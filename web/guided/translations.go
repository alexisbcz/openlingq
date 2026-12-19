package guided

import (
	"app/support/languages"
)

// Locales are the interface languages a course's own texts can be translated
// into: i18n.Locales, which this package can't import.
var Locales = []string{"en", "fr", "es"}

// TranslationsDir is the folder of a course that holds its translations.
const TranslationsDir = "i18n"

// Translation is what the pages show of a course around its exercises, in one
// interface language: the course's, units' and lessons' titles, descriptions
// and tips. It is read from <course>/i18n/<locale>.yaml, with units and
// lessons by id. The exercises themselves stay in the languages the course
// teaches and is taught from.
type Translation struct {
	File        string                     `yaml:"-"`
	Title       string                     `yaml:"title"`
	Description string                     `yaml:"description"`
	Levels      map[string]string          `yaml:"levels"`
	Units       map[string]UnitTranslation `yaml:"units"`
}

type UnitTranslation struct {
	Title       string                       `yaml:"title"`
	Description string                       `yaml:"description"`
	Lessons     map[string]LessonTranslation `yaml:"lessons"`
}

type LessonTranslation struct {
	Title string `yaml:"title"`
	Tip   string `yaml:"tip"`
}

// Text is a course's, unit's or lesson's title, description and tip in one
// interface language.
type Text struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Tip         string `json:"tip,omitempty"`
	// Levels name a course's levels (see Course.Levels).
	Levels map[string]string `json:"levels,omitempty"`
}

// Texts holds a course's, unit's or lesson's texts by locale.
type Texts map[string]Text

// TextIn is the course's title and description in locale. What isn't
// translated stays as written. A course named after its language ("Spanish")
// takes that language's name in locale when its translation gives no title.
func (c Course) TextIn(locale string) Text {
	text := Text{Title: c.Title, Description: c.Description}
	if locale != c.From {
		if title, ok := c.LanguageTitle(locale); ok {
			text.Title = title
		}
		t := c.Translations[locale]
		text = Text{Title: pick(t.Title, text.Title), Description: pick(t.Description, text.Description)}
	}
	for level := range c.Levels {
		if text.Levels == nil {
			text.Levels = map[string]string{}
		}
		text.Levels[level] = c.LevelIn(level, locale)
	}

	return text
}

// LanguageTitle is the name in locale of the language the course teaches,
// when the course is named after it in the language it is taught from
// (Spanish, or Espagnol for a course taught from French).
func (c Course) LanguageTitle(locale string) (string, bool) {
	language, ok := languages.Find(c.Language)
	if !ok || language.Name != c.Title && language.TitleIn(c.From) != c.Title {
		return "", false
	}

	return language.TitleIn(locale), true
}

// UnitTextIn is a unit's title and description in locale.
func (c Course) UnitTextIn(unit Unit, locale string) Text {
	t := c.Translations[locale].Units[unit.ID]
	if locale == c.From {
		t = UnitTranslation{}
	}

	return Text{Title: pick(t.Title, unit.Title), Description: pick(t.Description, unit.Description)}
}

// LessonTextIn is a lesson's title and tip in locale.
func (c Course) LessonTextIn(unit Unit, lesson Lesson, locale string) Text {
	t := c.Translations[locale].Units[unit.ID].Lessons[lesson.ID]
	if locale == c.From {
		t = LessonTranslation{}
	}
	text := Text{Title: pick(t.Title, lesson.Title), Tip: lesson.Tip}
	if lesson.Tip != "" {
		text.Tip = pick(t.Tip, lesson.Tip)
	}

	return text
}

// TranslatedLocales are the interface languages other than the one the course
// is written in.
func (c Course) TranslatedLocales() []string {
	var out []string
	for _, locale := range Locales {
		if locale != c.From {
			out = append(out, locale)
		}
	}

	return out
}

func pick(translated, original string) string {
	if translated != "" {
		return translated
	}

	return original
}
