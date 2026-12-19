package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/guided"
	"app/models"
	"app/tests"
)

func TestTheCatalogueSpeaksTheInterfaceLanguage(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.title", "Spanish").
		AssertProp("courses.0.description", "From your first hola to reading literature, debating ideas and handling formal, specialised and ironic Spanish. For complete beginners, up to C1.")
	client.WithCookie("locale", "fr").ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.slug", "es-en").
		AssertProp("courses.0.title", "Espagnol").
		AssertProp("courses.0.description", "De votre premier hola à la lecture de textes littéraires, au débat d’idées et à l’espagnol soutenu, spécialisé ou ironique. Pour les grands débutants, jusqu’au niveau C1.").
		AssertProp("courses.1.title", "Allemand")
	client.WithHeader("Accept-Language", "es-ES,es;q=0.9").ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.title", "Español").
		AssertProp("courses.1.title", "Alemán")

	api := client.WithToken(appToken(t, client, user))
	api.WithHeader("Accept-Language", "fr").GetJSON("/api/v1/guided").
		AssertOK().
		AssertJSONPath("courses.0.title", "Espagnol")
	api.GetJSON("/api/v1/guided").AssertOK().AssertJSONPath("courses.0.title", "Spanish")
}

func TestThePathSpeaksTheInterfaceLanguage(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.WithCookie("locale", "fr").ActingAs(&user).Get("/guided/courses/es-en").
		AssertOK().
		AssertProp("path.course.title", "Espagnol").
		AssertProp("path.units.0.title", "Premiers mots").
		AssertProp("path.units.0.lessons.0.title", "Bonjour et au revoir").
		AssertProp("path.next.title", "Bonjour et au revoir")

	api := client.WithToken(appToken(t, client, user)).WithHeader("Accept-Language", "es")
	api.GetJSON("/api/v1/guided/courses/es-en").
		AssertOK().
		AssertJSONPath("course.title", "Español").
		AssertJSONPath("units.0.title", "Primeras palabras").
		AssertJSONPath("units.0.lessons.0.title", "Hola y adiós").
		AssertJSONPath("units.0.reading_title", "¡Hola, Lucía!")
}

func TestALessonSpeaksTheInterfaceLanguageButItsExercisesStayAsWritten(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user)).WithHeader("Accept-Language", "fr")

	attempt := start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})
	if attempt.Course.Title != "Espagnol" || attempt.Unit.Title != "Premiers mots" || attempt.Lesson.Title != "Bonjour et au revoir" {
		t.Errorf("attempt = %+v %+v %+v", attempt.Course.Title, attempt.Unit, attempt.Lesson)
	}
	if attempt.Lesson.Tip == nil || *attempt.Lesson.Tip == course.Units[0].Lessons[0].Tip {
		t.Errorf("tip = %v, want the French one", attempt.Lesson.Tip)
	}
	if attempt.Exercises[0].Words[0].Gloss != "hello; hi" {
		t.Errorf("first exercise = %+v", attempt.Exercises[0])
	}

	completion := play(t, api, course, attempt, nil)
	if completion.Next == nil || completion.Next.Title != "Comment tu t’appelles\u202f?" {
		t.Errorf("next = %+v", completion.Next)
	}

	client.WithCookie("locale", "fr").ActingAs(&user).Get(fmt.Sprintf("/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertProp("attempt.lesson.title", "Bonjour et au revoir")
	client.WithCookie("locale", "es").ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertProp("guided.title", "Español").
		AssertProp("guided.next.title", "¿Cómo te llamas?")
}

func TestAChangedTranslationIsImportedAgain(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)

	french := course.Translations["fr"]
	unit := french.Units["first-words"]
	lesson := unit.Lessons["hello"]
	lesson.Title = "Salut et au revoir"
	unit.Lessons["hello"] = lesson
	french.Units["first-words"] = unit
	course.Translations["fr"] = french
	if _, err := actions.ImportCourses(client.Context(), []guided.Course{course}, true); err != nil {
		t.Fatal(err)
	}

	hello, err := model.Query[models.GuidedLesson]().WhereEq("id", guidedLesson(t, client, "hello").ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := hello.In("fr").Title; got != "Salut et au revoir" {
		t.Errorf("French title = %q", got)
	}
	if got := hello.In("en").Title; got != "Hello and goodbye" {
		t.Errorf("English title = %q", got)
	}
}
