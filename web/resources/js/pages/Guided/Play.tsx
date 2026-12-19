import { Link, router, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';

import { timeZone } from '@/components/guided/study-stats';
import {
    AlertCircleIcon,
    ArrowRightIcon,
    AwardIcon,
    CircleCheckIcon,
    FlameIcon,
    MicIcon,
    RepeatIcon,
    TriangleAlertIcon,
    Volume2Icon,
    XIcon,
} from '@/components/icons';
import { Illustration } from '@/components/illustration';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { InsetCard } from '@/components/ui/inset-card';
import { Kbd } from '@/components/ui/kbd';
import { Progress } from '@/components/ui/progress';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { postJSON } from '@/lib/api';
import { canRunVoz, loadVoz, vozLanguages } from '@/lib/desertant';
import { useI18n, useLanguageName } from '@/lib/i18n';
import { stopSpeaking, useSpeech } from '@/lib/speech';
import { cn } from '@/lib/utils';
import type { Answer, AnswerResult, AttemptView, Completion, ExerciseView, GivenAnswer, Gloss } from '@/types/guided';

interface Props {
    attempt: AttemptView;
    answers: GivenAnswer[];
    /** The exercises waiting for their second try, in order. */
    due_again: number[];
    finished: boolean;
}

/**
 * The exercises still to play: those not answered yet, then the ones missed
 * on the first try of a lesson, which come back once at the end. The server
 * says which are due again, so a reload carries on with the retry round.
 */
function remainingQueue(attempt: AttemptView, answers: GivenAnswer[], dueAgain: number[]) {
    const answered = new Set(answers.map((answer) => answer.exercise_id));
    const fresh = attempt.exercises.filter((view) => !answered.has(view.id));
    const again = dueAgain.flatMap((id) => attempt.exercises.filter((view) => view.id === id));

    return { queue: [...fresh, ...again], done: attempt.exercises.length - fresh.length, retryFrom: fresh.length };
}

export default function Play({ attempt, answers, due_again: dueAgain, finished }: Props) {
    const { t, format } = useI18n();
    const initial = useMemo(() => remainingQueue(attempt, answers, dueAgain), [attempt, answers, dueAgain]);
    const [queue, setQueue] = useState(initial.queue);
    const [position, setPosition] = useState(0);
    const [intro, setIntro] = useState(attempt.kind === 'lesson' && answers.length === 0);
    const [completion, setCompletion] = useState<Completion | null>(null);
    const [error, setError] = useState<string | null>(null);
    const finishing = useRef(false);
    const courseHref = `/guided/courses/${attempt.course.slug}`;
    // A voice already downloaded starts while the reader looks at the lesson's intro.
    useSpeech(attempt.course.language, { warm: true });

    const finish = useCallback(() => {
        if (finishing.current) {
            return;
        }
        finishing.current = true;
        setError(null);
        postJSON<Completion>(`/guided/attempts/${attempt.id}/completion`, { time_zone: timeZone() })
            .then(setCompletion)
            .catch(() => setError(t.app.guided.player.error))
            .finally(() => (finishing.current = false));
    }, [attempt.id, t]);

    const current = queue[position];
    useEffect(() => {
        if ((finished || !current) && !completion) {
            finish();
        }
    }, [finished, current, completion, finish]);

    const title =
        attempt.kind === 'test'
            ? format(t.app.guided.player.test, { title: attempt.unit.title })
            : (attempt.lesson?.title ?? attempt.unit.title);

    let body: ReactNode;
    if (completion) {
        body = <Results completion={completion} attempt={attempt} courseHref={courseHref} />;
    } else if (!current || finished) {
        body = (
            <div className="flex flex-col items-center gap-3 py-12 text-muted-foreground" role="status">
                {error ? (
                    <>
                        <p>{error}</p>
                        <Button onClick={finish}>{t.app.guided.results.again}</Button>
                    </>
                ) : (
                    <Spinner />
                )}
            </div>
        );
    } else if (intro) {
        body = <Intro attempt={attempt} onBegin={() => setIntro(false)} />;
    } else {
        const done = initial.done + position;
        const total = initial.done + queue.length;
        body = (
            <>
                <div className="flex items-center gap-3 text-sm text-muted-foreground">
                    <Progress
                        value={(done / Math.max(1, total)) * 100}
                        className="flex-1"
                        aria-label={format(t.app.guided.player.position, { number: done + 1, total })}
                    />
                    <span className="tabular-nums" aria-hidden="true">
                        {done + 1}/{total}
                    </span>
                </div>
                <VoiceProgress language={attempt.course.language} />
                {position >= initial.retryFrom && (
                    <p className="flex items-center gap-1.5 text-sm font-medium">
                        <RepeatIcon className="size-4" />
                        {t.app.guided.player.retryRound}
                    </p>
                )}
                <ExerciseCard
                    // A fresh card for each turn, even when an exercise comes back.
                    key={`${position}-${current.id}`}
                    attempt={attempt}
                    view={current}
                    number={done + 1}
                    total={total}
                    onResult={(result) => {
                        if (result.retry) {
                            setQueue((rest) => [...rest, current]);
                        }
                    }}
                    onNext={() => setPosition((n) => n + 1)}
                />
            </>
        );
    }

    return (
        <AppLayout
            title={title}
            parent={
                <Link href={courseHref} className="hover:text-foreground">
                    {attempt.course.title}
                </Link>
            }
            actions={
                !completion && (
                    <Button variant="ghost" size="sm" nativeButton={false} render={<Link href={courseHref} />}>
                        <XIcon />
                        <span className="max-sm:sr-only">{t.app.guided.player.quit}</span>
                    </Button>
                )
            }
        >
            <div className="mx-auto flex w-full max-w-2xl flex-col gap-4">{body}</div>
        </AppLayout>
    );
}

/** Before a lesson: its tip, and the words it teaches. */
function Intro({ attempt, onBegin }: { attempt: AttemptView; onBegin: () => void }) {
    const { t } = useI18n();
    const button = useRef<HTMLButtonElement>(null);
    useEffect(() => button.current?.focus(), []);

    return (
        <InsetCard
            title={attempt.lesson?.title}
            description={attempt.unit.title}
            footer={
                <span className="flex w-full items-center justify-end gap-2">
                    <Kbd>{t.app.guided.player.enterKey}</Kbd>
                    <Button ref={button} onClick={onBegin}>
                        {t.app.guided.player.begin}
                        <ArrowRightIcon />
                    </Button>
                </span>
            }
        >
            {attempt.lesson?.tip && (
                <div className="rounded-lg bg-muted/60 px-3 py-2.5">
                    <h2 className="text-sm font-medium">{t.app.guided.player.tip}</h2>
                    <p className="text-sm text-pretty">{attempt.lesson.tip}</p>
                </div>
            )}
            {attempt.new_words && attempt.new_words.length > 0 && (
                <div className="flex flex-col gap-2">
                    <h2 className="text-sm font-medium">{t.app.guided.player.newWords}</h2>
                    <dl className="grid gap-x-4 gap-y-1.5 sm:grid-cols-2">
                        {attempt.new_words.map((word) => (
                            <div key={word.text} className="flex items-baseline gap-2">
                                <dt lang={attempt.course.language} className="flex items-center gap-1 font-medium">
                                    {word.text}
                                    <ListenButton text={word.text} language={attempt.course.language} small />
                                </dt>
                                <dd lang={attempt.course.source_language} className="text-muted-foreground">
                                    {word.gloss}
                                </dd>
                            </div>
                        ))}
                    </dl>
                </div>
            )}
        </InsetCard>
    );
}

function ListenButton({
    text,
    language,
    slowly,
    small,
}: {
    text: string;
    language: string;
    slowly?: boolean;
    small?: boolean;
}) {
    const { t } = useI18n();
    const speech = useSpeech(language);
    if (!speech.available) {
        return null;
    }
    const label = slowly ? t.app.guided.player.listenSlowly : t.app.guided.player.listen;
    const loading = speech.phonon && (speech.state.step === 'downloading' || speech.state.step === 'starting');

    return (
        <Button
            type="button"
            variant={small ? 'ghost' : 'outline'}
            size={small ? 'icon-xs' : 'lg'}
            aria-label={small ? `${label}: ${text}` : label}
            aria-busy={loading || undefined}
            onClick={() => void speech.speak(text, slowly)}
        >
            {loading ? <Spinner /> : <Volume2Icon />}
            {!small && <span>{label}</span>}
        </Button>
    );
}

/**
 * While the course's on-device voice downloads the first time (it is kept
 * for later visits), or starts, say so: the first sentence waits for it.
 */
function VoiceProgress({ language }: { language: string }) {
    const { t, format } = useI18n();
    const { state } = useSpeech(language);
    if (state.step !== 'downloading' && state.step !== 'starting') {
        return null;
    }
    const percent = state.step === 'downloading' && state.progress !== null ? Math.round(state.progress * 100) : null;

    return (
        <div role="status" className="flex flex-col gap-1.5 rounded-lg bg-muted/60 px-3 py-2.5 text-sm">
            <p className="flex items-center gap-2">
                <Spinner />
                {state.step === 'downloading'
                    ? percent !== null
                        ? format(t.app.guided.player.voiceDownloading, { percent })
                        : t.app.guided.player.voiceDownloadingUnknown
                    : t.app.guided.player.voiceStarting}
            </p>
            {percent !== null && <Progress value={percent} aria-label={t.app.guided.player.voiceProgress} />}
        </div>
    );
}

/** The meanings of the words in a target-language text, under it. */
function Glossary({
    words,
    language,
    glossLanguage,
}: {
    words: Gloss[] | null;
    language: string;
    glossLanguage: string;
}) {
    const { t } = useI18n();
    if (!words || words.length === 0) {
        return null;
    }

    return (
        <details className="group text-sm">
            <summary className="cursor-pointer text-muted-foreground select-none hover:text-foreground">
                {t.app.guided.player.glossary}
            </summary>
            <dl className="mt-2 grid gap-x-4 gap-y-1 sm:grid-cols-2">
                {words.map((word) => (
                    <div key={word.text} className="flex items-baseline gap-2">
                        <dt lang={language} className="font-medium">
                            {word.text}
                        </dt>
                        <dd lang={glossLanguage} className="text-muted-foreground">
                            {word.gloss}
                        </dd>
                    </div>
                ))}
            </dl>
        </details>
    );
}

/** A language's name to use inside a sentence: lower case in French and Spanish. */
function useLanguageInSentence() {
    const { locale } = useI18n();
    const languageName = useLanguageName();

    return (code: string) => {
        const name = languageName(code, code);
        return locale === 'en' ? name : name.toLocaleLowerCase(locale);
    };
}

interface CardProps {
    attempt: AttemptView;
    view: ExerciseView;
    number: number;
    total: number;
    onResult: (result: AnswerResult) => void;
    onNext: () => void;
}

/** One exercise: the question, the answer being made, then the verdict. */
function ExerciseCard({ attempt, view, number, total, onResult, onNext }: CardProps) {
    const { t, format } = useI18n();
    const [draft, setDraft] = useState<Answer | null>(null);
    const [result, setResult] = useState<AnswerResult | null>(null);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const heading = useRef<HTMLHeadingElement>(null);
    // The next exercise cuts off whatever this one was saying.
    useEffect(() => stopSpeaking, []);
    const next = useRef<HTMLButtonElement>(null);
    const form = useRef<HTMLFormElement>(null);

    // Enter checks the answer from anywhere, not only from a text field: after
    // picking a choice with a number key, focus is on the page, not a field.
    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            const target = event.target as HTMLElement | null;
            if (event.key !== 'Enter' || target?.closest('input, textarea, button, a, select, summary')) {
                return;
            }
            event.preventDefault();
            form.current?.requestSubmit();
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, []);

    useEffect(() => {
        if (!['translate', 'gap', 'listen'].includes(view.type) || view.choices) {
            heading.current?.focus();
        }
    }, [view]);
    useEffect(() => {
        if (result) {
            next.current?.focus();
        }
    }, [result]);

    const submit = useCallback(
        (answer: Answer) => {
            if (sending || result) {
                return;
            }
            setSending(true);
            setError(null);
            postJSON<AnswerResult>(`/guided/attempts/${attempt.id}/answers`, { exercise_id: view.id, ...answer })
                .then((verdict) => {
                    setResult(verdict);
                    onResult(verdict);
                })
                .catch(() => setError(t.app.guided.player.error))
                .finally(() => setSending(false));
        },
        [attempt.id, view.id, sending, result, onResult, t],
    );

    const instruction = useInstruction(view);
    const skippable = view.type === 'listen' || view.type === 'speak';
    const props = { view, attempt, disabled: result !== null || sending, onDraft: setDraft, onSubmit: submit, result };

    return (
        <form
            ref={form}
            aria-label={format(t.app.guided.player.position, { number, total })}
            onSubmit={(event) => {
                event.preventDefault();
                if (result) {
                    onNext();
                } else if (draft) {
                    submit(draft);
                }
            }}
        >
            <InsetCard
                title={
                    <span ref={heading} tabIndex={-1} className="outline-none">
                        {instruction}
                    </span>
                }
                footer={
                    result ? (
                        <span className="flex w-full items-center justify-end gap-2">
                            <Kbd>{t.app.guided.player.enterKey}</Kbd>
                            <Button ref={next} type="submit">
                                {t.app.guided.player.next}
                                <ArrowRightIcon />
                            </Button>
                        </span>
                    ) : (
                        <span className="flex w-full flex-wrap items-center justify-between gap-2">
                            {skippable ? (
                                <Button
                                    type="button"
                                    variant="ghost"
                                    size="sm"
                                    disabled={sending}
                                    onClick={() => submit({ skipped: true })}
                                >
                                    {view.type === 'listen'
                                        ? t.app.guided.player.cantListen
                                        : t.app.guided.player.cantSpeak}
                                </Button>
                            ) : (
                                <span />
                            )}
                            {view.type !== 'match' && (
                                <span className="flex items-center gap-2">
                                    <Kbd>{t.app.guided.player.enterKey}</Kbd>
                                    <Button type="submit" disabled={!draft || sending}>
                                        {sending && <Spinner />}
                                        {t.app.guided.player.check}
                                    </Button>
                                </span>
                            )}
                        </span>
                    )
                }
            >
                <ExerciseBody {...props} />
                {error && (
                    <p role="alert" className="flex items-center gap-1.5 text-sm text-destructive">
                        <AlertCircleIcon className="size-4" />
                        {error}
                    </p>
                )}
                <div aria-live="polite" role="status">
                    {result && (
                        <Feedback
                            result={result}
                            language={view.answer_language}
                            target={view.answer_language === attempt.course.language}
                        />
                    )}
                </div>
            </InsetCard>
        </form>
    );
}

