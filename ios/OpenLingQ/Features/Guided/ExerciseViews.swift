import SwiftUI

/// The body of an exercise, by type. Each sets `draft` as the learner
/// answers; matching sends its answer itself once every pair is found.
struct ExerciseBody: View {
    let exercise: Exercise
    let attempt: Attempt
    let disabled: Bool
    let result: AnswerResult?
    @Binding var draft: AnswerDraft?
    let onSubmit: (AnswerDraft) -> Void

    var body: some View {
        switch exercise.type {
        case .choose:
            PromptView(exercise: exercise, courseLanguage: attempt.course.language)
            ChoicesView(choices: exercise.choices ?? [], language: exercise.answerLanguage, disabled: disabled, result: result) {
                draft = .text($0)
            }
        case .translate:
            PromptView(exercise: exercise, courseLanguage: attempt.course.language)
            TypedAnswer(language: exercise.answerLanguage, disabled: disabled, draft: $draft, onSubmit: onSubmit)
        case .build:
            PromptView(exercise: exercise, courseLanguage: attempt.course.language)
            WordBankView(tiles: exercise.tiles ?? [], language: exercise.answerLanguage, disabled: disabled, draft: $draft)
        case .match:
            MatchView(exercise: exercise, attempt: attempt, disabled: disabled, onSubmit: onSubmit)
        case .gap:
            GapView(exercise: exercise, disabled: disabled, result: result, draft: $draft, onSubmit: onSubmit)
        case .listen:
            ListenView(exercise: exercise, disabled: disabled, result: result, draft: $draft, onSubmit: onSubmit)
        case .speak:
            SpeakView(exercise: exercise, disabled: disabled, draft: $draft)
        }
    }
}

/// A language's name to use inside a sentence: lower case in French and Spanish.
func languageName(_ code: String) -> String {
    let app = Bundle.main.preferredLocalizations.first ?? "en"
    let name = Locale(identifier: app).localizedString(forLanguageCode: code) ?? code
    return app == "en" ? name.localizedCapitalized : name.lowercased()
}

/// Reads a text aloud; hidden where no voice can.
struct ListenButton: View {
    let text: String
    let language: String
    var slowly = false
    var compact = false

    var body: some View {
        if Speaker.shared.hasVoice(language) {
            Button {
                Speaker.shared.speak(text, language: language, slowly: slowly)
            } label: {
                if compact {
                    Image(systemName: "speaker.wave.2")
                        .accessibilityLabel(Text("Listen: \(text)"))
                } else {
                    Label {
                        slowly ? Text("Listen slowly") : Text("Listen")
                    } icon: {
                        Image(systemName: slowly ? "tortoise" : "speaker.wave.2.fill")
                    }
                    .padding(.vertical, 4)
                }
            }
            .buttonStyle(.bordered)
            .tint(.primary)
            .controlSize(compact ? .small : .large)
            .accessibilityIdentifier(slowly ? "listen-slowly" : "listen")
        }
    }
}

/// A sentence's prompt, with a speaker and the words' meanings when it is in the language taught.
private struct PromptView: View {
    let exercise: Exercise
    let courseLanguage: String

    private var inTarget: Bool { exercise.promptLanguage == courseLanguage }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                if inTarget {
                    ListenButton(text: exercise.prompt ?? "", language: exercise.promptLanguage, compact: true)
                }
                Text(exercise.prompt ?? "")
                    .font(.title2)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("prompt")
            }
            if inTarget { GlossaryView(words: exercise.words) }
        }
    }
}

/// The meanings of the words in a text in the language taught, folded away.
struct GlossaryView: View {
    let words: [Gloss]?
    @State private var open = false

