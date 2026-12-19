package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/guided"
	"app/models"
	"app/resources"
	"app/tests"
)

// importCourses imports the shipped courses taught from English, and returns
// the Spanish one as written in its files, to answer its exercises. The ones
// taught from French and Spanish stay out, so these tests don't change as
// they ship; guided_sources_test.go has its own.
func importCourses(t *testing.T, client *laraveltest.Client) guided.Course {
	t.Helper()

	all, err := guided.Load(resources.Courses)
	if err != nil {
		t.Fatal(err)
	}
	var courses []guided.Course
	for _, course := range all {
		if course.From == "en" {
			courses = append(courses, course)
		}
	}
	if _, err := actions.ImportCourses(client.Context(), courses, false); err != nil {
		t.Fatal(err)
	}
	for _, course := range courses {
		if course.ID == "es-en" {
			return course
		}
	}
	t.Fatal("the Spanish course doesn't ship")

	return guided.Course{}
}

func lessonsCount(course guided.Course) int {
	n := 0
	for _, unit := range course.Units {
		n += len(unit.Lessons)
	}

	return n
}

func rightAnswer(e guided.Exercise) map[string]any {
	switch {
	case e.Type == guided.Match:
		return map[string]any{"pairs": e.Pairs}
	case e.Type == guided.Gap && len(e.Choices) > 0:
		return map[string]any{"answer": guided.Display(e.Answers[0])}
	}

	return map[string]any{"answer": e.Accepted()[0]}
}

func wrongAnswer(e guided.Exercise) map[string]any {
	if e.Type == guided.Match {
		swapped := append([][2]string{}, e.Pairs...)
		swapped[0][1], swapped[1][1] = swapped[1][1], swapped[0][1]
		return map[string]any{"pairs": swapped}
	}

	return map[string]any{"answer": "zzz"}
}

func contentExercises(course guided.Course) map[string]guided.Exercise {
	all := map[string]guided.Exercise{}
	for _, unit := range course.Units {
		for _, e := range unit.Exercises() {
			all[e.ID] = e.Exercise
		}
	}

	return all
}

// spanishCourse is the Spanish course in the database: lesson and unit slugs
// are unique in a course, not across courses.
func spanishCourse(t *testing.T, client *laraveltest.Client) models.GuidedCourse {
	t.Helper()
	course, err := model.Query[models.GuidedCourse]().WhereEq("slug", "es-en").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return course
}

func guidedLesson(t *testing.T, client *laraveltest.Client, slug string) models.GuidedLesson {
	t.Helper()
	lesson, err := model.Query[models.GuidedLesson]().WhereEq("guided_course_id", spanishCourse(t, client).ID).WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return lesson
}

func guidedUnit(t *testing.T, client *laraveltest.Client, slug string) models.GuidedUnit {
	t.Helper()
	unit, err := model.Query[models.GuidedUnit]().WhereEq("guided_course_id", spanishCourse(t, client).ID).WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return unit
}

// play answers every exercise of an attempt, wrongly for the keys in wrong,
// and finishes it.
func play(t *testing.T, api *laraveltest.Client, course guided.Course, attempt actions.AttemptView, wrong map[string]bool) actions.Completion {
	t.Helper()
	answerAll(t, api, course, attempt, wrong)

	return api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), map[string]any{"time_zone": "Europe/Madrid"}).
		AssertOK().
		JSON[actions.Completion]()
}

// answerAll answers every exercise of an attempt, wrongly for the keys in
// wrong, then those again in the retry round.
func answerAll(t *testing.T, api *laraveltest.Client, course guided.Course, attempt actions.AttemptView, wrong map[string]bool) {
	t.Helper()
	exercises := contentExercises(course)

	var again []guided.View
	for _, view := range attempt.Exercises {
		answer := rightAnswer(exercises[view.Key])
		if wrong[view.Key] {
			answer = wrongAnswer(exercises[view.Key])
		}
		answer["exercise_id"] = view.ID
		result := api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), answer).
			AssertOK().
			JSON[actions.AnswerResult]()
		if wrong[view.Key] != (result.Verdict == guided.Wrong) {
			t.Fatalf("%s: verdict %s", view.Key, result.Verdict)
		}
		if result.Retry {
			again = append(again, view)
		}
	}
	for _, view := range again {
		answer := rightAnswer(exercises[view.Key])
		answer["exercise_id"] = view.ID
		api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), answer).
			AssertOK().
			AssertJSONPath("verdict", "correct").
			AssertJSONPath("retry", false)
	}
}

