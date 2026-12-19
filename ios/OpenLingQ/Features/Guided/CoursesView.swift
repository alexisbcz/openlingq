import SwiftUI

enum GuidedRoute: Hashable {
    /// The catalogue of guided courses.
    case courses
    /// A course's path, by slug.
    case path(String)
}

extension View {
    func guidedDestinations() -> some View {
        navigationDestination(for: GuidedRoute.self) { route in
            switch route {
            case .courses: CoursesView()
            case .path(let slug): CoursePathView(slug: slug)
            }
        }
    }
}

/// The guided courses, the study language's first, with the streak and the daily goal.
struct CoursesView: View {
    @Environment(Session.self) private var session
    @State private var catalogue: GuidedCatalogue?
    @State private var error: String?

    var body: some View {
        List {
            if let catalogue {
                Section {
                    Text("Short lessons that teach a language from scratch, level by level. Every word you meet joins your vocabulary and reviews, and each unit ends with a reading to open in the reader.")
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                        .listRowBackground(Color.clear)
                }
                if catalogue.courses.isEmpty {
                    Section {
                        ContentUnavailableView {
                            Label("No guided courses yet", systemImage: "graduationcap")
                        } description: {
                            Text("This server has none imported. Its administrator adds them with the courses:import command.")
                        }
                    }
                } else {
                    Section {
                        ForEach(catalogue.courses) { course in
                            NavigationLink(value: GuidedRoute.path(course.slug)) {
                                CourseRow(course: course, studyLanguage: session.user.studyLanguage)
                            }
                            .accessibilityIdentifier("course-\(course.slug)")
                        }
                    }
                }
                Section {
                    StudyStatsCard(stats: catalogue.stats)
                        .listRowInsets(EdgeInsets())
                        .listRowBackground(Color.clear)
                }
                Section {
                    DailyGoalPicker(goal: catalogue.stats.dailyGoal, goals: catalogue.goals) { stats in
                        if let stats { self.catalogue?.stats = stats }
                    }
                }
            }
        }
        .overlay {
            if catalogue == nil {
                if let error {
                    ContentUnavailableView {
                        Label("Couldn't load", systemImage: "wifi.exclamationmark")
                    } description: {
                        Text(error)
                    } actions: {
                        Button("Try again") { Task { await load() } }
                    }
                } else {
                    ProgressView()
                }
            }
        }
        .navigationTitle("Guided courses")
        .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
        .refreshable { await load() }
        .task { await load() }
    }

    private func load() async {
        if catalogue == nil { catalogue = session.cache.load(Session.guidedCatalogueKey()) }
        do {
            catalogue = try await session.guidedCatalogue()
            error = nil
        } catch {
            if catalogue == nil { self.error = error.localizedDescription }
        }
    }
}

private struct CourseRow: View {
    let course: CourseSummary
    let studyLanguage: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(course.title)
                    .font(.headline)
                Spacer()
                CEFRBadge(level: course.cefr)
            }
            Text(course.description)
                .font(.subheadline)
                .foregroundStyle(.secondary)
            (Text("\(course.unitsCount) units") + Text(verbatim: " · ") + Text("\(course.lessonsCount) lessons") + Text(verbatim: " · ") + Text(taughtFrom(course.sourceLanguage)))
                .font(.footnote)
                .foregroundStyle(.secondary)
            if studyLanguage != course.language {
                Text("Its words join your vocabulary in \(languageName(course.language)).")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }
            HStack(spacing: 10) {
                ProgressView(value: course.progress)
                    .frame(maxWidth: 80)
                    .tint(Color.knownSwatch)
                    .accessibilityHidden(true)
                Text("\(course.completedCount) of \(course.lessonsCount) lessons done")
                    .font(.footnote)
                    .monospacedDigit()
                    .foregroundStyle(.secondary)
                Spacer()
                Text(course.started ? "Continue" : "Start")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(Color.brand)
            }
        }
        .padding(.vertical, 6)
        .accessibilityElement(children: .combine)
    }
}

/// Which language a course is taught from, said in the interface language.
func taughtFrom(_ language: String) -> LocalizedStringKey {
    switch language {
    case "fr": "Taught from French"
    case "es": "Taught from Spanish"
    default: "Taught from English"
    }
}

struct CEFRBadge: View {
    let level: String

    var body: some View {
        Text(level)
            .font(.caption.weight(.semibold))
            .padding(.horizontal, 8)
            .padding(.vertical, 3)
            .background(Color(.tertiarySystemFill), in: Capsule())
            .accessibilityLabel(Text("Level \(level)"))
    }
}
