// Package guided holds the guided courses: their files, the validator that
// checks them, and the engine that checks a learner's answers.
package guided

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Exercise types.
const (
	Choose    = "choose"
	Translate = "translate"
	Build     = "build"
	Match     = "match"
	Gap       = "gap"
	Listen    = "listen"
	Speak     = "speak"
)

// Types lists every exercise type, in the order the docs describe them.
var Types = []string{Choose, Translate, Build, Match, Gap, Listen, Speak}

// GapMarker stands for the missing words in a gap exercise's text.
const GapMarker = "___"

// Course is one course, read from <id>/course.yaml and its units/ folder.
type Course struct {
	ID          string `yaml:"id" json:"id"`
	Language    string `yaml:"language" json:"language"`
	From        string `yaml:"from" json:"from"`
	Title       string `yaml:"title" json:"title"`
	Description string `yaml:"description" json:"description"`
	CEFR        string `yaml:"cefr" json:"cefr"`
	// Levels name the levels of the course's units in the path's section
	// headers, where the usual names don't fit: Latin's bands of reading
	// (B2: Adapted classical texts).
	Levels map[string]string `yaml:"levels" json:"levels,omitempty"`
	Names  []string          `yaml:"names" json:"names"`
	// Letters are single letters the course shows on their own (the
	// alphabet's), which need no gloss.
	Letters   []string `yaml:"letters" json:"-"`
	UnitFiles []string `yaml:"units" json:"-"`

	Units []Unit `yaml:"-" json:"units"`
	// Translations hold the course's own texts in other interface languages,
	// by locale, read from i18n/<locale>.yaml.
	Translations map[string]Translation `yaml:"-" json:"-"`
	// Hash changes whenever any of the course's files does.
	Hash string `yaml:"-" json:"-"`
}

// Unit is a step of the path: a few lessons and a graded reading.
type Unit struct {
	File        string `yaml:"-" json:"-"`
	ID          string `yaml:"id" json:"id"`
	Title       string `yaml:"title" json:"title"`
	Description string `yaml:"description" json:"description"`
	CEFR        string `yaml:"cefr" json:"cefr"`
	Words       []Word `yaml:"words" json:"words"`
	// Letters are single letters this unit and the ones after it show on
	// their own, without a gloss.
	Letters []string   `yaml:"letters" json:"-"`
	Lessons []Lesson   `yaml:"lessons" json:"lessons"`
	Reading Reading    `yaml:"reading" json:"reading"`
	Test    []Exercise `yaml:"test" json:"test"`
}

// Word is a glossary entry: a word or phrase in the course's language with
// its meaning in the learner's. Lemma names its dictionary form (soy → ser),
// which must have an entry of its own. Also lists other spellings of the same
// word (gerne for gern), accepted wherever this one is. CaseSensitive keeps
// the entry apart from one that differs only by case (Sie, sie). StrictAccents
// makes an answer that drops the word's accents wrong (schön is not schon).
// Number is the number a number word stands for, so digits are accepted for
// it.
type Word struct {
	Text          string   `yaml:"text" json:"text"`
	Gloss         string   `yaml:"gloss" json:"gloss"`
	Lemma         string   `yaml:"lemma" json:"lemma,omitempty"`
	Also          []string `yaml:"also" json:"also,omitempty"`
	CaseSensitive bool     `yaml:"case_sensitive" json:"case_sensitive,omitempty"`
	StrictAccents bool     `yaml:"strict_accents" json:"strict_accents,omitempty"`
	Number        *int     `yaml:"number" json:"number,omitempty"`
}

// ID tells glossary entries apart: their key, with its capitals for a
// case-sensitive one.
func (w Word) ID(language string) string {
	if w.CaseSensitive {
		return CasedKey(w.Text, language)
	}

	return Key(w.Text, language)
}

// Spellings are the word's text and its other spellings.
func (w Word) Spellings() []string {
	return append([]string{w.Text}, w.Also...)
}

// Lesson is about five minutes of exercises. Words lists the glossary entries
// it teaches.
type Lesson struct {
	ID        string     `yaml:"id" json:"id"`
	Title     string     `yaml:"title" json:"title"`
	Tip       string     `yaml:"tip" json:"tip,omitempty"`
	Words     []string   `yaml:"words" json:"words"`
	Exercises []Exercise `yaml:"exercises" json:"exercises"`
}