func start(t *testing.T, api *laraveltest.Client, body map[string]any) actions.AttemptView {
	t.Helper()

	return api.PostJSON("/api/v1/guided/attempts", body).AssertCreated().JSON[actions.AttemptView]()
}

func TestGuestsCannotOpenGuidedCourses(t *testing.T) {
	client := tests.New(t)

	client.Get("/guided").AssertRedirect("/login")
	client.GetJSON("/api/v1/guided").AssertUnauthorized()
	client.PostJSON("/api/v1/guided/attempts", map[string]any{"lesson_id": 1}).AssertUnauthorized()
}

func TestTheCommandsValidateAndImportTheCourses(t *testing.T) {
	client := tests.New(t)
	courses, err := guided.Load(resources.Courses)
	if err != nil {
		t.Fatal(err)
	}

	client.Command("courses:validate").AssertSuccessful().AssertErrorOutputContains(fmt.Sprintf("%d courses are valid", len(courses)))
	client.Command("courses:validate es-en").AssertSuccessful().AssertErrorOutputContains("1 course is valid (0 warnings).")
	client.Command("courses:import").AssertSuccessful().AssertErrorOutputContains("es-en:")
	client.AssertDatabaseHas("guided_courses", db.Values{"slug": "es-en", "language": "es", "source_language": "en"})
	client.AssertDatabaseHas("guided_lessons", db.Values{"slug": "hello", "position": 1})
	client.AssertDatabaseHas("guided_exercises", db.Values{"slug": "hello-01", "type": "choose"})

	client.Command("courses:import").AssertSuccessful().AssertErrorOutputContains("es-en is unchanged.")
}

func TestTheCommandsRefuseCoursesWithMistakes(t *testing.T) {
	client := tests.New(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "xx", "units"), 0o755); err != nil {
		t.Fatal(err)
	}
	course := "id: xx\nlanguage: es\nfrom: en\ntitle: Broken\ndescription: Broken.\nunits: [one]\n"
	unit := "id: one\ntitle: One\ndescription: One.\nwords:\n  - { text: hola, gloss: '' }\nlessons: []\nreading: { title: Hola, text: Hola. }\n"
	if err := os.WriteFile(filepath.Join(dir, "xx", "course.yaml"), []byte(course), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "xx", "units", "one.yaml"), []byte(unit), 0o644); err != nil {
		t.Fatal(err)
	}

	client.CommandArgs([]string{"courses:validate", "--dir", dir}).
		AssertExitCode(1).
		AssertErrorOutputContains(`"hola" has no gloss`)
	client.CommandArgs([]string{"courses:import", "--dir", dir}).
		AssertExitCode(1).
		AssertErrorOutputContains("Nothing was imported")
	client.AssertDatabaseMissing("guided_courses", db.Values{"slug": "xx"})
}

func TestReimportingKeepsProgressAndDropsRemovedLessons(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	hello := guidedLesson(t, client, "hello")
	model.Create(client.Context(), &models.GuidedLessonCompletion{UserID: user.ID, GuidedLessonID: hello.ID, Times: 1})

	course.Units[0].Lessons = course.Units[0].Lessons[:2]
	course.Units[0].Lessons[0].Title = "Hi and bye"
	if _, err := actions.ImportCourses(client.Context(), []guided.Course{course}, true); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("guided_lessons", db.Values{"id": hello.ID, "title": "Hi and bye"})
	client.AssertDatabaseHas("guided_lesson_completions", db.Values{"guided_lesson_id": hello.ID})
	spanish := spanishCourse(t, client)
	client.AssertDatabaseMissing("guided_lessons", db.Values{"slug": "people", "guided_course_id": spanish.ID})
	client.AssertDatabaseMissing("guided_exercises", db.Values{"slug": "people-01", "guided_course_id": spanish.ID})
}

