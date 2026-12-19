package guided_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"app/guided"
	"app/support/languages"
)

func TestLevels(t *testing.T) {
	for cefr, want := range map[string]string{"A1": "A1", "C1": "C1", "A1–A2": "A1", "B2–C1": "B2", "A1-A2": "", "C2": "", "A2–A1": "", "": ""} {
		if got := guided.Level(cefr); got != want {
			t.Errorf("Level(%q) = %q, want %q", cefr, got, want)
		}
	}
}

const frenchCourse = `
id: es-fr
language: es
from: fr
title: Espagnol
description: De votre premier hola aux conversations de tous les jours.
cefr: A1–B1
names: [Ana]
units: [one]
`

const frenchUnitFile = `
id: one
title: Premiers mots
description: Saluer et remercier.
cefr: A1
words:
  - { text: hola, gloss: bonjour ; salut }
  - { text: buenos días, gloss: bonjour (le matin) }
  - { text: gracias, gloss: merci }
  - { text: adiós, gloss: au revoir }
lessons:
  - id: l1
    title: Bonjour et merci
    tip: Hola se dit à toute heure, buenos días le matin.
    words: [hola, buenos días, gracias, adiós]
    exercises:
      - { id: e1, type: choose, prompt: Hola, choices: [Bonjour, Au revoir], answer: Bonjour }
      - { id: e2, type: translate, from: es, prompt: "Hola, Ana.", answers: ["[Bonjour|Salut], Ana."] }
      - { id: e3, type: build, from: fr, prompt: "Bonjour, Ana.", answer: "Hola, Ana.", distractors: [adiós] }
      - { id: e4, type: match, pairs: [[hola, bonjour], [gracias, merci], [adiós, au revoir]] }
      - { id: e5, type: gap, text: "___, Ana.", translation: "Merci, Ana.", answers: [Gracias] }
      - { id: e6, type: listen, mode: pick, text: Buenos días., translation: Bonjour., choices: [Buenos días., Adiós.] }
      - { id: e7, type: speak, text: Gracias., translation: Merci. }
reading:
  title: Hola
  text: Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós. Hola, Ana. Buenos días. Gracias. Adiós.
`

const englishOfFrench = `
title: Spanish
description: From your first hola to everyday conversations.
units:
  one:
    title: First words
    description: Saying hello and thank you.
    lessons:
      l1:
        title: Hello and thank you
        tip: Hola is said at any time of day, buenos días in the morning.
`

const spanishOfFrench = `
description: De tu primer hola a las conversaciones de cada día.
units:
  one:
    title: Primeras palabras
    description: Saludar y dar las gracias.
    lessons:
      l1:
        title: Hola y gracias
        tip: «Hola» se dice a cualquier hora, «buenos días» por la mañana.
`

func frenchCourseFS(course, unit string, translations map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"es-fr/course.yaml":    {Data: []byte(course)},
		"es-fr/units/one.yaml": {Data: []byte(unit)},
	}
	for file, data := range translations {
		fsys["es-fr/i18n/"+file] = &fstest.MapFile{Data: []byte(data)}
	}

	return fsys
}

func validateFrench(t *testing.T, course, unit string, translations map[string]string) []guided.Problem {
	t.Helper()

	return guided.ValidateCourse(frenchCourseFS(course, unit, translations), "es-fr", languages.Codes())
}

func TestACourseTaughtFromFrenchHasNoProblems(t *testing.T) {
	for _, p := range validateFrench(t, frenchCourse, frenchUnitFile, map[string]string{"en.yaml": englishOfFrench, "es.yaml": spanishOfFrench}) {
		t.Error(p)
	}
}

func TestACourseTaughtFromFrenchSpeaksFrenchAndIsTranslated(t *testing.T) {
	c, err := guided.LoadCourse(frenchCourseFS(frenchCourse, frenchUnitFile, map[string]string{"en.yaml": englishOfFrench, "es.yaml": spanishOfFrench}), "es-fr")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.TextIn("fr").Title; got != "Espagnol" {
		t.Errorf("French title = %q", got)
	}
	if got := c.TextIn("en").Title; got != "Spanish" {
		t.Errorf("English title = %q", got)
	}
	if got := c.TextIn("es"); got.Title != "Español" || got.Description != "De tu primer hola a las conversaciones de cada día." {
		t.Errorf("Spanish course, named after its language = %+v", got)
	}
	if got := c.LessonTextIn(c.Units[0], c.Units[0].Lessons[0], "en").Tip; !strings.HasPrefix(got, "Hola is said") {
		t.Errorf("English tip = %q", got)
	}
	if got := c.TranslatedLocales(); strings.Join(got, ",") != "en,es" {
		t.Errorf("translated locales = %v", got)
	}
}

