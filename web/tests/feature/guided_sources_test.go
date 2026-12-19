package feature_test

import (
	"fmt"
	"os"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/guided"
	"app/models"
	"app/tests"
)

// The courses in testdata/courses are taught from French (es-fr) and from
// Spanish (it-es). They are small, for these tests only, and don't ship.
const sourceCourses = "testdata/courses"

func importSourceCourses(t *testing.T, client *laraveltest.Client) map[string]guided.Course {
	t.Helper()
	courses, err := guided.Load(os.DirFS(sourceCourses))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ImportCourses(client.Context(), courses, false); err != nil {
		t.Fatal(err)
	}
	bySlug := map[string]guided.Course{}
	for _, course := range courses {
		bySlug[course.ID] = course
	}

	return bySlug
}

func sourceLesson(t *testing.T, client *laraveltest.Client, course, slug string) models.GuidedLesson {
	t.Helper()
	row, err := model.Query[models.GuidedCourse]().WhereEq("slug", course).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	lesson, err := model.Query[models.GuidedLesson]().WhereEq("guided_course_id", row.ID).WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return lesson
}

// answerer answers the exercises of an attempt by their key.
func answerer(t *testing.T, api *laraveltest.Client, attempt actions.AttemptView) func(key, text string) *webtest.Response {
	return func(key, text string) *webtest.Response {
		t.Helper()
		for _, e := range attempt.Exercises {
			if e.Key == key {
				return api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": e.ID, "answer": text})
			}
		}
		t.Fatalf("no exercise %s", key)

		return nil
	}
}

func TestTheFixtureCoursesAreValid(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{"courses:validate", "--dir", sourceCourses}).
		AssertSuccessful().
		AssertErrorOutputContains("2 courses are valid (0 warnings).")
	client.CommandArgs([]string{"courses:import", "--dir", sourceCourses}).AssertSuccessful()
	client.AssertDatabaseHas("guided_courses", db.Values{"slug": "es-fr", "language": "es", "source_language": "fr"})
	client.AssertDatabaseHas("guided_courses", db.Values{"slug": "it-es", "language": "it", "source_language": "es"})
}

func TestTheCatalogueShowsTheCoursesTaughtFromTheInterfaceLanguageFirst(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	importSourceCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.WithCookie("locale", "fr").ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.slug", "es-fr").
		AssertProp("courses.0.source_language", "fr").
		AssertProp("courses.0.title", "Espagnol").
		AssertProp("courses.1.slug", "es-en")
	client.WithCookie("locale", "es").ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.slug", "it-es").
		AssertProp("courses.0.title", "Italiano").
		AssertProp("courses.1.slug", "es-en")
	client.ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("courses.0.slug", "es-en")

	api := client.WithToken(appToken(t, client, user))
	api.WithHeader("Accept-Language", "fr").GetJSON("/api/v1/guided").
		AssertOK().
		AssertJSONPath("courses.0.slug", "es-fr").
		AssertJSONPath("courses.0.description", "Un petit cours d’essai, pour les tests seulement.")
	api.WithHeader("Accept-Language", "en").GetJSON("/api/v1/guided").
		AssertOK().
		AssertJSONPath("courses.0.slug", "es-en")
}

func TestThePathGroupsTheUnitsByLevel(t *testing.T) {
	client := tests.New(t)
	importSourceCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.WithCookie("locale", "fr").ActingAs(&user).Get("/guided/courses/es-fr").
		AssertOK().
		AssertProp("path.units.0.cefr", "A1").
		AssertProp("path.units.0.level", "A1").
		AssertProp("path.units.0.level_title", "Débutant").
		AssertProp("path.units.1.level", "A2").
		AssertProp("path.units.1.level_title", "Premières conversations").
		AssertProp("path.units.1.title", "L’âge")

	api := client.WithToken(appToken(t, client, user))
	api.WithHeader("Accept-Language", "en").GetJSON("/api/v1/guided/courses/es-fr").
		AssertOK().
		AssertJSONPath("course.title", "Spanish").
		AssertJSONPath("units.0.level_title", "Beginner").
		AssertJSONPath("units.1.level_title", "First conversations").
		AssertJSONPath("units.1.title", "Age")
	api.WithHeader("Accept-Language", "es").GetJSON("/api/v1/guided/courses/es-fr").
		AssertOK().
		AssertJSONPath("course.title", "Español").
		AssertJSONPath("units.0.level_title", "Principiante").
		AssertJSONPath("units.1.level_title", "Primeras conversaciones")
	api.WithHeader("Accept-Language", "fr").GetJSON("/api/v1/guided/courses/it-es").
		AssertOK().
		AssertJSONPath("course.title", "Italien").
		AssertJSONPath("units.0.title", "Premiers mots").
		AssertJSONPath("units.0.level_title", "Débutant")
}