func TestThePickerListsTheCoursesWithTheStreak(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/guided").
		AssertOK().
		AssertInertia("Guided/Index").
		AssertProp("courses.0.slug", "es-en").
		AssertProp("courses.0.lessons_count", lessonsCount(course)).
		AssertProp("courses.0.completed_count", 0).
		AssertProp("stats.streak", 0).
		AssertProp("stats.daily_goal", 20)

	api := client.WithToken(appToken(t, client, user))
	api.GetJSON("/api/v1/guided").
		AssertOK().
		AssertJSONPath("courses.0.title", "Spanish").
		AssertJSONPath("goals", []any{10.0, 20.0, 30.0, 50.0})
}

func TestThePathOpensLessonsOneAfterTheOther(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/guided/courses/es-en").
		AssertOK().
		AssertInertia("Guided/Show").
		AssertProp("path.units.0.state", "available").
		AssertProp("path.units.0.lessons.0.state", "available").
		AssertProp("path.units.0.lessons.1.state", "locked").
		AssertProp("path.next.slug", "hello")

	client.ActingAs(&user).Get("/guided/courses/nope").AssertNotFound()

	api := client.WithToken(appToken(t, client, user))
	api.GetJSON("/api/v1/guided/courses/es-en").
		AssertOK().
		AssertJSONPath("course.slug", "es-en").
		AssertJSONPath("units.0.reading_title", "¡Hola, Lucía!").
		AssertJSONPath("units.0.lessons.0.exercises_count", 10).
		AssertJSONPath("stats.streak", 0)

	names := guidedLesson(t, client, "names")
	api.PostJSON("/api/v1/guided/attempts", map[string]any{"lesson_id": names.ID}).AssertForbidden()
	api.PostJSON("/api/v1/guided/attempts", map[string]any{}).AssertInvalid("lesson_id")
}

func TestAPlayedLessonAddsItsWordsAndXP(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("gracias"), factories.Status(models.Known)))
	api := client.WithToken(appToken(t, client, user))

	attempt := start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})
	if len(attempt.Exercises) != 10 || attempt.Lesson == nil || attempt.Lesson.Tip == nil {
		t.Fatalf("attempt = %+v", attempt)
	}
	if attempt.Exercises[0].Key != "hello-01" || attempt.Exercises[0].Words[0].Gloss != "hello; hi" {
		t.Errorf("first exercise = %+v", attempt.Exercises[0])
	}
	if len(attempt.NewWords) != 14 {
		t.Errorf("new words = %d", len(attempt.NewWords))
	}

	completion := play(t, api, course, attempt, nil)

	if completion.XP != actions.LessonXP+actions.PerfectBonusXP || completion.Score != 10 || completion.Total != 10 {
		t.Errorf("completion = %+v", completion)
	}
	if completion.Next == nil || completion.Next.Slug != "names" {
		t.Errorf("next = %+v", completion.Next)
	}
	if completion.WordsAdded != 13 {
		t.Errorf("words added = %d, want 13 (gracias was known)", completion.WordsAdded)
	}
	if completion.Stats.Streak != 1 || completion.Stats.TodayXP != 15 {
		t.Errorf("stats = %+v", completion.Stats)
	}
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "language": "es", "text": "hola", "status": "learning", "meaning": "hello; hi"})
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "buenos días", "status": "learning"})
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "gracias", "status": "known"})
	client.AssertDatabaseHas("guided_lesson_completions", db.Values{"user_id": user.ID, "times": 1, "best_score": 10})
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "time_zone": "Europe/Madrid"})

	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), nil).
		AssertOK().
		AssertJSONPath("xp", 15.0)
	api.GetJSON("/api/v1/guided/stats").AssertOK().AssertJSONPath("today_xp", 15.0)
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": attempt.Exercises[0].ID, "answer": "Hello"}).
		AssertStatus(409)

	api.PostJSON("/api/v1/guided/attempts", map[string]any{"lesson_id": guidedLesson(t, client, "names").ID}).AssertCreated()
}

