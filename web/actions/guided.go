package actions

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/guided"
	"app/models"
	"app/reading"
)

var (
	ErrLessonLocked      = errors.New("finish the lessons before this one first, or pass a unit test to skip ahead")
	ErrNotInAttempt      = errors.New("the exercise is not part of this lesson")
	ErrAttemptFinished   = errors.New("this lesson is already finished")
	ErrAttemptUnfinished = errors.New("answer every exercise before finishing")
	ErrReadingLocked     = errors.New("finish the unit's lessons to open its reading")
)

// PassMark is the share of a unit test to get right on the first try.
const PassMark = 0.8

// ImportResult says what importing a course did.
type ImportResult struct {
	Slug      string `json:"slug"`
	Units     int    `json:"units"`
	Lessons   int    `json:"lessons"`
	Exercises int    `json:"exercises"`
	Unchanged bool   `json:"unchanged"`
}

// ImportCourses writes the courses into the database, replacing what an
// earlier import of each wrote. Units, lessons and exercises keep their rows,
// and so their learners' progress, as long as their ids don't change; the
// ones that left the files are deleted. A course whose files haven't changed
// is skipped unless force is set.
func ImportCourses(ctx context.Context, courses []guided.Course, force bool) ([]ImportResult, error) {
	var results []ImportResult
	for _, course := range courses {
		result, err := db.TransactionValue(ctx, func(ctx context.Context) (ImportResult, error) {
			return importCourse(ctx, course, force)
		})
		if err != nil {
			return results, fmt.Errorf("importing %s: %w", course.ID, err)
		}
		results = append(results, result)
	}

	return results, nil
}

func importCourse(ctx context.Context, course guided.Course, force bool) (ImportResult, error) {
	result := ImportResult{Slug: course.ID}

	row, created, err := model.FirstOrCreate[models.GuidedCourse](ctx,
		db.Values{"slug": course.ID},
		db.Values{
			"language": course.Language, "source_language": course.From, "title": course.Title,
			"description": course.Description, "cefr": course.CEFR, "content_hash": "",
		},
	)
	if err != nil {
		return result, err
	}
	if !created && !force && row.ContentHash == course.Hash {
		result.Unchanged = true
		return result, nil
	}

	courseTexts := guided.Texts{}
	for _, locale := range guided.Locales {
		courseTexts[locale] = course.TextIn(locale)
	}
	if err := model.Update(ctx, &row, db.Values{
		"language": course.Language, "source_language": course.From, "title": course.Title,
		"description": course.Description, "cefr": course.CEFR, "content_hash": course.Hash,
		"translations": db.NewJSON(courseTexts),
	}); err != nil {
		return result, err
	}

	var unitSlugs, lessonSlugs, exerciseSlugs []string
	for u, unit := range course.Units {
		unitTexts := guided.Texts{}
		for _, locale := range course.TranslatedLocales() {
			unitTexts[locale] = course.UnitTextIn(unit, locale)
		}
		unitRow, _, err := model.UpdateOrCreate[models.GuidedUnit](ctx,
			db.Values{"guided_course_id": row.ID, "slug": unit.ID},
			db.Values{
				"position": u + 1, "title": unit.Title, "description": unit.Description, "cefr": unit.CEFR,
				"words": db.NewJSON(unit.Words), "reading_title": unit.Reading.Title, "reading_text": unit.Reading.Text,
				"translations": db.NewJSON(unitTexts),
			},
		)
		if err != nil {
			return result, err
		}
		unitSlugs = append(unitSlugs, unit.ID)
		result.Units++

		for l, lesson := range unit.Lessons {
			lessonTexts := guided.Texts{}
			for _, locale := range course.TranslatedLocales() {
				lessonTexts[locale] = course.LessonTextIn(unit, lesson, locale)
			}
			values := db.Values{
				"guided_unit_id": unitRow.ID, "position": l + 1, "title": lesson.Title,
				"tip": nilIfBlank(lesson.Tip), "words": db.NewJSON(nonNil(lesson.Words)),
				"translations": db.NewJSON(lessonTexts),
			}
			lessonRow, _, err := model.UpdateOrCreate[models.GuidedLesson](ctx,
				db.Values{"guided_course_id": row.ID, "slug": lesson.ID}, values)
			if err != nil {
				return result, err
			}
			lessonSlugs = append(lessonSlugs, lesson.ID)
			result.Lessons++

			for e, exercise := range lesson.Exercises {
				if err := upsertExercise(ctx, row.ID, unitRow.ID, &lessonRow.ID, e+1, exercise); err != nil {
					return result, err
				}
				exerciseSlugs = append(exerciseSlugs, exercise.ID)
				result.Exercises++
			}
		}

		for e, exercise := range unit.Test {
			if err := upsertExercise(ctx, row.ID, unitRow.ID, nil, e+1, exercise); err != nil {
				return result, err
			}
			exerciseSlugs = append(exerciseSlugs, exercise.ID)
			result.Exercises++
		}
	}

	if _, err := model.Query[models.GuidedExercise]().WhereEq("guided_course_id", row.ID).WhereNotIn("slug", exerciseSlugs).Delete(ctx); err != nil {
		return result, err
	}
	if _, err := model.Query[models.GuidedLesson]().WhereEq("guided_course_id", row.ID).WhereNotIn("slug", lessonSlugs).Delete(ctx); err != nil {
		return result, err
	}
	if _, err := model.Query[models.GuidedUnit]().WhereEq("guided_course_id", row.ID).WhereNotIn("slug", unitSlugs).Delete(ctx); err != nil {
		return result, err
	}

	return result, nil
}

