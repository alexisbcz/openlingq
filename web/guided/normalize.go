package guided

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Key is the form answers are compared in: lowercase, without punctuation,
// with one kind of apostrophe and single spaces. Stress marks never count
// (молоко́ is молоко), Russian ё matches е, German ä matches ae, and English
// contractions match their long forms (I'm is I am). In Latin, macrons and
// breves never count (rosā is rosa), and i matches j and u matches v, as
// editions write them either way (Iūlia is Julia, uīnum is vinum). A
// capital Σ at the end of a word lowers to ς, as Greek writes it (ΟΔΟΣ is
// οδος). Italian keeps the apostrophe that ends an elided word (un', l',
// po'), so un' and un are two words. French writes œ and æ as oe and ae,
// and splits an elision at its apostrophe (l'eau is l eau, j’ai is j ai), so
// a learner may type the apostrophe either way, or a space for it.
// Spanish ¿ and ¡, French « » and no-break spaces are punctuation and
// spaces like any other.
func Key(text, language string) string {
	return fold(text, language, true, true)
}

// CasedKey is Key without lowering the case, for the glossary entries whose
// case tells them apart (German Sie and sie).
func CasedKey(text, language string) string {
	return fold(text, language, false, true)
}

func fold(text, language string, lower, letters bool) string {
	runes := []rune(norm.NFD.String(text))

	var b strings.Builder
	var previous rune
	for i, r := range runes {
		switch {
		case r == '\u0301' || r == '\u0300':
			if isCyrillic(previous) {
				continue
			}
			b.WriteRune(r)
		case letters && (r == '\u0304' || r == '\u0306') && language == "la" && isLatin(previous):
			continue
		case isApostrophe(r):
			b.WriteRune('\'')
		case r == '-' || r == '‐' || r == '‑':
			b.WriteRune(' ')
		case unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r):
			b.WriteRune(' ')
		case lower && r == 'Σ' && isGreek(previous) && !letterFollows(runes[i+1:]):
			b.WriteRune('ς')
		case lower:
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
		if !unicode.Is(unicode.Mn, r) {
			previous = r
		}
	}

	key := norm.NFC.String(b.String())
	words := strings.Fields(key)
	for i, word := range words {
		words[i] = trimApostrophes(word, language)
	}
	key = strings.Join(strings.Fields(strings.Join(words, " ")), " ")

	switch language {
	case "ru":
		key = strings.NewReplacer("ё", "е", "Ё", "Е").Replace(key)
	}
	if !letters {
		return key
	}
	switch language {
	case "de":
		key = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "Ä", "Ae", "Ö", "Oe", "Ü", "Ue", "ẞ", "SS").Replace(key)
	case "en":
		if lower {
			key = expandContractions(key)
		}
	case "fr":
		key = frenchLetters.Replace(key)
		key = strings.Join(strings.Fields(strings.ReplaceAll(key, "'", " ")), " ")
	case "la":
		key = strings.NewReplacer("j", "i", "v", "u", "J", "I", "V", "U").Replace(key)
	}

	return key
}

// trimApostrophes drops the apostrophes around a word, which are quotes,
// except the one that ends an Italian elision (un', dell').
func trimApostrophes(word, language string) string {
	if language == "it" && !strings.HasPrefix(word, "'") && strings.HasSuffix(word, "'") {
		if stem := strings.TrimRight(word, "'"); stem != "" {
			return stem + "'"
		}
	}

	return strings.Trim(word, "'")
}

// Bare drops the accents of Latin and Greek letters from a key (está →
// esta, καλός → καλος, Ελλάδα → Ελλαδα, προϊόν → προιον), so an answer that
// differs only by them can be told apart from a wrong one. German umlauts,
// written ae, oe and ue by Key, lose their e, and Greek final ς is σ, so
// καλόσ typed with the inner sigma is a slip of spelling too.
func Bare(key, language string) string {
	return bare(spelling(key, language), language)
}

func bare(key, language string) string {
	if language == "de" {
		key = strings.NewReplacer("ae", "a", "oe", "o", "ue", "u").Replace(key)
	}

	var b strings.Builder
	var base rune
	for _, r := range norm.NFD.String(key) {
		if unicode.Is(unicode.Mn, r) {
			if !isLatin(base) && !isGreek(base) {
				b.WriteRune(r)
			}

			continue
		}
		base = r
		b.WriteRune(r)
	}

	return norm.NFC.String(b.String())
}