func TestMissedExercisesComeBackOnceAndTheirWordsAreDue(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	nextWeek := time.Now().AddDate(0, 0, 7)
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("gracias")), func(term *models.Term) { term.DueAt = &nextWeek })
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("hasta")), func(term *models.Term) { term.DueAt = &nextWeek })
	api := client.WithToken(appToken(t, client, user))

	attempt := start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})
	completion := play(t, api, course, attempt, map[string]bool{"hello-02": true, "hello-03": true})

	if completion.XP != actions.LessonXP || completion.Score != 8 || len(completion.Mistakes) != 2 {
		t.Errorf("completion = %+v", completion)
	}
	if completion.Mistakes[0].Expected != "Thank you" || completion.Mistakes[0].Prompt != "Gracias" {
		t.Errorf("mistake = %+v", completion.Mistakes[0])
	}

	gracias, err := model.Query[models.Term]().WhereEq("user_id", user.ID).WhereEq("text", "gracias").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	hasta, err := model.Query[models.Term]().WhereEq("user_id", user.ID).WhereEq("text", "hasta").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !gracias.DueAt.Before(*hasta.DueAt) {
		t.Errorf("a missed word is due at %v, an unmissed one at %v", gracias.DueAt, hasta.DueAt)
	}
}

func TestAnswersAreCheckedOnTheServerWithTolerance(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))
	attempt := start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})

	id := func(key string) int64 {
		for _, e := range attempt.Exercises {
			if e.Key == key {
				return e.ID
			}
		}
		t.Fatalf("no exercise %s", key)
		return 0
	}
	answer := func(key, text string) *webtest.Response {
		return api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": id(key), "answer": text})
	}

	answer("hello-09", "gracias hasta lugo").AssertOK().
		AssertJSONPath("verdict", "near_miss").
		AssertJSONPath("note", "typo").
		AssertJSONPath("expected", "¡Gracias, hasta luego!")
	answer("hello-08", "hola buenos dias").AssertOK().
		AssertJSONPath("verdict", "near_miss").
		AssertJSONPath("note", "accent")
	answer("hello-05", "Bye!").AssertOK().AssertJSONPath("verdict", "correct")
	answer("hello-01", "Goodbye").AssertOK().
		AssertJSONPath("verdict", "wrong").
		AssertJSONPath("expected", "Hello").
		AssertJSONPath("retry", true)
	answer("hello-01", "Goodbye").AssertOK().AssertJSONPath("retry", false)
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": id("hello-10"), "skipped": true}).
		AssertOK().
		AssertJSONPath("verdict", "skipped")

	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), nil).AssertInvalid("attempt")

	other := guidedLesson(t, client, "names")
	foreign, err := model.Query[models.GuidedExercise]().WhereEq("guided_lesson_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": foreign.ID, "answer": "x"}).
		AssertInvalid("exercise_id")
}

func TestOtherPeoplesAttemptsAreHidden(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	owner := client.Create(factories.User.State(factories.StudyingSpanish))
	attempt := start(t, client.WithToken(appToken(t, client, owner)), map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})

	intruder := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.NewBrowser().WithToken(appToken(t, client, intruder))
	api.GetJSON(fmt.Sprintf("/api/v1/guided/attempts/%d", attempt.ID)).AssertNotFound()
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": attempt.Exercises[0].ID, "answer": "Hello"}).AssertNotFound()
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), nil).AssertNotFound()
}

func TestTheWebPlayerShowsAnAttemptAndResumesIt(t *testing.T) {
	client := tests.New(t)
	importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	hello := guidedLesson(t, client, "hello")

	res := client.ActingAs(&user).Post("/guided/attempts", url.Values{"lesson_id": {fmt.Sprint(hello.ID)}})
	attempt, err := model.Query[models.GuidedAttempt]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/guided/attempts/%d", attempt.ID))

	client.ActingAs(&user).Get(fmt.Sprintf("/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertInertia("Guided/Play").
		AssertProp("attempt.kind", "lesson").
		AssertProp("attempt.lesson.title", "Hello and goodbye").
		AssertProp("attempt.exercises.0.type", "choose").
		AssertPropMissing("attempt.exercises.0.answer").
		AssertProp("finished", false)
}

func TestPassingAUnitTestSkipsTheUnit(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))
	unit := guidedUnit(t, client, "first-words")

	attempt := start(t, api, map[string]any{"unit_id": unit.ID})
	if attempt.Kind != models.TestAttempt || len(attempt.Exercises) != guided.TestSize {
		t.Fatalf("attempt = %d exercises of %s", len(attempt.Exercises), attempt.Kind)
	}
	for _, e := range attempt.Exercises {
		if e.Type == guided.Match || e.Type == guided.Speak {
			t.Errorf("a unit test asks a %s exercise", e.Type)
		}
	}

	completion := play(t, api, course, attempt, map[string]bool{attempt.Exercises[0].Key: true})

	if !completion.Passed || completion.XP != actions.TestPassedXP || !completion.UnitCompleted {
		t.Errorf("completion = %+v", completion)
	}
	if next := course.Units[1].Lessons[0].ID; completion.Next == nil || completion.Next.Slug != next {
		t.Errorf("next = %+v, want the next unit's %s", completion.Next, next)
	}
	client.AssertDatabaseCount("guided_lesson_completions", 5)
	client.AssertDatabaseHas("guided_lesson_completions", db.Values{"user_id": user.ID, "tested_out": true})
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "hola", "status": "known"})
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "soy", "status": "known"})
}

