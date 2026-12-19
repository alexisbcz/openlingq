package com.openlingq.app

import com.openlingq.app.data.AnswerResult
import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.AttemptKind
import com.openlingq.app.data.AttemptProgress
import com.openlingq.app.data.AttemptResult
import com.openlingq.app.data.Catalogue
import com.openlingq.app.data.CompletionBody
import com.openlingq.app.data.CoursePath
import com.openlingq.app.data.Dashboard
import com.openlingq.app.data.DailyGoal
import com.openlingq.app.data.ExerciseType
import com.openlingq.app.data.GuidedAnswer
import com.openlingq.app.data.GuidedRepository
import com.openlingq.app.data.Instance
import com.openlingq.app.data.PathState
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.data.Verdict
import com.openlingq.app.ui.guided.remainingTurns
import java.time.OffsetDateTime
import java.time.ZoneOffset
import kotlinx.serialization.builtins.ListSerializer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Decodes guided course payloads recorded from a real server, and encodes what the app sends. */
class GuidedJsonTest {
    private fun fixture(name: String) = javaClass.getResource("/fixtures/$name")!!.readText()

    @Test
    fun catalogue() {
        val catalogue = ApiJson.decodeFromString(Catalogue.serializer(), fixture("guided.json"))
        assertTrue(catalogue.courses.isNotEmpty())
        val spanish = catalogue.courses.first { it.slug == "es-en" }
        assertEquals("es", spanish.language)
        assertEquals("en", spanish.sourceLanguage)
        assertTrue(spanish.lessonsCount > 0)
        assertEquals(listOf(10, 20, 30, 50), catalogue.goals)
        assertEquals(7, catalogue.stats.week.size)
    }

    @Test
    fun path() {
        val path = ApiJson.decodeFromString(CoursePath.serializer(), fixture("guided-path.json"))
        assertEquals("es-en", path.course.slug)
        assertTrue(path.units.isNotEmpty())
        val first = path.units.first()
        assertEquals(1, first.position)
        assertTrue(first.lessons.any { it.state == PathState.Completed })
        assertTrue(first.lessons.any { it.state == PathState.Locked })
        assertEquals(path.next?.id, first.lessons.first { it.state == PathState.Available }.id)
        assertTrue(first.readingTitle.isNotBlank())
        assertEquals("A1", first.level)
        assertEquals("Beginner", first.levelTitle)
        assertEquals(listOf("A1"), path.sections.map { it.level })
        assertEquals(path.units.size, path.sections.single().units.size)
    }

    @Test
    fun attemptWithEveryKindOfExercise() {
        val attempt = ApiJson.decodeFromString(Attempt.serializer(), fixture("guided-attempt.json"))
        assertEquals(AttemptKind.Lesson, attempt.kind)
        assertNotNull(attempt.lesson?.tip)
        assertTrue(attempt.newWords!!.any { it.new })
        val types = attempt.exercises.map { it.type }.toSet()
        assertTrue(types.containsAll(listOf(ExerciseType.Choose, ExerciseType.Translate, ExerciseType.Build, ExerciseType.Match, ExerciseType.Gap, ExerciseType.Listen, ExerciseType.Speak)))
        val match = attempt.exercises.first { it.type == ExerciseType.Match }
        assertTrue(match.pairs!!.all { it.size == 2 })
        val listen = attempt.exercises.first { it.type == ExerciseType.Listen }
        assertTrue(listen.text.isNotBlank())
        val gap = attempt.exercises.first { it.type == ExerciseType.Gap }
        assertTrue("___" in gap.text)
        assertEquals(0.8, attempt.passMark, 0.0001)
    }

    @Test
    fun answersAndProgress() {
        val answers = ApiJson.decodeFromString(ListSerializer(AnswerResult.serializer()), fixture("guided-answers.json"))
        assertEquals(setOf(Verdict.Correct, Verdict.NearMiss, Verdict.Wrong, Verdict.Skipped), answers.map { it.verdict }.toSet())
        assertTrue(answers.filter { it.verdict == Verdict.Wrong }.all { it.retry })
        val progress = ApiJson.decodeFromString(AttemptProgress.serializer(), fixture("guided-progress.json"))
        assertFalse(progress.finished)
        assertTrue(progress.answers.isNotEmpty())
        // Recorded before due_again and comes_back: the app derives the retry round itself.
        assertNull(progress.dueAgain)
        assertTrue(progress.answers.none { it.comesBack })
    }

