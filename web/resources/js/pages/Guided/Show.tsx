import { Link, router } from '@inertiajs/react';
import { useId, useState } from 'react';

import { StudyStatsCard } from '@/components/guided/study-stats';
import {
    AwardIcon,
    BookOpenTextIcon,
    ChevronDownIcon,
    CircleCheckIcon,
    LockedIcon,
    PlayIcon,
    RotateCcwIcon,
} from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { pathSections } from '@/lib/guided';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import type { Path, PathLesson, PathSection, PathUnit, StudyStats } from '@/types/guided';

export default function Show({ path, stats }: { path: Path; stats: StudyStats }) {
    const { t, format } = useI18n();
    const lessons = path.units.flatMap((unit) => unit.lessons);
    const done = lessons.filter((lesson) => lesson.state === 'completed').length;

    return (
        <AppLayout
            title={path.course.title}
            parent={
                <Link href="/guided" className="hover:text-foreground">
                    {t.app.guided.title}
                </Link>
            }
        >
            <div className="mx-auto grid w-full max-w-6xl gap-4 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start">
                <div className="flex flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <p className="max-w-prose text-pretty text-muted-foreground">{path.course.description}</p>
                        <div className="flex items-center gap-3 text-sm text-muted-foreground">
                            <Progress
                                value={lessons.length ? (done / lessons.length) * 100 : 0}
                                className="max-w-48"
                                aria-label={format(t.app.guided.progress, { done, total: lessons.length })}
                            />
                            <span className="tabular-nums">
                                {format(t.app.guided.progress, { done, total: lessons.length })}
                            </span>
                        </div>
                        {!path.next && lessons.length > 0 && (
                            <p role="status" className="flex items-center gap-1.5 text-sm font-medium">
                                <AwardIcon className="size-4" />
                                {t.app.guided.courseDone}
                            </p>
                        )}
                    </div>
                    <div className="flex flex-col gap-6">
                        {pathSections(path.units).map((section) =>
                            section.level ? (
                                <LevelSection
                                    key={section.units[0].id}
                                    section={section}
                                    language={path.course.language}
                                />
                            ) : (
                                <Units
                                    key={section.units[0].id}
                                    units={section.units}
                                    language={path.course.language}
                                />
                            ),
                        )}
                    </div>
                </div>
                <StudyStatsCard stats={stats} />
            </div>
        </AppLayout>
    );
}

function Units({ units, language }: { units: PathUnit[]; language: string }) {
    return (
        <ol className="flex flex-col gap-4">
            {units.map((unit) => (
                <li key={unit.id}>
                    <UnitCard unit={unit} language={language} />
                </li>
            ))}
        </ol>
    );
}

/**
 * The units of one level under a header with the level's progress. A level
 * whose lessons are all done starts folded, so the path opens on what's next.
 */
function LevelSection({ section, language }: { section: PathSection; language: string }) {
    const { t, format, plural } = useI18n();
    const headingId = useId();
    const lessons = section.units.flatMap((unit) => unit.lessons);
    const done = lessons.filter((lesson) => lesson.state === 'completed').length;
    const finished = lessons.length > 0 && done === lessons.length;
    const progress = format(t.app.guided.progress, { done, total: lessons.length });

    return (
        <section aria-labelledby={headingId}>
            <Collapsible defaultOpen={!finished} className="flex flex-col gap-3">
                <h2 id={headingId} className="text-lg font-semibold">
                    <CollapsibleTrigger className="group/level flex w-full flex-wrap items-center gap-x-3 gap-y-1 rounded-lg text-start focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none">
                        <Badge variant="outline">{section.level}</Badge>
                        <span>{section.title}</span>
                        <span className="flex items-center gap-2 text-sm font-normal text-muted-foreground">
                            {finished && (
                                <span className="flex items-center gap-1">
                                    <CircleCheckIcon className="size-4" />
                                    {t.app.guided.levelDone}
                                </span>
                            )}
                            <span>{plural(t.app.guided.levelUnits, section.units.length)}</span>
                            <span className="tabular-nums">{progress}</span>
                        </span>
                        <ChevronDownIcon
                            aria-hidden="true"
                            className="ms-auto size-4 text-muted-foreground transition-transform group-data-[panel-open]/level:rotate-180 motion-reduce:transition-none"
                        />
                    </CollapsibleTrigger>
                </h2>
                <Progress
                    value={lessons.length ? (done / lessons.length) * 100 : 0}
                    className="max-w-48"
                    aria-label={progress}
                />
                <CollapsibleContent>
                    <Units units={section.units} language={language} />
                </CollapsibleContent>
            </Collapsible>
        </section>
    );
}

/** Starts a lesson or a unit test, then the player takes over. */
function useStart() {
    const [pending, setPending] = useState<string | null>(null);

    return {
        pending,
        start: (key: string, body: { lesson_id: number } | { unit_id: number }) => {
            setPending(key);
            router.post('/guided/attempts', body, { onFinish: () => setPending(null) });
        },
    };
}