func TestFailingAUnitTestChangesNothingButXP(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))

	attempt := start(t, api, map[string]any{"unit_id": guidedUnit(t, client, "first-words").ID})
	wrong := map[string]bool{}
	for _, e := range attempt.Exercises[:3] {
		wrong[e.Key] = true
	}
	completion := play(t, api, course, attempt, wrong)

	if completion.Passed || completion.XP != actions.TestTriedXP || completion.Score != 9 {
		t.Errorf("completion = %+v", completion)
	}
	client.AssertDatabaseCount("guided_lesson_completions", 0)
	client.AssertDatabaseMissing("terms", db.Values{"user_id": user.ID})
}

func TestTheUnitsReadingOpensInTheReader(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	unit := guidedUnit(t, client, "first-words")
	api := client.WithToken(appToken(t, client, user))

	client.ActingAs(&user).Post(fmt.Sprintf("/guided/units/%d/reading", unit.ID), nil).AssertForbidden()

	play(t, api, course, start(t, api, map[string]any{"unit_id": unit.ID}), nil)

	res := client.ActingAs(&user).Post(fmt.Sprintf("/guided/units/%d/reading", unit.ID), nil)
	lesson, err := model.Query[models.Lesson]().WhereEq("user_id", user.ID).With("course").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/lessons/%d", lesson.ID))
	if lesson.Title != "¡Hola, Lucía!" || lesson.Course == nil || lesson.Course.Title != "Spanish" {
		t.Errorf("lesson = %+v", lesson)
	}

	api.PostJSON(fmt.Sprintf("/api/v1/guided/units/%d/reading", unit.ID), nil).
		AssertCreated().
		AssertJSONPath("id", float64(lesson.ID))
	api.GetJSON("/api/v1/guided/courses/es-en").AssertJSONPath("units.0.reading_lesson_id", float64(lesson.ID))
	api.GetJSON(fmt.Sprintf("/api/v1/lessons/%d", lesson.ID)).
		AssertOK().
		AssertJSONPath("sentences.0.text", "Pablo: ¡Hola!").
		AssertJSONPath("terms.0.status", "known")
	client.AssertDatabaseCount("lessons", 1)
}

func TestTheStreakCountsDaysAndFreezesCoverOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	ctx := client.Context()

	award := func() actions.StudyStats {
		t.Helper()
		fresh, err := model.Find[models.User](ctx, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := actions.AwardXP(ctx, &fresh, 10, 1); err != nil {
			t.Fatal(err)
		}
		if fresh, err = model.Find[models.User](ctx, user.ID); err != nil {
			t.Fatal(err)
		}
		stats, err := actions.StudyStatsOf(ctx, &fresh)
		if err != nil {
			t.Fatal(err)
		}

		return stats
	}

	if stats := award(); stats.Streak != 1 || stats.Freezes != 1 || !stats.StudiedToday || stats.GoalMet {
		t.Fatalf("day 1: %+v", stats)
	}
	if stats := award(); stats.Streak != 1 || stats.TodayXP != 20 || !stats.GoalMet {
		t.Fatalf("day 1 again: %+v", stats)
	}
	client.Travel(24 * time.Hour)
	if stats := award(); stats.Streak != 2 {
		t.Fatalf("day 2: %+v", stats)
	}

	client.Travel(48 * time.Hour)
	if stats := award(); stats.Streak != 3 || stats.Freezes != 0 {
		t.Fatalf("day 4, after a missed day: %+v", stats)
	}
	client.AssertDatabaseHas("study_days", db.Values{"user_id": user.ID, "day": "2026-12-03", "frozen": true})

	client.Travel(72 * time.Hour)
	if stats := award(); stats.Streak != 1 || stats.Longest != 3 {
		t.Fatalf("day 7, after two missed days: %+v", stats)
	}
}

