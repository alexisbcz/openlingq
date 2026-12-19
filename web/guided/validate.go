package guided

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Problem is something wrong in a course's files. Warnings are worth a look
// but don't stop an import.
type Problem struct {
	File    string `json:"file"`
	Where   string `json:"where"`
	Message string `json:"message"`
	Warning bool   `json:"warning"`
}

func (p Problem) String() string {
	level := "error"
	if p.Warning {
		level = "warning"
	}
	if p.Where == "" {
		return fmt.Sprintf("%s: %s: %s", p.File, level, p.Message)
	}

	return fmt.Sprintf("%s: %s: %s: %s", p.File, p.Where, level, p.Message)
}

// Limits a course's content is held to.
const (
	MinExercises = 7
	MaxExercises = 20
	MinChoices   = 2
	MaxChoices   = 6
	MinPairs     = 3
	MaxPairs     = 6
	MinTest      = 8
)

// SourceLanguages are the languages courses can be taught from: the
// interface languages, so a learner reads the course in their own.
var SourceLanguages = []string{"en", "fr", "es"}

// Validate checks every course in fsys and returns what is wrong with them.
// languages lists the codes a course may teach.
func Validate(fsys fs.FS, languages []string) []Problem {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return []Problem{{File: ".", Message: err.Error()}}
	}

	var problems []Problem
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := entry.Name()
		if _, err := fs.Stat(fsys, path.Join(dir, "course.yaml")); err != nil {
			problems = append(problems, Problem{File: dir, Message: "the folder has no course.yaml"})
			continue
		}
		problems = append(problems, ValidateCourse(fsys, dir, languages)...)
	}

	return problems
}

// ValidateCourse checks the course in folder dir.
func ValidateCourse(fsys fs.FS, dir string, languages []string) []Problem {
	course, err := LoadCourse(fsys, dir)
	if err != nil {
		file, message := path.Join(dir, "course.yaml"), err.Error()
		if fileErr, ok := err.(*FileError); ok {
			file, message = fileErr.File, fileErr.Err.Error()
		}

		return []Problem{{File: file, Message: message}}
	}

	v := &validator{course: course, file: path.Join(dir, "course.yaml")}
	v.checkCourse(dir, languages)
	for _, file := range UnlistedUnits(fsys, dir, course) {
		v.problems = append(v.problems, Problem{File: file, Message: "course.yaml doesn't list this unit, so nobody would see it", Warning: true})
	}
	v.checkTranslations(fsys, dir)

	return v.problems
}

type validator struct {
	course   Course
	file     string
	problems []Problem
	checker  Checker

	// glossary maps each word's ID to the unit that defines it, and
	// spellings each spelling's key (cased for a case-sensitive word) to the
	// unit whose glossary has it.
	glossary  map[string]string
	spellings map[string]string
	lexicon   Lexicon
	names     map[string]bool
	// letters holds the single letters the path shows on their own so far.
	letters map[string]bool
	// taught holds the IDs of the words learners have met so far, in path
	// order.
	taught map[string]bool
	ids    map[string]string
}

func (v *validator) fail(where, format string, args ...any) {
	v.problems = append(v.problems, Problem{File: v.file, Where: where, Message: fmt.Sprintf(format, args...)})
}

func (v *validator) warn(where, format string, args ...any) {
	v.problems = append(v.problems, Problem{File: v.file, Where: where, Message: fmt.Sprintf(format, args...), Warning: true})
}

func (v *validator) checkCourse(dir string, languages []string) {
	c := v.course
	if c.ID != dir {
		v.fail("id", "the id is %q but the folder is %q: they must be the same", c.ID, dir)
	}
	if !slices.Contains(languages, c.Language) {
		v.fail("language", "%q is not a language OpenLingQ supports (support/languages)", c.Language)
	}
	if !slices.Contains(SourceLanguages, c.From) {
		v.fail("from", "courses are taught from %s, not %q", strings.Join(SourceLanguages, ", "), c.From)
	}
	if c.Language == c.From {
		v.fail("from", "a course can't teach %s from %s", c.Language, c.From)
	} else if want := c.Language + "-" + c.From; c.ID != want && c.Language != "" && c.From != "" {
		v.warn("id", "a course of %s taught from %s is called %s: name the course and its folder so", c.Language, c.From, want)
	}
	v.required("title", c.Title)
	v.required("description", c.Description)
	v.sourceTitle("title", c.Title)
	v.sourceText("description", c.Description)
	v.checkCourseLevels()
	if len(c.UnitFiles) == 0 {
		v.fail("units", "the course has no units")
	}
	v.unique("units", c.UnitFiles)

	v.checker = NewChecker(c)
	v.glossary = map[string]string{}
	v.spellings = map[string]string{}
	v.lexicon = NewLexicon(c.Language, nil)
	v.names = map[string]bool{}
	v.letters = map[string]bool{}
	v.taught = map[string]bool{}
	v.ids = map[string]string{}
	for _, name := range c.Names {
		for _, word := range Words(name, c.Language) {
			v.names[word] = true
		}
	}
	v.addLetters("letters", c.Letters)

	for _, unit := range c.Units {
		v.file = unit.File
		v.collectWords(unit)
	}
	for _, unit := range c.Units {
		v.file = unit.File
		v.checkLemmas(unit)
	}
	for _, unit := range c.Units {
		v.file = unit.File
		v.checkUnit(unit)
	}
}