function UnitCard({ unit, language }: { unit: PathUnit; language: string }) {
    const { t, format, plural } = useI18n();
    const { pending, start } = useStart();
    const [opening, setOpening] = useState(false);
    const completed = unit.state === 'completed';

    return (
        <InsetCard
            title={
                <span className="flex flex-col gap-0.5">
                    <span className="text-xs font-normal tracking-wide text-muted-foreground uppercase">
                        {format(t.app.guided.unit, { number: unit.position })}
                    </span>
                    {unit.title}
                </span>
            }
            description={unit.description}
            action={
                <span className="flex items-center gap-2">
                    {completed && (
                        <Badge variant="secondary">
                            <CircleCheckIcon />
                            {t.app.guided.states.completed}
                        </Badge>
                    )}
                    {unit.cefr !== unit.level && <Badge variant="outline">{unit.cefr}</Badge>}
                </span>
            }
            footer={
                <>
                    <span>
                        {[
                            plural(t.app.guided.lessons, unit.lessons.length),
                            plural(t.app.guided.words, unit.words_count),
                        ].join(' · ')}
                    </span>
                    {!completed && (
                        <Button
                            variant="ghost"
                            size="sm"
                            title={format(t.app.guided.testHint, { percent: '80%' })}
                            disabled={pending !== null}
                            onClick={() => start(`unit-${unit.id}`, { unit_id: unit.id })}
                        >
                            {pending === `unit-${unit.id}` ? <Spinner /> : <AwardIcon />}
                            {t.app.guided.test}
                        </Button>
                    )}
                </>
            }
        >
            <ol className="flex flex-col gap-1.5">
                {unit.lessons.map((lesson) => (
                    <li key={lesson.id}>
                        <LessonRow
                            lesson={lesson}
                            pending={pending === `lesson-${lesson.id}`}
                            disabled={pending !== null}
                            onStart={() => start(`lesson-${lesson.id}`, { lesson_id: lesson.id })}
                        />
                    </li>
                ))}
            </ol>
            {!completed && (
                <p className="text-xs text-muted-foreground">{format(t.app.guided.testHint, { percent: '80%' })}</p>
            )}
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-dashed px-3 py-2.5">
                <span className="flex min-w-0 flex-col">
                    <span className="flex items-center gap-1.5 text-sm font-medium">
                        <BookOpenTextIcon className="size-4 shrink-0" />
                        <span>
                            {format(t.app.guided.reading, { title: '' })}
                            <span lang={language}>{unit.reading_title}</span>
                        </span>
                    </span>
                    <span className="text-xs text-muted-foreground">
                        {completed || unit.reading_lesson_id ? t.app.guided.readingHint : t.app.guided.readingLocked}
                    </span>
                </span>
                {unit.reading_lesson_id ? (
                    <Button
                        size="sm"
                        variant="outline"
                        nativeButton={false}
                        render={<Link href={`/lessons/${unit.reading_lesson_id}`} />}
                    >
                        {t.app.guided.openReading}
                    </Button>
                ) : (
                    <Button
                        size="sm"
                        variant="outline"
                        disabled={!completed || opening}
                        onClick={() => {
                            setOpening(true);
                            router.post(`/guided/units/${unit.id}/reading`, {}, { onFinish: () => setOpening(false) });
                        }}
                    >
                        {opening ? <Spinner /> : !completed && <LockedIcon />}
                        {t.app.guided.openReading}
                    </Button>
                )}
            </div>
        </InsetCard>
    );
}

function LessonRow({
    lesson,
    pending,
    disabled,
    onStart,
}: {
    lesson: PathLesson;
    pending: boolean;
    disabled: boolean;
    onStart: () => void;
}) {
    const { t, plural } = useI18n();
    const state =
        lesson.state === 'completed' && lesson.tested_out
            ? t.app.guided.states.testedOut
            : t.app.guided.states[lesson.state];

    return (
        <div
            className={cn(
                'flex items-center gap-3 rounded-lg border px-3 py-2',
                lesson.state === 'available' && 'border-primary/50 bg-primary/5',
                lesson.state === 'locked' && 'text-muted-foreground',
            )}
        >
            <span
                className={cn(
                    'flex size-8 shrink-0 items-center justify-center rounded-full border text-sm tabular-nums',
                    lesson.state === 'completed' && 'border-emerald-600 text-emerald-700 dark:text-emerald-400',
                )}
                aria-hidden="true"
            >
                {lesson.state === 'completed' ? (
                    <CircleCheckIcon className="size-4" />
                ) : lesson.state === 'locked' ? (
                    <LockedIcon className="size-4" />
                ) : (
                    lesson.position
                )}
            </span>
            <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-sm font-medium">{lesson.title}</span>
                <span className="text-xs text-muted-foreground">
                    {state} · {plural(t.app.guided.exercises, lesson.exercises_count)}
                </span>
            </span>
            {lesson.state === 'locked' ? (
                <span className="sr-only">{t.app.guided.lockedHint}</span>
            ) : (
                <Button
                    size="sm"
                    variant={lesson.state === 'available' ? 'default' : 'outline'}
                    disabled={disabled}
                    onClick={onStart}
                    aria-label={`${lesson.state === 'available' ? t.app.guided.start : t.app.guided.practise}: ${lesson.title}`}
                >
                    {pending ? <Spinner /> : lesson.state === 'available' ? <PlayIcon /> : <RotateCcwIcon />}
                    <span className="max-sm:sr-only">
                        {lesson.state === 'available' ? t.app.guided.start : t.app.guided.practise}
                    </span>
                </Button>
            )}
        </div>
    );
}
