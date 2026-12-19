import Foundation
import Testing
@testable import OpenLingQ

private final class GuidedFixtures {
    static func decode<T: Decodable>(_ name: String, as type: T.Type = T.self) throws -> T {
        let url = try #require(Bundle(for: GuidedFixtures.self).url(forResource: name, withExtension: "json"))
        return try JSON.decoder.decode(T.self, from: Data(contentsOf: url))
    }
}

/// Stands in for the server: answers each exercise from a script, in order.
@MainActor private final class FakeBackend: GuidedBackend {
    var progress: AttemptProgress
    var verdicts: [Int: [AnswerResult]] = [:]
    var completion: GuidedCompletion?
    var offline = false
    var failAnswers = false
    var failCompletion = false
    private(set) var finishedAt: [Date] = []
    private(set) var sent: [(exercise: Int, draft: AnswerDraft)] = []
    private(set) var completed = 0
    private(set) var forgotten: [PlayRequest] = []

    init(progress: AttemptProgress, completion: GuidedCompletion?) {
        self.progress = progress
        self.completion = completion
    }

    func startAttempt(_ start: PlayRequest) async throws(APIError) -> AttemptProgress { progress }

    func answer(attempt: Int, exercise: Int, _ draft: AnswerDraft) async throws(APIError) -> AnswerResult {
        if failAnswers { throw .offline }
        sent.append((exercise, draft))
        if var list = verdicts[exercise], !list.isEmpty {
            let next = list.removeFirst()
            verdicts[exercise] = list
            return next
        }
        return AnswerResult(verdict: .correct, expected: "", note: .none, retry: false)
    }

    func complete(attempt: Int, finishedAt: Date) async throws(APIError) -> GuidedCompletion? {
        self.finishedAt.append(finishedAt)
        if failCompletion { throw .server(status: 500, message: nil) }
        completed += 1
        return offline ? nil : completion
    }

    func forgetAttempt(_ start: PlayRequest) { forgotten.append(start) }
}

private let wrong = AnswerResult(verdict: .wrong, expected: "Me llamo Pablo.", note: .none, retry: true)
private let wrongAgain = AnswerResult(verdict: .wrong, expected: "Me llamo Pablo.", note: .none, retry: false)

struct GuidedDecodingTests {
    @Test func decodesTheCatalogue() throws {
        let catalogue: GuidedCatalogue = try GuidedFixtures.decode("guided-catalogue")
        let course = try #require(catalogue.courses.first)
        #expect(course.slug == "es-en")
        #expect(course.sourceLanguage == "en")
        #expect(course.started)
        #expect(catalogue.goals == [10, 20, 30, 50])
        #expect(catalogue.stats.week.count == 7)
        #expect(catalogue.stats.week.last?.date != nil)
    }

    @Test func decodesThePath() throws {
        let path: GuidedPath = try GuidedFixtures.decode("guided-path")
        let unit = try #require(path.units.first)
        #expect(unit.lessons.count == 5)
        #expect(unit.readingLessonId == nil)
        #expect(path.next?.state == .available)
        #expect(path.completedCount == unit.lessons.count { $0.state == .completed })
        #expect(path.stats != nil)
        #expect(unit.level == "A1")
        #expect(unit.levelTitle == "Beginner")
        #expect(path.sections.map(\.level) == ["A1"])
    }

    private func pathUnit(_ id: Int, cefr: String, level: String?, done: Bool) -> PathUnit {
        let lesson = PathLesson(
            id: id, slug: "l\(id)", title: "Lesson \(id)", position: 1,
            state: done ? .completed : .available, testedOut: false, times: done ? 1 : 0, exercisesCount: 10
        )
        return PathUnit(
            id: id, slug: "u\(id)", position: id, title: "Unit \(id)", description: "", cefr: cefr,
            level: level, levelTitle: level.map { "Level \($0)" }, state: done ? .completed : .available,
            wordsCount: 10, lessons: [lesson], readingTitle: "", readingLessonId: nil
        )
    }

