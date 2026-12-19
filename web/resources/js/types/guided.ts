/** Guided courses, as the server sends them (see actions/guided.go). */

export interface GuidedCourse {
    id: number;
    slug: string;
    language: string;
    source_language: string;
    title: string;
    description: string;
    cefr: string;
}

export interface CourseSummary extends GuidedCourse {
    units_count: number;
    lessons_count: number;
    completed_count: number;
    enrolled: boolean;
}

export type PathState = 'locked' | 'available' | 'completed';

export interface PathLesson {
    id: number;
    slug: string;
    title: string;
    position: number;
    state: PathState;
    tested_out: boolean;
    times: number;
    exercises_count: number;
}

export interface PathUnit {
    id: number;
    slug: string;
    position: number;
    title: string;
    description: string;
    cefr: string;
    /** The section of the path the unit is in: its level, the first of a range (A1 for A1–A2). */
    level: string;
    /** The section's name in the interface language (Beginner, or the course's own). */
    level_title: string;
    state: PathState;
    words_count: number;
    lessons: PathLesson[];
    reading_title: string;
    reading_lesson_id: number | null;
}

/** Consecutive units of a path at the same level, shown under one header. */
export interface PathSection {
    level: string;
    title: string;
    units: PathUnit[];
}

export interface Path {
    course: GuidedCourse;
    units: PathUnit[];
    next: PathLesson | null;
    enrolled: boolean;
}

export interface StudyDay {
    day: string;
    xp: number;
    frozen: boolean;
    goal_met: boolean;
}

export interface StudyStats {
    streak: number;
    longest: number;
    freezes: number;
    studied_today: boolean;
    today_xp: number;
    daily_goal: number;
    goal_met: boolean;
    total_xp: number;
    week: StudyDay[];
}

export interface CourseProgress {
    slug: string;
    title: string;
    language: string;
    lessons_count: number;
    completed_count: number;
    next: PathLesson | null;
}

export type ExerciseType = 'choose' | 'translate' | 'build' | 'match' | 'gap' | 'listen' | 'speak';

export interface Gloss {
    text: string;
    gloss: string;
    new: boolean;
}

/** An exercise as the player shows it: never with its answer. */
export interface ExerciseView {
    id: number;
    key: string;
    type: ExerciseType;
    prompt?: string;
    prompt_language: string;
    answer_language: string;
    choices?: string[];
    tiles?: string[];
    pairs?: [string, string][];
    text?: string;
    translation?: string;
    mode?: 'pick' | 'type';
    words: Gloss[] | null;
}

export interface AttemptView {
    id: number;
    kind: 'lesson' | 'test';
    course: GuidedCourse;
    unit: { id: number; title: string };
    lesson: { id: number; title: string; tip: string | null } | null;
    new_words: Gloss[] | null;
    exercises: ExerciseView[];
    pass_mark: number;
}

export interface GivenAnswer {
    id: number;
    exercise_id: number;
    given: string;
    verdict: Verdict;
    /** Given in the retry round: a second answer to its exercise. */
    retry: boolean;
    /** This answer sent its exercise back for a second try at the end of the lesson. */
    comes_back: boolean;
}

export type Verdict = 'correct' | 'near_miss' | 'wrong' | 'skipped';

export interface AnswerResult {
    verdict: Verdict;
    expected: string;
    note: '' | 'typo' | 'accent' | 'spelling' | 'speech' | 'match';
    retry: boolean;
}

/** What the player sends for one exercise. */
export interface Answer {
    answer?: string;
    pairs?: [string, string][];
    mistakes?: number;
    skipped?: boolean;
}

export interface Mistake {
    exercise_id: number;
    type: ExerciseType;
    prompt: string;
    given: string;
    expected: string;
}

export interface Completion {
    attempt_id: number;
    unit_id: number;
    kind: 'lesson' | 'test';
    score: number;
    total: number;
    passed: boolean;
    xp: number;
    words_added: number;
    mistakes: Mistake[] | null;
    unit_completed: boolean;
    next: PathLesson | null;
    course_slug: string;
    stats: StudyStats;
}
