import SwiftUI

/// A course's path: its units, their lessons in order, the unit test and the reading.
struct CoursePathView: View {
    @Environment(Session.self) private var session
    let slug: String

    @State private var path: GuidedPath?
    @State private var error: String?
    @State private var playing: PlayRequest?
    @State private var reading: ReadingRoute?
    @State private var openingReading: Int?
    /// The level sections folded or unfolded by hand, against their default.
    @State private var toggled: Set<String> = []

    private struct ReadingRoute: Hashable, Identifiable {
        let id: Int
    }

    var body: some View {
        List {
            if let path {
                Section {
                    header(path)
                        .listRowBackground(Color.clear)
                }
                ForEach(path.sections) { section in
                    if !section.level.isEmpty {
                        levelHeader(section)
                    }
                    if isOpen(section) {
                        ForEach(section.units) { unit in
                            unitSection(unit, language: path.course.language)
                        }
                    }
                }
                if let stats = path.stats {
                    Section {
                        StudyStatsCard(stats: stats)
                            .listRowInsets(EdgeInsets())
                            .listRowBackground(Color.clear)
                    }
                }
            }
        }
        .overlay {
            if path == nil {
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
        .navigationTitle(path?.course.title ?? "")
        .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
        .refreshable { await load() }
        .task { await load() }
        .fullScreenCover(item: $playing, onDismiss: { Task { await load() } }) { request in
            PlayerView(request: request, backend: session)
                .environment(session)
        }
        .navigationDestination(item: $reading) { ReaderView(lessonID: $0.id) }
        .errorAlert($error.whenLoaded(path != nil))
        .onAppear {
            #if DEBUG
            if playing == nil, let lesson = DebugLaunch.guidedLesson { playing = .lesson(lesson) }
            if playing == nil, let unit = DebugLaunch.guidedTest { playing = .test(unit: unit) }
            #endif
        }
    }

    private func header(_ path: GuidedPath) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(path.course.description)
                .font(.subheadline)
                .foregroundStyle(.secondary)
            HStack(spacing: 10) {
                ProgressView(value: Double(path.completedCount), total: Double(max(1, path.lessons.count)))
                    .frame(maxWidth: 160)
                    .tint(Color.knownSwatch)
                    .accessibilityHidden(true)
                Text("\(path.completedCount) of \(path.lessons.count) lessons done")
                    .font(.footnote)
                    .monospacedDigit()
                    .foregroundStyle(.secondary)
            }
            .accessibilityElement(children: .combine)
            if path.next == nil, !path.lessons.isEmpty {
                Label("You finished every lesson of this course.", systemImage: "rosette")
                    .font(.subheadline.weight(.medium))
            } else if let next = path.next {
                Button {
                    playing = .lesson(next.id)
                } label: {
                    Label {
                        Text(path.completedCount == 0 ? "Start: \(next.title)" : "Continue: \(next.title)")
                            .fontWeight(.semibold)
                            .lineLimit(2)
                    } icon: {
                        Image(systemName: "play.fill")
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 6)
                }
                .brandProminent()
                .padding(.top, 4)
                .accessibilityIdentifier("path-next")
            }
        }
    }

    /// Finished levels start folded, so the path opens on what's next.
    private func isOpen(_ section: PathSection) -> Bool {
        section.level.isEmpty || section.finished == toggled.contains(section.level)
    }