func (v *validator) required(where, value string) {
	if strings.TrimSpace(value) == "" {
		v.fail(where, "this is required")
	}
}

func (v *validator) unique(where string, values []string) {
	seen := map[string]bool{}
	for _, value := range values {
		if seen[value] {
			v.fail(where, "%q is listed twice", value)
		}
		seen[value] = true
	}
}

// id records an id and fails when another unit, lesson or exercise has it.
func (v *validator) id(where, id string) {
	if strings.TrimSpace(id) == "" {
		v.fail(where, "the id is missing")
		return
	}
	if strings.ContainsAny(id, " /") || strings.ToLower(id) != id {
		v.fail(where, "the id %q must be lowercase, without spaces or slashes", id)
	}
	if other, ok := v.ids[id]; ok {
		v.fail(where, "the id %q is already used by %s", id, other)
		return
	}
	v.ids[id] = v.file + " " + where
}

func (v *validator) collectWords(unit Unit) {
	language := v.course.Language
	for i, word := range unit.Words {
		where := fmt.Sprintf("words[%d] (%s)", i, word.Text)
		if Key(word.Text, language) == "" {
			v.fail(where, "the word has no text")
			continue
		}
		if strings.TrimSpace(word.Gloss) == "" {
			v.fail(where, "%q has no gloss: give its meaning in %s", word.Text, localeName(v.course.From))
		}
		if word.Number != nil && *word.Number < 0 {
			v.fail(where+".number", "a number word stands for a number of 0 or more")
		}
		if other, ok := v.spellings[v.spellingKey(word, word.Text)]; ok {
			v.fail(where, "%q is already in the glossary of %s: a word has one entry per course, so put every meaning in its gloss (or, for two words that differ by case, mark them case_sensitive)", word.Text, other)
			continue
		}

		v.spellings[v.spellingKey(word, word.Text)] = unit.File
		for _, spelling := range word.Also {
			key := v.spellingKey(word, spelling)
			switch other, ok := v.spellings[key]; {
			case Key(spelling, language) == "":
				v.fail(where+".also", "a spelling has no text")
			case key == v.spellingKey(word, word.Text):
				v.fail(where+".also", "%q is the word's own spelling once case, stress marks and punctuation are ignored", spelling)
			case ok:
				v.fail(where+".also", "%q is already in the glossary of %s", spelling, other)
			default:
				v.spellings[key] = unit.File
			}
		}
		v.glossary[word.ID(language)] = unit.File
		v.lexicon.Add(word)
	}
}

// spellingKey is the key a spelling is unique by: its key, or its cased key
// for a case-sensitive word. A lowercase case-sensitive spelling has the same
// key as a plain one, so the two clash.
func (v *validator) spellingKey(word Word, spelling string) string {
	if word.CaseSensitive {
		return CasedKey(spelling, v.course.Language)
	}

	return Key(spelling, v.course.Language)
}

// addLetters records the single letters shown from here on.
func (v *validator) addLetters(where string, letters []string) {
	seen := map[string]bool{}
	for _, letter := range letters {
		key := Key(letter, v.course.Language)
		if !singleLetter(key) {
			v.fail(where, "%q is not a single letter", letter)
			continue
		}
		if seen[key] {
			v.fail(where, "%q is listed twice", letter)
		}
		seen[key] = true
		v.letters[key] = true
	}
}

// singleLetter reports whether key is one letter, with or without marks.
func singleLetter(key string) bool {
	letters := 0
	for _, r := range norm.NFD.String(key) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r):
			letters++
		default:
			return false
		}
	}

	return letters == 1
}

