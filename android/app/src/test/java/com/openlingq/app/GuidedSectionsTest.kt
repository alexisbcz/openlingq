package com.openlingq.app

import com.openlingq.app.data.PathLesson
import com.openlingq.app.data.PathState
import com.openlingq.app.data.PathUnit
import com.openlingq.app.data.pathSections
import com.openlingq.app.ui.guided.taughtFrom
import org.junit.Assert.assertEquals
import org.junit.Test

/** The course path's level sections, and the language a course is taught from. */
class GuidedSectionsTest {
    private fun unit(id: Long, cefr: String, level: String, done: Boolean) = PathUnit(
        id = id,
        position = id.toInt(),
        title = "Unit $id",
        cefr = cefr,
        level = level,
        levelTitle = if (level.isEmpty()) "" else "Level $level",
        state = if (done) PathState.Completed else PathState.Available,
        lessons = listOf(
            PathLesson(id = id, title = "Lesson $id", position = 1, state = if (done) PathState.Completed else PathState.Available),
        ),
    )

    @Test
    fun groupsConsecutiveUnitsByLevel() {
        val sections = pathSections(
            listOf(
                unit(1, "A1", "A1", done = true),
                unit(2, "A1–A2", "A1", done = true),
                unit(3, "A2", "A2", done = true),
                unit(4, "A2", "A2", done = false),
                unit(5, "B1", "B1", done = false),
            ),
        )
        assertEquals(listOf("A1", "A2", "B1"), sections.map { it.level })
        assertEquals(listOf("Level A1", "Level A2", "Level B1"), sections.map { it.title })
        assertEquals(listOf(listOf(1L, 2L), listOf(3L, 4L), listOf(5L)), sections.map { s -> s.units.map { it.id } })
        assertEquals(listOf(true, false, false), sections.map { it.finished })
        assertEquals(1, sections[1].done)
        assertEquals(2, sections[1].lessons.size)
    }

    @Test
    fun aPathFromAnOlderServerIsOneSection() {
        val sections = pathSections(listOf(unit(1, "A1", "", done = false), unit(2, "A2", "", done = false)))
        assertEquals(1, sections.size)
        assertEquals("", sections.single().level)
        assertEquals(2, sections.single().units.size)
    }

    @Test
    fun namesTheLanguageACourseIsTaughtFrom() {
        assertEquals(R.string.guided_taught_from_fr, taughtFrom("fr"))
        assertEquals(R.string.guided_taught_from_es, taughtFrom("es"))
        assertEquals(R.string.guided_taught_from, taughtFrom("en"))
    }
}