func TestTheValidatorTellsWhichLanguagesCoursesAreTaughtFrom(t *testing.T) {
	german := strings.Replace(frenchCourse, "from: fr", "from: de", 1)
	errs := problemsIn(validateFrench(t, german, frenchUnitFile, nil), false)
	if !strings.Contains(errs, "courses are taught from en, fr, es, not \"de\"") {
		t.Errorf("errors:\n%s", errs)
	}

	misnamed := strings.Replace(frenchCourse, "from: fr", "from: en", 1)
	warnings := problemsIn(validateFrench(t, misnamed, frenchUnitFile, nil), true)
	if !strings.Contains(warnings, "a course of es taught from en is called es-en") {
		t.Errorf("warnings:\n%s", warnings)
	}

	unglossed := strings.Replace(frenchUnitFile, "gloss: merci", "gloss: ''", 1)
	errs = problemsIn(validateFrench(t, frenchCourse, unglossed, nil), false)
	if !strings.Contains(errs, `"gracias" has no gloss: give its meaning in French`) {
		t.Errorf("errors:\n%s", errs)
	}

	french := problemsIn(validateFrench(t, frenchCourse, frenchUnitFile, map[string]string{"fr.yaml": englishOfFrench}), false)
	if !strings.Contains(french, "the course is written in fr already") {
		t.Errorf("errors:\n%s", french)
	}
}

func TestTheValidatorChecksTheLevels(t *testing.T) {
	cases := map[string]struct {
		course, unit, want string
		warning            bool
	}{
		"a level that doesn't exist":  {frenchCourse, strings.Replace(frenchUnitFile, "cefr: A1", "cefr: C2", 1), `"C2" is not a level`, false},
		"a range with a hyphen":       {frenchCourse, strings.Replace(frenchUnitFile, "cefr: A1", "cefr: A1-A2", 1), `"A1-A2" is not a level`, false},
		"a range backwards":           {frenchCourse, strings.Replace(frenchUnitFile, "cefr: A1", "cefr: B1–A2", 1), `"B1–A2" is not a level`, false},
		"a course range that isn't":   {strings.Replace(frenchCourse, "cefr: A1–B1", "cefr: beginners", 1), frenchUnitFile, `"beginners" is not a level`, false},
		"a unit without a level":      {frenchCourse, strings.Replace(frenchUnitFile, "cefr: A1\n", "", 1), "give the unit its level", true},
		"a unit beyond the course":    {frenchCourse, strings.Replace(frenchUnitFile, "cefr: A1", "cefr: C1", 1), "outside the course's A1–B1", true},
		"a course without its levels": {strings.Replace(frenchCourse, "cefr: A1–B1\n", "", 1), frenchUnitFile, "give the course the range of levels", true},
		"a name for a level no unit is at": {
			frenchCourse + "levels: { B2: Textes adaptés }\n", frenchUnitFile, "no unit of the course is at B2", false,
		},
		"a name for something that isn't a level": {
			frenchCourse + "levels: { X1: Textes }\n", frenchUnitFile, `"X1" is not a level`, false,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := problemsIn(validateFrench(t, c.course, c.unit, nil), c.warning)
			if !strings.Contains(got, c.want) {
				t.Errorf("want %q in:\n%s", c.want, got)
			}
		})
	}
}

func TestUnitsMustFollowTheirLevels(t *testing.T) {
	course := strings.Replace(frenchCourse, "units: [one]", "units: [one, two]", 1)
	two := strings.NewReplacer("id: one", "id: two", "id: l1", "id: m1", "id: e", "id: f", "cefr: A1", "cefr: A2").Replace(frenchUnitFile)
	two = strings.Replace(two, "words:\n  - { text: hola, gloss: bonjour ; salut }\n  - { text: buenos días, gloss: bonjour (le matin) }\n  - { text: gracias, gloss: merci }\n  - { text: adiós, gloss: au revoir }\n", "words:\n  - { text: Ana, gloss: Ana }\n", 1)
	two = strings.Replace(two, "words: [hola, buenos días, gracias, adiós]", "words: [Ana]", 1)
	one := strings.Replace(frenchUnitFile, "cefr: A1", "cefr: B1", 1)
	fsys := fstest.MapFS{
		"es-fr/course.yaml":    {Data: []byte(course)},
		"es-fr/units/one.yaml": {Data: []byte(one)},
		"es-fr/units/two.yaml": {Data: []byte(two)},
	}
	warnings := problemsIn(guided.ValidateCourse(fsys, "es-fr", languages.Codes()), true)
	if !strings.Contains(warnings, "the unit is at A2 after a unit at B1") {
		t.Errorf("warnings:\n%s", warnings)
	}
}