func (v *validator) checkLemmas(unit Unit) {
	for i, word := range unit.Words {
		if word.Lemma == "" {
			continue
		}
		where := fmt.Sprintf("words[%d] (%s)", i, word.Text)
		lemma, ok := v.lexicon.Entry(word.Lemma)
		if ok && lemma.ID(v.course.Language) == word.ID(v.course.Language) {
			v.fail(where, "%q is its own lemma: leave lemma out", word.Text)
			continue
		}
		if !ok {
			v.fail(where, "the lemma %q of %q has no glossary entry of its own: add one with its gloss", word.Lemma, word.Text)
		}
	}
}

func (v *validator) checkUnit(unit Unit) {
	v.id("id", unit.ID)
	v.required("title", unit.Title)
	v.required("description", unit.Description)
	v.sourceTitle("title", unit.Title)
	v.sourceText("description", unit.Description)
	if len(unit.Lessons) == 0 {
		v.fail("lessons", "the unit has no lessons")
	}
	if len(unit.Words) == 0 {
		v.fail("words", "the unit teaches no words")
	}

	v.addLetters("letters", unit.Letters)

	teaching := map[string]string{}
	for i, lesson := range unit.Lessons {
		for _, text := range lesson.Words {
			id := v.entryID(text)
			if other, ok := teaching[id]; ok {
				v.fail(fmt.Sprintf("lessons[%d] (%s).words", i, lesson.ID), "%q is already taught by lesson %s", text, other)
			}
			teaching[id] = lesson.ID
		}
	}
	for i, word := range unit.Words {
		if _, ok := teaching[word.ID(v.course.Language)]; !ok {
			v.fail(fmt.Sprintf("words[%d] (%s)", i, word.Text), "no lesson of the unit teaches %q: add it to one lesson's words", word.Text)
		}
	}

	for i, lesson := range unit.Lessons {
		v.checkLesson(unit, lesson, fmt.Sprintf("lessons[%d] (%s)", i, lesson.ID))
	}

	for i, exercise := range unit.Test {
		v.checkExercise(exercise, fmt.Sprintf("test[%d] (%s)", i, exercise.ID))
	}
	if len(unit.Test) > 0 && len(unit.Test) < MinTest {
		v.warn("test", "a unit test of %d exercises is short: give it at least %d, or leave test out to draw one from the lessons", len(unit.Test), MinTest)
	}

	v.checkReading(unit.Reading)
}

func (v *validator) checkLesson(unit Unit, lesson Lesson, where string) {
	v.id(where+".id", lesson.ID)
	v.required(where+".title", lesson.Title)
	v.sourceTitle(where+".title", lesson.Title)
	v.sourceText(where+".tip", lesson.Tip)

	for _, text := range lesson.Words {
		id := v.entryID(text)
		if v.glossary[id] != unit.File {
			if other, ok := v.glossary[id]; ok {
				v.fail(where+".words", "%q is in the glossary of %s, not this unit's", text, other)
			} else {
				v.fail(where+".words", "%q is not in the unit's glossary (words)", text)
			}
			continue
		}
		v.taught[id] = true
	}

	switch n := len(lesson.Exercises); {
	case n < MinExercises:
		v.fail(where+".exercises", "a lesson needs at least %d exercises, this one has %d", MinExercises, n)
	case n > MaxExercises:
		v.warn(where+".exercises", "%d exercises is more than five minutes: split the lesson (at most %d)", n, MaxExercises)
	}

	types := map[string]bool{}
	for i, exercise := range lesson.Exercises {
		v.checkExercise(exercise, fmt.Sprintf("%s.exercises[%d] (%s)", where, i, exercise.ID))
		types[exercise.Type] = true
	}
	if len(lesson.Exercises) >= MinExercises && len(types) < 3 {
		v.warn(where+".exercises", "the lesson uses %d kinds of exercise: mix at least 3", len(types))
	}
}

func (v *validator) checkReading(reading Reading) {
	v.required("reading.title", reading.Title)
	v.required("reading.text", reading.Text)
	v.covered("reading.title", reading.Title)
	v.covered("reading.text", reading.Text)
	if n := len(Words(reading.Text, v.course.Language)); n > 0 && n < 40 {
		v.warn("reading.text", "the reading has %d words: aim for 60 to 250", n)
	}
}

