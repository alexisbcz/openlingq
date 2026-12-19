package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/guided"
	"app/i18n"
)

// GuidedCourse is a course imported from resources/courses: a path of units
// for beginners, taught from another language.
type GuidedCourse struct {
	ID             int64  `json:"id"`
	Slug           string `json:"slug"`
	Language       string `json:"language"`
	SourceLanguage string `json:"source_language"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	CEFR           string `json:"cefr" db:"cefr"`
	ContentHash    string `json:"-"`
	// Translations hold the title and description in the other interface
	// languages; In picks one.
	Translations db.JSON[guided.Texts] `json:"-"`
	CreatedAt    time.Time             `json:"-"`
	UpdatedAt    time.Time             `json:"-"`

	Units []GuidedUnit `json:"units,omitzero" model:"has_many"`
}

type GuidedUnit struct {
	ID             int64                  `json:"id"`
	GuidedCourseID int64                  `json:"-"`
	Slug           string                 `json:"slug"`
	Position       int64                  `json:"position"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	CEFR           string                 `json:"cefr" db:"cefr"`
	Words          db.JSON[[]guided.Word] `json:"-"`
	ReadingTitle   string                 `json:"reading_title"`
	ReadingText    string                 `json:"-"`
	Translations   db.JSON[guided.Texts]  `json:"-"`
	CreatedAt      time.Time              `json:"-"`
	UpdatedAt      time.Time              `json:"-"`

	Lessons []GuidedLesson `json:"lessons,omitzero" model:"has_many"`
}

type GuidedLesson struct {
	ID             int64                 `json:"id"`
	GuidedCourseID int64                 `json:"-"`
	GuidedUnitID   int64                 `json:"unit_id"`
	Slug           string                `json:"slug"`
	Position       int64                 `json:"position"`
	Title          string                `json:"title"`
	Tip            *string               `json:"tip"`
	Words          db.JSON[[]string]     `json:"-"`
	Translations   db.JSON[guided.Texts] `json:"-"`
	CreatedAt      time.Time             `json:"-"`
	UpdatedAt      time.Time             `json:"-"`
	Exercises      []GuidedExercise      `json:"-" model:"has_many"`
	ExercisesCount *int                  `json:"exercises_count,omitzero" model:"count"`
}

type GuidedExercise struct {
	ID             int64                    `json:"id"`
	GuidedCourseID int64                    `json:"-"`
	GuidedUnitID   int64                    `json:"-"`
	GuidedLessonID *int64                   `json:"-"`
	Slug           string                   `json:"slug"`
	Position       int64                    `json:"position"`
	Type           string                   `json:"type"`
	Data           db.JSON[guided.Exercise] `json:"-"`
	CreatedAt      time.Time                `json:"-"`
	UpdatedAt      time.Time                `json:"-"`
}

// In is the course with its title and description in an interface language,
// as written where it has no translation into it.
func (c GuidedCourse) In(locale string) GuidedCourse {
	if text, ok := c.Translations.V[locale]; ok {
		c.Title = translated(text.Title, c.Title)
		c.Description = translated(text.Description, c.Description)
	}

	return c
}

// LevelTitle is the name of one of the course's levels in an interface
// language: the course's own name for it, else the level's usual one
// (Beginner for A1). It is "" for no level.
func (c GuidedCourse) LevelTitle(level, locale string) string {
	if level == "" {
		return ""
	}
	if name := c.Translations.V[locale].Levels[level]; name != "" {
		return name
	}

	return i18n.For(i18n.Locale(locale)).GuidedLevel(level)
}

// In is the unit with its title and description in an interface language.
func (u GuidedUnit) In(locale string) GuidedUnit {
	if text, ok := u.Translations.V[locale]; ok {
		u.Title = translated(text.Title, u.Title)
		u.Description = translated(text.Description, u.Description)
	}

	return u
}

// In is the lesson with its title and tip in an interface language.
func (l GuidedLesson) In(locale string) GuidedLesson {
	if text, ok := l.Translations.V[locale]; ok {
		l.Title = translated(text.Title, l.Title)
		if l.Tip != nil && text.Tip != "" {
			l.Tip = &text.Tip
		}
	}

	return l
}

func translated(text, original string) string {
	if text != "" {
		return text
	}

	return original
}

// GuidedEnrollment records that a user started a course.
type GuidedEnrollment struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"-"`
	GuidedCourseID int64      `json:"course_id"`
	CourseID       *int64     `json:"-"`
	LastPlayedAt   *time.Time `json:"last_played_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"-"`
}

// GuidedLessonCompletion is a lesson a user finished, or skipped by passing
// its unit's test.
type GuidedLessonCompletion struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"-"`
	GuidedLessonID int64     `json:"lesson_id"`
	TestedOut      bool      `json:"tested_out" db:",default"`
	Times          int64     `json:"times" db:",default"`
	BestScore      int64     `json:"best_score" db:",default"`
	CreatedAt      time.Time `json:"completed_at"`
	UpdatedAt      time.Time `json:"-"`
}

// GuidedReading links a unit's graded reading to the lesson it became in the
// user's library.
type GuidedReading struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"-"`
	GuidedUnitID int64     `json:"unit_id"`
	LessonID     int64     `json:"lesson_id"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

type AttemptKind string

const (
	LessonAttempt AttemptKind = "lesson"
	TestAttempt   AttemptKind = "test"
)

// GuidedAttempt is one play of a lesson or a unit test, with the exercises it
// asks in order.
type GuidedAttempt struct {
	ID             int64            `json:"id"`
	UserID         int64            `json:"-"`
	GuidedCourseID int64            `json:"-"`
	GuidedUnitID   int64            `json:"unit_id"`
	GuidedLessonID *int64           `json:"lesson_id"`
	Kind           AttemptKind      `json:"kind"`
	ExerciseIDs    db.JSON[[]int64] `json:"-" db:"exercise_ids"`
	Seed           int64            `json:"-"`
	Score          int64            `json:"score" db:",default"`
	XP             int64            `json:"xp" db:"xp,default"`
	Passed         bool             `json:"passed" db:",default"`
	FinishedAt     *time.Time       `json:"finished_at"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"-"`
}

type GuidedAnswer struct {
	ID               int64          `json:"id"`
	GuidedAttemptID  int64          `json:"-"`
	GuidedExerciseID int64          `json:"exercise_id"`
	Given            string         `json:"given"`
	Verdict          guided.Verdict `json:"verdict"`
	Retry            bool           `json:"retry" db:",default"`
	CreatedAt        time.Time      `json:"-"`
	UpdatedAt        time.Time      `json:"-"`
}

// StudyDay is a day the user studied, in their time zone: the XP they earned,
// or a streak freeze that kept their streak over a missed day.
type StudyDay struct {
	ID        int64     `json:"-"`
	UserID    int64     `json:"-"`
	Day       date.Date `json:"day"`
	XP        int64     `json:"xp" db:"xp,default"`
	Lessons   int64     `json:"lessons" db:",default"`
	Frozen    bool      `json:"frozen" db:",default"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