func TestAFrenchSpeakerAnswersInFrench(t *testing.T) {
	client := tests.New(t)
	courses := importSourceCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user)).WithHeader("Accept-Language", "fr")

	attempt := start(t, api, map[string]any{"lesson_id": sourceLesson(t, client, "es-fr", "saludos").ID})
	if attempt.Exercises[0].Words[0].Gloss != "bonjour, salut" || attempt.Exercises[0].AnswerLanguage != "fr" {
		t.Errorf("first exercise = %+v", attempt.Exercises[0])
	}
	answer := answerer(t, api, attempt)

	answer("saludos-03", "j'ai de l'eau").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saludos-03", "J ai de l eau").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saludos-02", "salut ana !").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saludos-02", "Bonjoru, Ana").AssertOK().
		AssertJSONPath("verdict", "near_miss").
		AssertJSONPath("note", "typo").
		AssertJSONPath("expected", "Bonjour, Ana\u202f!")
	answer("saludos-01", "Merci").AssertOK().AssertJSONPath("verdict", "wrong").AssertJSONPath("expected", "Bonjour")

	completion := play(t, api, courses["es-fr"], attempt, nil)
	if completion.Next == nil || completion.Next.Title != "Quel âge as-tu\u00a0?" {
		t.Errorf("next = %+v", completion.Next)
	}
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "language": "es", "text": "hola", "meaning": "bonjour, salut"})

	attempt = start(t, api, map[string]any{"lesson_id": sourceLesson(t, client, "es-fr", "anos").ID})
	answer = answerer(t, api, attempt)
	answer("anos-01", "J'ai 22 ans").AssertOK().AssertJSONPath("verdict", "correct")
	answer("anos-02", "quel age as tu").AssertOK().AssertJSONPath("verdict", "near_miss").AssertJSONPath("note", "accent")
	answer("anos-02", "Tu as quel âge ?").AssertOK().AssertJSONPath("verdict", "correct")
	answer("anos-03", "Tengo 3 años").AssertOK().AssertJSONPath("verdict", "correct")
	answer("anos-03", "Tengo tres anos").AssertOK().AssertJSONPath("verdict", "near_miss").AssertJSONPath("note", "accent")
}

func TestASpanishSpeakerAnswersInSpanish(t *testing.T) {
	client := tests.New(t)
	courses := importSourceCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user)).WithHeader("Accept-Language", "es")

	attempt := start(t, api, map[string]any{"lesson_id": sourceLesson(t, client, "it-es", "saluti").ID})
	if attempt.Course.Title != "Italiano" || attempt.Lesson == nil || attempt.Lesson.Title != "¿Cómo estás?" {
		t.Errorf("attempt = %+v, %+v", attempt.Course, attempt.Lesson)
	}
	answer := answerer(t, api, attempt)

	answer("saluti-02", "¿Cómo estás?").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saluti-02", "Cómo estás").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saluti-02", "como estas").AssertOK().AssertJSONPath("verdict", "near_miss").AssertJSONPath("note", "accent")
	answer("saluti-02", "que tal").AssertOK().AssertJSONPath("verdict", "near_miss").AssertJSONPath("expected", "¿Qué tal?")
	answer("saluti-03", "Tengo 22 años").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saluti-03", "tengo veintidos años").AssertOK().AssertJSONPath("verdict", "correct")
	answer("saluti-03", "Tengo veintitrés años").AssertOK().AssertJSONPath("verdict", "wrong")
	answer("saluti-04", "grazie").AssertOK().AssertJSONPath("verdict", "correct")

	play(t, api, courses["it-es"], attempt, nil)
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "language": "it", "text": "grazie", "meaning": "gracias"})

	client.WithCookie("locale", "fr").ActingAs(&user).Get(fmt.Sprintf("/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertProp("attempt.course.source_language", "es").
		AssertProp("attempt.lesson.title", "Comment vas-tu\u00a0?")
}