function useInstruction(view: ExerciseView) {
    const { t, format } = useI18n();
    const voice = useSpeech(view.prompt_language).available;
    const inSentence = useLanguageInSentence();
    const copy = t.app.guided.player.instructions;
    const language = inSentence(view.answer_language);

    switch (view.type) {
        case 'choose':
            return copy.choose;
        case 'translate':
            return format(copy.translate, { language });
        case 'build':
            return format(copy.build, { language });
        case 'match':
            return copy.match;
        case 'gap':
            return view.choices ? copy.gapChoose : copy.gap;
        case 'listen':
            if (!voice) {
                return view.mode === 'pick'
                    ? copy.listenPickText
                    : format(copy.translate, { language: inSentence(view.prompt_language) });
            }
            return view.mode === 'pick' ? copy.listenPick : copy.listenType;
        case 'speak':
            return copy.speak;
    }
}

interface BodyProps {
    view: ExerciseView;
    attempt: AttemptView;
    disabled: boolean;
    result: AnswerResult | null;
    onDraft: (answer: Answer | null) => void;
    onSubmit: (answer: Answer) => void;
}

function ExerciseBody(props: BodyProps) {
    switch (props.view.type) {
        case 'choose':
            return (
                <>
                    <Prompt view={props.view} glossLanguage={props.attempt.course.source_language} />
                    <Choices {...props} choices={props.view.choices ?? []} language={props.view.answer_language} />
                </>
            );
        case 'translate':
            return (
                <>
                    <Prompt view={props.view} glossLanguage={props.attempt.course.source_language} />
                    <TypedAnswer {...props} language={props.view.answer_language} />
                </>
            );
        case 'build':
            return (
                <>
                    <Prompt view={props.view} glossLanguage={props.attempt.course.source_language} />
                    <WordBank {...props} />
                </>
            );
        case 'match':
            return <Match {...props} />;
        case 'gap':
            return <Gap {...props} />;
        case 'listen':
            return <Listen {...props} />;
        case 'speak':
            return <Speak {...props} />;
    }
}