    private func levelHeader(_ section: PathSection) -> some View {
        Section {
            Button {
                if toggled.contains(section.level) { toggled.remove(section.level) } else { toggled.insert(section.level) }
            } label: {
                VStack(alignment: .leading, spacing: 6) {
                    HStack(spacing: 8) {
                        CEFRBadge(level: section.level)
                        Text(section.title)
                            .font(.title2.weight(.bold))
                            .foregroundStyle(.primary)
                        Spacer()
                        Image(systemName: isOpen(section) ? "chevron.up" : "chevron.down")
                            .foregroundStyle(.secondary)
                            .accessibilityHidden(true)
                    }
                    HStack(spacing: 10) {
                        ProgressView(value: Double(section.completedCount), total: Double(max(1, section.lessons.count)))
                            .frame(maxWidth: 120)
                            .tint(Color.knownSwatch)
                            .accessibilityHidden(true)
                        if section.finished {
                            Label("Level complete", systemImage: "checkmark.circle.fill")
                                .foregroundStyle(Color.knownSwatch)
                        }
                        Text("\(section.completedCount) of \(section.lessons.count) lessons done")
                            .monospacedDigit()
                            .foregroundStyle(.secondary)
                    }
                    .font(.footnote)
                }
            }
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isHeader)
            .accessibilityHint(isOpen(section) ? Text("Hide the units of this level") : Text("Show the units of this level"))
            .accessibilityIdentifier("level-\(section.level)")
            .listRowBackground(Color.clear)
        }
    }

    private func unitSection(_ unit: PathUnit, language: String) -> some View {
        Section {
            ForEach(unit.lessons) { lesson in
                PathLessonRow(lesson: lesson) { playing = .lesson(lesson.id) }
            }
            if unit.state != .completed {
                Button {
                    playing = .test(unit: unit.id)
                } label: {
                    VStack(alignment: .leading, spacing: 2) {
                        Label("Take the unit test", systemImage: "rosette")
                        Text("Already know this? Get \(0.8.formatted(.percent)) right on the first try to complete the unit and skip ahead.")
                            .font(.footnote)
                            .foregroundStyle(.secondary)
                    }
                }
                .accessibilityIdentifier("unit-test-\(unit.position)")
            }
            readingRow(unit, language: language)
        } header: {
            VStack(alignment: .leading, spacing: 4) {
                HStack {
                    Text("Unit \(unit.position)")
                    Spacer()
                    if unit.state == .completed {
                        Label("Done", systemImage: "checkmark.circle.fill")
                            .foregroundStyle(Color.knownSwatch)
                    }
                    if unit.cefr != unit.level {
                        CEFRBadge(level: unit.cefr)
                    }
                }
                Text(unit.title)
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(.primary)
                    .textCase(nil)
                    .accessibilityAddTraits(.isHeader)
                Text(unit.description)
                    .font(.subheadline)
                    .textCase(nil)
                (Text("\(unit.lessons.count) lessons") + Text(verbatim: " · ") + Text("\(unit.wordsCount) words"))
                    .font(.footnote)
                    .textCase(nil)
            }
            .padding(.top, 8)
        }
    }

    private func readingRow(_ unit: PathUnit, language: String) -> some View {
        let open = unit.state == .completed || unit.readingLessonId != nil
        return Button {
            Task { await openReading(unit) }
        } label: {
            HStack(spacing: 12) {
                Image(systemName: open ? "book" : "lock")
                    .frame(width: 28)
                    .foregroundStyle(.secondary)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Reading: \(unit.readingTitle)")
                        .foregroundStyle(open ? .primary : .secondary)
                    Text(open ? "A short text with the words of the unit, in the reader." : "Finish the unit to read it.")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                if openingReading == unit.id {
                    ProgressView()
                } else if open {
                    Text("Open in the reader")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Color.brand)
                }
            }
        }
        .disabled(!open || openingReading != nil)
        .accessibilityIdentifier("reading-\(unit.position)")
    }

    private func openReading(_ unit: PathUnit) async {
        if let id = unit.readingLessonId {
            reading = ReadingRoute(id: id)
            return
        }
        openingReading = unit.id
        defer { openingReading = nil }
        do {
            let lesson = try await session.openReading(unit: unit.id)
            reading = ReadingRoute(id: lesson.id)
            await load()
        } catch {
            self.error = error.localizedDescription
        }
    }

    private func load() async {
        if path == nil { path = session.cache.load(Session.guidedPathKey(slug)) }
        do {
            path = try await session.guidedPath(slug)
            error = nil
        } catch {
            if path == nil { self.error = error.localizedDescription }
        }
    }
}

/// A lesson on the path: done, up next or locked, said in words and with an icon.
private struct PathLessonRow: View {
    let lesson: PathLesson
    let onPlay: () -> Void

    var body: some View {
        Button(action: onPlay) {
            HStack(spacing: 12) {
                ZStack {
                    Circle()
                        .strokeBorder(lesson.state == .completed ? Color.knownSwatch : Color(.separator), lineWidth: 1.5)
                        .background(Circle().fill(lesson.state == .available ? Color.brand.opacity(0.12) : .clear))
                    switch lesson.state {
                    case .completed:
                        Image(systemName: "checkmark")
                            .font(.footnote.weight(.bold))
                            .foregroundStyle(Color.knownSwatch)
                    case .locked:
                        Image(systemName: "lock.fill")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    case .available:
                        Text("\(lesson.position)")
                            .font(.subheadline.weight(.semibold))
                            .monospacedDigit()
                    }
                }
                .frame(width: 32, height: 32)
                .accessibilityHidden(true)

                VStack(alignment: .leading, spacing: 2) {
                    Text(lesson.title)
                        .foregroundStyle(lesson.state == .locked ? .secondary : .primary)
                    (Text(stateText) + Text(verbatim: " · ") + Text("\(lesson.exercisesCount) exercises"))
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                if lesson.state != .locked {
                    Image(systemName: lesson.state == .available ? "play.fill" : "arrow.counterclockwise")
                        .foregroundStyle(lesson.state == .available ? Color.brand : .secondary)
                        .accessibilityHidden(true)
                }
            }
            .padding(.vertical, 2)
        }
        .disabled(lesson.state == .locked)
        .accessibilityHint(hint)
        .accessibilityIdentifier("lesson-\(lesson.id)")
    }

    private var stateText: String {
        switch lesson.state {
        case .locked: String(localized: "Locked")
        case .available: String(localized: "Up next")
        case .completed: lesson.testedOut ? String(localized: "Skipped with the unit test") : String(localized: "Done")
        }
    }

    private var hint: Text {
        switch lesson.state {
        case .locked: Text("Finish the lessons before this one to open it.")
        case .available: Text("Start")
        case .completed: Text("Practise again")
        }
    }
}

private extension Binding where Value == String? {
    /// Errors to show in an alert only once something is on screen; before, the empty state shows them.
    func whenLoaded(_ loaded: Bool) -> Binding<String?> {
        Binding(get: { loaded ? wrappedValue : nil }, set: { wrappedValue = $0 })
    }
}
