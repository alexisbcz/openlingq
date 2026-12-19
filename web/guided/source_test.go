package guided_test

import (
	"testing"

	"app/guided"
)

// spanishForFrench and italianForSpanish are courses taught from French and
// from Spanish: the learner answers in their own language on one side.
var spanishForFrench = guided.Course{
	ID: "es-fr", Language: "es", From: "fr",
	Units: []guided.Unit{{Words: []guided.Word{
		{Text: "tengo", Gloss: "j’ai"},
		{Text: "agua", Gloss: "eau"},
		{Text: "huevo", Gloss: "œuf"},
		{Text: "años", Gloss: "ans"},
		{Text: "veintidós", Gloss: "vingt-deux", Number: number(22)},
		{Text: "fui", Gloss: "je suis allé(e)"},
	}}},
}

var italianForSpanish = guided.Course{
	ID: "it-es", Language: "it", From: "es",
	Units: []guided.Unit{{Words: []guided.Word{
		{Text: "ho", Gloss: "tengo"},
		{Text: "anni", Gloss: "años"},
		{Text: "ventidue", Gloss: "veintidós", Number: number(22)},
		{Text: "come", Gloss: "cómo"},
		{Text: "stai", Gloss: "estás"},
		{Text: "città", Gloss: "ciudad", StrictAccents: true},
	}}},
}

func TestFrenchAnswersIgnoreHowTheApostropheAndSpacesAreTyped(t *testing.T) {
	for _, pair := range [][2]string{
		{"L’eau", "l'eau"},
		{"l'eau", "l eau"},
		{"J’ai de l’eau.", "j ai de l eau"},
		{"Qu’est-ce que c’est ?", "qu est ce que c est"},
		{"Ça va\u00a0?", "ça va"},
		{"Ça va\u202f!", "ça va"},
		{"« Bonjour »", "bonjour"},
		{"Aujourd’hui", "aujourd'hui"},
		{"un œuf", "un oeuf"},
		{"Œuvre", "oeuvre"},
		{"ex æquo", "ex aequo"},
	} {
		if got, want := guided.Key(pair[0], "fr"), guided.Key(pair[1], "fr"); got != want {
			t.Errorf("Key(%q) = %q, Key(%q) = %q", pair[0], got, pair[1], want)
		}
	}
	if guided.Key("le eau", "fr") == guided.Key("l'eau", "fr") {
		t.Error("le eau matches l'eau")
	}
}

func TestSpanishAnswersIgnoreTheInvertedMarks(t *testing.T) {
	for _, pair := range [][2]string{
		{"¿Cómo estás?", "cómo estás"},
		{"¡Hola!", "hola"},
		{"«Hola»", "hola"},
	} {
		if got, want := guided.Key(pair[0], "es"), guided.Key(pair[1], "es"); got != want {
			t.Errorf("Key(%q) = %q, Key(%q) = %q", pair[0], got, pair[1], want)
		}
	}
}

func TestOnlyEnglishExpandsContractions(t *testing.T) {
	if guided.Key("I'm", "en") != "i am" {
		t.Errorf("English I'm = %q", guided.Key("I'm", "en"))
	}
	if got := guided.Key("don't", "fr"); got != "don t" {
		t.Errorf("French don't = %q, want it left as typed", got)
	}
	if got := guided.Key("it's", "es"); got != "it's" {
		t.Errorf("Spanish it's = %q, want it left as typed", got)
	}
}

func TestAFrenchAnswerTakesTheApostropheAnyWay(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Tengo agua.", Answers: []string{"J’ai de l’eau."}}

	for _, answer := range []string{"J'ai de l'eau.", "j’ai de l’eau", "J ai de l eau", "« J’ai de l’eau. »"} {
		expect(t, check(t, spanishForFrench, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "J'ai de la eau"}), guided.Wrong, "")
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "J'ai de l'aeu"}), guided.Wrong, "")
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "J'ai de leau"}), guided.NearMiss, guided.NoteTypo)

	e = guided.Exercise{Type: guided.Translate, Prompt: "Tengo un huevo.", Answers: []string{"J’ai un œuf."}}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "j'ai un oeuf"}), guided.Correct, "")
}

func TestAMissingFrenchOrSpanishAccentIsANearMiss(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Fui.", Answers: []string{"Je suis [allé|allée]."}}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "je suis alle"}), guided.NearMiss, guided.NoteAccent)
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "je suis allee"}), guided.NearMiss, guided.NoteAccent)
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "je suis alé"}), guided.NearMiss, guided.NoteTypo)

	e = guided.Exercise{Type: guided.Translate, Prompt: "Come stai?", Answers: []string{"¿Cómo estás?"}}
	expect(t, check(t, italianForSpanish, e, guided.Answer{Text: "como estas"}), guided.NearMiss, guided.NoteAccent)
	expect(t, check(t, italianForSpanish, e, guided.Answer{Text: "Cómo estás"}), guided.Correct, "")
}