// Reading closes a unit: a short text in the course's language that uses only
// words the unit and the ones before it taught.
type Reading struct {
	Title string `yaml:"title" json:"title"`
	Text  string `yaml:"text" json:"text"`
}

// Exercise is one question. Which fields it uses depends on its type; see
// docs/contributing/writing-courses.
type Exercise struct {
	ID          string      `yaml:"id" json:"id"`
	Type        string      `yaml:"type" json:"type"`
	Prompt      string      `yaml:"prompt" json:"prompt,omitempty"`
	From        string      `yaml:"from" json:"from,omitempty"`
	Choices     []string    `yaml:"choices" json:"choices,omitempty"`
	Answer      string      `yaml:"answer" json:"answer,omitempty"`
	Answers     []string    `yaml:"answers" json:"answers,omitempty"`
	Distractors []string    `yaml:"distractors" json:"distractors,omitempty"`
	Pairs       [][2]string `yaml:"pairs" json:"pairs,omitempty"`
	Text        string      `yaml:"text" json:"text,omitempty"`
	Translation string      `yaml:"translation" json:"translation,omitempty"`
	Mode        string      `yaml:"mode" json:"mode,omitempty"`
	// Reject lists wrong words or answers that would otherwise pass as a
	// typo or a slip of accents (larga for largo).
	Reject []string `yaml:"reject" json:"reject,omitempty"`
	// StrictAccents makes an answer that differs only by accents wrong, for
	// minimal pairs (e and è).
	StrictAccents bool `yaml:"strict_accents" json:"strict_accents,omitempty"`
}

// Listen modes.
const (
	Pick = "pick"
	Type = "type"
)

// FileError is a file that can't be read or parsed.
type FileError struct {
	File string
	Err  error
}

func (e *FileError) Error() string { return e.File + ": " + e.Err.Error() }
func (e *FileError) Unwrap() error { return e.Err }

// Load reads every course in fsys: each folder holding a course.yaml.
func Load(fsys fs.FS) ([]Course, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}

	var courses []Course
	var errs []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := fs.Stat(fsys, path.Join(entry.Name(), "course.yaml")); err != nil {
			continue
		}
		course, err := LoadCourse(fsys, entry.Name())
		if err != nil {
			errs = append(errs, err)
			continue
		}
		courses = append(courses, course)
	}

	return courses, errors.Join(errs...)
}

// LoadCourse reads the course in folder dir of fsys, with its units in the
// order course.yaml lists them.
func LoadCourse(fsys fs.FS, dir string) (Course, error) {
	hash := sha256.New()

	var course Course
	file := path.Join(dir, "course.yaml")
	if err := decode(fsys, file, &course, hash); err != nil {
		return course, err
	}

	for _, name := range course.UnitFiles {
		file := path.Join(dir, "units", name+".yaml")
		unit := Unit{File: file}
		if err := decode(fsys, file, &unit, hash); err != nil {
			return course, err
		}
		course.Units = append(course.Units, unit)
	}

	entries, _ := fs.ReadDir(fsys, path.Join(dir, TranslationsDir))
	for _, entry := range entries {
		locale, ok := strings.CutSuffix(entry.Name(), ".yaml")
		if !ok || entry.IsDir() {
			continue
		}
		translation := Translation{File: path.Join(dir, TranslationsDir, entry.Name())}
		if err := decode(fsys, translation.File, &translation, hash); err != nil {
			return course, err
		}
		if course.Translations == nil {
			course.Translations = map[string]Translation{}
		}
		course.Translations[locale] = translation
	}
	course.Hash = hex.EncodeToString(hash.Sum(nil))

	return course, nil
}

// UnlistedUnits returns the unit files in the course's folder that course.yaml
// doesn't list, which would never be shown.
func UnlistedUnits(fsys fs.FS, dir string, course Course) []string {
	entries, err := fs.ReadDir(fsys, path.Join(dir, "units"))
	if err != nil {
		return nil
	}

	var unlisted []string
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".yaml")
		if ok && !slices.Contains(course.UnitFiles, name) {
			unlisted = append(unlisted, path.Join(dir, "units", entry.Name()))
		}
	}

	return unlisted
}

func decode(fsys fs.FS, file string, into any, hash interface{ Write([]byte) (int, error) }) error {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return &FileError{File: file, Err: err}
	}
	_, _ = hash.Write([]byte(file))
	_, _ = hash.Write(data)

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(into); err != nil {
		return &FileError{File: file, Err: fmt.Errorf("%w", err)}
	}

	return nil
}