    var body: some View {
        if let words, !words.isEmpty {
            DisclosureGroup(isExpanded: $open) {
                VStack(alignment: .leading, spacing: 6) {
                    ForEach(words, id: \.text) { word in
                        HStack(alignment: .firstTextBaseline, spacing: 8) {
                            Text(word.text).fontWeight(.semibold)
                            Text(word.gloss).foregroundStyle(.secondary)
                        }
                        .font(.subheadline)
                        .accessibilityElement(children: .combine)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.top, 6)
            } label: {
                Text("Word meanings")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
            }
            .tint(.secondary)
            .accessibilityIdentifier("glossary")
        }
    }
}

/// Buttons to pick one answer; on iPad, the number keys pick them too.
private struct ChoicesView: View {
    let choices: [String]
    let language: String
    let disabled: Bool
    let result: AnswerResult?
    let onPick: (String) -> Void

    @State private var picked: Int?
    @Environment(\.horizontalSizeClass) private var sizeClass

    var body: some View {
        let columns = sizeClass == .regular ? [GridItem(.flexible()), GridItem(.flexible())] : [GridItem(.flexible())]
        LazyVGrid(columns: columns, spacing: 10) {
            ForEach(Array(choices.enumerated()), id: \.offset) { index, choice in
                let chosen = picked == index
                let wrong = chosen && result?.verdict == .wrong
                let right = chosen && result?.verdict.isRight == true
                Button {
                    picked = index
                    Haptics.selection()
                    onPick(choice)
                } label: {
                    HStack(spacing: 12) {
                        Text(verbatim: "\(index + 1)")
                            .font(.caption.weight(.semibold))
                            .monospacedDigit()
                            .frame(width: 22, height: 22)
                            .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 5))
                            .accessibilityHidden(true)
                        Text(choice)
                            .multilineTextAlignment(.leading)
                            .frame(maxWidth: .infinity, alignment: .leading)
                        if wrong {
                            Image(systemName: "xmark").foregroundStyle(.red)
                        } else if right {
                            Image(systemName: "checkmark").foregroundStyle(Color.knownSwatch)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 14)
                    .contentShape(Rectangle())
                    .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    .overlay(
                        RoundedRectangle(cornerRadius: 12, style: .continuous)
                            .strokeBorder(wrong ? Color.red : chosen ? Color.brand : Color(.separator), lineWidth: chosen ? 2 : 1)
                    )
                }
                .buttonStyle(.plain)
                .disabled(disabled)
                .keyboardShortcut(KeyEquivalent(Character(String(min(index + 1, 9)))), modifiers: [])
                .accessibilityAddTraits(chosen ? .isSelected : [])
                .accessibilityIdentifier("choice-\(index)")
            }
        }
    }
}

/// A text field for translating or writing what one hears; Return checks.
private struct TypedAnswer: View {
    let language: String
    let disabled: Bool
    @Binding var draft: AnswerDraft?
    let onSubmit: (AnswerDraft) -> Void

    @State private var text = ""
    @FocusState private var focused: Bool

    var body: some View {
        TextField(String(localized: "Write in \(languageName(language))"), text: $text, axis: .vertical)
            .font(.title3)
            .lineLimit(1...4)
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .submitLabel(.done)
            .focused($focused)
            .disabled(disabled)
            .padding(14)
            .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Color(.separator)))
            .accessibilityLabel(Text("Your answer"))
            .accessibilityIdentifier("answer-field")
            .onChange(of: text) { _, value in
                // A vertical field takes Return as a new line: treat it as "Check".
                if value.contains("\n") {
                    text = value.replacingOccurrences(of: "\n", with: "")
                    if let draft { onSubmit(draft) }
                    return
                }
                draft = value.trimmingCharacters(in: .whitespaces).isEmpty ? nil : .text(value)
            }
            .onAppear { focused = true }
    }
}

/// Builds a sentence from tiles: a tile moves to the sentence, and back.
private struct WordBankView: View {
    let language: String
    let disabled: Bool
    @Binding var draft: AnswerDraft?

    @State private var bank: WordBank

