package guided

import (
	"strconv"
	"strings"
)

var englishUnits = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19,
}

var englishTens = map[string]int{
	"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
}

// spelledNumbers writes in digits the numbers a key in a language courses
// are taught from spells in words (twenty two is 22, deux cent cinq is 205,
// treinta y dos is 32), up to 999 999, so an answer can give either. Accents
// don't count in the words (dieciseis is dieciséis). A lone article stays a
// word: un, une, uno and una are only a number inside one (vingt et un,
// ciento uno, mil una).
func spelledNumbers(key, language string) string {
	read := numberReaders[language]
	if read == nil {
		return key
	}
	words := strings.Fields(key)
	plain := strings.Fields(bare(key, language))
	if len(plain) != len(words) {
		plain = words
	}
	out := make([]string, 0, len(words))
	for i := 0; i < len(words); {
		if n, size := read(plain[i:]); size > 0 {
			out = append(out, strconv.Itoa(n))
			i += size
			continue
		}
		out = append(out, words[i])
		i++
	}

	return strings.Join(out, " ")
}

var numberReaders = map[string]func([]string) (int, int){
	"en": englishNumber,
	"fr": frenchNumber,
	"es": spanishNumber,
}

// englishNumber reads the number the words start with: how much it is, and
// how many words it takes (0 for none).
func englishNumber(words []string) (int, int) {
	n, size := belowThousand(words)
	if size == 0 || size >= len(words) || words[size] != "thousand" {
		return n, size
	}
	n, size = n*1000, size+1
	if rest, more := afterAnd(words[size:], belowThousand); more > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func belowThousand(words []string) (int, int) {
	n, size := belowHundred(words)
	if size == 0 || size >= len(words) || words[size] != "hundred" || n == 0 || n > 9 {
		return n, size
	}
	n, size = n*100, size+1
	if rest, more := afterAnd(words[size:], belowHundred); more > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func belowHundred(words []string) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	if n, ok := englishUnits[words[0]]; ok {
		return n, 1
	}
	tens, ok := englishTens[words[0]]
	if !ok {
		return 0, 0
	}
	if len(words) > 1 {
		if unit, ok := englishUnits[words[1]]; ok && unit > 0 && unit < 10 {
			return tens + unit, 2
		}
	}

	return tens, 1
}

// afterAnd reads a number that may follow "and" (a hundred and five).
func afterAnd(words []string, read func([]string) (int, int)) (int, int) {
	if len(words) > 1 && words[0] == "and" {
		if n, size := read(words[1:]); size > 0 && n > 0 {
			return n, size + 1
		}
		return 0, 0
	}
	if n, size := read(words); size > 0 && n > 0 {
		return n, size
	}

	return 0, 0
}

// numberConnectors join tens and units in a language that writes them apart
// (treinta y dos).
var numberConnectors = map[string]string{"es": "y", "la": "et"}

// joinNumbers writes the numbers a key spells in several words as one: 20 2
// is 22, 100 20 is 120, 2 1000 is 2000, and treinta y dos, written 30 y 2,
// is 32. Only tens join units across the connector, so the time las diez y
// cinco (10 y 5) stays as it is.
func joinNumbers(key, language string) string {
	words := strings.Fields(key)
	out := make([]string, 0, len(words))
	for i := 0; i < len(words); {
		n, err := strconv.Atoi(words[i])
		if err != nil || n < 0 {
			out = append(out, words[i])
			i++
			continue
		}
		total, current, j := 0, n, i+1
		for j < len(words) {
			next, connected := words[j], false
			if c := numberConnectors[language]; c != "" && next == c && j+1 < len(words) {
				next, connected = words[j+1], true
			}
			v, err := strconv.Atoi(next)
			if err != nil || v <= 0 {
				break
			}
			switch {
			case connected:
				if current < 30 || current > 90 || current%10 != 0 || v > 9 {
					break
				}
				current += v
				j += 2
				continue
			case v >= 1000 && current > 0 && current < 1000:
				total += current * v
				current = 0
				j++
				continue
			case v == 100 && current > 0 && current < 10:
				current *= 100
				j++
				continue
			case v < 1000 && current%place(v) == 0 && current > v:
				current += v
				j++
				continue
			case v < 1000 && current == 0 && total > 0:
				current = v
				j++
				continue
			}
			break
		}
		out = append(out, strconv.Itoa(total+current))
		i = j
	}

	return strings.Join(out, " ")
}

// place is the power of ten above a number's first digit: 10 for 7, 100 for
// 20 or 99.
func place(n int) int {
	p := 10
	for n >= p {
		p *= 10
	}

	return p
}

var frenchUnits = map[string]int{
	"zero": 0, "deux": 2, "trois": 3, "quatre": 4, "cinq": 5, "six": 6, "sept": 7, "huit": 8, "neuf": 9,
	"dix": 10, "onze": 11, "douze": 12, "treize": 13, "quatorze": 14, "quinze": 15, "seize": 16,
}

// frenchTens hold the Belgian and Swiss septante, huitante, octante and
// nonante too.
var frenchTens = map[string]int{
	"vingt": 20, "trente": 30, "quarante": 40, "cinquante": 50, "soixante": 60,
	"septante": 70, "huitante": 80, "octante": 80, "nonante": 90,
}

// frenchNumber reads a French number: dix-sept, soixante et onze,
// quatre-vingt-dix-neuf, deux cents, mille deux cent trente-quatre. Key has
// split the hyphens.
func frenchNumber(words []string) (int, int) {
	n, size := frenchBelowThousand(words, false)
	if size > 0 && n == 0 || size >= len(words) || words[size] != "mille" && words[size] != "mil" {
		return n, size
	}
	if size == 0 {
		n = 1
	}
	n, size = n*1000, size+1
	if rest, more := frenchBelowThousand(words[size:], true); more > 0 && rest > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func frenchBelowThousand(words []string, one bool) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	n, size := 100, 1
	if words[0] != "cent" {
		n, size = frenchBelowHundred(words, one)
		if size == 0 || size >= len(words) || words[size] != "cent" && words[size] != "cents" || n < 2 || n > 9 {
			return n, size
		}
		n, size = n*100, size+1
	}
	if rest, more := frenchBelowHundred(words[size:], true); more > 0 && rest > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func frenchBelowHundred(words []string, one bool) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	tens, size := 0, 0
	if t, ok := frenchTens[words[0]]; ok {
		tens, size = t, 1
	} else if words[0] == "quatre" && len(words) > 1 && (words[1] == "vingt" || words[1] == "vingts") {
		tens, size = 80, 2
	}
	if size == 0 {
		return frenchSmall(words, one)
	}
	if words[size-1] == "vingts" {
		return tens, size
	}

	rest := words[size:]
	if len(rest) > 1 && rest[0] == "et" {
		switch {
		case rest[1] == "un" || rest[1] == "une":
			return tens + 1, size + 2
		case rest[1] == "onze" && tens == 60:
			return 71, size + 2
		}

		return tens, size
	}
	sixties := tens == 60 || tens == 80 && words[0] == "quatre"
	if n, more := frenchSmall(rest, tens == 80); more > 0 && n > 0 && (n < 10 || sixties) {
		return tens + n, size + more
	}

	return tens, size
}

// frenchSmall reads 0 to 19, and un or une when they may be a number.
func frenchSmall(words []string, one bool) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	switch word := words[0]; {
	case word == "un" || word == "une":
		if one {
			return 1, 1
		}
		return 0, 0
	case word == "dix" && len(words) > 1:
		if n, ok := map[string]int{"sept": 7, "huit": 8, "neuf": 9}[words[1]]; ok {
			return 10 + n, 2
		}
	}
	if n, ok := frenchUnits[words[0]]; ok {
		return n, 1
	}

	return 0, 0
}