function Prompt({ view, glossLanguage }: { view: ExerciseView; glossLanguage: string }) {
    const target = view.prompt_language !== glossLanguage;

    return (
        <div className="flex flex-col gap-2">
            <p lang={view.prompt_language} className="flex items-center gap-2 text-2xl leading-snug text-pretty">
                {target && <ListenButton text={view.prompt ?? ''} language={view.prompt_language} small />}
                {view.prompt}
            </p>
            {target && <Glossary words={view.words} language={view.prompt_language} glossLanguage={glossLanguage} />}
        </div>
    );
}

/** Buttons for picking one answer; the number keys pick them too. */
function Choices({
    choices,
    language,
    disabled,
    result,
    onDraft,
}: BodyProps & {
    choices: string[];
    language: string;
}) {
    const [picked, setPicked] = useState<number | null>(null);
    const pick = useCallback(
        (index: number) => {
            setPicked(index);
            onDraft({ answer: choices[index] });
        },
        [choices, onDraft],
    );

    useEffect(() => {
        if (disabled) {
            return;
        }
        const onKey = (event: KeyboardEvent) => {
            if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) {
                return;
            }
            const index = Number(event.key) - 1;
            if (Number.isInteger(index) && index >= 0 && index < choices.length) {
                pick(index);
            }
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, [choices, disabled, pick]);

    return (
        <div role="radiogroup" className="grid gap-2 sm:grid-cols-2">
            {choices.map((choice, index) => {
                const chosen = picked === index;
                const wrong = chosen && result?.verdict === 'wrong';

                return (
                    <button
                        key={choice}
                        type="button"
                        role="radio"
                        aria-checked={chosen}
                        disabled={disabled}
                        onClick={() => pick(index)}
                        className={cn(
                            'flex items-center gap-3 rounded-lg border bg-background px-3 py-3 text-left text-base transition-colors hover:border-foreground/30 hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:cursor-default',
                            chosen && 'border-primary bg-primary/5 ring-1 ring-primary',
                            wrong && 'border-destructive ring-destructive',
                        )}
                    >
                        <Kbd aria-hidden="true">{index + 1}</Kbd>
                        <span lang={language} className="flex-1">
                            {choice}
                        </span>
                    </button>
                );
            })}
        </div>
    );
}

function TypedAnswer({ language, disabled, onDraft }: BodyProps & { language: string }) {
    const { t, format } = useI18n();
    const inSentence = useLanguageInSentence();
    const [text, setText] = useState('');

    return (
        <Input
            autoFocus
            lang={language}
            value={text}
            disabled={disabled}
            autoComplete="off"
            autoCorrect="off"
            autoCapitalize="off"
            spellCheck={false}
            className="h-11 text-base"
            aria-label={t.app.guided.player.typeAnswer}
            placeholder={format(t.app.guided.player.typeIn, { language: inSentence(language) })}
            onChange={(event) => {
                setText(event.target.value);
                onDraft(event.target.value.trim() ? { answer: event.target.value } : null);
            }}
        />
    );
}

/** Builds a sentence from tiles: a tile moves to the sentence, and back. */
function WordBank({ view, disabled, onDraft }: BodyProps) {
    const { t, format } = useI18n();
    const tiles = view.tiles ?? [];
    const [chosen, setChosen] = useState<number[]>([]);
    const update = (next: number[]) => {
        setChosen(next);
        onDraft(next.length ? { answer: next.map((index) => tiles[index]).join(' ') } : null);
    };

    return (
        <div className="flex flex-col gap-3">
            <div>
                <h3 className="sr-only">{t.app.guided.player.yourSentence}</h3>
                <ul
                    lang={view.answer_language}
                    className="flex min-h-14 flex-wrap items-center gap-2 border-b-2 border-dashed pb-2"
                    aria-label={t.app.guided.player.yourSentence}
                >
                    {chosen.length === 0 && (
                        <li className="text-sm text-muted-foreground">{t.app.guided.player.emptySentence}</li>
                    )}
                    {chosen.map((index, at) => (
                        <li key={index}>
                            <Button
                                type="button"
                                variant="secondary"
                                disabled={disabled}
                                aria-label={format(t.app.guided.player.remove, { word: tiles[index] })}
                                onClick={() => update(chosen.filter((_, i) => i !== at))}
                            >
                                {tiles[index]}
                            </Button>
                        </li>
                    ))}
                </ul>
            </div>
            <div>
                <h3 className="sr-only">{t.app.guided.player.wordBank}</h3>
                <ul
                    lang={view.answer_language}
                    className="flex flex-wrap gap-2"
                    aria-label={t.app.guided.player.wordBank}
                >
                    {tiles.map((tile, index) => {
                        const used = chosen.includes(index);

                        return (
                            <li key={index}>
                                <Button
                                    type="button"
                                    variant="outline"
                                    disabled={disabled || used}
                                    aria-label={format(t.app.guided.player.add, { word: tile })}
                                    className={cn(used && 'opacity-30')}
                                    onClick={() => update([...chosen, index])}
                                >
                                    {tile}
                                </Button>
                            </li>
                        );
                    })}
                </ul>
            </div>
        </div>
    );
}

/** A stable shuffle, so a pair's two halves don't line up. */
function shuffle<T>(items: T[], seed: number): T[] {
    const out = [...items];
    let state = seed || 1;
    for (let i = out.length - 1; i > 0; i--) {
        state = (state * 1103515245 + 12345) % 2147483648;
        const j = state % (i + 1);
        [out[i], out[j]] = [out[j], out[i]];
    }

    return out;
}

/**
 * Pick a word, then its meaning, in either order. A right pair stays matched;
 * a wrong one is said aloud for screen readers and counted as a mistake.
 */
function Match({ view, attempt, disabled, onSubmit }: BodyProps) {
    const { t, format } = useI18n();
    const inSentence = useLanguageInSentence();
    const pairs = useMemo(() => view.pairs ?? [], [view.pairs]);
    const left = useMemo(
        () =>
            shuffle(
                pairs.map((pair) => pair[0]),
                view.id,
            ),
        [pairs, view.id],
    );
    const right = useMemo(
        () =>
            shuffle(
                pairs.map((pair) => pair[1]),
                view.id * 7 + 3,
            ),
        [pairs, view.id],
    );
    const [selected, setSelected] = useState<{ side: 0 | 1; text: string } | null>(null);
    const [matched, setMatched] = useState<[string, string][]>([]);
    const [mistakes, setMistakes] = useState(0);
    const [miss, setMiss] = useState<string | null>(null);
    const isMatched = (side: 0 | 1, text: string) => matched.some((pair) => pair[side] === text);

    const choose = (side: 0 | 1, text: string) => {
        setMiss(null);
        if (!selected || selected.side === side) {
            setSelected({ side, text });
            return;
        }
        const pair: [string, string] = side === 1 ? [selected.text, text] : [text, selected.text];
        setSelected(null);
        if (pairs.some((p) => p[0] === pair[0] && p[1] === pair[1])) {
            const next = [...matched, pair];
            setMatched(next);
            if (next.length === pairs.length) {
                onSubmit({ pairs: next, mistakes });
            }
        } else {
            setMistakes((n) => n + 1);
            setMiss(`${pair[0]} ≠ ${pair[1]}`);
        }
    };

    const column = (side: 0 | 1, items: string[], label: string, language: string) => (
        <div className="flex flex-col gap-2">
            <h3 className="text-xs font-medium text-muted-foreground">{label}</h3>
            <ul className="flex flex-col gap-2">
                {items.map((text) => {
                    const done = isMatched(side, text);
                    const active = selected?.side === side && selected.text === text;

                    return (
                        <li key={text}>
                            <button
                                type="button"
                                lang={language}
                                aria-pressed={active}
                                disabled={disabled || done}
                                onClick={() => choose(side, text)}
                                className={cn(
                                    'flex w-full items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2.5 text-left text-base transition-colors hover:border-foreground/30 hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none',
                                    active && 'border-primary bg-primary/5 ring-1 ring-primary',
                                    done && 'border-dashed text-muted-foreground hover:bg-background',
                                )}
                            >
                                <span>{text}</span>
                                {done && (
                                    <>
                                        <CircleCheckIcon className="size-4 text-emerald-600" />
                                        <span className="sr-only">{t.app.guided.player.matched}</span>
                                    </>
                                )}
                            </button>
                        </li>
                    );
                })}
            </ul>
        </div>
    );

    return (
        <div className="flex flex-col gap-3">
            <div className="grid grid-cols-2 gap-3">
                {column(
                    0,
                    left,
                    format(t.app.guided.player.matchLeft, { language: inSentence(attempt.course.language) }),
                    attempt.course.language,
                )}
                {column(1, right, t.app.guided.player.matchRight, attempt.course.source_language)}
            </div>
            <p aria-live="assertive" className="min-h-5 text-sm text-destructive">
                {miss && (
                    <span className="flex items-center gap-1.5">
                        <XIcon className="size-4" />
                        {miss}
                    </span>
                )}
            </p>
        </div>
    );
}

/** A sentence with a gap, to type into or to fill from choices. */
function Gap(props: BodyProps) {
    const { t } = useI18n();
    const { view, attempt, disabled, onDraft } = props;
    const [before, after] = (view.text ?? '').split('___');
    const [text, setText] = useState('');
    const [picked, setPicked] = useState<string | null>(null);

    return (
        <div className="flex flex-col gap-3">
            <p lang={view.prompt_language} className="text-2xl leading-relaxed text-pretty">
                {before}
                {view.choices ? (
                    <span className="mx-1 inline-block min-w-16 border-b-2 border-foreground/40 text-center">
                        {picked ?? <span className="sr-only">…</span>}
                    </span>
                ) : (
                    <Input
                        autoFocus
                        lang={view.prompt_language}
                        value={text}
                        disabled={disabled}
                        autoComplete="off"
                        autoCorrect="off"
                        autoCapitalize="off"
                        spellCheck={false}
                        aria-label={t.app.guided.player.typeAnswer}
                        className="mx-1 inline-flex h-10 w-40 align-baseline text-xl"
                        onChange={(event) => {
                            setText(event.target.value);
                            onDraft(event.target.value.trim() ? { answer: event.target.value } : null);
                        }}
                    />
                )}
                {after}
            </p>
            {view.translation && (
                <p lang={attempt.course.source_language} className="text-muted-foreground">
                    {view.translation}
                </p>
            )}
            <Glossary
                words={view.words}
                language={view.prompt_language}
                glossLanguage={attempt.course.source_language}
            />
            {view.choices && (
                <Choices
                    {...props}
                    choices={view.choices}
                    language={view.prompt_language}
                    onDraft={(answer) => {
                        setPicked(answer?.answer ?? null);
                        onDraft(answer);
                    }}
                />
            )}
        </div>
    );
}

/**
 * Hear a sentence, then pick it or type it. Without a voice for the language
 * the meaning stands in for the sound, so the exercise still teaches.
 */
function Listen(props: BodyProps) {
    const { view } = props;
    const language = view.prompt_language;
    const { available: voice, speak } = useSpeech(language);
    const text = view.text ?? '';

    useEffect(() => {
        if (voice) {
            void speak(text);
        }
    }, [voice, text, speak]);

    return (
        <div className="flex flex-col gap-4">
            {voice ? (
                <div className="flex flex-wrap gap-2">
                    <ListenButton text={text} language={language} />
                    <ListenButton text={text} language={language} slowly />
                </div>
            ) : (
                <p lang={props.attempt.course.source_language} className="text-2xl leading-snug text-pretty">
                    {view.translation}
                </p>
            )}
            {view.mode === 'pick' ? (
                <Choices {...props} choices={view.choices ?? []} language={language} />
            ) : (
                <TypedAnswer {...props} language={language} />
            )}
        </div>
    );
}

type Recording =
    | { step: 'idle' }
    | { step: 'recording' }
    | { step: 'downloading'; progress: number }
    | { step: 'transcribing' }
    | { step: 'heard'; text: string }
    | { step: 'failed' };

/**
 * Say the sentence: it is recorded and transcribed on the device with Voz,
 * then checked like any answer. Where Voz can't run, it can only be skipped.
 */
function Speak({ view, attempt, disabled, onDraft }: BodyProps) {
    const { t, format } = useI18n();
    const { desertant } = usePage().props;
    const language = view.prompt_language;
    const available =
        desertant.enabled &&
        vozLanguages.includes(language) &&
        typeof window !== 'undefined' &&
        typeof MediaRecorder !== 'undefined' &&
        !!navigator.mediaDevices &&
        canRunVoz();
    const [state, setState] = useState<Recording>({ step: 'idle' });
    const recorder = useRef<MediaRecorder | null>(null);

    useEffect(() => () => recorder.current?.stream.getTracks().forEach((track) => track.stop()), []);

    const start = async () => {
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            const media = new MediaRecorder(stream);
            const chunks: Blob[] = [];
            media.ondataavailable = (event) => chunks.push(event.data);
            media.onstop = async () => {
                stream.getTracks().forEach((track) => track.stop());
                try {
                    setState({ step: 'downloading', progress: 0 });
                    const voz = await loadVoz(desertant, (progress) => setState({ step: 'downloading', progress }));
                    setState({ step: 'transcribing' });
                    const heard = await voz.transcribe(new Blob(chunks, { type: media.mimeType }));
                    setState({ step: 'heard', text: heard.text.trim() });
                    onDraft(heard.text.trim() ? { answer: heard.text.trim() } : null);
                } catch {
                    setState({ step: 'failed' });
                }
            };
            recorder.current = media;
            media.start();
            setState({ step: 'recording' });
        } catch {
            setState({ step: 'failed' });
        }
    };

    return (
        <div className="flex flex-col gap-4">
            <p lang={language} className="flex items-center gap-2 text-2xl leading-snug text-pretty">
                <ListenButton text={view.text ?? ''} language={language} small />
                {view.text}
            </p>
            {view.translation && (
                <p lang={attempt.course.source_language} className="text-muted-foreground">
                    {view.translation}
                </p>
            )}
            <Glossary words={view.words} language={language} glossLanguage={attempt.course.source_language} />
            {available ? (
                <div className="flex flex-col gap-2">
                    {state.step === 'recording' ? (
                        <Button
                            type="button"
                            variant="destructive"
                            size="lg"
                            className="self-start"
                            onClick={() => recorder.current?.stop()}
                        >
                            <span
                                className="size-2 rounded-full bg-current motion-safe:animate-pulse"
                                aria-hidden="true"
                            />
                            {t.app.guided.player.stop}
                        </Button>
                    ) : (
                        <Button
                            type="button"
                            variant="outline"
                            size="lg"
                            className="self-start"
                            disabled={disabled || state.step === 'downloading' || state.step === 'transcribing'}
                            onClick={start}
                        >
                            <MicIcon />
                            {t.app.guided.player.record}
                        </Button>
                    )}
                    <p className="text-sm text-muted-foreground" aria-live="polite">
                        {state.step === 'downloading' &&
                            `${t.app.guided.player.downloading} ${Math.round(state.progress * 100)}%`}
                        {state.step === 'transcribing' && t.app.guided.player.transcribing}
                        {state.step === 'heard' && format(t.app.guided.player.heard, { text: state.text })}
                        {state.step === 'failed' && t.app.guided.player.micDenied}
                    </p>
                </div>
            ) : (
                <p className="text-sm text-muted-foreground">{t.app.guided.player.micDenied}</p>
            )}
        </div>
    );
}