// entryID is the ID of the entry a course file names, or its key when there
// is none.
func (v *validator) entryID(text string) string {
	if word, ok := v.lexicon.Entry(text); ok {
		return word.ID(v.course.Language)
	}

	return Key(text, v.course.Language)
}

// taughtAmong reports whether one of the entries a word can be is taught.
func (v *validator) taughtAmong(words []Word) bool {
	return slices.ContainsFunc(words, func(w Word) bool { return v.taught[w.ID(v.course.Language)] })
}

// covered fails for each word of a text in the course's language that has no
// glossary entry, or that the path hasn't taught yet.
func (v *validator) covered(where, text string) {
	tokens := Tokens(text, v.course.Language)
	inPhrase := v.phraseWords(tokens)

	reported := map[string]bool{}
	for i, token := range tokens {
		word := token.Word
		if v.names[word] || inPhrase[i] || reported[word] {
			continue
		}
		found := v.lexicon.Find(token.Cased, token.Initial)
		if v.taughtAmong(found) {
			continue
		}
		if v.elision(token.Cased) {
			continue
		}
		key := Key(word, v.course.Language)
		if v.letters[key] && singleLetter(key) {
			continue
		}
		reported[word] = true
		if len(found) > 0 {
			v.fail(where, "%q is used before a lesson teaches it (it is taught in %s)", word, v.glossary[found[0].ID(v.course.Language)])
		} else {
			v.fail(where, "%q has no glossary entry: add it with its gloss to a unit's words and to the lesson that teaches it, or to the course's names", word)
		}
	}
}

// elision accepts l'acqua when both l' (or l) and acqua are taught.
func (v *validator) elision(word string) bool {
	head, tail, ok := strings.Cut(word, "'")
	if !ok || head == "" || tail == "" {
		return false
	}

	elided := v.taughtAmong(v.lexicon.Find(head+"'", false)) || v.taughtAmong(v.lexicon.Find(head, false))

	return elided && (v.taughtAmong(v.lexicon.Find(tail, false)) || v.names[Key(tail, "")])
}

// phraseWords marks the words that are part of a taught phrase, so buenos
// días is covered by its entry even when buenos isn't one.
func (v *validator) phraseWords(tokens []Token) map[int]bool {
	marked := map[int]bool{}
	for size := min(4, len(tokens)); size >= 2; size-- {
		for i := 0; i+size <= len(tokens); i++ {
			parts := make([]string, size)
			for j := range size {
				parts[j] = tokens[i+j].Cased
			}
			if v.taughtAmong(v.lexicon.Find(strings.Join(parts, " "), tokens[i].Initial)) {
				for j := i; j < i+size; j++ {
					marked[j] = true
				}
			}
		}
	}

	return marked
}

func (v *validator) checkExercise(e Exercise, where string) {
	v.id(where+".id", e.ID)
	if !slices.Contains(Types, e.Type) {
		v.fail(where+".type", "%q is not an exercise type: use one of %s", e.Type, strings.Join(Types, ", "))
		return
	}

	c := v.course
	if e.From != "" && e.From != c.Language && e.From != c.From {
		v.fail(where+".from", "from must be %s or %s", c.Language, c.From)
	}
	for _, answer := range append(append(slices.Clone(e.Answers), e.Answer), e.Reject...) {
		if _, err := Expand(answer); err != nil {
			v.fail(where, "%v", err)
		}
	}
	if len(e.Reject) > 0 && (e.Type == Gap && len(e.Choices) > 0 || e.Type == Listen && e.Mode == Pick) {
		v.fail(where+".reject", "only a typed answer can reject words: a choice is right or wrong already")
	}

	switch e.Type {
	case Choose:
		v.checkChoose(e, where)
	case Translate:
		v.checkTranslate(e, where)
	case Build:
		v.checkBuild(e, where)
	case Match:
		v.checkMatch(e, where)
	case Gap:
		v.checkGap(e, where)
	case Listen:
		v.checkListen(e, where)
	case Speak:
		v.required(where+".text", e.Text)
		v.required(where+".translation", e.Translation)
		v.covered(where+".text", e.Text)
	}

	v.unused(e, where)
	v.rightAnswerPasses(e, where)
	v.checkSourceTexts(e, where)
}

func (v *validator) inTarget(e Exercise) bool {
	return e.PromptLanguage(v.course) == v.course.Language
}

func (v *validator) checkChoose(e Exercise, where string) {
	v.required(where+".prompt", e.Prompt)
	v.required(where+".answer", e.Answer)
	v.choices(where, e.Choices, e.Answer, e.AnswerLanguage(v.course))
	if v.inTarget(e) {
		v.covered(where+".prompt", e.Prompt)
	} else {
		for _, choice := range e.Choices {
			v.covered(where+".choices", choice)
		}
	}
}