// AnswerLanguage is the language the learner answers an exercise in.
func (e Exercise) AnswerLanguage(course Course) string {
	switch e.Type {
	case Choose, Translate, Build:
		if e.PromptLanguage(course) == course.Language {
			return course.From
		}
	}

	return course.Language
}

// PromptLanguage is the language of an exercise's prompt: the one its from
// field names, else the course's.
func (e Exercise) PromptLanguage(course Course) string {
	if e.From != "" {
		return e.From
	}

	return course.Language
}

// Accepted returns every answer an exercise takes, the main one first, with
// [a|b] choices written out.
func (e Exercise) Accepted() []string {
	var written []string
	switch e.Type {
	case Choose:
		written = []string{e.Answer}
	case Translate, Gap:
		written = e.Answers
	case Build:
		written = append([]string{e.Answer}, e.Answers...)
	case Listen:
		if e.Mode == Pick {
			written = []string{e.Text}
		} else {
			written = append([]string{e.Text}, e.Answers...)
		}
	case Speak:
		written = append([]string{e.Text}, e.Answers...)
	}

	var accepted []string
	for _, answer := range written {
		options, err := Expand(answer)
		if err != nil {
			options = []string{answer}
		}
		for _, option := range options {
			if !slices.Contains(accepted, option) {
				accepted = append(accepted, option)
			}
		}
	}

	return accepted
}

// MaxExpansions bounds how many answers one [a|b] pattern may stand for.
const MaxExpansions = 256

// Expand writes out an answer's choices: "I [am|'m] [called|named] Ana"
// stands for four answers, and "[the |]house" for "the house" and "house".
func Expand(pattern string) ([]string, error) {
	results := []string{""}
	rest := pattern
	for rest != "" {
		open := strings.IndexByte(rest, '[')
		close := strings.IndexByte(rest, ']')
		if open < 0 {
			if close >= 0 {
				return nil, fmt.Errorf("%q has a ] without a [", pattern)
			}
			results = appendAll(results, []string{rest})
			break
		}
		if close >= 0 && close < open {
			return nil, fmt.Errorf("%q has a ] without a [", pattern)
		}
		if close < 0 {
			return nil, fmt.Errorf("%q has a [ without a ]", pattern)
		}
		inside := rest[open+1 : close]
		if strings.ContainsRune(inside, '[') {
			return nil, fmt.Errorf("%q nests brackets", pattern)
		}
		results = appendAll(results, []string{rest[:open]})
		results = appendAll(results, strings.Split(inside, "|"))
		if len(results) > MaxExpansions {
			return nil, fmt.Errorf("%q stands for more than %d answers", pattern, MaxExpansions)
		}
		rest = rest[close+1:]
	}

	for i, result := range results {
		results[i] = strings.Join(strings.FieldsFunc(result, isPlainSpace), " ")
	}

	return results, nil
}

// isPlainSpace is a space an answer may have too many of. A no-break space
// stays, since French writes one before ? and !.
func isPlainSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

func appendAll(prefixes, parts []string) []string {
	out := make([]string, 0, len(prefixes)*len(parts))
	for _, prefix := range prefixes {
		for _, part := range parts {
			out = append(out, prefix+part)
		}
	}

	return out
}

// Display is an answer as the learner sees it: the first of its choices.
func Display(pattern string) string {
	options, err := Expand(pattern)
	if err != nil || len(options) == 0 {
		return pattern
	}

	return options[0]
}

// Glossary is every word of a course, to look words up in.
func (c Course) Glossary() Lexicon {
	var words []Word
	for _, unit := range c.Units {
		words = append(words, unit.Words...)
	}

	return NewLexicon(c.Language, words)
}

// Exercises returns every exercise of a unit with the lesson it belongs to,
// "" for the unit test's own.
func (u Unit) Exercises() []LessonExercise {
	var all []LessonExercise
	for _, lesson := range u.Lessons {
		for _, exercise := range lesson.Exercises {
			all = append(all, LessonExercise{Lesson: lesson.ID, Exercise: exercise})
		}
	}
	for _, exercise := range u.Test {
		all = append(all, LessonExercise{Exercise: exercise})
	}

	return all
}

type LessonExercise struct {
	Lesson string
	Exercise
}
