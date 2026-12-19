package com.openlingq.app.data

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// Guided courses, as web/api/openapi.yaml describes them under /guided.

/** The streak, today's XP against the daily goal, and the last seven days. */
@Serializable
data class StudyStats(
    val streak: Int = 0,
    val longest: Int = 0,
    val freezes: Int = 0,
    val studiedToday: Boolean = false,
    val todayXp: Int = 0,
    val dailyGoal: Int = 20,
    val goalMet: Boolean = false,
    val totalXp: Int = 0,
    val week: List<StudyDay> = emptyList(),
)

@Serializable
data class StudyDay(val day: String, val xp: Int = 0, val frozen: Boolean = false, val goalMet: Boolean = false)

@Serializable
data class GuidedCourse(
    val id: Long,
    val slug: String,
    val language: String,
    val sourceLanguage: String = "en",
    val title: String,
    val description: String = "",
    val cefr: String = "",
)

/** A course in the catalogue, with how far the learner is. */
@Serializable
data class CourseSummary(
    val id: Long,
    val slug: String,
    val language: String,
    val sourceLanguage: String = "en",
    val title: String,
    val description: String = "",
    val cefr: String = "",
    val unitsCount: Int = 0,
    val lessonsCount: Int = 0,
    val completedCount: Int = 0,
    val enrolled: Boolean = false,
) {
    val started get() = completedCount > 0 || enrolled
}

/** GET /guided. */
@Serializable
data class Catalogue(
    val courses: List<CourseSummary> = emptyList(),
    val stats: StudyStats = StudyStats(),
    val goals: List<Int> = listOf(10, 20, 30, 50),
)

/** The course played last in the study language, on the dashboard. */
@Serializable
data class CourseProgress(
    val slug: String,
    val title: String,
    val language: String,
    val lessonsCount: Int = 0,
    val completedCount: Int = 0,
    val next: PathLesson? = null,
)

@Serializable
enum class PathState {
    @SerialName("locked") Locked,
    @SerialName("available") Available,
    @SerialName("completed") Completed,
}

@Serializable
data class PathLesson(
    val id: Long,
    val slug: String = "",
    val title: String,
    val position: Int = 0,
    val state: PathState = PathState.Locked,
    val testedOut: Boolean = false,
    val times: Int = 0,
    val exercisesCount: Int = 0,
)

@Serializable
data class PathUnit(
    val id: Long,
    val slug: String = "",
    val position: Int = 0,
    val title: String,
    val description: String = "",
    val cefr: String = "",
    /** The section of the path the unit is in: its level, or the first of a range (A1 for A1–A2). */
    val level: String = "",
    /** The section's name in the interface language (Beginner, or the course's own). */
    val levelTitle: String = "",
    val state: PathState = PathState.Locked,
    val wordsCount: Int = 0,
    val lessons: List<PathLesson> = emptyList(),
    val readingTitle: String = "",
    val readingLessonId: Long? = null,
) {
    val completed get() = state == PathState.Completed
}

/** GET /guided/courses/{slug}. */
@Serializable
data class CoursePath(
    val course: GuidedCourse,
    val units: List<PathUnit> = emptyList(),
    val next: PathLesson? = null,
    val enrolled: Boolean = false,
    val stats: StudyStats = StudyStats(),
) {
    val lessons get() = units.flatMap { it.lessons }
    val done get() = lessons.count { it.state == PathState.Completed }
    /** The units grouped into the path's level sections, in order. */
    val sections get() = pathSections(units)
}

/** Consecutive units of a path at the same level, shown under one header. */
data class PathSection(val level: String, val title: String, val units: List<PathUnit>) {
    val lessons get() = units.flatMap { it.lessons }
    val done get() = lessons.count { it.state == PathState.Completed }
    /** Every lesson done: the section starts folded. */
    val finished get() = lessons.isNotEmpty() && done == lessons.size
}

fun pathSections(units: List<PathUnit>): List<PathSection> {
    val sections = mutableListOf<PathSection>()
    for (unit in units) {
        val last = sections.lastOrNull()
        if (last != null && last.level == unit.level) {
            sections[sections.lastIndex] = last.copy(units = last.units + unit)
        } else {
            sections += PathSection(unit.level, unit.levelTitle, listOf(unit))
        }
    }
    return sections
}

/** A word of an exercise with its meaning; [new] marks the words this lesson teaches. */
@Serializable
data class Gloss(val text: String, val gloss: String, val new: Boolean = false)

@Serializable
enum class ExerciseType {
    @SerialName("choose") Choose,
    @SerialName("translate") Translate,
    @SerialName("build") Build,
    @SerialName("match") Match,
    @SerialName("gap") Gap,
    @SerialName("listen") Listen,
    @SerialName("speak") Speak,
}

