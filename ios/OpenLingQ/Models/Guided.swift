import Foundation

// The guided courses' types, as `/api/v1/guided…` sends them.

/// XP, the daily goal and the streak, for everything one studies.
struct StudyStats: Codable, Hashable, Sendable {
    struct Day: Codable, Hashable, Sendable {
        let day: String
        let xp: Int
        let frozen: Bool
        let goalMet: Bool

        var date: Date? {
            try? Date.ISO8601FormatStyle().year().month().day().parse(day)
        }
    }

    var streak: Int
    var longest: Int
    var freezes: Int
    var studiedToday: Bool
    var todayXp: Int
    var dailyGoal: Int
    var goalMet: Bool
    var totalXp: Int
    /// The last seven days, oldest first, ending today.
    var week: [Day]

    /// Today's progress towards the goal, from 0 to 1.
    var goalProgress: Double {
        min(1, Double(todayXp) / Double(max(1, dailyGoal)))
    }

    /// The goals one can choose, when the server hasn't said.
    static let defaultGoals = [10, 20, 30, 50]
}

struct GuidedCourse: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let slug: String
    /// The language taught.
    let language: String
    /// The language it is taught from.
    let sourceLanguage: String
    let title: String
    let description: String
    let cefr: String
}

/// A course in the catalogue, with how far one is.
struct CourseSummary: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let slug: String
    let language: String
    let sourceLanguage: String
    let title: String
    let description: String
    let cefr: String
    let unitsCount: Int
    let lessonsCount: Int
    let completedCount: Int
    let enrolled: Bool

    var started: Bool { completedCount > 0 || enrolled }
    var progress: Double { lessonsCount == 0 ? 0 : Double(completedCount) / Double(lessonsCount) }
}

struct GuidedCatalogue: Codable, Sendable {
    var courses: [CourseSummary]
    var stats: StudyStats
    var goals: [Int]
}

enum PathState: String, Codable, Sendable {
    case locked, available, completed

    init(from decoder: Decoder) throws {
        self = PathState(rawValue: try decoder.singleValueContainer().decode(String.self)) ?? .locked
    }
}

struct PathLesson: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let slug: String
    let title: String
    let position: Int
    var state: PathState
    /// Completed by passing the unit test.
    var testedOut: Bool
    /// How many times it was finished.
    var times: Int
    let exercisesCount: Int
}

struct PathUnit: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let slug: String
    let position: Int
    let title: String
    let description: String
    let cefr: String
    /// The section of the path the unit is in: its level, or the first of a range
    /// (A1 for A1–A2). Older servers leave it out.
    var level: String? = nil
    /// The section's name in the interface language (Beginner, or the course's own).
    var levelTitle: String? = nil
    var state: PathState
    let wordsCount: Int
    var lessons: [PathLesson]
    let readingTitle: String
    /// The library lesson of the reading, once opened.
    var readingLessonId: Int?
}

/// Consecutive units of a path at the same level, shown under one header.
struct PathSection: Hashable, Identifiable, Sendable {
    let level: String
    let title: String
    var units: [PathUnit]

    var id: Int { units.first?.id ?? 0 }
    var lessons: [PathLesson] { units.flatMap(\.lessons) }
    var completedCount: Int { lessons.count { $0.state == .completed } }
    /// Every lesson done: the section starts folded.
    var finished: Bool { !lessons.isEmpty && completedCount == lessons.count }

    static func group(_ units: [PathUnit]) -> [PathSection] {
        var sections: [PathSection] = []
        for unit in units {
            let level = unit.level ?? ""
            if let last = sections.indices.last, sections[last].level == level {
                sections[last].units.append(unit)
            } else {
                sections.append(PathSection(level: level, title: unit.levelTitle ?? "", units: [unit]))
            }
        }
        return sections
    }
}

/// A course's units and lessons, with what is open.
struct GuidedPath: Codable, Sendable {
    var course: GuidedCourse
    var units: [PathUnit]
    /// The lesson to play next; nil once all are done.
    var next: PathLesson?
    var enrolled: Bool
    var stats: StudyStats?

    var lessons: [PathLesson] { units.flatMap(\.lessons) }
    /// The units grouped into the path's level sections, in order.
    var sections: [PathSection] { PathSection.group(units) }
    var completedCount: Int { lessons.count { $0.state == .completed } }
}

/// The course played last in the study language, on the dashboard.
struct CourseProgress: Codable, Hashable, Sendable {
    let slug: String
    let title: String
    let language: String
    let lessonsCount: Int
    let completedCount: Int
    let next: PathLesson?
}