func upsertExercise(ctx context.Context, courseID, unitID int64, lessonID *int64, position int, exercise guided.Exercise) error {
	_, _, err := model.UpdateOrCreate[models.GuidedExercise](ctx,
		db.Values{"guided_course_id": courseID, "slug": exercise.ID},
		db.Values{
			"guided_unit_id": unitID, "guided_lesson_id": lessonID, "position": position,
			"type": exercise.Type, "data": db.NewJSON(exercise),
		},
	)

	return err
}

// CourseSummary is a course in the picker, with the user's progress.
type CourseSummary struct {
	models.GuidedCourse
	Units     int  `json:"units_count"`
	Lessons   int  `json:"lessons_count"`
	Completed int  `json:"completed_count"`
	Enrolled  bool `json:"enrolled"`
}

// GuidedCourses lists every imported course in an interface language: the
// ones taught from that language first, then the user's study language
// first, then by title.
func GuidedCourses(ctx context.Context, user *models.User, locale string) ([]CourseSummary, error) {
	courses, err := db.Select[CourseSummary](ctx, `
		select c.id, c.slug, c.language, c.source_language, c.title, c.description, c.cefr, c.translations,
			(select count(*) from guided_units u where u.guided_course_id = c.id) as units,
			(select count(*) from guided_lessons l where l.guided_course_id = c.id) as lessons,
			(select count(*) from guided_lesson_completions lc
				join guided_lessons l on l.id = lc.guided_lesson_id
				where l.guided_course_id = c.id and lc.user_id = ?) as completed,
			exists(select 1 from guided_enrollments e where e.guided_course_id = c.id and e.user_id = ?) as enrolled
		from guided_courses c
		order by c.id`,
		user.ID, user.ID)
	if err != nil {
		return nil, err
	}

	for i := range courses {
		courses[i].GuidedCourse = courses[i].In(locale)
	}
	titles := collate.New(language.Make(locale))
	slices.SortStableFunc(courses, func(a, b CourseSummary) int {
		if first := cmp.Compare(boolRank(b.SourceLanguage == locale), boolRank(a.SourceLanguage == locale)); first != 0 {
			return first
		}
		if first := cmp.Compare(boolRank(b.Language == user.Language()), boolRank(a.Language == user.Language())); first != 0 {
			return first
		}

		return titles.CompareString(a.Title, b.Title)
	})

	return courses, nil
}

func boolRank(b bool) int {
	if b {
		return 1
	}

	return 0
}

// Lesson and unit states on the path.
const (
	Locked    = "locked"
	Available = "available"
	Completed = "completed"
)

// PathLesson is a lesson on the course's path.
type PathLesson struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Position  int64  `json:"position"`
	State     string `json:"state"`
	TestedOut bool   `json:"tested_out"`
	Times     int64  `json:"times"`
	Exercises int    `json:"exercises_count"`
}