    @Test func groupsThePathIntoLevelSections() {
        let units = [
            pathUnit(1, cefr: "A1", level: "A1", done: true),
            pathUnit(2, cefr: "A1–A2", level: "A1", done: true),
            pathUnit(3, cefr: "A2", level: "A2", done: true),
            pathUnit(4, cefr: "A2", level: "A2", done: false),
            pathUnit(5, cefr: "B1", level: "B1", done: false),
        ]
        let sections = PathSection.group(units)
        #expect(sections.map(\.level) == ["A1", "A2", "B1"])
        #expect(sections.map(\.title) == ["Level A1", "Level A2", "Level B1"])
        #expect(sections.map { $0.units.map(\.id) } == [[1, 2], [3, 4], [5]])
        #expect(sections.map(\.finished) == [true, false, false])
        #expect(sections[1].completedCount == 1)
        #expect(sections[1].lessons.count == 2)
    }

    @Test func aPathFromAnOlderServerIsOneSection() {
        let sections = PathSection.group([pathUnit(1, cefr: "A1", level: nil, done: false), pathUnit(2, cefr: "A2", level: nil, done: false)])
        #expect(sections.count == 1)
        #expect(sections[0].level.isEmpty)
        #expect(sections[0].units.count == 2)
    }

    @Test func namesTheLanguageACourseIsTaughtFrom() {
        #expect(taughtFrom("fr") == "Taught from French")
        #expect(taughtFrom("es") == "Taught from Spanish")
        #expect(taughtFrom("en") == "Taught from English")
    }