func (v *validator) checkTranslate(e Exercise, where string) {
	v.required(where+".prompt", e.Prompt)
	if len(e.Answers) == 0 {
		v.fail(where+".answers", "a translate exercise needs answers: the main translation first, then every other right one")
	}
	if v.inTarget(e) {
		v.covered(where+".prompt", e.Prompt)
	} else {
		for _, answer := range e.Accepted() {
			v.covered(where+".answers", answer)
		}
	}
	v.duplicates(where+".answers", e.Accepted(), e.AnswerLanguage(v.course))
}

func (v *validator) checkBuild(e Exercise, where string) {
	v.required(where+".prompt", e.Prompt)
	v.required(where+".answer", e.Answer)
	language := e.AnswerLanguage(v.course)

	tiles := Words(Display(e.Answer), language)
	if len(tiles) < 2 {
		v.fail(where+".answer", "a sentence to build needs at least two words")
	}
	if len(e.Distractors) == 0 {
		v.warn(where+".distractors", "with no extra words, the only choice is the order: add one or two distractors")
	}
	for _, answer := range e.Accepted() {
		if !sameWords(Words(answer, language), tiles) {
			v.fail(where+".answers", "%q can't be built from the tiles of %q: alternatives must use the same words in another order", answer, Display(e.Answer))
		}
	}
	for _, distractor := range e.Distractors {
		if len(Words(distractor, language)) != 1 {
			v.fail(where+".distractors", "%q must be a single word", distractor)
		}
		if words := Words(distractor, language); len(words) == 1 && slices.Contains(tiles, words[0]) {
			v.warn(where+".distractors", "%q is also a word of the answer", distractor)
		}
	}

	if v.inTarget(e) {
		v.covered(where+".prompt", e.Prompt)
	} else {
		v.covered(where+".answer", Display(e.Answer))
		for _, distractor := range e.Distractors {
			v.covered(where+".distractors", distractor)
		}
	}
}

func (v *validator) checkMatch(e Exercise, where string) {
	if n := len(e.Pairs); n < MinPairs || n > MaxPairs {
		v.fail(where+".pairs", "a match exercise takes %d to %d pairs, not %d", MinPairs, MaxPairs, n)
	}
	var left, right []string
	for i, pair := range e.Pairs {
		if strings.TrimSpace(pair[0]) == "" || strings.TrimSpace(pair[1]) == "" {
			v.fail(fmt.Sprintf("%s.pairs[%d]", where, i), "both sides of a pair are required")
		}
		left = append(left, Key(pair[0], v.course.Language))
		right = append(right, Key(pair[1], v.course.From))
		v.covered(fmt.Sprintf("%s.pairs[%d]", where, i), pair[0])
	}
	v.unique(where+".pairs", left)
	v.unique(where+".pairs", right)
}

func (v *validator) checkGap(e Exercise, where string) {
	v.required(where+".translation", e.Translation)
	if strings.Count(e.Text, GapMarker) != 1 {
		v.fail(where+".text", "the text needs exactly one %s where the missing words go", GapMarker)
		return
	}
	if len(e.Answers) == 0 {
		v.fail(where+".answers", "a gap needs the words that fill it")
		return
	}
	if len(e.Choices) > 0 {
		v.choices(where, e.Choices, Display(e.Answers[0]), v.course.Language)
	}
	for _, answer := range e.Accepted() {
		v.covered(where+".text", strings.Replace(e.Text, GapMarker, answer, 1))
	}
	for _, choice := range e.Choices {
		v.covered(where+".choices", choice)
	}
	v.duplicates(where+".answers", e.Accepted(), v.course.Language)
}

func (v *validator) checkListen(e Exercise, where string) {
	v.required(where+".text", e.Text)
	v.required(where+".translation", e.Translation)
	v.covered(where+".text", e.Text)
	switch e.Mode {
	case Pick:
		v.choices(where, e.Choices, e.Text, v.course.Language)
		for _, choice := range e.Choices {
			v.covered(where+".choices", choice)
		}
	case Type:
		for _, answer := range e.Answers {
			v.covered(where+".answers", answer)
		}
	default:
		v.fail(where+".mode", "a listen exercise's mode is %s (choose what you hear) or %s (write it)", Pick, Type)
	}
}