/// A word on screen with its meaning in the source language.
struct Gloss: Codable, Hashable, Sendable {
    let text: String
    let gloss: String
    /// First taught in this lesson.
    let new: Bool
}

enum ExerciseType: String, Codable, Sendable {
    case choose, translate, build, match, gap, listen, speak
}

/// An exercise as the player shows it, never with its answer.
struct Exercise: Codable, Hashable, Identifiable, Sendable {
    let id: Int
    let key: String
    let type: ExerciseType
    var prompt: String?
    let promptLanguage: String
    let answerLanguage: String
    var choices: [String]?
    var tiles: [String]?
    /// For `match`: target word and meaning.
    var pairs: [[String]]?
    var text: String?
    var translation: String?
    /// For `listen`: `pick` chooses the sentence, `type` writes it.
    var mode: String?
    var words: [Gloss]?

    /// Whether the learner may skip it, when they can't listen or speak now.
    var skippable: Bool { type == .listen || type == .speak }
    var picksFromChoices: Bool { !(choices ?? []).isEmpty }
}

struct Attempt: Codable, Identifiable, Sendable {
    enum Kind: String, Codable, Sendable { case lesson, test }

    struct Unit: Codable, Sendable {
        let id: Int
        let title: String
    }

    struct Lesson: Codable, Sendable {
        let id: Int
        let title: String
        /// A short grammar or usage note to show first.
        let tip: String?
    }

    let id: Int
    let kind: Kind
    let course: GuidedCourse
    let unit: Unit
    /// Nil for a unit test.
    let lesson: Lesson?
    /// The words the lesson teaches, to show before it starts.
    let newWords: [Gloss]?
    let exercises: [Exercise]
    /// The share of first answers a unit test needs.
    let passMark: Double
}

enum Verdict: String, Codable, Sendable {
    case correct, nearMiss = "near_miss", wrong, skipped

    /// A near miss counts as right.
    var isRight: Bool { self == .correct || self == .nearMiss }
}

/// An answer already given, to carry on an attempt after a restart.
struct GivenAnswer: Codable, Sendable {
    let id: Int?
    let exerciseId: Int
    let given: String?
    let verdict: Verdict
    /// Given in the retry round.
    let retry: Bool?
    /// This answer sent its exercise back for a second try. Missing from older servers.
    var comesBack: Bool? = nil
}

struct AttemptProgress: Codable, Sendable {
    let attempt: Attempt
    let answers: [GivenAnswer]
    /// The exercises waiting for their second try, in order. Older servers leave
    /// it out: the app works it out from the answers then.
    var dueAgain: [Int]? = nil
    let finished: Bool
}

/// What the learner answers: text, a choice or tiles joined by spaces in
/// `answer`; for `match`, the pairs and the wrong tries on the way.
struct AnswerDraft: Codable, Equatable, Sendable {
    var answer: String?
    var pairs: [[String]]?
    var mistakes: Int?
    var skipped: Bool?

    static func text(_ text: String) -> AnswerDraft { AnswerDraft(answer: text) }
    static let skip = AnswerDraft(skipped: true)
}

struct AnswerResult: Codable, Equatable, Sendable {
    enum Note: String, Codable, Sendable {
        case none = "", typo, accent, spelling, speech, match

        /// A note this app doesn't know yet shows as no note, with the expected answer.
        init(from decoder: Decoder) throws {
            self = Note(rawValue: try decoder.singleValueContainer().decode(String.self)) ?? .none
        }
    }

    let verdict: Verdict
    /// The answer as written in the course (empty for match).
    let expected: String
    let note: Note
    /// Wrong on the first try in a lesson: it comes back at the end.
    let retry: Bool

    /// Whether to show the expected answer: after a mistake, or a pass with a slip.
    var showsExpected: Bool {
        !expected.isEmpty && (verdict != .correct || note != .none)
    }
}

/// What finishing a lesson or a test earned.
struct GuidedCompletion: Codable, Sendable {
    struct Mistake: Codable, Hashable, Sendable {
        let exerciseId: Int
        let type: String
        let prompt: String
        let given: String
        let expected: String
    }

    let attemptId: Int
    let unitId: Int
    let kind: Attempt.Kind
    /// Right on the first try.
    let score: Int
    /// Exercises counted (skipped ones aren't).
    let total: Int
    let passed: Bool
    let xp: Int
    let wordsAdded: Int
    let mistakes: [Mistake]?
    let unitCompleted: Bool
    let next: PathLesson?
    let courseSlug: String
    let stats: StudyStats
}