    @Test
    fun progressWithWhatIsDueAgain() {
        val progress = ApiJson.decodeFromString(AttemptProgress.serializer(), fixture("guided-progress-due-again.json"))
        val ids = progress.attempt.exercises.map { it.id }
        // The first exercise was missed twice, the next two once each and wait for their second try.
        assertEquals(ids.subList(1, 3), progress.dueAgain)
        assertEquals(listOf(true, false, true, true), progress.answers.map { it.comesBack })
        assertEquals(listOf(false, true, false, false), progress.answers.map { it.retry })
        val turns = remainingTurns(progress)
        assertEquals(ids.drop(3) + ids.subList(1, 3), turns.queue.map { it.id })
        assertEquals(3, turns.done)
        assertEquals(ids.size - 3, turns.retryFrom)
    }

    @Test
    fun aSpellingNote() {
        val result = ApiJson.decodeFromString(
            AnswerResult.serializer(),
            """{"verdict":"near_miss","expected":"un po'","note":"spelling","retry":false}""",
        )
        assertEquals(Verdict.NearMiss, result.verdict)
        assertEquals("spelling", result.note)
    }

    @Test
    fun completion() {
        val result = ApiJson.decodeFromString(AttemptResult.serializer(), fixture("guided-completion.json"))
        assertEquals(AttemptKind.Lesson, result.kind)
        assertTrue(result.total > 0 && result.score <= result.total)
        assertTrue(result.xp >= 10)
        assertTrue(result.mistakes!!.isNotEmpty())
        assertNotNull(result.next)
        assertEquals("es-en", result.courseSlug)
    }

    @Test
    fun dashboardWithTheStreakAndTheCourse() {
        val dashboard = ApiJson.decodeFromString(Dashboard.serializer(), fixture("dashboard-guided.json"))
        val study = dashboard.study!!
        assertTrue(study.totalXp > 0)
        assertEquals("es-en", dashboard.guided?.slug)
        // Recorded before guided courses: both are simply absent.
        val older = ApiJson.decodeFromString(Dashboard.serializer(), fixture("dashboard.json"))
        assertNull(older.study)
        assertNull(older.guided)
    }

    @Test
    fun instanceOffersPhonon() {
        val instance = ApiJson.decodeFromString(Instance.serializer(), fixture("instance-speech.json"))
        val english = instance.speech.phonon.first { it.language == "en" }
        assertEquals(24_000, english.sampleRate)
        assertTrue(english.files.weightsQ8.endsWith("model.q8.gguf"))
        assertTrue(english.voice.url.endsWith(".safetensors"))
        assertTrue(english.voice.name.isNotBlank())
        assertTrue(ApiJson.decodeFromString(Instance.serializer(), fixture("instance.json")).speech.phonon.isEmpty())
    }

    @Test
    fun requestsLeaveOutWhatIsntSent() {
        assertEquals("""{"lesson_id":3}""", ApiJson.encodeToString(StartAttempt.serializer(), StartAttempt(lessonId = 3)))
        assertEquals("""{"unit_id":2}""", ApiJson.encodeToString(StartAttempt.serializer(), StartAttempt(unitId = 2)))
        assertEquals(
            """{"exercise_id":4,"answer":"Hola"}""",
            ApiJson.encodeToString(GuidedAnswer.serializer(), GuidedAnswer(exerciseId = 4, answer = "Hola")),
        )
        assertEquals(
            """{"exercise_id":5,"pairs":[["hola","hello"]],"mistakes":1}""",
            ApiJson.encodeToString(GuidedAnswer.serializer(), GuidedAnswer(exerciseId = 5, pairs = listOf(listOf("hola", "hello")), mistakes = 1)),
        )
        assertEquals("""{"exercise_id":6,"skipped":true}""", ApiJson.encodeToString(GuidedAnswer.serializer(), GuidedAnswer(exerciseId = 6, skipped = true)))
        assertEquals(
            """{"daily_goal":30,"time_zone":"Europe/Madrid"}""",
            ApiJson.encodeToString(DailyGoal.serializer(), DailyGoal(30, "Europe/Madrid")),
        )
        assertEquals(
            """{"time_zone":"Europe/Madrid","finished_at":"2026-12-17T23:40:00+01:00"}""",
            ApiJson.encodeToString(
                CompletionBody.serializer(),
                GuidedRepository.completionBody(OffsetDateTime.of(2026, 12, 17, 23, 40, 0, 123_000_000, ZoneOffset.ofHours(1)), "Europe/Madrid"),
            ),
        )
        assertEquals("2026-12-18T04:05:06Z", GuidedRepository.rfc3339(OffsetDateTime.of(2026, 12, 18, 4, 5, 6, 0, ZoneOffset.UTC)))
        assertEquals("2026-12-18T04:05:06-03:30", GuidedRepository.rfc3339(OffsetDateTime.of(2026, 12, 18, 4, 5, 6, 0, ZoneOffset.ofHoursMinutes(-3, -30))))
    }
}