/** An exercise as the player shows it, never with its answer. */
@Serializable
data class Exercise(
    val id: Long,
    val key: String = "",
    val type: ExerciseType,
    val prompt: String = "",
    val promptLanguage: String,
    val answerLanguage: String,
    val choices: List<String>? = null,
    val tiles: List<String>? = null,
    val pairs: List<List<String>>? = null,
    val text: String = "",
    val translation: String = "",
    /** For listen: pick the sentence from [choices], or type it. */
    val mode: String = "",
    val words: List<Gloss>? = null,
) {
    val skippable get() = type == ExerciseType.Listen || type == ExerciseType.Speak
    val picks get() = mode == "pick"
}

@Serializable
data class AttemptUnit(val id: Long = 0, val title: String = "")

@Serializable
data class AttemptLesson(val id: Long = 0, val title: String = "", val tip: String? = null)

@Serializable
enum class AttemptKind {
    @SerialName("lesson") Lesson,
    @SerialName("test") Test,
}

/** A lesson or a unit test being played. */
@Serializable
data class Attempt(
    val id: Long,
    val kind: AttemptKind = AttemptKind.Lesson,
    val course: GuidedCourse,
    val unit: AttemptUnit = AttemptUnit(),
    val lesson: AttemptLesson? = null,
    val newWords: List<Gloss>? = null,
    val exercises: List<Exercise> = emptyList(),
    val passMark: Double = 0.8,
)

@Serializable
enum class Verdict {
    @SerialName("correct") Correct,
    @SerialName("near_miss") NearMiss,
    @SerialName("wrong") Wrong,
    @SerialName("skipped") Skipped,
    ;

    val right get() = this == Correct || this == NearMiss
}

/** An answer already given in an attempt, to carry on after a restart. */
@Serializable
data class GivenAnswer(
    val id: Long = 0,
    val exerciseId: Long,
    val given: String = "",
    val verdict: Verdict = Verdict.Wrong,
    /** Given in the retry round: the exercise's second answer. */
    val retry: Boolean = false,
    /** This answer sent its exercise back for a second try (left out by older servers). */
    val comesBack: Boolean = false,
)

/** GET /guided/attempts/{id}. */
@Serializable
data class AttemptProgress(
    val attempt: Attempt,
    val answers: List<GivenAnswer> = emptyList(),
    /** The exercises waiting for their second try, in the attempt's order; null from older servers. */
    val dueAgain: List<Long>? = null,
    val finished: Boolean = false,
)

/** POST /guided/attempts: [lessonId] to play a lesson, [unitId] to take the unit test. */
@Serializable
data class StartAttempt(val lessonId: Long? = null, val unitId: Long? = null)

/** An answer to send: the text, choice or tiles; for match the [pairs] and [mistakes]; or [skipped]. */
@Serializable
data class GuidedAnswer(
    val exerciseId: Long,
    val answer: String? = null,
    val pairs: List<List<String>>? = null,
    val mistakes: Int? = null,
    val skipped: Boolean? = null,
)

@Serializable
data class AnswerResult(
    val verdict: Verdict,
    /** The answer as the course writes it; empty for match. */
    val expected: String = "",
    /** typo, accent, spelling, speech or match; empty without a note. New ones may come: see [com.openlingq.app.ui.guided.noteOf]. */
    val note: String = "",
    /** Wrong on the first try in a lesson: it comes back at the end. */
    val retry: Boolean = false,
)

/** POST /guided/attempts/{id}/completion: the learner's day, and when the lesson was finished (RFC 3339 with an offset). */
@Serializable
data class CompletionBody(val timeZone: String, val finishedAt: String? = null)

@Serializable
data class Mistake(
    val exerciseId: Long = 0,
    val type: String = "",
    val prompt: String = "",
    val given: String = "",
    val expected: String = "",
)

/** POST /guided/attempts/{id}/completion. */
@Serializable
data class AttemptResult(
    val attemptId: Long,
    val unitId: Long = 0,
    val kind: AttemptKind = AttemptKind.Lesson,
    val score: Int = 0,
    val total: Int = 0,
    val passed: Boolean = false,
    val xp: Int = 0,
    val wordsAdded: Int = 0,
    val mistakes: List<Mistake>? = null,
    val unitCompleted: Boolean = false,
    val next: PathLesson? = null,
    val courseSlug: String = "",
    val stats: StudyStats = StudyStats(),
)

@Serializable
data class DailyGoal(val dailyGoal: Int, val timeZone: String? = null)
