package com.openlingq.app.ui.guided

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.automirrored.outlined.ArrowForward
import androidx.compose.material.icons.outlined.School
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.CourseSummary
import com.openlingq.app.data.SessionState
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.settings.languageName
import com.openlingq.app.ui.theme.trackColor

/** A language's name inside a sentence: lower case in French and Spanish. */
@Composable
fun languageInSentence(code: String): String {
    val locale = appLocale()
    val name = languageName(code, code, locale)
    return if (locale.language == "en") name else name.lowercase(locale)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CoursesScreen(onBack: () -> Unit, onOpenCourse: (slug: String, title: String) -> Unit, model: CoursesViewModel = viewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val session by appContainer().session.state.collectAsStateWithLifecycle()
    val studyLanguage = (session as? SessionState.SignedIn)?.session?.user?.studyLanguage
    LifecycleResumeEffect(Unit) {
        if (state.catalogue != null) model.refresh()
        onPauseOrDispose { }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.guided_title)) },
                navigationIcon = {
                    IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                },
            )
        },
    ) { padding ->
        val catalogue = state.catalogue
        PullToRefreshBox(
            isRefreshing = state.refreshing && catalogue != null,
            onRefresh = { model.refresh(pulled = true) },
            modifier = Modifier.padding(padding).fillMaxSize(),
        ) {
            when {
                catalogue != null -> Readable {
                    LazyColumn(
                        contentPadding = PaddingValues(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp),
                        modifier = Modifier.fillMaxSize(),
                    ) {
                        item {
                            Text(
                                stringResource(R.string.guided_intro),
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        if (catalogue.courses.isEmpty()) {
                            item {
                                EmptyState(Icons.Outlined.School, stringResource(R.string.guided_empty), stringResource(R.string.guided_empty_hint))
                            }
                        }
                        items(catalogue.courses, key = { it.id }) { course ->
                            CourseCard(course, otherLanguage = course.language != studyLanguage) { onOpenCourse(course.slug, course.title) }
                        }
                        item(key = "stats") { StudyStatsCard(catalogue.stats, goals = catalogue.goals, onGoal = model::setGoal) }
                    }
                }
                state.error != null -> ErrorState(state.error!!, { model.refresh() })
                else -> Loading()
            }
        }
    }
}

@Composable
private fun CourseCard(course: CourseSummary, otherLanguage: Boolean, onOpen: () -> Unit) {
    val progress = stringResource(R.string.guided_progress, course.completedCount, course.lessonsCount)
    SectionCard(null) {
        Row(verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(course.title, style = MaterialTheme.typography.titleMedium, modifier = Modifier.semantics { heading() })
                Text(course.description, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (course.cefr.isNotBlank()) {
                Surface(shape = MaterialTheme.shapes.small, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
                    Text(course.cefr, style = MaterialTheme.typography.labelMedium, modifier = Modifier.padding(horizontal = 8.dp, vertical = 2.dp))
                }
            }
        }
        Text(
            listOf(
                pluralStringResource(R.plurals.guided_units, course.unitsCount, course.unitsCount),
                pluralStringResource(R.plurals.guided_lessons, course.lessonsCount, course.lessonsCount),
                stringResource(taughtFrom(course.sourceLanguage)),
            ).joinToString(" · "),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        if (otherLanguage) {
            Text(
                stringResource(R.string.guided_other_language, languageInSentence(course.language)),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LinearProgressIndicator(
                progress = { if (course.lessonsCount == 0) 0f else course.completedCount.toFloat() / course.lessonsCount },
                modifier = Modifier.weight(1f).clearAndSetSemantics { contentDescription = progress },
                trackColor = trackColor(),
            )
            Text(progress, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        val action = stringResource(if (course.started) R.string.guided_continue else R.string.guided_start)
        Button(
            onClick = onOpen,
            modifier = Modifier.fillMaxWidth().semantics { contentDescription = "$action: ${course.title}" },
        ) {
            Text(action)
            Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
        }
    }
}

/** The string that names the language a course is taught from. */
fun taughtFrom(language: String) = when (language) {
    "fr" -> R.string.guided_taught_from_fr
    "es" -> R.string.guided_taught_from_es
    else -> R.string.guided_taught_from
}
