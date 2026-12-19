package com.openlingq.app.ui.guided

import android.app.Application
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.automirrored.outlined.MenuBook
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.EmojiEvents
import androidx.compose.material.icons.outlined.ExpandLess
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material.icons.outlined.PlayArrow
import androidx.compose.material.icons.outlined.Replay
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.CoursePath
import com.openlingq.app.data.PathLesson
import com.openlingq.app.data.PathSection
import com.openlingq.app.data.PathState
import com.openlingq.app.data.PathUnit
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.trackColor
import java.text.NumberFormat
import com.openlingq.app.ui.settings.appLocale

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PathScreen(
    slug: String,
    title: String,
    onBack: () -> Unit,
    onPlay: (StartAttempt) -> Unit,
    onOpenReading: (lessonId: Long) -> Unit,
) {
    val application = LocalContext.current.applicationContext as Application
    val model: PathViewModel = viewModel(key = "path:$slug") { PathViewModel(application, slug) }
    val state by model.state.collectAsStateWithLifecycle()
    // The level sections folded or unfolded by hand, against their default:
    // finished levels start folded, so the path opens on what's next.
    var toggled by remember { mutableStateOf(setOf<String>()) }
    LifecycleResumeEffect(Unit) {
        if (state.path != null) model.refresh()
        onPauseOrDispose { }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(state.path?.course?.title ?: title, maxLines = 1, overflow = TextOverflow.Ellipsis) },
                navigationIcon = {
                    IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                },
            )
        },
    ) { padding ->
        val path = state.path
        PullToRefreshBox(
            isRefreshing = state.refreshing && path != null,
            onRefresh = { model.refresh(pulled = true) },
            modifier = Modifier.padding(padding).fillMaxSize(),
        ) {
            when {
                path != null -> Readable {
                    LazyColumn(
                        contentPadding = PaddingValues(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp),
                        modifier = Modifier.fillMaxSize(),
                    ) {
                        item { CourseHeader(path) }
                        if (state.openError != null) {
                            item { Text(state.openError!!, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium) }
                        }
                        path.sections.forEach { section ->
                            val open = section.level.isEmpty() || section.finished == (section.level in toggled)
                            if (section.level.isNotEmpty()) {
                                item(key = "level-${section.level}-${section.units.first().id}") {
                                    LevelHeader(section, open) {
                                        toggled = if (section.level in toggled) toggled - section.level else toggled + section.level
                                    }
                                }
                            }
                            if (open) {
                                items(section.units, key = { it.id }) { unit ->
                                    UnitCard(
                                        unit,
                                        opening = state.opening == unit.id,
                                        onPlay = onPlay,
                                        onReading = {
                                            val opened = unit.readingLessonId
                                            if (opened != null) onOpenReading(opened)
                                            else model.openReading(unit.id) { onOpenReading(it.id) }
                                        },
                                    )
                                }
                            }
                        }
                        item(key = "stats") { StudyStatsCard(path.stats) }
                    }
                }
                state.error != null -> ErrorState(state.error!!, { model.refresh() })
                else -> Loading()
            }
        }
    }
}

@Composable
private fun CourseHeader(path: CoursePath) {
    val progress = stringResource(R.string.guided_progress, path.done, path.lessons.size)
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(path.course.description, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LinearProgressIndicator(
                progress = { if (path.lessons.isEmpty()) 0f else path.done.toFloat() / path.lessons.size },
                modifier = Modifier.weight(1f).clearAndSetSemantics { contentDescription = progress },
                trackColor = trackColor(),
            )
            Text(progress, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (path.next == null && path.lessons.isNotEmpty()) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Icon(Icons.Outlined.EmojiEvents, null, Modifier.size(18.dp))
                Text(stringResource(R.string.guided_course_done), style = MaterialTheme.typography.labelLarge)
            }
        }
    }
}