// spelling undoes the slips of spelling that aren't accents: Greek σ typed
// for a final ς, and an Italian elision typed without its apostrophe (un po
// for un po').
func spelling(key, language string) string {
	switch language {
	case "el":
		return strings.ReplaceAll(key, "ς", "σ")
	case "it":
		words := strings.Fields(key)
		for i, word := range words {
			words[i] = strings.TrimRight(word, "'")
		}
		return strings.Join(words, " ")
	}

	return key
}

// Words splits text into the words the reader would show, normalized as Key
// does but without folding: apostrophes inside a word keep it whole (l'acqua),
// hyphens split it.
func Words(text, language string) []string {
	var words []string
	for _, token := range Tokens(text, language) {
		words = append(words, token.Word)
	}

	return words
}

// Token is a word of a text: as Words gives it, as written (with its
// capitals), and whether it starts a sentence.
type Token struct {
	Word    string
	Cased   string
	Initial bool
}

// Capitals reports whether the token is written all in capitals, as signs
// are (ΤΑΞΙ, EXIT), with at least two letters.
func (t Token) Capitals() bool {
	letters := 0
	for _, r := range t.Cased {
		if unicode.IsLetter(r) {
			if !unicode.IsUpper(r) {
				return false
			}
			letters++
		}
	}

	return letters >= 2
}

// Tokens splits text into words as Words does, keeping each word's capitals
// and where its sentence starts: at the start of the text or of a line, and
// after . ! ? … or :.
func Tokens(text, language string) []Token {
	var tokens []Token
	for line := range strings.SplitSeq(text, "\n") {
		initial := true
		for _, field := range strings.Fields(line) {
			lower := strings.Fields(fold(field, language, true, false))
			cased := strings.Fields(fold(field, language, false, false))
			for i, word := range lower {
				if strings.IndexFunc(word, unicode.IsLetter) < 0 || i >= len(cased) {
					continue
				}
				tokens = append(tokens, Token{Word: word, Cased: cased[i], Initial: initial})
				initial = false
			}
			if ends := strings.TrimRightFunc(field, func(r rune) bool { return strings.ContainsRune(`"'»”’)]`, r) }); ends != "" {
				if last, _ := utf8.DecodeLastRuneInString(ends); strings.ContainsRune(".!?…:;\u037e", last) {
					initial = true
				}
			}
		}
	}

	return tokens
}

func isApostrophe(r rune) bool {
	return strings.ContainsRune("'’ʼ‘`´ʹ", r)
}

func isCyrillic(r rune) bool {
	return unicode.Is(unicode.Cyrillic, r)
}

func isGreek(r rune) bool {
	return unicode.Is(unicode.Greek, r)
}

// letterFollows reports whether the next character that is not a combining
// mark is a letter.
func letterFollows(rest []rune) bool {
	for _, r := range rest {
		if !unicode.Is(unicode.Mn, r) {
			return unicode.IsLetter(r)
		}
	}

	return false
}

func isLatin(r rune) bool {
	return unicode.Is(unicode.Latin, r)
}

var frenchLetters = strings.NewReplacer("œ", "oe", "æ", "ae", "Œ", "Oe", "Æ", "Ae")

var contractions = strings.NewReplacer(
	"i'm ", "i am ",
	"you're ", "you are ",
	"we're ", "we are ",
	"they're ", "they are ",
	"he's ", "he is ",
	"she's ", "she is ",
	"it's ", "it is ",
	"that's ", "that is ",
	"what's ", "what is ",
	"where's ", "where is ",
	"who's ", "who is ",
	"there's ", "there is ",
	"how's ", "how is ",
	"i've ", "i have ",
	"you've ", "you have ",
	"we've ", "we have ",
	"they've ", "they have ",
	"i'll ", "i will ",
	"you'll ", "you will ",
	"he'll ", "he will ",
	"she'll ", "she will ",
	"we'll ", "we will ",
	"they'll ", "they will ",
	"i'd ", "i would ",
	"you'd ", "you would ",
	"don't ", "do not ",
	"doesn't ", "does not ",
	"didn't ", "did not ",
	"isn't ", "is not ",
	"aren't ", "are not ",
	"wasn't ", "was not ",
	"weren't ", "were not ",
	"haven't ", "have not ",
	"hasn't ", "has not ",
	"won't ", "will not ",
	"wouldn't ", "would not ",
	"can't ", "cannot ",
	"couldn't ", "could not ",
	"shouldn't ", "should not ",
	"let's ", "let us ",
)

func expandContractions(key string) string {
	expanded := contractions.Replace(key + " ")

	return strings.TrimSpace(strings.ReplaceAll(expanded, "can not", "cannot"))
}