func TestStrictAccentsHoldOnlyInTheLanguageTaught(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Fui.", Answers: []string{"Je suis allé."}, StrictAccents: true}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "je suis alle"}), guided.NearMiss, guided.NoteAccent)

	e = guided.Exercise{Type: guided.Translate, From: "es", Prompt: "La ciudad.", Answers: []string{"La città."}}
	expect(t, check(t, italianForSpanish, e, guided.Answer{Text: "la citta"}), guided.Wrong, "")
}

func TestFrenchAndSpanishNumbersMayBeTypedAsDigits(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Tengo veintidós años.", Answers: []string{"J’ai vingt-deux ans."}}
	for _, answer := range []string{"J'ai 22 ans", "j’ai vingt deux ans", "J'ai vingt-deux ans."} {
		expect(t, check(t, spanishForFrench, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "J'ai 23 ans"}), guided.Wrong, "")

	e = guided.Exercise{Type: guided.Translate, Prompt: "Ho ventidue anni.", Answers: []string{"Tengo veintidós años."}}
	for _, answer := range []string{"Tengo 22 años", "tengo veintidos años"} {
		expect(t, check(t, italianForSpanish, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, italianForSpanish, e, guided.Answer{Text: "tengo 22 anos"}), guided.NearMiss, guided.NoteAccent)

	e = guided.Exercise{Type: guided.Translate, From: "fr", Prompt: "J’ai 22 ans.", Answers: []string{"Tengo veintidós años."}}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "Tengo 22 años"}), guided.Correct, "")
}

func TestFrenchNumberWords(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Tengo agua.", Answers: []string{"x"}}
	for words, digits := range map[string]string{
		"zéro":                            "0",
		"dix-sept":                        "17",
		"vingt et un":                     "21",
		"vingt-et-un":                     "21",
		"trente-deux":                     "32",
		"soixante-dix":                    "70",
		"soixante et onze":                "71",
		"soixante-dix-neuf":               "79",
		"quatre-vingts":                   "80",
		"quatre-vingt-un":                 "81",
		"quatre-vingt-dix-neuf":           "99",
		"septante-cinq":                   "75",
		"nonante":                         "90",
		"cent":                            "100",
		"cent un":                         "101",
		"deux cents":                      "200",
		"trois cent quatre":               "304",
		"mille":                           "1000",
		"mille un":                        "1001",
		"deux mille vingt-six":            "2026",
		"mille deux cent trente-quatre":   "1234",
		"cent mille":                      "100000",
		"il est deux heures et quart":     "il est 2 heures et quart",
		"un chat et une souris":           "un chat et une souris",
		"deux et trois font cinq":         "2 et 3 font 5",
		"quatre chats":                    "4 chats",
		"neuf cent quatre-vingt-dix-neuf": "999",
	} {
		e.Answers = []string{words}
		expect(t, check(t, spanishForFrench, e, guided.Answer{Text: digits}), guided.Correct, "")
	}
	e.Answers = []string{"un chat"}
	expect(t, check(t, spanishForFrench, e, guided.Answer{Text: "1 chat"}), guided.Wrong, "")
}

func TestSpanishNumberWords(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, Prompt: "Ho ventidue anni.", Answers: []string{"x"}}
	for words, digits := range map[string]string{
		"cero":                        "0",
		"dieciséis":                   "16",
		"dieciseis":                   "16",
		"veintiuno":                   "21",
		"veintidós":                   "22",
		"treinta y dos":               "32",
		"noventa y nueve":             "99",
		"cien":                        "100",
		"ciento uno":                  "101",
		"doscientas":                  "200",
		"quinientos cincuenta":        "550",
		"mil":                         "1000",
		"dos mil quinientos":          "2500",
		"veintiún mil":                "21000",
		"cien mil":                    "100000",
		"las dos y cinco":             "las 2 y 5",
		"un perro y una gata":         "un perro y una gata",
		"tengo treinta y un años":     "tengo 31 años",
		"novecientos noventa y nueve": "999",
	} {
		e.Answers = []string{words}
		expect(t, check(t, italianForSpanish, e, guided.Answer{Text: digits}), guided.Correct, "")
	}
	e.Answers = []string{"un perro"}
	expect(t, check(t, italianForSpanish, e, guided.Answer{Text: "1 perro"}), guided.Wrong, "")
}