@Composable
private fun LevelHeader(section: PathSection, open: Boolean, onToggle: () -> Unit) {
    val progress = stringResource(R.string.guided_progress, section.done, section.lessons.size)
    val action = stringResource(if (open) R.string.guided_level_hide else R.string.guided_level_show)
    Column(
        Modifier
            .fillMaxWidth()
            .clickable(onClickLabel = action, role = Role.Button, onClick = onToggle)
            .semantics(mergeDescendants = true) { heading() }
            .padding(top = 8.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Badge(section.level, null)
            Text(section.title, style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
            Icon(if (open) Icons.Outlined.ExpandLess else Icons.Outlined.ExpandMore, null)
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LinearProgressIndicator(
                progress = { if (section.lessons.isEmpty()) 0f else section.done.toFloat() / section.lessons.size },
                modifier = Modifier.weight(1f).clearAndSetSemantics { },
                trackColor = trackColor(),
            )
            if (section.finished) Badge(stringResource(R.string.guided_level_done), Icons.Outlined.CheckCircle)
            Text(progress, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
private fun UnitCard(unit: PathUnit, opening: Boolean, onPlay: (StartAttempt) -> Unit, onReading: () -> Unit) {
    val percent = NumberFormat.getPercentInstance(appLocale()).format(0.8)
    SectionCard(null) {
        Row(verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Column(Modifier.weight(1f).semantics(mergeDescendants = true) { heading() }) {
                Text(
                    stringResource(R.string.guided_unit, unit.position).uppercase(appLocale()),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(unit.title, style = MaterialTheme.typography.titleMedium)
            }
            if (unit.completed) {
                Badge(stringResource(R.string.guided_state_completed), Icons.Outlined.CheckCircle)
            }
            if (unit.cefr.isNotBlank() && unit.cefr != unit.level) Badge(unit.cefr, null)
        }
        if (unit.description.isNotBlank()) {
            Text(unit.description, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Text(
            listOf(
                pluralStringResource(R.plurals.guided_lessons, unit.lessons.size, unit.lessons.size),
                pluralStringResource(R.plurals.guided_words, unit.wordsCount, unit.wordsCount),
            ).joinToString(" · "),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            unit.lessons.forEach { lesson -> LessonRow(lesson) { onPlay(StartAttempt(lessonId = lesson.id)) } }
        }
        if (!unit.completed) {
            Text(
                stringResource(R.string.guided_test_hint, percent),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = { onPlay(StartAttempt(unitId = unit.id)) }) {
                Icon(Icons.Outlined.EmojiEvents, null, Modifier.size(18.dp))
                Text(stringResource(R.string.guided_test), Modifier.padding(start = 8.dp))
            }
        }
        Reading(unit, opening, onReading)
    }
}

@Composable
private fun Badge(text: String, icon: androidx.compose.ui.graphics.vector.ImageVector?) {
    Surface(shape = MaterialTheme.shapes.small, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
        Row(
            Modifier.padding(horizontal = 8.dp, vertical = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            if (icon != null) Icon(icon, null, Modifier.size(14.dp))
            Text(text, style = MaterialTheme.typography.labelMedium)
        }
    }
}

@Composable
private fun LessonRow(lesson: PathLesson, onStart: () -> Unit) {
    val colors = guidedColors()
    val state = when {
        lesson.state == PathState.Completed && lesson.testedOut -> stringResource(R.string.guided_state_tested_out)
        lesson.state == PathState.Completed -> stringResource(R.string.guided_state_completed)
        lesson.state == PathState.Available -> stringResource(R.string.guided_state_available)
        else -> stringResource(R.string.guided_state_locked)
    }
    val exercises = pluralStringResource(R.plurals.guided_exercises, lesson.exercisesCount, lesson.exercisesCount)
    val available = lesson.state == PathState.Available
    val locked = lesson.state == PathState.Locked
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = if (available) MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.4f) else Color.Transparent,
        border = BorderStroke(1.dp, if (available) MaterialTheme.colorScheme.primary.copy(alpha = 0.5f) else MaterialTheme.colorScheme.outlineVariant),
    ) {
        Row(
            Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Surface(
                shape = CircleShape,
                color = Color.Transparent,
                border = BorderStroke(1.dp, if (lesson.state == PathState.Completed) colors.right else MaterialTheme.colorScheme.outline),
                modifier = Modifier.size(32.dp),
            ) {
                Box(contentAlignment = Alignment.Center) {
                    when (lesson.state) {
                        PathState.Completed -> Icon(Icons.Outlined.CheckCircle, null, Modifier.size(18.dp), tint = colors.right)
                        PathState.Locked -> Icon(Icons.Outlined.Lock, null, Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                        PathState.Available -> Text("${lesson.position}", style = MaterialTheme.typography.labelLarge)
                    }
                }
            }
            Column(
                Modifier.weight(1f).semantics(mergeDescendants = true) {},
            ) {
                Text(
                    lesson.title,
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.Medium,
                    color = if (locked) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onSurface,
                )
                Text("$state · $exercises", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            when (lesson.state) {
                PathState.Available -> {
                    val label = stringResource(R.string.guided_start_a11y, lesson.title)
                    Button(onClick = onStart, modifier = Modifier.semantics { contentDescription = label }) {
                        Icon(Icons.Outlined.PlayArrow, null, Modifier.size(18.dp))
                        Text(stringResource(R.string.guided_start), Modifier.padding(start = 4.dp))
                    }
                }
                PathState.Completed -> {
                    val label = stringResource(R.string.guided_practise_a11y, lesson.title)
                    IconButton(onClick = onStart, modifier = Modifier.semantics { contentDescription = label }) {
                        Icon(Icons.Outlined.Replay, null)
                    }
                }
                PathState.Locked -> Unit
            }
        }
    }
}

@Composable
private fun Reading(unit: PathUnit, opening: Boolean, onOpen: () -> Unit) {
    val open = unit.completed || unit.readingLessonId != null
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.surfaceContainerLow,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
    ) {
        Column(Modifier.fillMaxWidth().padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Icon(Icons.AutoMirrored.Outlined.MenuBook, null, Modifier.size(18.dp))
                Text(stringResource(R.string.guided_reading, unit.readingTitle), style = MaterialTheme.typography.labelLarge)
            }
            Text(
                stringResource(if (open) R.string.guided_reading_hint else R.string.guided_reading_locked),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            FilledTonalButton(onClick = onOpen, enabled = open && !opening) {
                when {
                    opening -> CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp)
                    !open -> Icon(Icons.Outlined.Lock, null, Modifier.size(16.dp))
                    else -> Unit
                }
                Text(stringResource(R.string.guided_open_reading), Modifier.padding(start = if (opening || !open) 8.dp else 0.dp))
            }
        }
    }
}