    init(tiles: [String], language: String, disabled: Bool, draft: Binding<AnswerDraft?>) {
        self.language = language
        self.disabled = disabled
        _draft = draft
        _bank = State(initialValue: WordBank(tiles: tiles))
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            FlowLayout(spacing: 8) {
                if bank.chosen.isEmpty {
                    Text("Tap the words in order.")
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                        .padding(.vertical, 10)
                }
                ForEach(Array(bank.chosen.enumerated()), id: \.element) { position, index in
                    Button {
                        update { $0.remove(at: position) }
                    } label: {
                        Text(bank.tiles[index])
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(Color(.tertiarySystemFill))
                    .foregroundStyle(.primary)
                    .disabled(disabled)
                    .accessibilityLabel(Text("Remove “\(bank.tiles[index])”"))
                    .accessibilityIdentifier("sentence-tile-\(position)")
                }
            }
            .frame(maxWidth: .infinity, minHeight: 52, alignment: .leading)
            .overlay(alignment: .bottom) {
                Rectangle()
                    .fill(Color(.separator))
                    .frame(height: 1.5)
            }
            .accessibilityElement(children: .contain)
            .accessibilityLabel(Text("Your sentence"))

            FlowLayout(spacing: 8) {
                ForEach(Array(bank.tiles.enumerated()), id: \.offset) { index, tile in
                    let used = bank.isUsed(index)
                    Button {
                        update { $0.add(index) }
                    } label: {
                        Text(tile)
                    }
                    .buttonStyle(.bordered)
                    .tint(.primary)
                    .opacity(used ? 0.3 : 1)
                    .disabled(disabled || used)
                    .accessibilityLabel(Text("Add “\(tile)”"))
                    .accessibilityHidden(used)
                    .accessibilityIdentifier("tile-\(tile)")
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityLabel(Text("Word bank"))
        }
    }

    private func update(_ change: (inout WordBank) -> Void) {
        Haptics.selection()
        change(&bank)
        draft = bank.answer
    }
}

/// Pick a word, then its meaning, in either order.
private struct MatchView: View {
    let exercise: Exercise
    let attempt: Attempt
    let disabled: Bool
    let onSubmit: (AnswerDraft) -> Void

    @State private var board: MatchBoard

    init(exercise: Exercise, attempt: Attempt, disabled: Bool, onSubmit: @escaping (AnswerDraft) -> Void) {
        self.exercise = exercise
        self.attempt = attempt
        self.disabled = disabled
        self.onSubmit = onSubmit
        _board = State(initialValue: MatchBoard(pairs: exercise.pairs ?? [], seed: exercise.id))
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .top, spacing: 12) {
                column(.word, board.words, title: String(localized: "Words in \(languageName(attempt.course.language))"))
                column(.meaning, board.meanings, title: String(localized: "Meanings"))
            }
            if let miss = board.miss {
                Label { Text(verbatim: "\(miss.word) ≠ \(miss.meaning)") } icon: { Image(systemName: "xmark") }
                    .font(.subheadline)
                    .foregroundStyle(.red)
                    .accessibilityIdentifier("match-miss")
            }
        }
        .onChange(of: board.miss?.word) { _, word in
            guard word != nil, let miss = board.miss else { return }
            Haptics.impact()
            AccessibilityNotification.Announcement(String(localized: "Not a pair: \(miss.word), \(miss.meaning)")).post()
        }
    }

    private func column(_ side: MatchBoard.Side, _ items: [String], title: String) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(title)
                .font(.caption.weight(.medium))
                .foregroundStyle(.secondary)
            ForEach(items, id: \.self) { text in
                let done = board.isMatched(side, text)
                let active = board.selected == MatchBoard.Pick(side: side, text: text)
                Button {
                    board.choose(side, text)
                    Haptics.selection()
                    if board.isComplete { onSubmit(board.answer) }
                } label: {
                    HStack {
                        Text(text)
                            .multilineTextAlignment(.leading)
                        Spacer(minLength: 4)
                        if done {
                            Image(systemName: "checkmark.circle.fill")
                                .foregroundStyle(Color.knownSwatch)
                        }
                    }
                    .padding(.horizontal, 12)
                    .padding(.vertical, 12)
                    .frame(maxWidth: .infinity, minHeight: 48, alignment: .leading)
                    .contentShape(Rectangle())
                    .foregroundStyle(done ? .secondary : .primary)
                    .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
                    .overlay(
                        RoundedRectangle(cornerRadius: 10, style: .continuous)
                            .strokeBorder(active ? Color.brand : Color(.separator), style: StrokeStyle(lineWidth: active ? 2 : 1, dash: done ? [4, 3] : []))
                    )
                }
                .buttonStyle(.plain)
                .disabled(disabled || done)
                .accessibilityValue(done ? Text("Matched") : Text(""))
                .accessibilityAddTraits(active ? .isSelected : [])
                .accessibilityIdentifier("match-\(side == .word ? "word" : "meaning")-\(text)")
            }
        }
        .frame(maxWidth: .infinity)
    }
}