// choices checks a multiple choice: the right answer among a few different
// options.
func (v *validator) choices(where string, choices []string, answer, language string) {
	if n := len(choices); n < MinChoices || n > MaxChoices {
		v.fail(where+".choices", "give %d to %d choices, not %d", MinChoices, MaxChoices, n)
	}
	right := 0
	keys := map[string]bool{}
	for _, choice := range choices {
		key := Key(choice, language)
		if keys[key] {
			v.fail(where+".choices", "%q is a choice twice", choice)
		}
		keys[key] = true
		if key == Key(answer, language) {
			right++
		}
	}
	if right == 0 && answer != "" {
		v.fail(where+".choices", "the answer %q is not one of the choices", answer)
	}
}

func (v *validator) duplicates(where string, answers []string, language string) {
	seen := map[string]string{}
	for _, answer := range answers {
		key := Key(answer, language)
		if other, ok := seen[key]; ok && other != answer {
			v.warn(where, "%q and %q are the same answer once case, stress marks and punctuation are ignored", other, answer)
		}
		seen[key] = answer
	}
}

// unused warns about fields the exercise's type ignores, which are usually a
// mistake.
func (v *validator) unused(e Exercise, where string) {
	allowed := map[string][]string{
		Choose:    {"prompt", "from", "choices", "answer"},
		Translate: {"prompt", "from", "answers", "reject", "strict_accents"},
		Build:     {"prompt", "from", "answer", "answers", "distractors"},
		Match:     {"pairs"},
		Gap:       {"text", "answers", "choices", "translation", "reject", "strict_accents"},
		Listen:    {"text", "mode", "choices", "answers", "translation", "reject", "strict_accents"},
		Speak:     {"text", "answers", "translation"},
	}[e.Type]
	set := map[string]bool{
		"prompt":         e.Prompt != "",
		"from":           e.From != "",
		"choices":        len(e.Choices) > 0,
		"answer":         e.Answer != "",
		"answers":        len(e.Answers) > 0,
		"distractors":    len(e.Distractors) > 0,
		"pairs":          len(e.Pairs) > 0,
		"text":           e.Text != "",
		"translation":    e.Translation != "",
		"mode":           e.Mode != "",
		"reject":         len(e.Reject) > 0,
		"strict_accents": e.StrictAccents,
	}
	for _, field := range []string{"prompt", "from", "choices", "answer", "answers", "distractors", "pairs", "text", "translation", "mode", "reject", "strict_accents"} {
		if set[field] && !slices.Contains(allowed, field) {
			v.fail(where+"."+field, "a %s exercise has no %s", e.Type, field)
		}
	}
}

// rightAnswerPasses runs the engine on the exercise's own answers, so an
// exercise can't ship that nobody could get right.
func (v *validator) rightAnswerPasses(e Exercise, where string) {
	var answers []Answer
	switch e.Type {
	case Match:
		answers = []Answer{{Pairs: e.Pairs}}
	case Gap:
		if len(e.Choices) > 0 && len(e.Answers) > 0 {
			answers = []Answer{{Text: Display(e.Answers[0])}}
			break
		}
		for _, answer := range e.Accepted() {
			answers = append(answers, Answer{Text: answer})
		}
	default:
		for _, answer := range e.Accepted() {
			answers = append(answers, Answer{Text: answer})
		}
	}
	if len(answers) == 0 {
		v.fail(where, "the exercise has no right answer")
		return
	}

	for _, answer := range answers {
		if result := v.checker.Check(e, answer); result.Verdict != Correct {
			v.fail(where, "its own answer %q is judged %s", answer.Text, result.Verdict)
		}
	}
	for _, pattern := range e.Reject {
		options, _ := Expand(pattern)
		for _, option := range options {
			if v.checker.Check(e, Answer{Text: option}).Verdict == Correct {
				v.fail(where+".reject", "%q is rejected but is also a right answer", option)
			}
		}
	}

	// A wrong choice that reads the same as the right one would be right too.
	if e.Type == Choose || (e.Type == Listen && e.Mode == Pick) || (e.Type == Gap && len(e.Choices) > 0) {
		right := 0
		for _, choice := range e.Choices {
			if v.checker.Check(e, Answer{Text: choice}).Verdict.Accepted() {
				right++
			}
		}
		if right > 1 {
			v.fail(where+".choices", "%d choices are accepted as right: only one may be", right)
		}
	}
}

func sameWords(a, b []string) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)

	return slices.Equal(x, y)
}