var spanishUnits = map[string]int{
	"cero": 0, "dos": 2, "tres": 3, "cuatro": 4, "cinco": 5, "seis": 6, "siete": 7, "ocho": 8, "nueve": 9,
	"diez": 10, "once": 11, "doce": 12, "trece": 13, "catorce": 14, "quince": 15, "dieciseis": 16,
	"diecisiete": 17, "dieciocho": 18, "diecinueve": 19, "veinte": 20, "veintiuno": 21, "veintiun": 21,
	"veintiuna": 21, "veintidos": 22, "veintitres": 23, "veinticuatro": 24, "veinticinco": 25,
	"veintiseis": 26, "veintisiete": 27, "veintiocho": 28, "veintinueve": 29,
}

var spanishTens = map[string]int{
	"treinta": 30, "cuarenta": 40, "cincuenta": 50, "sesenta": 60, "setenta": 70, "ochenta": 80, "noventa": 90,
}

var spanishHundreds = map[string]int{
	"cien": 100, "ciento": 100, "doscientos": 200, "doscientas": 200, "trescientos": 300, "trescientas": 300,
	"cuatrocientos": 400, "cuatrocientas": 400, "quinientos": 500, "quinientas": 500, "seiscientos": 600,
	"seiscientas": 600, "setecientos": 700, "setecientas": 700, "ochocientos": 800, "ochocientas": 800,
	"novecientos": 900, "novecientas": 900,
}

// spanishNumber reads a Spanish number: dieciséis, treinta y dos, ciento
// uno, doscientas, dos mil quinientos.
func spanishNumber(words []string) (int, int) {
	n, size := spanishBelowThousand(words, false)
	if size > 0 && n == 0 || size >= len(words) || words[size] != "mil" {
		return n, size
	}
	if size == 0 {
		n = 1
	}
	n, size = n*1000, size+1
	if rest, more := spanishBelowThousand(words[size:], true); more > 0 && rest > 0 {
		n, size = n+rest, size+more
	}

	return n, size
}

func spanishBelowThousand(words []string, one bool) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	hundreds, ok := spanishHundreds[words[0]]
	if !ok {
		return spanishBelowHundred(words, one)
	}
	if words[0] == "cien" {
		return 100, 1
	}
	if rest, more := spanishBelowHundred(words[1:], true); more > 0 && rest > 0 {
		return hundreds + rest, 1 + more
	}

	return hundreds, 1
}

func spanishBelowHundred(words []string, one bool) (int, int) {
	if len(words) == 0 {
		return 0, 0
	}
	if tens, ok := spanishTens[words[0]]; ok {
		if len(words) > 2 && words[1] == "y" {
			if n, size := spanishSmall(words[2:], true); size > 0 && n > 0 && n < 10 {
				return tens + n, 3
			}
		}
		return tens, 1
	}

	return spanishSmall(words, one)
}

// spanishSmall reads 0 to 29, and uno, un or una when they may be a number.
func spanishSmall(words []string, one bool) (int, int) {
	switch words[0] {
	case "uno", "un", "una":
		if one {
			return 1, 1
		}
		return 0, 0
	}
	if n, ok := spanishUnits[words[0]]; ok {
		return n, 1
	}

	return 0, 0
}