/// A sentence with a gap, to type into or to fill from choices.
private struct GapView: View {
    let exercise: Exercise
    let disabled: Bool
    let result: AnswerResult?
    @Binding var draft: AnswerDraft?
    let onSubmit: (AnswerDraft) -> Void

    @State private var picked: String?

    var body: some View {
        let gap = GapText(exercise.text ?? "")
        VStack(alignment: .leading, spacing: 14) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                if let result, !result.expected.isEmpty {
                    // Once checked, the whole sentence can be heard.
                    ListenButton(text: gap.filled(with: result.verdict.isRight ? picked ?? result.expected : result.expected), language: exercise.promptLanguage, compact: true)
                }
                sentence(gap)
                    .font(.title2)
                    .accessibilityLabel(Text(gap.filled(with: picked)))
                    .accessibilityIdentifier("gap-text")
            }
            if let translation = exercise.translation, !translation.isEmpty {
                Text(translation)
                    .foregroundStyle(.secondary)
            }
            GlossaryView(words: exercise.words)
            if exercise.picksFromChoices {
                ChoicesView(choices: exercise.choices ?? [], language: exercise.promptLanguage, disabled: disabled, result: result) {
                    picked = $0
                    draft = .text($0)
                }
            } else {
                TypedAnswer(language: exercise.promptLanguage, disabled: disabled, draft: $draft, onSubmit: onSubmit)
            }
        }
    }

    private func sentence(_ gap: GapText) -> Text {
        var blank = AttributedString(picked ?? String(repeating: "\u{2007}", count: 6))
        blank.underlineStyle = Text.LineStyle(pattern: .solid, color: .secondary)
        if picked != nil { blank.inlinePresentationIntent = .stronglyEmphasized }
        return Text(AttributedString(gap.before) + blank + AttributedString(gap.after))
    }
}

/// Hear a sentence, then pick it or type it. Without a voice for the
/// language, its meaning stands in for the sound, so it still teaches.
private struct ListenView: View {
    let exercise: Exercise
    let disabled: Bool
    let result: AnswerResult?
    @Binding var draft: AnswerDraft?
    let onSubmit: (AnswerDraft) -> Void

    var body: some View {
        let language = exercise.promptLanguage
        let text = exercise.text ?? ""
        let voice = Speaker.shared.hasVoice(language)
        VStack(alignment: .leading, spacing: 16) {
            if voice {
                HStack(spacing: 10) {
                    ListenButton(text: text, language: language)
                    ListenButton(text: text, language: language, slowly: true)
                }
            } else {
                Text(exercise.translation ?? "")
                    .font(.title2)
                    .accessibilityIdentifier("listen-meaning")
            }
            if exercise.mode == "pick" {
                ChoicesView(choices: exercise.choices ?? [], language: language, disabled: disabled, result: result) {
                    draft = .text($0)
                }
            } else {
                TypedAnswer(language: language, disabled: disabled, draft: $draft, onSubmit: onSubmit)
            }
        }
        .task {
            if voice { Speaker.shared.speak(text, language: language) }
        }
    }
}

/// Say the sentence: it is recorded and transcribed on the device with Voz,
/// then checked like any answer. Where Voz can't run, it can only be skipped.
private struct SpeakView: View {
    @Environment(Session.self) private var session
    let exercise: Exercise
    let disabled: Bool
    @Binding var draft: AnswerDraft?