func TestAWeekOfStreakEarnsAFreeze(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	model.Update(client.Context(), &user, db.Values{"streak_freezes": 0})
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	ctx := client.Context()

	for day := range 7 {
		fresh, _ := model.Find[models.User](ctx, user.ID)
		if err := actions.AwardXP(ctx, &fresh, 5, 0); err != nil {
			t.Fatal(err)
		}
		if day < 6 {
			client.Travel(24 * time.Hour)
		}
	}

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "streak_freezes": 1})
}

func TestTheStreakIsAliveUntilTheDayIsOver(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	model.Update(client.Context(), &user, db.Values{"streak_freezes": 0})
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	if err := actions.AwardXP(client.Context(), &user, 10, 1); err != nil {
		t.Fatal(err)
	}
	api := client.WithToken(appToken(t, client, user))

	client.Travel(24 * time.Hour)
	api.GetJSON("/api/v1/guided/stats").AssertOK().AssertJSONPath("streak", 1.0).AssertJSONPath("studied_today", false)
	client.Travel(24 * time.Hour)
	api.GetJSON("/api/v1/guided/stats").AssertOK().AssertJSONPath("streak", 0.0)
}

func TestTheDailyGoalCanBeChanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Put("/guided/goal", url.Values{"daily_goal": {"30"}}).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "daily_goal": 30})
	client.ActingAs(&user).Put("/guided/goal", url.Values{"daily_goal": {"25"}}).AssertInvalid("daily_goal")

	api := client.WithToken(appToken(t, client, user))
	api.PutJSON("/api/v1/guided/goal", map[string]any{"daily_goal": 50, "time_zone": "America/Mexico_City"}).
		AssertOK().
		AssertJSONPath("daily_goal", 50.0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "time_zone": "America/Mexico_City"})
	api.PutJSON("/api/v1/guided/goal", map[string]any{"daily_goal": 50, "time_zone": "Mars/Olympus"}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "time_zone": "America/Mexico_City"})
}

func TestReviewsAndReadingEarnXPToo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	term := client.Create(factories.Term.State(factories.Owner(user)))
	lesson := client.Create(factories.Lesson.For("user", user))

	client.ActingAs(&user).PostJSON("/reviews", map[string]any{"term_id": term.ID, "rating": 3}).AssertOK()
	client.ActingAs(&user).PostJSON(fmt.Sprintf("/lessons/%d/completion", lesson.ID), map[string]any{"words": []string{}}).AssertOK()
	client.ActingAs(&user).PostJSON(fmt.Sprintf("/lessons/%d/completion", lesson.ID), map[string]any{"words": []string{}}).AssertOK()

	client.AssertDatabaseHas("study_days", db.Values{"user_id": user.ID, "xp": actions.ReviewXP + actions.ReadingXP})
}

func TestTheDashboardShowsTheStreakAndTheCourse(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertProp("study.streak", 0).AssertProp("guided", nil)

	play(t, api, course, start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID}), nil)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertProp("study.streak", 1).
		AssertProp("guided.slug", "es-en").
		AssertProp("guided.completed_count", 1).
		AssertProp("guided.next.slug", "names")
	api.GetJSON("/api/v1/dashboard").
		AssertOK().
		AssertJSONPath("study.today_xp", 15.0).
		AssertJSONPath("guided.lessons_count", float64(lessonsCount(course)))
}