/** The verdict, in words and with an icon as well as a colour. */
function Feedback({ result, language, target }: { result: AnswerResult; language: string; target: boolean }) {
    const { t } = useI18n();
    const copy = t.app.guided.player;
    const right = result.verdict === 'correct' || result.verdict === 'near_miss';
    const showExpected = result.expected && (result.verdict !== 'correct' || result.note !== '');

    return (
        <div
            className={cn(
                'flex gap-3 rounded-lg border px-3 py-2.5',
                right && 'border-emerald-600/40 bg-emerald-500/10',
                result.verdict === 'wrong' && 'border-destructive/40 bg-destructive/10',
                result.verdict === 'skipped' && 'bg-muted/60',
            )}
        >
            {right ? (
                <CircleCheckIcon className="mt-0.5 size-5 shrink-0 text-emerald-700 dark:text-emerald-400" />
            ) : result.verdict === 'wrong' ? (
                <TriangleAlertIcon className="mt-0.5 size-5 shrink-0 text-destructive" />
            ) : (
                <ArrowRightIcon className="mt-0.5 size-5 shrink-0 text-muted-foreground" />
            )}
            <div className="flex flex-col gap-0.5 text-sm">
                <p className="text-base font-medium">{copy.verdicts[result.verdict]}</p>
                {result.note && result.note !== 'match' && <p>{copy.notes[result.note]}</p>}
                {result.note === 'match' && <p>{copy.notes.match}</p>}
                {showExpected && (
                    <p>
                        {result.note === '' && <span className="text-muted-foreground">{copy.rightAnswer} </span>}
                        <span lang={language} className="font-medium">
                            {result.expected}
                        </span>
                        {target && (
                            <span className="ml-1 inline-flex align-middle">
                                <ListenButton text={result.expected} language={language} small />
                            </span>
                        )}
                    </p>
                )}
                {result.retry && <p className="text-muted-foreground">{copy.comesBack}</p>}
            </div>
        </div>
    );
}