    @State private var recorder = SpeechRecorder()

    var body: some View {
        let language = exercise.promptLanguage
        VStack(alignment: .leading, spacing: 14) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                ListenButton(text: exercise.text ?? "", language: language, compact: true)
                Text(exercise.text ?? "")
                    .font(.title2)
                    .accessibilityIdentifier("speak-text")
            }
            if let translation = exercise.translation, !translation.isEmpty {
                Text(translation).foregroundStyle(.secondary)
            }
            GlossaryView(words: exercise.words)
            if SpeechRecorder.isAvailable(language: language, instance: session.instance) {
                controls
            } else {
                Text("Speech recognition isn't available here. Skip this one.")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                    .accessibilityIdentifier("speak-unavailable")
            }
        }
        .onDisappear { recorder.cancel() }
    }

    @ViewBuilder private var controls: some View {
        VStack(alignment: .leading, spacing: 8) {
            if recorder.step == .recording {
                Button(role: .destructive) {
                    Task {
                        if let heard = await recorder.stop(instance: session.instance) { draft = .text(heard) }
                    }
                } label: {
                    Label("Stop", systemImage: "stop.circle.fill")
                        .padding(.vertical, 4)
                }
                .buttonStyle(.borderedProminent)
                .tint(.red)
                .controlSize(.large)
                .accessibilityIdentifier("speak-stop")
            } else {
                Button {
                    draft = nil
                    Task { await recorder.start() }
                } label: {
                    Label("Start speaking", systemImage: "mic.fill")
                        .padding(.vertical, 4)
                }
                .buttonStyle(.bordered)
                .tint(.primary)
                .controlSize(.large)
                .disabled(disabled || busy)
                .accessibilityIdentifier("speak-record")
            }
            Group {
                switch recorder.step {
                case .idle, .recording: EmptyView()
                case .downloading(let fraction):
                    VStack(alignment: .leading, spacing: 4) {
                        Text("Getting speech recognition ready…")
                        ProgressView(value: fraction)
                    }
                case .transcribing:
                    Text("Listening to what you said…")
                case .heard(let text):
                    Text("We heard: “\(text)”")
                        .accessibilityIdentifier("speak-heard")
                case .failed:
                    Text("The microphone isn't available. Skip this one, or allow it and try again.")
                }
            }
            .font(.subheadline)
            .foregroundStyle(.secondary)
        }
    }

    private var busy: Bool {
        switch recorder.step {
        case .downloading, .transcribing: true
        default: false
        }
    }
}

/// Lays out tiles in rows, wrapping like words in a paragraph.
struct FlowLayout: Layout {
    var spacing: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(subviews, width: proposal.width ?? .infinity)
        let height = rows.last.map { $0.y + $0.height } ?? 0
        let width = rows.map(\.width).max() ?? 0
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for row in arrange(subviews, width: bounds.width) {
            var x = bounds.minX
            for index in row.items {
                let size = subviews[index].sizeThatFits(.unspecified)
                subviews[index].place(at: CGPoint(x: x, y: bounds.minY + row.y + (row.height - size.height) / 2), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
        }
    }

    private struct Row {
        var items: [Int] = []
        var y: CGFloat = 0
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func arrange(_ subviews: Subviews, width: CGFloat) -> [Row] {
        var rows: [Row] = []
        var row = Row()
        for index in subviews.indices {
            let size = subviews[index].sizeThatFits(.unspecified)
            let needed = row.items.isEmpty ? size.width : row.width + spacing + size.width
            if !row.items.isEmpty, needed > width {
                rows.append(row)
                row = Row(y: row.y + row.height + spacing)
            }
            row.width = row.items.isEmpty ? size.width : row.width + spacing + size.width
            row.height = max(row.height, size.height)
            row.items.append(index)
        }
        if !row.items.isEmpty { rows.append(row) }
        return rows
    }
}