    @Test func decodesEveryExerciseTypeOfALesson() throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        #expect(attempt.kind == .lesson)
        #expect(attempt.lesson?.tip?.isEmpty == false)
        #expect(attempt.newWords?.isEmpty == false)
        let types = Set(attempt.exercises.map(\.type))
        #expect(types == [.choose, .translate, .build, .gap, .match, .listen, .speak])
        let match = try #require(attempt.exercises.first { $0.type == .match })
        #expect(match.pairs?.allSatisfy { $0.count == 2 } == true)
        let listen = try #require(attempt.exercises.first { $0.type == .listen })
        #expect(listen.text?.isEmpty == false)
        #expect(listen.translation?.isEmpty == false)
        #expect(listen.skippable)
    }

    @Test func decodesAUnitTest() throws {
        let test: Attempt = try GuidedFixtures.decode("guided-test")
        #expect(test.kind == .test)
        #expect(test.lesson == nil)
        #expect(test.passMark == 0.8)
        #expect(!test.exercises.contains { $0.type == .match || $0.type == .speak })
    }

    @Test func decodesACompletion() throws {
        let completion: GuidedCompletion = try GuidedFixtures.decode("guided-completion")
        #expect(completion.kind == .lesson)
        #expect(completion.passed)
        #expect(completion.xp == 10)
        #expect(completion.mistakes?.isEmpty == false)
        #expect(completion.next?.id == 3)
        #expect(completion.stats.goalMet)
    }

    @Test func decodesTheVerdicts() throws {
        let nearMiss = try JSON.decoder.decode(AnswerResult.self, from: Data(#"{"verdict":"near_miss","expected":"My name is Ana.","note":"typo","retry":false}"#.utf8))
        #expect(nearMiss.verdict.isRight)
        #expect(nearMiss.note == .typo)
        #expect(nearMiss.showsExpected)
        let correct = try JSON.decoder.decode(AnswerResult.self, from: Data(#"{"verdict":"correct","expected":"Hola.","note":"","retry":false}"#.utf8))
        #expect(!correct.showsExpected)
        let match = try JSON.decoder.decode(AnswerResult.self, from: Data(#"{"verdict":"near_miss","expected":"","note":"match","retry":false}"#.utf8))
        #expect(!match.showsExpected)
    }

    @Test func aSpellingSlipHasItsOwnNote() throws {
        let slip = try JSON.decoder.decode(AnswerResult.self, from: Data(#"{"verdict":"near_miss","expected":"Πού είναι ο σταθμός;","note":"spelling","retry":false}"#.utf8))
        #expect(slip.note == .spelling)
        #expect(slip.showsExpected)
        #expect(FeedbackView.noteText(.spelling) == "Watch the spelling:")
        #expect(FeedbackView.noteText(.accent) == "Watch the accents:")
    }

    /// The server may add notes: one this app doesn't know shows as no note,
    /// with the right answer still shown.
    @Test func anUnknownNoteShowsAsNoNote() throws {
        let later = try JSON.decoder.decode(AnswerResult.self, from: Data(#"{"verdict":"near_miss","expected":"Ciao.","note":"elision","retry":false}"#.utf8))
        #expect(later.verdict.isRight)
        #expect(later.note == .none)
        #expect(FeedbackView.noteText(later.note) == nil)
        #expect(later.showsExpected)
    }

    @Test func decodesTheExercisesDueAgain() throws {
        let url = try #require(Bundle(for: GuidedFixtures.self).url(forResource: "guided-progress", withExtension: "json"))
        var object = try #require(try JSONSerialization.jsonObject(with: Data(contentsOf: url)) as? [String: Any])
        var answers = try #require(object["answers"] as? [[String: Any]])
        for index in answers.indices { answers[index]["comes_back"] = answers[index]["verdict"] as? String == "wrong" }
        object["answers"] = answers
        object["due_again"] = [16, 13]
        let progress = try JSON.decoder.decode(AttemptProgress.self, from: JSONSerialization.data(withJSONObject: object))
        #expect(progress.dueAgain == [16, 13])
        #expect(progress.answers.first { $0.exerciseId == 13 }?.comesBack == true)
        #expect(progress.answers.first { $0.exerciseId == 11 }?.comesBack == false)
        // An older server sends neither.
        let old: AttemptProgress = try GuidedFixtures.decode("guided-progress")
        #expect(old.dueAgain == nil)
        #expect(old.answers.allSatisfy { $0.comesBack == nil })
    }

    @Test func theCompletionSaysWhenTheLessonWasFinished() throws {
        let paris = try #require(TimeZone(identifier: "Europe/Paris"))
        // 22:40 UTC is 23:40 in Paris, still the 17th there.
        let endpoint = Session.completion(attempt: 7, finishedAt: Date(timeIntervalSince1970: 1_797_547_200), zone: paris)
        #expect(endpoint.method == "POST")
        #expect(endpoint.path == "guided/attempts/7/completion")
        let body = try #require(endpoint.body)
        let object = try #require(try JSONSerialization.jsonObject(with: body) as? [String: String])
        #expect(object == ["time_zone": "Europe/Paris", "finished_at": "2026-12-17T23:40:00+01:00"])
        // Queued offline, the same body waits on disk and is sent later.
        let queued = try JSON.decoder.decode(PendingWrite.self, from: JSON.encoder.encode(PendingWrite(endpoint)))
        #expect(queued.endpoint.body == endpoint.body)
        #expect(queued.path == endpoint.path)
    }

    @Test func theDashboardCarriesTheStreakAndTheCourse() throws {
        let dashboard: Dashboard = try GuidedFixtures.decode("dashboard-guided")
        #expect(dashboard.study?.dailyGoal == 20)
        #expect(dashboard.guided?.slug == "es-en")
        // An older server or cache, without either, still decodes.
        let old = try JSON.decoder.decode(Dashboard.self, from: Data(#"{"stats":null,"recent":[]}"#.utf8))
        #expect(old.study == nil && old.guided == nil)
    }

    @Test func readsThePhononLanguagesButNeedsACoreMLBundleOnIOS() throws {
        let entry = #"{"language":"en","model":"gradium/phonon-31m-en","revision":"0a16","license":"apache-2.0","sample_rate":24000,"files":{"config":"https://hf.co/c.json","tokenizer":"https://hf.co/t.json","weights_q8":"https://hf.co/m.q8.gguf"%@},"voice":{"name":"Hadley","url":"https://hf.co/v.safetensors"}}"#
        func instance(_ extra: String) throws -> Instance {
            let json = #"{"name":"OpenLingQ","registration":true,"languages":[],"speech":{"phonon":["#
                + entry.replacingOccurrences(of: "%@", with: extra) + "]}}"
            return try JSON.decoder.decode(Instance.self, from: Data(json.utf8))
        }
        let raw = try instance("")
        #expect(raw.speech?.phonon.first?.files.weightsQ8.lastPathComponent == "m.q8.gguf")
        #expect(raw.phononModels.isEmpty)
        let bundled = try instance(#","coreml":"https://example.com/speech/en/coreml/""#)
        let model = try #require(bundled.phononModels["en"])
        #expect(model.bundle.absoluteString == "https://example.com/speech/en/coreml/")
        // The bundle holds many voices: the app speaks with the one the server names.
        #expect(model.voice == "Hadley")
        // PhononModels.download fetches every file at its path under the base,
        // with the spaces of voice names percent-encoded, as the server serves them.
        #expect(model.bundle.appending(path: "bundle.json").absoluteString == "https://example.com/speech/en/coreml/bundle.json")
        #expect(model.bundle.appending(path: "voices/Captain Silas Blackwater.safetensors").absoluteString
            == "https://example.com/speech/en/coreml/voices/Captain%20Silas%20Blackwater.safetensors")
        // Older servers send no speech settings at all.
        let old = try JSON.decoder.decode(Instance.self, from: Data(#"{"name":"OpenLingQ","registration":true,"languages":[]}"#.utf8))
        #expect(old.phononModels.isEmpty)
    }

    @Test func answersAreSentInSnakeCaseWithoutEmptyFields() throws {
        struct Body: Encodable {
            let exerciseId: Int
            let answer: String?
            let pairs: [[String]]?
            let skipped: Bool?
        }
        let data = try JSON.encoder.encode(Body(exerciseId: 3, answer: "hola", pairs: nil, skipped: nil))
        let object = try #require(try JSONSerialization.jsonObject(with: data) as? [String: Any])
        #expect(object["exercise_id"] as? Int == 3)
        #expect(object.keys.sorted() == ["answer", "exercise_id"])
    }
}

@MainActor
struct PlayQueueTests {
    @Test func aFreshLessonPlaysEveryExercise() throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let queue = PlayQueue(attempt, answers: [])
        #expect(queue.exercises.map(\.id) == attempt.exercises.map(\.id))
        #expect(queue.done == 0)
        #expect(queue.retryFrom == attempt.exercises.count)
    }

    /// The server marks an answer `retry` only when it was given in the retry
    /// round, so a first wrong answer alone means the exercise comes back.
    @Test func carryingOnBringsBackFirstMistakesAtTheEnd() throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let ids = attempt.exercises.map(\.id)
        let answers = [
            GivenAnswer(id: 1, exerciseId: ids[0], given: "a", verdict: .correct, retry: false),
            GivenAnswer(id: 2, exerciseId: ids[1], given: "b", verdict: .wrong, retry: false),
            GivenAnswer(id: 3, exerciseId: ids[2], given: "c", verdict: .wrong, retry: false),
            GivenAnswer(id: 4, exerciseId: ids[2], given: "d", verdict: .correct, retry: true),
        ]
        let queue = PlayQueue(attempt, answers: answers)
        #expect(queue.done == 3)
        #expect(queue.exercises.map(\.id) == Array(ids.dropFirst(3)) + [ids[1]])
        #expect(queue.retryFrom == ids.count - 3)
    }

    @Test func aUnitTestHasNoRetryRound() throws {
        let test: Attempt = try GuidedFixtures.decode("guided-test")
        let first = try #require(test.exercises.first)
        let queue = PlayQueue(test, answers: [GivenAnswer(id: 1, exerciseId: first.id, given: "x", verdict: .wrong, retry: false)])
        #expect(queue.exercises.count == test.exercises.count - 1)
        #expect(!queue.exercises.contains { $0.id == first.id })
    }

    /// A newer server says which exercises come back: its list wins over the
    /// answers, in its order.
    @Test func theServersDueAgainBuildsTheRetryRound() throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let ids = attempt.exercises.map(\.id)
        let answers = [
            GivenAnswer(id: 1, exerciseId: ids[0], given: "a", verdict: .wrong, retry: false, comesBack: true),
            GivenAnswer(id: 2, exerciseId: ids[1], given: "b", verdict: .wrong, retry: false, comesBack: true),
            GivenAnswer(id: 3, exerciseId: ids[2], given: "c", verdict: .wrong, retry: false, comesBack: true),
            GivenAnswer(id: 4, exerciseId: ids[2], given: "d", verdict: .wrong, retry: true, comesBack: false),
        ]
        let queue = PlayQueue(attempt, answers: answers, dueAgain: [ids[1], ids[0]])
        #expect(queue.done == 3)
        #expect(queue.exercises.map(\.id) == Array(ids.dropFirst(3)) + [ids[1], ids[0]])
        #expect(queue.retryFrom == ids.count - 3)
        // Nothing due again: no retry round, whatever the answers look like.
        #expect(PlayQueue(attempt, answers: answers, dueAgain: []).exercises.map(\.id) == Array(ids.dropFirst(3)))
        // An id the attempt doesn't have is left out.
        #expect(PlayQueue(attempt, answers: answers, dueAgain: [999]).exercises.count == ids.count - 3)
    }

    @Test func progressFromTheGivenAnswers() throws {
        let progress: AttemptProgress = try GuidedFixtures.decode("guided-progress")
        let queue = PlayQueue(progress.attempt, answers: progress.answers)
        #expect(queue.done == progress.attempt.exercises.count)
        // Every exercise answered: only first mistakes are left, for the retry round.
        #expect(queue.retryFrom == 0)
        #expect(queue.exercises.allSatisfy { exercise in progress.answers.contains { $0.exerciseId == exercise.id && $0.verdict == .wrong } })
    }
}

@MainActor
struct PlayerModelTests {
    private func model(answers: [GivenAnswer] = [], dueAgain: [Int]? = nil, finished: Bool = false) throws -> (PlayerModel, FakeBackend) {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let completion: GuidedCompletion = try GuidedFixtures.decode("guided-completion")
        let backend = FakeBackend(progress: AttemptProgress(attempt: attempt, answers: answers, dueAgain: dueAgain, finished: finished), completion: completion)
        return (PlayerModel(.lesson(attempt.lesson!.id), backend: backend), backend)
    }

    @Test func aNewLessonOpensOnItsIntro() async throws {
        let (model, _) = try model()
        await model.load()
        #expect(model.phase == .intro)
        #expect(model.title == "What's your name?")
        model.begin()
        #expect(model.phase == .playing)
        #expect(model.number == 1)
        #expect(model.current?.type == .choose)
    }

    @Test func playsEveryExerciseThenShowsTheResults() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        let total = model.total
        for _ in 0..<total {
            await model.submit(.text("hola"))
            #expect(model.result?.verdict == .correct)
            await model.next()
        }
        #expect(backend.sent.count == total)
        #expect(backend.completed == 1)
        guard case .results(let completion) = model.phase else { Issue.record("No results: \(model.phase)"); return }
        #expect(completion.xp == 10)
        #expect(backend.forgotten == [.lesson(2)])
    }

    @Test func aFirstMistakeComesBackOnceAtTheEnd() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        let first = try #require(model.current)
        backend.verdicts[first.id] = [wrong, wrongAgain]
        let total = model.total

        await model.submit(.text("Pablo me llamo"))
        #expect(model.result?.retry == true)
        #expect(model.total == total + 1)
        #expect(!model.inRetryRound)
        await model.next()
        for _ in 1..<total {
            await model.submit(.text("ok"))
            await model.next()
        }
        #expect(model.current?.id == first.id)
        #expect(model.inRetryRound)
        await model.submit(.text("still wrong"))
        // A mistake in the retry round doesn't come back again.
        #expect(model.result?.retry == false)
        #expect(model.total == total + 1)
        await model.next()
        #expect(backend.completed == 1)
    }

    @Test func checkingTwiceSendsOneAnswer() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        await model.submit(.text("a"))
        await model.submit(.text("b"))
        #expect(backend.sent.count == 1)
    }

    @Test func aFailedAnswerCanBeCheckedAgain() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        backend.failAnswers = true
        await model.submit(.text("a"))
        #expect(model.result == nil)
        #expect(model.error != nil)
        backend.failAnswers = false
        await model.submit(.text("a"))
        #expect(model.result != nil)
        #expect(model.error == nil)
    }

    @Test func listeningAndSpeakingCanBeSkipped() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        while let exercise = model.current, !exercise.skippable {
            await model.submit(.text("x"))
            await model.next()
        }
        let skippable = try #require(model.current)
        backend.verdicts[skippable.id] = [AnswerResult(verdict: .skipped, expected: "¿Cómo te llamas?", note: .none, retry: false)]
        await model.submit(.skip)
        #expect(backend.sent.last?.draft == AnswerDraft(skipped: true))
        #expect(model.result?.verdict == .skipped)
    }

    @Test func carryingOnSkipsTheIntro() async throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let (model, _) = try model(answers: [GivenAnswer(id: 1, exerciseId: attempt.exercises[0].id, given: "x", verdict: .correct, retry: false)])
        await model.load()
        #expect(model.phase == .playing)
        #expect(model.number == 2)
        #expect(model.total == attempt.exercises.count)
    }

    @Test func resumingPlaysTheServersRetryRound() async throws {
        let attempt: Attempt = try GuidedFixtures.decode("guided-attempt")
        let ids = attempt.exercises.map(\.id)
        let answers = ids.enumerated().map { index, id in
            GivenAnswer(id: index + 1, exerciseId: id, given: "x", verdict: index < 2 ? .wrong : .correct, retry: false, comesBack: index < 2)
        }
        let (model, backend) = try model(answers: answers, dueAgain: [ids[1]])
        await model.load()
        #expect(model.phase == .playing)
        #expect(model.inRetryRound)
        #expect(model.current?.id == ids[1])
        #expect(model.total == ids.count + 1)
        await model.submit(.text("ok"))
        await model.next()
        #expect(backend.sent.map(\.exercise) == [ids[1]])
        #expect(backend.completed == 1)
    }

    @Test func theCompletionCarriesWhenTheLastExerciseWasDone() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        let before = Date()
        for _ in 0..<model.total {
            await model.submit(.text("x"))
            await model.next()
        }
        let at = try #require(backend.finishedAt.first)
        #expect(at >= before && at <= Date())
    }

    @Test func tryingToFinishAgainKeepsTheTimeItWasFinished() async throws {
        let (model, backend) = try model()
        await model.load()
        model.begin()
        backend.failCompletion = true
        for _ in 0..<model.total {
            await model.submit(.text("x"))
            await model.next()
        }
        if case .failed = model.phase {} else { Issue.record("Expected a failure, got \(model.phase)") }
        try await Task.sleep(for: .milliseconds(20))
        backend.failCompletion = false
        await model.finish()
        if case .results = model.phase {} else { Issue.record("Expected results, got \(model.phase)") }
        #expect(backend.finishedAt.count == 2)
        #expect(backend.finishedAt[0] == backend.finishedAt[1])
    }

    @Test func aFinishedAttemptGoesStraightToTheResults() async throws {
        let (model, backend) = try model(finished: true)
        await model.load()
        #expect(backend.completed == 1)
        if case .results = model.phase {} else { Issue.record("Expected results, got \(model.phase)") }
    }

    @Test func finishingOfflineIsSavedForLater() async throws {
        let (model, backend) = try model()
        backend.offline = true
        await model.load()
        model.begin()
        for _ in 0..<model.total {
            await model.submit(.text("x"))
            await model.next()
        }
        #expect(model.phase == .savedOffline)
        #expect(backend.finishedAt.count == 1)
    }
}

struct ExerciseHelperTests {
    @Test func matchingCountsWrongPairsAndFinishes() {
        var board = MatchBoard(pairs: [["yo", "I"], ["tú", "you"], ["y", "and"]], seed: 15)
        #expect(Set(board.words) == ["yo", "tú", "y"])
        #expect(Set(board.meanings) == ["I", "you", "and"])
        board.choose(.word, "yo")
        board.choose(.meaning, "you")
        #expect(board.mistakes == 1)
        #expect(board.miss?.word == "yo")
        // Meaning first works too.
        board.choose(.meaning, "I")
        board.choose(.word, "yo")
        #expect(board.isMatched(.word, "yo"))
        #expect(board.miss == nil)
        // Picking the same side twice changes the pick, it isn't a mistake.
        board.choose(.word, "tú")
        board.choose(.word, "y")
        board.choose(.meaning, "and")
        board.choose(.word, "tú")
        board.choose(.meaning, "you")
        #expect(board.isComplete)
        #expect(board.answer == AnswerDraft(pairs: [["yo", "I"], ["y", "and"], ["tú", "you"]], mistakes: 1))
    }

    @Test func aMatchedWordCannotBePickedAgain() {
        var board = MatchBoard(pairs: [["yo", "I"], ["tú", "you"]], seed: 1)
        board.choose(.word, "yo")
        board.choose(.meaning, "I")
        board.choose(.word, "yo")
        #expect(board.selected == nil)
    }

    @Test func theShuffleIsStableAndKeepsEveryItem() {
        let items = Array(1...8)
        #expect(stableShuffle(items, seed: 42) == stableShuffle(items, seed: 42))
        #expect(stableShuffle(items, seed: 42).sorted() == items)
        #expect(stableShuffle(items, seed: 42) != stableShuffle(items, seed: 43))
    }

    @Test func buildingJoinsTilesInOrder() {
        var bank = WordBank(tiles: ["Pablo", "te", "llamo", "Me", "llamas"])
        #expect(bank.answer == nil)
        bank.add(3)
        bank.add(2)
        bank.add(2)
        bank.add(0)
        #expect(bank.sentence == "Me llamo Pablo")
        #expect(bank.isUsed(2))
        bank.remove(at: 1)
        #expect(bank.sentence == "Me Pablo")
        #expect(!bank.isUsed(2))
        #expect(bank.answer == .text("Me Pablo"))
    }

    @Test func aGapSplitsAroundItsMarker() {
        let gap = GapText("Me ___ Lucía.")
        #expect(gap.before == "Me ")
        #expect(gap.after == " Lucía.")
        #expect(gap.filled(with: "llamo") == "Me llamo Lucía.")
        #expect(gap.filled(with: nil) == "Me … Lucía.")
    }

    @Test func todaysGoalProgressIsCapped() throws {
        var stats: StudyStats = try GuidedFixtures.decode("guided-completion", as: GuidedCompletion.self).stats
        stats.todayXp = 45
        stats.dailyGoal = 30
        #expect(stats.goalProgress == 1)
        stats.todayXp = 15
        #expect(stats.goalProgress == 0.5)
    }

    @Test func attemptsAreRememberedPerLessonAndTest() {
        #expect(PlayRequest.lesson(4).cacheKey != PlayRequest.test(unit: 4).cacheKey)
    }
}

@MainActor struct GuidedCacheTests {
    @Test func theCourseTextsAreCachedByInterfaceLanguage() {
        #expect(Session.guidedCatalogueKey(language: "en") != Session.guidedCatalogueKey(language: "fr"))
        #expect(Session.guidedPathKey("es-en", language: "fr") != Session.guidedPathKey("es-en", language: "es"))
        #expect(Session.guidedPathKey("es-en", language: "fr") != Session.guidedPathKey("it-en", language: "fr"))
        #expect(Session.dashboardKey.hasSuffix(APIClient.acceptLanguage))
    }
}