function Results({
    completion,
    attempt,
    courseHref,
}: {
    completion: Completion;
    attempt: AttemptView;
    courseHref: string;
}) {
    const { t, format, plural, tag } = useI18n();
    const copy = t.app.guided.results;
    const [starting, setStarting] = useState(false);
    const next = useRef<HTMLSpanElement>(null);
    useEffect(() => next.current?.focus(), []);
    const percent = new Intl.NumberFormat(tag, { style: 'percent' }).format(attempt.pass_mark);
    const failedTest = completion.kind === 'test' && !completion.passed;

    return (
        <div className="flex flex-col gap-4">
            <InsetCard
                title={
                    <span ref={next} tabIndex={-1} className="text-xl outline-none">
                        {completion.kind === 'lesson' ? copy.lesson : completion.passed ? copy.passed : copy.failed}
                    </span>
                }
                description={failedTest ? format(copy.failedHint, { percent }) : undefined}
                action={<Illustration name={failedTest ? 'sprout' : 'star'} className="-mt-1 w-14 rotate-6" />}
                footer={
                    <span className="flex w-full flex-wrap items-center justify-end gap-2">
                        <Button variant="ghost" nativeButton={false} render={<Link href={courseHref} />}>
                            {copy.backToCourse}
                        </Button>
                        {completion.words_added > 0 && (
                            <Button variant="outline" nativeButton={false} render={<Link href="/review" />}>
                                {copy.review}
                            </Button>
                        )}
                        {completion.next && (
                            <Button
                                disabled={starting}
                                onClick={() => {
                                    setStarting(true);
                                    router.post(
                                        '/guided/attempts',
                                        { lesson_id: completion.next!.id },
                                        { onFinish: () => setStarting(false) },
                                    );
                                }}
                            >
                                {starting && <Spinner />}
                                {format(copy.next, { title: completion.next.title })}
                                <ArrowRightIcon />
                            </Button>
                        )}
                    </span>
                }
            >
                <ul className="grid gap-3 sm:grid-cols-3">
                    <Stat
                        icon={<AwardIcon className="size-5" />}
                        value={format(copy.score, { score: completion.score, total: completion.total })}
                    />
                    <Stat
                        icon={<FlameIcon className="size-5 text-orange-600 dark:text-orange-400" />}
                        value={`${format(copy.xp, { xp: completion.xp })} · ${plural(t.app.guided.stats.streak, completion.stats.streak)}`}
                    />
                    <Stat
                        icon={<CircleCheckIcon className="size-5" />}
                        value={plural(copy.wordsAdded, completion.words_added)}
                    />
                </ul>
                {completion.stats.goal_met && (
                    <p className="flex items-center gap-1.5 text-sm font-medium">
                        <Badge variant="secondary">{t.app.guided.stats.goalMet}</Badge>
                    </p>
                )}
            </InsetCard>

            {completion.mistakes && completion.mistakes.length > 0 && (
                <InsetCard title={copy.mistakes}>
                    <ul className="flex flex-col divide-y">
                        {completion.mistakes.map((mistake) => {
                            const exercise = attempt.exercises.find((view) => view.id === mistake.exercise_id);
                            const language = attempt.course.language;
                            return (
                                <li
                                    key={mistake.exercise_id}
                                    className="flex flex-col gap-0.5 py-2 text-sm first:pt-0 last:pb-0"
                                >
                                    <span
                                        lang={exercise?.prompt_language}
                                        className="flex items-center gap-1 font-medium"
                                    >
                                        {mistake.prompt}
                                        {exercise?.prompt_language === language && (
                                            <ListenButton text={mistake.prompt} language={language} small />
                                        )}
                                    </span>
                                    {mistake.given && (
                                        <span className="text-muted-foreground">
                                            {copy.youAnswered} <span className="line-through">{mistake.given}</span>
                                        </span>
                                    )}
                                    {mistake.expected && (
                                        <span>
                                            <span className="text-muted-foreground">
                                                {t.app.guided.player.rightAnswer}{' '}
                                            </span>
                                            <span lang={exercise?.answer_language} className="font-medium">
                                                {mistake.expected}
                                            </span>
                                            {exercise?.answer_language === language && (
                                                <span className="ml-1 inline-flex align-middle">
                                                    <ListenButton text={mistake.expected} language={language} small />
                                                </span>
                                            )}
                                        </span>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </InsetCard>
            )}
        </div>
    );
}

function Stat({ icon, value }: { icon: ReactNode; value: string }) {
    return (
        <li className="flex items-center gap-2 rounded-lg bg-muted/60 px-3 py-2.5 text-sm">
            {icon}
            <span>{value}</span>
        </li>
    );
}