// PathUnit is a unit on the path, with its lessons, its test and its reading.
type PathUnit struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Position    int64  `json:"position"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CEFR        string `json:"cefr"`
	// Level is the section of the path the unit is in (A1 for A1–A2), and
	// LevelTitle that section's name in the interface language.
	Level           string       `json:"level"`
	LevelTitle      string       `json:"level_title"`
	State           string       `json:"state"`
	Words           int          `json:"words_count"`
	Lessons         []PathLesson `json:"lessons"`
	ReadingTitle    string       `json:"reading_title"`
	ReadingLessonID *int64       `json:"reading_lesson_id"`
}

// Path is a course as the learner walks it.
type Path struct {
	Course   models.GuidedCourse `json:"course"`
	Units    []PathUnit          `json:"units"`
	Next     *PathLesson         `json:"next"`
	Enrolled bool                `json:"enrolled"`
}

// FindGuidedCourse finds a course by its slug.
func FindGuidedCourse(ctx context.Context, slug string) (models.GuidedCourse, error) {
	return model.Query[models.GuidedCourse]().WhereEq("slug", slug).First(ctx)
}

// CoursePath reads a course's units and lessons with what the user has done,
// in an interface language: lessons open one after the other, the first one
// not done being the next.
func CoursePath(ctx context.Context, user *models.User, course models.GuidedCourse, locale string) (Path, error) {
	path := Path{Course: course.In(locale), Units: []PathUnit{}}

	units, err := model.Query[models.GuidedUnit]().WhereEq("guided_course_id", course.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return path, err
	}
	lessons, err := model.Query[models.GuidedLesson]().
		WhereEq("guided_course_id", course.ID).
		WithCount("exercises").
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return path, err
	}
	done, err := completions(ctx, user, course.ID)
	if err != nil {
		return path, err
	}
	readings, err := model.Query[models.GuidedReading]().
		WhereEq("user_id", user.ID).
		WhereIn("guided_unit_id", ids(units, func(u models.GuidedUnit) int64 { return u.ID })).
		Get(ctx)
	if err != nil {
		return path, err
	}
	path.Enrolled, err = model.Query[models.GuidedEnrollment]().WhereEq("user_id", user.ID).WhereEq("guided_course_id", course.ID).Exists(ctx)
	if err != nil {
		return path, err
	}

	for _, unit := range units {
		unit = unit.In(locale)
		level := guided.Level(unit.CEFR)
		pathUnit := PathUnit{
			ID: unit.ID, Slug: unit.Slug, Position: unit.Position, Title: unit.Title,
			Description: unit.Description, CEFR: unit.CEFR, Level: level,
			LevelTitle: course.LevelTitle(level, locale), Words: len(unit.Words.V),
			ReadingTitle: unit.ReadingTitle, Lessons: []PathLesson{},
		}
		for _, r := range readings {
			if r.GuidedUnitID == unit.ID {
				pathUnit.ReadingLessonID = &r.LessonID
			}
		}

		finished := true
		for _, lesson := range lessons {
			if lesson.GuidedUnitID != unit.ID {
				continue
			}
			lesson = lesson.In(locale)
			p := PathLesson{ID: lesson.ID, Slug: lesson.Slug, Title: lesson.Title, Position: lesson.Position, State: Locked}
			if lesson.ExercisesCount != nil {
				p.Exercises = *lesson.ExercisesCount
			}
			if c, ok := done[lesson.ID]; ok {
				p.State, p.TestedOut, p.Times = Completed, c.TestedOut, c.Times
			} else {
				finished = false
				if path.Next == nil {
					p.State = Available
					next := p
					path.Next = &next
				}
			}
			pathUnit.Lessons = append(pathUnit.Lessons, p)
		}

		switch {
		case finished && len(pathUnit.Lessons) > 0:
			pathUnit.State = Completed
		case slices.ContainsFunc(pathUnit.Lessons, func(l PathLesson) bool { return l.State != Locked }):
			pathUnit.State = Available
		default:
			pathUnit.State = Locked
		}
		path.Units = append(path.Units, pathUnit)
	}

	return path, nil
}

func completions(ctx context.Context, user *models.User, courseID int64) (map[int64]models.GuidedLessonCompletion, error) {
	rows, err := db.Select[models.GuidedLessonCompletion](ctx, `
		select lc.* from guided_lesson_completions lc
		join guided_lessons l on l.id = lc.guided_lesson_id
		where lc.user_id = ? and l.guided_course_id = ?`,
		user.ID, courseID)
	if err != nil {
		return nil, err
	}

	done := map[int64]models.GuidedLessonCompletion{}
	for _, row := range rows {
		done[row.GuidedLessonID] = row
	}

	return done, nil
}

// AttemptView is a lesson or unit test ready to play.
type AttemptView struct {
	ID       int64               `json:"id"`
	Kind     models.AttemptKind  `json:"kind"`
	Course   models.GuidedCourse `json:"course"`
	Unit     AttemptUnit         `json:"unit"`
	Lesson   *AttemptLesson      `json:"lesson"`
	NewWords []guided.Gloss      `json:"new_words"`
	// Exercises come in order. A wrong answer in a lesson comes back once
	// after the last one; a unit test asks each once.
	Exercises []guided.View `json:"exercises"`
	PassMark  float64       `json:"pass_mark"`
}

type AttemptUnit struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type AttemptLesson struct {
	ID    int64   `json:"id"`
	Title string  `json:"title"`
	Tip   *string `json:"tip"`
}

// StartLesson begins playing a lesson the user has reached.
func StartLesson(ctx context.Context, user *models.User, lesson models.GuidedLesson, locale string) (AttemptView, error) {
	course, err := model.Find[models.GuidedCourse](ctx, lesson.GuidedCourseID)
	if err != nil {
		return AttemptView{}, err
	}
	path, err := CoursePath(ctx, user, course, locale)
	if err != nil {
		return AttemptView{}, err
	}
	if lessonState(path, lesson.ID) == Locked {
		return AttemptView{}, ErrLessonLocked
	}

	exercises, err := model.Query[models.GuidedExercise]().WhereEq("guided_lesson_id", lesson.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return AttemptView{}, err
	}

	return startAttempt(ctx, user, course, lesson.GuidedUnitID, &lesson, models.LessonAttempt, exercises, rand.Uint64(), locale)
}

// StartTest begins a unit's test, which any unit not yet done offers: passing
// it completes the unit and the ones before it.
func StartTest(ctx context.Context, user *models.User, unit models.GuidedUnit, locale string) (AttemptView, error) {
	course, err := model.Find[models.GuidedCourse](ctx, unit.GuidedCourseID)
	if err != nil {
		return AttemptView{}, err
	}

	exercises, err := model.Query[models.GuidedExercise]().WhereEq("guided_unit_id", unit.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return AttemptView{}, err
	}

	seed := rand.Uint64()
	var own []models.GuidedExercise
	pools := map[int64][]models.GuidedExercise{}
	for _, e := range exercises {
		if e.GuidedLessonID == nil {
			own = append(own, e)
		} else if guided.InTest(e.Data.V) {
			pools[*e.GuidedLessonID] = append(pools[*e.GuidedLessonID], e)
		}
	}

	drawn := own
	if len(own) == 0 {
		lessonIDs, err := model.Query[models.GuidedLesson]().WhereEq("guided_unit_id", unit.ID).OrderBy("position").Pluck[int64](ctx, "id")
		if err != nil {
			return AttemptView{}, err
		}
		var ordered [][]models.GuidedExercise
		for _, id := range lessonIDs {
			ordered = append(ordered, pools[id])
		}
		drawn = guided.DrawTest(ordered, seed)
	}

	return startAttempt(ctx, user, course, unit.ID, nil, models.TestAttempt, drawn, seed, locale)
}

func startAttempt(ctx context.Context, user *models.User, course models.GuidedCourse, unitID int64, lesson *models.GuidedLesson, kind models.AttemptKind, exercises []models.GuidedExercise, seed uint64, locale string) (AttemptView, error) {
	attempt := models.GuidedAttempt{
		UserID:         user.ID,
		GuidedCourseID: course.ID,
		GuidedUnitID:   unitID,
		Kind:           kind,
		ExerciseIDs:    db.NewJSON(ids(exercises, func(e models.GuidedExercise) int64 { return e.ID })),
		Seed:           int64(seed >> 1),
	}
	if lesson != nil {
		attempt.GuidedLessonID = &lesson.ID
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return AttemptView{}, err
	}

	return attemptView(ctx, attempt, course, lesson, exercises, locale)
}

// ShowAttempt reads back an attempt, to resume it after a reload.
func ShowAttempt(ctx context.Context, attempt models.GuidedAttempt, locale string) (AttemptView, error) {
	course, err := model.Find[models.GuidedCourse](ctx, attempt.GuidedCourseID)
	if err != nil {
		return AttemptView{}, err
	}
	var lesson *models.GuidedLesson
	if attempt.GuidedLessonID != nil {
		l, err := model.Find[models.GuidedLesson](ctx, *attempt.GuidedLessonID)
		if err != nil {
			return AttemptView{}, err
		}
		lesson = &l
	}
	exercises, err := attemptExercises(ctx, attempt)
	if err != nil {
		return AttemptView{}, err
	}

	return attemptView(ctx, attempt, course, lesson, exercises, locale)
}

func attemptView(ctx context.Context, attempt models.GuidedAttempt, course models.GuidedCourse, lesson *models.GuidedLesson, exercises []models.GuidedExercise, locale string) (AttemptView, error) {
	content, err := courseContent(ctx, course)
	if err != nil {
		return AttemptView{}, err
	}
	unit, err := model.Find[models.GuidedUnit](ctx, attempt.GuidedUnitID)
	if err != nil {
		return AttemptView{}, err
	}
	glossary := content.Glossary()

	fresh := map[string]bool{}
	view := AttemptView{
		ID:        attempt.ID,
		Kind:      attempt.Kind,
		Course:    course.In(locale),
		Unit:      AttemptUnit{ID: unit.ID, Title: unit.In(locale).Title},
		NewWords:  []guided.Gloss{},
		Exercises: []guided.View{},
		PassMark:  PassMark,
	}
	if lesson != nil {
		shown := lesson.In(locale)
		view.Lesson = &AttemptLesson{ID: lesson.ID, Title: shown.Title, Tip: shown.Tip}
		for _, text := range lesson.Words.V {
			if word, ok := glossary.Entry(text); ok {
				fresh[word.ID(course.Language)] = true
				view.NewWords = append(view.NewWords, guided.Gloss{Text: word.Text, Gloss: word.Gloss, New: true})
			}
		}
	}

	for i, e := range exercises {
		v := guided.NewView(content, glossary, fresh, e.Data.V, uint64(attempt.Seed)+uint64(i))
		v.ID = e.ID
		view.Exercises = append(view.Exercises, v)
	}

	return view, nil
}

// courseContent rebuilds the part of a course the engine needs: its languages
// and glossary.
func courseContent(ctx context.Context, course models.GuidedCourse) (guided.Course, error) {
	units, err := model.Query[models.GuidedUnit]().WhereEq("guided_course_id", course.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return guided.Course{}, err
	}

	content := guided.Course{ID: course.Slug, Language: course.Language, From: course.SourceLanguage, Title: course.Title}
	for _, unit := range units {
		content.Units = append(content.Units, guided.Unit{ID: unit.Slug, Words: unit.Words.V})
	}

	return content, nil
}

func attemptExercises(ctx context.Context, attempt models.GuidedAttempt) ([]models.GuidedExercise, error) {
	rows, err := model.Query[models.GuidedExercise]().WhereIn("id", attempt.ExerciseIDs.V).Get(ctx)
	if err != nil {
		return nil, err
	}

	byID := map[int64]models.GuidedExercise{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	var ordered []models.GuidedExercise
	for _, id := range attempt.ExerciseIDs.V {
		if row, ok := byID[id]; ok {
			ordered = append(ordered, row)
		}
	}

	return ordered, nil
}

// AnswerResult is the verdict on one answer. Retry says the exercise comes
// back at the end of the lesson.
type AnswerResult struct {
	guided.Result
	Retry bool `json:"retry"`
}

// AnswerExercise checks an answer on the server and records it.
func AnswerExercise(ctx context.Context, attempt models.GuidedAttempt, exerciseID int64, answer guided.Answer) (AnswerResult, error) {
	if attempt.FinishedAt != nil {
		return AnswerResult{}, ErrAttemptFinished
	}
	if !slices.Contains(attempt.ExerciseIDs.V, exerciseID) {
		return AnswerResult{}, ErrNotInAttempt
	}

	exercise, err := model.Find[models.GuidedExercise](ctx, exerciseID)
	if err != nil {
		return AnswerResult{}, err
	}
	course, err := model.Find[models.GuidedCourse](ctx, attempt.GuidedCourseID)
	if err != nil {
		return AnswerResult{}, err
	}
	content, err := courseContent(ctx, course)
	if err != nil {
		return AnswerResult{}, err
	}

	earlier, err := model.Query[models.GuidedAnswer]().WhereEq("guided_attempt_id", attempt.ID).WhereEq("guided_exercise_id", exerciseID).Count(ctx)
	if err != nil {
		return AnswerResult{}, err
	}

	result := guided.NewChecker(content).Check(exercise.Data.V, answer)
	given := answer.Text
	if exercise.Type == guided.Match {
		encoded, _ := json.Marshal(answer.Pairs)
		given = string(encoded)
	}
	if err := model.Create(ctx, &models.GuidedAnswer{
		GuidedAttemptID:  attempt.ID,
		GuidedExerciseID: exerciseID,
		Given:            given,
		Verdict:          result.Verdict,
		Retry:            earlier > 0,
	}); err != nil {
		return AnswerResult{}, err
	}

	return AnswerResult{
		Result: result,
		Retry:  attempt.Kind == models.LessonAttempt && result.Verdict == guided.Wrong && earlier == 0,
	}, nil
}

// GivenAnswer is a stored answer as the player reads it back. Retry says the
// answer was given in the retry round (a second answer to its exercise);
// ComesBack says this answer sent its exercise back for that second try, as
// the retry of the answer's result did.
type GivenAnswer struct {
	models.GuidedAnswer
	ComesBack bool `json:"comes_back"`
}

// GivenAnswers reads back an attempt's answers, in the order given.
func GivenAnswers(attempt models.GuidedAttempt, answers []models.GuidedAnswer) []GivenAnswer {
	out := make([]GivenAnswer, len(answers))
	for i, answer := range answers {
		out[i] = GivenAnswer{GuidedAnswer: answer, ComesBack: comesBack(attempt, answer)}
	}

	return out
}

// comesBack reports whether an answer sends its exercise back for a second
// try: a wrong first answer in a lesson. A unit test gives no second try.
func comesBack(attempt models.GuidedAttempt, answer models.GuidedAnswer) bool {
	return attempt.Kind == models.LessonAttempt && !answer.Retry && answer.Verdict == guided.Wrong
}

// DueAgain lists the exercises of a lesson waiting for their second try, in
// the attempt's order: those with one answer so far, and that one wrong. A
// unit test gives no second try.
func DueAgain(attempt models.GuidedAttempt, answers []models.GuidedAnswer) []int64 {
	due := []int64{}
	if attempt.Kind != models.LessonAttempt {
		return due
	}
	given := map[int64][]models.GuidedAnswer{}
	for _, answer := range answers {
		given[answer.GuidedExerciseID] = append(given[answer.GuidedExerciseID], answer)
	}
	for _, id := range attempt.ExerciseIDs.V {
		if list := given[id]; len(list) == 1 && comesBack(attempt, list[0]) {
			due = append(due, id)
		}
	}

	return due
}

// Completion is what finishing a lesson or test earned.
type Completion struct {
	AttemptID     int64              `json:"attempt_id"`
	UnitID        int64              `json:"unit_id"`
	Kind          models.AttemptKind `json:"kind"`
	Score         int64              `json:"score"`
	Total         int64              `json:"total"`
	Passed        bool               `json:"passed"`
	XP            int64              `json:"xp"`
	WordsAdded    int                `json:"words_added"`
	Mistakes      []MistakeView      `json:"mistakes"`
	UnitCompleted bool               `json:"unit_completed"`
	Next          *PathLesson        `json:"next"`
	CourseSlug    string             `json:"course_slug"`
	Stats         StudyStats         `json:"stats"`
}

// MistakeView is an exercise the learner first got wrong, with the answer.
type MistakeView struct {
	ExerciseID int64  `json:"exercise_id"`
	Type       string `json:"type"`
	Prompt     string `json:"prompt"`
	Given      string `json:"given"`
	Expected   string `json:"expected"`
}

// CompleteAttempt finishes a lesson or test once every exercise has an
// answer. A lesson's words join the user's vocabulary as learning words with
// their glosses, and the ones missed are due for review now. A passed test
// completes its unit and the ones before it, and their words become known.
// Finishing again returns what the first time earned.
//
// finishedAt is when the device finished it, for a lesson finished offline:
// its XP counts on that day when StudyDayAt allows. nil means now.
func CompleteAttempt(ctx context.Context, user *models.User, attempt models.GuidedAttempt, finishedAt *time.Time, locale string) (Completion, error) {
	course, err := model.Find[models.GuidedCourse](ctx, attempt.GuidedCourseID)
	if err != nil {
		return Completion{}, err
	}
	content, err := courseContent(ctx, course)
	if err != nil {
		return Completion{}, err
	}
	exercises, err := attemptExercises(ctx, attempt)
	if err != nil {
		return Completion{}, err
	}
	answers, err := model.Query[models.GuidedAnswer]().WhereEq("guided_attempt_id", attempt.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return Completion{}, err
	}

	first := map[int64]models.GuidedAnswer{}
	for _, answer := range answers {
		if _, ok := first[answer.GuidedExerciseID]; !ok {
			first[answer.GuidedExerciseID] = answer
		}
	}

	completion := Completion{AttemptID: attempt.ID, UnitID: attempt.GuidedUnitID, Kind: attempt.Kind, CourseSlug: course.Slug, Mistakes: []MistakeView{}}
	checker := guided.NewChecker(content)
	var missed []guided.Exercise
	for _, e := range exercises {
		answer, ok := first[e.ID]
		if !ok {
			if attempt.FinishedAt == nil {
				return Completion{}, ErrAttemptUnfinished
			}
			continue
		}
		if answer.Verdict == guided.Skipped {
			continue
		}
		completion.Total++
		if answer.Verdict.Accepted() {
			completion.Score++
			continue
		}
		missed = append(missed, e.Data.V)
		completion.Mistakes = append(completion.Mistakes, MistakeView{
			ExerciseID: e.ID, Type: e.Type, Prompt: promptOf(e.Data.V), Given: answer.Given,
			Expected: checker.Check(e.Data.V, guided.Answer{Skipped: true}).Expected,
		})
	}

	if attempt.FinishedAt != nil {
		completion.XP, completion.Passed = attempt.XP, attempt.Passed
		return finishCompletion(ctx, user, course, completion, locale)
	}

	switch attempt.Kind {
	case models.LessonAttempt:
		completion.Passed = true
		completion.XP = LessonXP
		if len(missed) == 0 {
			completion.XP += PerfectBonusXP
		}
	case models.TestAttempt:
		completion.Passed = completion.Total > 0 && float64(completion.Score) >= PassMark*float64(completion.Total)
		completion.XP = TestTriedXP
		if completion.Passed {
			completion.XP = TestPassedXP
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &attempt, db.Values{
			"finished_at": date.Now(ctx), "score": completion.Score, "xp": completion.XP, "passed": completion.Passed,
		}); err != nil {
			return err
		}
		if err := enroll(ctx, user, course); err != nil {
			return err
		}

		glossary := content.Glossary()
		switch {
		case attempt.Kind == models.LessonAttempt && attempt.GuidedLessonID != nil:
			lesson, err := model.Find[models.GuidedLesson](ctx, *attempt.GuidedLessonID)
			if err != nil {
				return err
			}
			if err := completeLesson(ctx, user, lesson.ID, completion.Score, false); err != nil {
				return err
			}
			completion.WordsAdded, err = AddCourseWords(ctx, user, course.Language, wordsOf(glossary, course.Language, lesson.Words.V), glossary, models.Learning)
			if err != nil {
				return err
			}
			if err := dueNow(ctx, user, course.Language, missedWords(content, glossary, missed)); err != nil {
				return err
			}
		case attempt.Kind == models.TestAttempt && completion.Passed:
			completion.WordsAdded, err = testOut(ctx, user, course, attempt.GuidedUnitID, glossary, completion.Score)
			if err != nil {
				return err
			}
		}

		day, err := StudyDayAt(ctx, user, finishedAt)
		if err != nil {
			return err
		}

		return AwardXPOn(ctx, user, completion.XP, 1, day)
	})
	if err != nil {
		return Completion{}, err
	}

	return finishCompletion(ctx, user, course, completion, locale)
}

func finishCompletion(ctx context.Context, user *models.User, course models.GuidedCourse, completion Completion, locale string) (Completion, error) {
	path, err := CoursePath(ctx, user, course, locale)
	if err != nil {
		return completion, err
	}
	completion.Next = path.Next
	for _, unit := range path.Units {
		if unit.ID == completion.UnitID && unit.State == Completed {
			completion.UnitCompleted = true
		}
	}

	fresh, err := model.Find[models.User](ctx, user.ID)
	if err != nil {
		return completion, err
	}
	completion.Stats, err = StudyStatsOf(ctx, &fresh)

	return completion, err
}

func enroll(ctx context.Context, user *models.User, course models.GuidedCourse) error {
	_, _, err := model.UpdateOrCreate[models.GuidedEnrollment](ctx,
		db.Values{"user_id": user.ID, "guided_course_id": course.ID},
		db.Values{"last_played_at": date.Now(ctx)},
	)

	return err
}

func completeLesson(ctx context.Context, user *models.User, lessonID, score int64, testedOut bool) error {
	existing, err := model.Query[models.GuidedLessonCompletion]().WhereEq("user_id", user.ID).WhereEq("guided_lesson_id", lessonID).First(ctx)
	if db.IsNotFound(err) {
		return model.Create(ctx, &models.GuidedLessonCompletion{UserID: user.ID, GuidedLessonID: lessonID, TestedOut: testedOut, Times: 1, BestScore: score})
	}
	if err != nil {
		return err
	}
	if testedOut {
		return nil
	}

	return model.Update(ctx, &existing, db.Values{"times": existing.Times + 1, "best_score": max(existing.BestScore, score), "tested_out": false})
}

// testOut completes every lesson up to the end of the unit that isn't done
// yet, and records their words as known.
func testOut(ctx context.Context, user *models.User, course models.GuidedCourse, unitID int64, glossary guided.Lexicon, score int64) (int, error) {
	unit, err := model.Find[models.GuidedUnit](ctx, unitID)
	if err != nil {
		return 0, err
	}
	lessons, err := db.Select[models.GuidedLesson](ctx, `
		select l.* from guided_lessons l
		join guided_units u on u.id = l.guided_unit_id
		where l.guided_course_id = ? and u.position <= ?
			and not exists (select 1 from guided_lesson_completions lc where lc.guided_lesson_id = l.id and lc.user_id = ?)
		order by u.position, l.position`,
		course.ID, unit.Position, user.ID)
	if err != nil {
		return 0, err
	}

	added := 0
	for _, lesson := range lessons {
		if err := completeLesson(ctx, user, lesson.ID, score, true); err != nil {
			return added, err
		}
		n, err := AddCourseWords(ctx, user, course.Language, wordsOf(glossary, course.Language, lesson.Words.V), glossary, models.Known)
		if err != nil {
			return added, err
		}
		added += n
	}

	return added, nil
}

func wordsOf(glossary guided.Lexicon, language string, texts []string) []guided.Word {
	var words []guided.Word
	for _, text := range texts {
		if word, ok := glossary.Entry(text); ok {
			words = append(words, word)
		}
	}

	return words
}

// AddCourseWords puts a course's words into the user's vocabulary, with their
// gloss as the meaning and linked to their lemma, so the reader and reviews
// know them. Words the user already has keep their status, and get the gloss
// if they had no meaning. It returns how many words were new.
func AddCourseWords(ctx context.Context, user *models.User, language string, words []guided.Word, glossary guided.Lexicon, status models.TermStatus) (int, error) {
	added := 0
	for _, word := range words {
		var lemmaID *int64
		if word.Lemma != "" {
			lemma, _ := glossary.Entry(word.Lemma)
			if lemma.Text == "" {
				lemma = guided.Word{Text: word.Lemma}
			}
			lemmaTerm, _, err := courseTerm(ctx, user, language, lemma, status)
			if err != nil {
				return added, err
			}
			lemmaID = &lemmaTerm.ID
		}

		term, created, err := courseTerm(ctx, user, language, word, status)
		if err != nil {
			return added, err
		}
		if created {
			added++
		}
		if lemmaID != nil && term.LemmaID == nil && term.ID != *lemmaID {
			if err := model.Update(ctx, &term, db.Values{"lemma_id": *lemmaID}); err != nil {
				return added, err
			}
		}
	}

	return added, nil
}

func courseTerm(ctx context.Context, user *models.User, language string, word guided.Word, status models.TermStatus) (models.Term, bool, error) {
	text := reading.Normalize(word.Text)
	values := db.Values{"status": status, "meaning": nilIfBlank(word.Gloss)}
	now := date.Now(ctx)
	if status == models.Known {
		values["known_at"] = now
	} else {
		values["due_at"] = now
	}

	term, created, err := model.FirstOrCreate[models.Term](ctx,
		db.Values{"user_id": user.ID, "language": language, "text": text}, values)
	if err != nil || created {
		return term, created, err
	}
	if term.Meaning == nil && word.Gloss != "" {
		err = model.Update(ctx, &term, db.Values{"meaning": word.Gloss})
	}

	return term, false, err
}

// missedWords lists the glossary words in the exercises the learner got
// wrong, so their reviews come up soon.
func missedWords(course guided.Course, glossary guided.Lexicon, missed []guided.Exercise) []string {
	var texts []string
	for _, e := range missed {
		for _, text := range targetTexts(course, e) {
			for _, token := range guided.Tokens(text, course.Language) {
				if len(glossary.Find(token.Cased, token.Initial)) > 0 && !slices.Contains(texts, token.Word) {
					texts = append(texts, token.Word)
				}
			}
		}
	}

	return texts
}

func targetTexts(course guided.Course, e guided.Exercise) []string {
	inTarget := e.PromptLanguage(course) == course.Language
	switch e.Type {
	case guided.Choose:
		if inTarget {
			return []string{e.Prompt}
		}
		return []string{e.Answer}
	case guided.Translate, guided.Build:
		if inTarget {
			return []string{e.Prompt}
		}
		return e.Accepted()[:1]
	case guided.Match:
		var left []string
		for _, pair := range e.Pairs {
			left = append(left, pair[0])
		}
		return left
	case guided.Gap:
		return []string{strings.Replace(e.Text, guided.GapMarker, guided.Display(e.Answers[0]), 1)}
	}

	return []string{e.Text}
}

// dueNow brings the user's learning words among texts up for review now.
func dueNow(ctx context.Context, user *models.User, language string, texts []string) error {
	if len(texts) == 0 {
		return nil
	}
	keys := make([]string, len(texts))
	for i, text := range texts {
		keys[i] = reading.Normalize(text)
	}

	_, err := model.Query[models.Term]().
		WhereEq("user_id", user.ID).
		WhereEq("language", language).
		WhereEq("status", models.Learning).
		WhereIn("text", keys).
		Update(ctx, db.Values{"due_at": date.Now(ctx)})

	return err
}

func promptOf(e guided.Exercise) string {
	switch e.Type {
	case guided.Choose, guided.Translate, guided.Build:
		return e.Prompt
	case guided.Gap:
		return e.Text
	case guided.Listen, guided.Speak:
		return e.Text
	}

	return ""
}

func lessonState(path Path, lessonID int64) string {
	for _, unit := range path.Units {
		for _, lesson := range unit.Lessons {
			if lesson.ID == lessonID {
				return lesson.State
			}
		}
	}

	return Locked
}

// OpenReading puts a finished unit's reading in the user's library, in a book
// named after the course, and returns its lesson. Opening it again returns
// the same lesson, unless the user deleted it.
func OpenReading(ctx context.Context, user *models.User, unit models.GuidedUnit, locale string) (models.Lesson, error) {
	course, err := model.Find[models.GuidedCourse](ctx, unit.GuidedCourseID)
	if err != nil {
		return models.Lesson{}, err
	}
	path, err := CoursePath(ctx, user, course, locale)
	if err != nil {
		return models.Lesson{}, err
	}
	for _, u := range path.Units {
		if u.ID == unit.ID && u.State != Completed {
			return models.Lesson{}, ErrReadingLocked
		}
		if u.ID == unit.ID && u.ReadingLessonID != nil {
			lesson, err := model.Find[models.Lesson](ctx, *u.ReadingLessonID)
			if err == nil {
				return lesson, nil
			}
			if !db.IsNotFound(err) {
				return lesson, err
			}
		}
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Lesson, error) {
		if err := enroll(ctx, user, course); err != nil {
			return models.Lesson{}, err
		}
		enrollment, err := model.Query[models.GuidedEnrollment]().WhereEq("user_id", user.ID).WhereEq("guided_course_id", course.ID).First(ctx)
		if err != nil {
			return models.Lesson{}, err
		}

		var book models.Course
		if enrollment.CourseID != nil {
			book, err = model.Find[models.Course](ctx, *enrollment.CourseID)
			if err != nil && !db.IsNotFound(err) {
				return models.Lesson{}, err
			}
		}
		if book.ID == 0 {
			book = models.Course{UserID: user.ID, Language: course.Language, Title: course.In(locale).Title}
			if err := model.Create(ctx, &book); err != nil {
				return models.Lesson{}, err
			}
			if err := model.Update(ctx, &enrollment, db.Values{"course_id": book.ID}); err != nil {
				return models.Lesson{}, err
			}
		}

		lesson := models.Lesson{
			UserID:   user.ID,
			CourseID: &book.ID,
			Position: unit.Position,
			Language: course.Language,
			Title:    unit.ReadingTitle,
			Kind:     models.TextLesson,
		}
		if err := CreateLesson(ctx, &lesson, reading.Paragraphs(unit.ReadingText)); err != nil {
			return lesson, err
		}

		_, err = model.Query[models.GuidedReading]().WhereEq("user_id", user.ID).WhereEq("guided_unit_id", unit.ID).Delete(ctx)
		if err != nil {
			return lesson, err
		}

		return lesson, model.Create(ctx, &models.GuidedReading{UserID: user.ID, GuidedUnitID: unit.ID, LessonID: lesson.ID})
	})
}

func ids[T any](items []T, id func(T) int64) []int64 {
	out := make([]int64, len(items))
	for i, item := range items {
		out[i] = id(item)
	}

	return out
}

func nilIfBlank(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}

	return &s
}

func nonNil(words []string) []string {
	if words == nil {
		return []string{}
	}

	return words
}

// CourseProgress is where the user is in a course, for the dashboard.
type CourseProgress struct {
	Slug      string      `json:"slug"`
	Title     string      `json:"title"`
	Language  string      `json:"language"`
	Lessons   int         `json:"lessons_count"`
	Completed int         `json:"completed_count"`
	Next      *PathLesson `json:"next"`
}

// ContinueCourse is the course in the user's study language they played
// last, or nil when they haven't started one.
func ContinueCourse(ctx context.Context, user *models.User, locale string) (*CourseProgress, error) {
	courses, err := db.Select[models.GuidedCourse](ctx, `
		select c.* from guided_courses c
		join guided_enrollments e on e.guided_course_id = c.id
		where e.user_id = ? and c.language = ?
		order by e.last_played_at desc nulls last, e.id desc
		limit 1`,
		user.ID, user.Language())
	if err != nil || len(courses) == 0 {
		return nil, err
	}

	path, err := CoursePath(ctx, user, courses[0], locale)
	if err != nil {
		return nil, err
	}
	progress := &CourseProgress{Slug: courses[0].Slug, Title: path.Course.Title, Language: courses[0].Language, Next: path.Next}
	for _, unit := range path.Units {
		for _, lesson := range unit.Lessons {
			progress.Lessons++
			if lesson.State == Completed {
				progress.Completed++
			}
		}
	}

	return progress, nil
}