func TestACourseNamesItsLevelsInEveryInterfaceLanguage(t *testing.T) {
	course := strings.Replace(frenchCourse, "cefr: A1–B1", "cefr: A1–B1\nlevels: { A1: Premiers pas }", 1)
	english := englishOfFrench + "levels:\n  A1: First steps\n"
	spanish := spanishOfFrench

	problems := validateFrench(t, course, frenchUnitFile, map[string]string{"en.yaml": english, "es.yaml": spanish})
	if errs := problemsIn(problems, false); errs != "" {
		t.Errorf("errors:\n%s", errs)
	}
	if warnings := problemsIn(problems, true); !strings.Contains(warnings, "es-fr/i18n/es.yaml: levels.A1: warning: this has no Spanish translation") {
		t.Errorf("warnings:\n%s", warnings)
	}

	errs := problemsIn(validateFrench(t, course, frenchUnitFile, map[string]string{"en.yaml": english + "  B1: Reading\n", "es.yaml": spanish}), false)
	if !strings.Contains(errs, "course.yaml gives B1 no name of its own to translate") {
		t.Errorf("errors:\n%s", errs)
	}

	c, err := guided.LoadCourse(frenchCourseFS(course, frenchUnitFile, map[string]string{"en.yaml": english}), "es-fr")
	if err != nil {
		t.Fatal(err)
	}
	for locale, want := range map[string]string{"fr": "Premiers pas", "en": "First steps", "es": "Premiers pas"} {
		if got := c.TextIn(locale).Levels["A1"]; got != want {
			t.Errorf("A1 in %s = %q, want %q", locale, got, want)
		}
	}
	if got := c.LevelIn("A2", "en"); got != "" {
		t.Errorf("an unnamed level = %q", got)
	}
}

func TestTheValidatorChecksTheTypographyOfTheLearnersLanguage(t *testing.T) {
	unit := strings.NewReplacer(
		"title: Bonjour et merci", "title: Bonjour !",
		"tip: Hola se dit", `tip: Hola se dit "à toute heure",`,
		`translation: "Merci, Ana."`, `translation: "Merci, Ana !"`,
	).Replace(frenchUnitFile)
	warnings := problemsIn(validateFrench(t, frenchCourse, unit, nil), true)
	for _, want := range []string{
		`lessons[0] (l1).title: warning: "!" has a plain space`,
		"lessons[0] (l1).tip: warning: French quotes with guillemets",
		`exercises[4] (e5).translation: warning: "!" has a plain space`,
	} {
		if !strings.Contains(warnings, want) {
			t.Errorf("want %q in:\n%s", want, warnings)
		}
	}

	spanishCourse := strings.NewReplacer("id: es-fr", "id: it-es", "language: es", "language: it", "from: fr", "from: es").Replace(frenchCourse)
	italian := `
id: one
title: Cómo te llamas?
description: Saludar.
cefr: A1
words:
  - { text: ciao, gloss: hola }
  - { text: grazie, gloss: gracias }
  - { text: arrivederci, gloss: adiós }
lessons:
  - id: l1
    title: Hola!
    words: [ciao, grazie, arrivederci]
    exercises:
      - { id: e1, type: choose, prompt: Ciao, choices: [Hola, Adiós], answer: Hola }
      - { id: e2, type: translate, from: it, prompt: "Ciao!", answers: ["Hola!"] }
      - { id: e3, type: translate, from: es, prompt: "¡Gracias!", answers: ["Grazie!"] }
      - { id: e4, type: match, pairs: [[ciao, hola], [grazie, gracias], [arrivederci, adiós]] }
      - { id: e5, type: gap, text: "___!", translation: "¡Gracias!", answers: [Grazie] }
      - { id: e6, type: listen, mode: type, text: Grazie., translation: Gracias. }
      - { id: e7, type: speak, text: Ciao., translation: Hola. }
reading:
  title: Ciao
  text: Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci. Ciao. Grazie. Arrivederci.
`
	fsys := fstest.MapFS{"it-es/course.yaml": {Data: []byte(spanishCourse)}, "it-es/units/one.yaml": {Data: []byte(italian)}}
	problems := guided.ValidateCourse(fsys, "it-es", languages.Codes())
	if errs := problemsIn(problems, false); errs != "" {
		t.Errorf("errors:\n%s", errs)
	}
	warnings = problemsIn(problems, true)
	for _, want := range []string{
		`title: warning: "Cómo te llamas?": Spanish opens a question with ¿`,
		`lessons[0] (l1).title: warning: "Hola!": Spanish opens an exclamation with ¡`,
		`exercises[1] (e2).answers: warning: "Hola!": Spanish opens an exclamation with ¡`,
	} {
		if !strings.Contains(warnings, want) {
			t.Errorf("want %q in:\n%s", want, warnings)
		}
	}
	for _, unwanted := range []string{"(e3)", "(e5)"} {
		if strings.Contains(warnings, unwanted) {
			t.Errorf("no warning wanted for %s:\n%s", unwanted, warnings)
		}
	}
}

func TestAnAnswerKeepsItsNoBreakSpaces(t *testing.T) {
	if got := guided.Display("[Bonjour|Salut],  Ana\u202f!"); got != "Bonjour, Ana\u202f!" {
		t.Errorf("Display = %q", got)
	}
}