func TestALessonResumesItsRetryRoundAfterARestart(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))
	attempt := start(t, api, map[string]any{"lesson_id": guidedLesson(t, client, "hello").ID})
	id := map[string]int64{}
	for _, e := range attempt.Exercises {
		id[e.Key] = e.ID
	}
	answer := func(key, text string) {
		api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": id[key], "answer": text}).AssertOK()
	}

	answer("hello-01", "Goodbye")
	answer("hello-02", "zzz")
	right := rightAnswer(contentExercises(course)["hello-03"])
	right["exercise_id"] = id["hello-03"]
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), right).AssertOK().AssertJSONPath("verdict", "correct")
	answer("hello-02", "zzz")
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", attempt.ID), map[string]any{"exercise_id": id["hello-10"], "skipped": true}).AssertOK()

	api.GetJSON(fmt.Sprintf("/api/v1/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertJSONPath("due_again", []any{float64(id["hello-01"])}).
		AssertJSONPath("answers.0.exercise_id", float64(id["hello-01"])).
		AssertJSONPath("answers.0.retry", false).
		AssertJSONPath("answers.0.comes_back", true).
		AssertJSONPath("answers.1.comes_back", true).
		AssertJSONPath("answers.3.retry", true).
		AssertJSONPath("answers.3.comes_back", false).
		AssertJSONPath("answers.4.verdict", "skipped").
		AssertJSONPath("answers.4.comes_back", false)

	client.ActingAs(&user).Get(fmt.Sprintf("/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertProp("due_again", []any{float64(id["hello-01"])}).
		AssertProp("answers.0.comes_back", true)

	answer("hello-01", "Hello")
	api.GetJSON(fmt.Sprintf("/api/v1/guided/attempts/%d", attempt.ID)).
		AssertOK().
		AssertJSONCount("due_again", 0).
		AssertJSONPath("answers.0.comes_back", true).
		AssertJSONPath("answers.5.retry", true).
		AssertJSONPath("answers.5.comes_back", false)

	test := start(t, api, map[string]any{"unit_id": guidedUnit(t, client, "first-words").ID})
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/answers", test.ID), map[string]any{"exercise_id": test.Exercises[0].ID, "answer": "zzz"}).
		AssertOK().
		AssertJSONPath("retry", false)
	api.GetJSON(fmt.Sprintf("/api/v1/guided/attempts/%d", test.ID)).
		AssertOK().
		AssertJSONCount("due_again", 0).
		AssertJSONPath("answers.0.comes_back", false)
}

func TestALessonFinishedOfflineCountsOnTheDayItWasFinished(t *testing.T) {
	client := tests.New(t)
	course := importCourses(t, client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	model.Update(client.Context(), &user, db.Values{"streak_freezes": 0})
	api := client.WithToken(appToken(t, client, user))
	client.TravelTo(time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC))
	hello := guidedLesson(t, client, "hello").ID

	finish := func(finishedAt string) *webtest.Response {
		t.Helper()
		attempt := start(t, api, map[string]any{"lesson_id": hello})
		answerAll(t, api, course, attempt, nil)

		return api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), map[string]any{"time_zone": "Europe/Madrid", "finished_at": finishedAt})
	}

	// Finished at 23:30 in Madrid on the 1st, sent the next morning.
	finish("2026-12-01T22:30:00Z").AssertOK().AssertJSONPath("stats.streak", 1.0).AssertJSONPath("stats.studied_today", false)
	client.AssertDatabaseHas("study_days", db.Values{"user_id": user.ID, "day": "2026-12-01", "xp": 15})

	// Too old, or in the future: today.
	finish("2026-11-20T10:00:00+01:00").AssertOK().AssertJSONPath("stats.today_xp", 15.0).AssertJSONPath("stats.streak", 2.0)
	finish("2026-12-05T10:00:00+01:00").AssertOK().AssertJSONPath("stats.today_xp", 30.0)
	// The 1st is behind a day that has XP now, so it isn't reopened.
	finish("2026-12-01T20:00:00+01:00").AssertOK().AssertJSONPath("stats.today_xp", 45.0)
	client.AssertDatabaseHas("study_days", db.Values{"user_id": user.ID, "day": "2026-12-01", "xp": 15})

	attempt := start(t, api, map[string]any{"lesson_id": hello})
	answerAll(t, api, course, attempt, nil)
	api.PostJSON(fmt.Sprintf("/api/v1/guided/attempts/%d/completion", attempt.ID), map[string]any{"finished_at": "yesterday"}).
		AssertInvalid("finished_at")
}
