package guided

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"app/support/languages"
)

// checkTranslations checks the course's i18n folder: one file per interface
// language, naming only units and lessons the course has. A missing
// translation is a warning, since the text as written shows instead.
func (v *validator) checkTranslations(fsys fs.FS, dir string) {
	c := v.course
	locales := c.TranslatedLocales()

	entries, _ := fs.ReadDir(fsys, path.Join(dir, TranslationsDir))
	for _, entry := range entries {
		v.file = path.Join(dir, TranslationsDir, entry.Name())
		locale, ok := strings.CutSuffix(entry.Name(), ".yaml")
		switch {
		case entry.IsDir() || !ok:
			v.fail("", "the i18n folder holds one <locale>.yaml file per interface language, such as fr.yaml")
		case locale == c.From:
			v.fail("", "the course is written in %s already: a translation into %s has nothing to do", c.From, locale)
		case !slices.Contains(locales, locale):
			v.fail("", "%q is not an interface language (%s)", locale, strings.Join(locales, ", "))
		}
	}

	for _, locale := range locales {
		v.file = path.Join(dir, TranslationsDir, locale+".yaml")
		t, ok := c.Translations[locale]
		if !ok {
			v.warn("", "the course has no %s translation, so its titles, descriptions and tips show in %s: add this file", localeName(locale), localeName(c.From))
			continue
		}
		v.checkTranslation(locale, t)
	}
}

func (v *validator) checkTranslation(locale string, t Translation) {
	c := v.course
	if _, named := c.LanguageTitle(locale); !named {
		v.translated("title", locale, t.Title)
	} else {
		v.typography("title", locale, t.Title)
	}
	v.invertedMarks("title", locale, t.Title)
	v.translated("description", locale, t.Description)
	for _, level := range sortedKeys(t.Levels) {
		if _, ok := c.Levels[level]; !ok {
			v.fail("levels."+level, "course.yaml gives %s no name of its own to translate", level)
		}
	}
	for _, level := range sortedKeys(c.Levels) {
		v.translated("levels."+level, locale, t.Levels[level])
		v.invertedMarks("levels."+level, locale, t.Levels[level])
	}

	units := map[string]Unit{}
	lessonUnits := map[string]string{}
	for _, unit := range c.Units {
		units[unit.ID] = unit
		for _, lesson := range unit.Lessons {
			lessonUnits[lesson.ID] = unit.ID
		}
	}
	for _, id := range sortedKeys(t.Units) {
		if _, ok := units[id]; !ok {
			v.fail("units."+id, "the course has no unit %q", id)
		}
	}

	for _, unit := range c.Units {
		where := "units." + unit.ID
		ut, ok := t.Units[unit.ID]
		if !ok {
			v.warn(where, "the unit has no %s translation", localeName(locale))
			continue
		}
		v.translated(where+".title", locale, ut.Title)
		v.invertedMarks(where+".title", locale, ut.Title)
		v.translated(where+".description", locale, ut.Description)

		lessons := map[string]Lesson{}
		for _, lesson := range unit.Lessons {
			lessons[lesson.ID] = lesson
		}
		for _, id := range sortedKeys(ut.Lessons) {
			if _, ok := lessons[id]; ok {
				continue
			}
			if other, ok := lessonUnits[id]; ok {
				v.fail(where+".lessons."+id, "the lesson %q belongs to unit %q", id, other)
			} else {
				v.fail(where+".lessons."+id, "the unit has no lesson %q", id)
			}
		}

		for _, lesson := range unit.Lessons {
			where := where + ".lessons." + lesson.ID
			lt, ok := ut.Lessons[lesson.ID]
			if !ok {
				v.warn(where, "the lesson has no %s translation", localeName(locale))
				continue
			}
			v.translated(where+".title", locale, lt.Title)
			v.invertedMarks(where+".title", locale, lt.Title)
			switch {
			case lesson.Tip == "" && lt.Tip != "":
				v.fail(where+".tip", "the lesson has no tip to translate")
			case lesson.Tip != "":
				v.translated(where+".tip", locale, lt.Tip)
			}
		}
	}
}

// translated warns when a text has no translation, fails when it is only
// spaces, and checks its typography.
func (v *validator) translated(where, locale, text string) {
	switch {
	case text == "":
		v.warn(where, "this has no %s translation", localeName(locale))
	case strings.TrimSpace(text) == "":
		v.fail(where, "the translation is blank: leave it out until it is written")
	default:
		v.typography(where, locale, text)
	}
}

// typography warns about the usual slips of French typography: a plain
// space before a high punctuation mark (it needs a no-break one, which
// doesn't let the mark wrap onto a line of its own), and straight double
// quotes for guillemets.
func (v *validator) typography(where, locale, text string) {
	if locale != "fr" {
		return
	}
	for _, mark := range []string{" :", " ;", " ?", " !", "« ", " »"} {
		if strings.Contains(text, mark) {
			v.warn(where, "%q has a plain space: French puts a no-break space there (U+00A0, or U+202F before ; ? !)", strings.TrimSpace(mark))
		}
	}
	if strings.Contains(text, `"`) {
		v.warn(where, "French quotes with guillemets « », not straight quotes")
	}
}

func localeName(locale string) string {
	if language, ok := languages.Find(locale); ok {
		return language.Name
	}

	return locale
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return keys
}
