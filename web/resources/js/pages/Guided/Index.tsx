import { Link, usePage } from '@inertiajs/react';

import { StudyStatsCard } from '@/components/guided/study-stats';
import { ArrowRightIcon, ChevronDownIcon } from '@/components/icons';
import { Illustration } from '@/components/illustration';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import AppLayout from '@/layouts/app-layout';
import { useI18n, useLanguageName } from '@/lib/i18n';
import type { CourseSummary, StudyStats } from '@/types/guided';

export default function Index({
    courses,
    stats,
    goals,
}: {
    courses: CourseSummary[];
    stats: StudyStats;
    goals: number[];
}) {
    const { t, locale } = useI18n();
    const yours = courses.filter((course) => course.source_language === locale);
    const others = courses.filter((course) => course.source_language !== locale);

    return (
        <AppLayout title={t.app.guided.title}>
            <div className="mx-auto grid w-full max-w-6xl gap-4 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start">
                <div className="flex flex-col gap-4">
                    <p className="max-w-prose text-pretty text-muted-foreground">{t.app.guided.intro}</p>
                    {courses.length === 0 ? (
                        <Empty className="border">
                            <EmptyHeader>
                                <EmptyMedia>
                                    <Illustration name="paper-boat" className="w-24 -rotate-3" />
                                </EmptyMedia>
                                <EmptyTitle>{t.app.guided.empty}</EmptyTitle>
                                <EmptyDescription>{t.app.guided.emptyHint}</EmptyDescription>
                            </EmptyHeader>
                        </Empty>
                    ) : yours.length === 0 ? (
                        <>
                            <p className="max-w-prose text-sm text-pretty text-muted-foreground">
                                {t.app.guided.noneInYourLanguage}
                            </p>
                            <CourseList courses={others} />
                        </>
                    ) : (
                        <>
                            <section aria-labelledby="your-courses" className="flex flex-col gap-3">
                                <h2 id="your-courses" className="text-lg font-semibold">
                                    {t.app.guided.yourCourses}
                                </h2>
                                <CourseList courses={yours} />
                            </section>
                            {others.length > 0 && <OtherCourses courses={others} />}
                        </>
                    )}
                </div>
                <StudyStatsCard stats={stats} goals={goals} />
            </div>
        </AppLayout>
    );
}

function CourseList({ courses }: { courses: CourseSummary[] }) {
    return (
        <ul className="grid gap-4 md:grid-cols-2">
            {courses.map((course) => (
                <li key={course.id} className="flex">
                    <CourseCard course={course} />
                </li>
            ))}
        </ul>
    );
}

/** The courses taught from other languages than the interface's, folded. */
function OtherCourses({ courses }: { courses: CourseSummary[] }) {
    const { t, plural } = useI18n();

    return (
        <Collapsible className="flex flex-col gap-3">
            <h2 className="text-lg font-semibold">
                <CollapsibleTrigger className="group/others flex items-center gap-2 rounded-lg text-start focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none">
                    {plural(t.app.guided.otherCourses, courses.length)}
                    <ChevronDownIcon
                        aria-hidden="true"
                        className="size-4 text-muted-foreground transition-transform group-data-[panel-open]/others:rotate-180 motion-reduce:transition-none"
                    />
                </CollapsibleTrigger>
            </h2>
            <p className="max-w-prose text-sm text-pretty text-muted-foreground">{t.app.guided.otherCoursesHint}</p>
            <CollapsibleContent>
                <CourseList courses={courses} />
            </CollapsibleContent>
        </Collapsible>
    );
}

function CourseCard({ course }: { course: CourseSummary }) {
    const { t, format, plural, locale } = useI18n();
    const { auth } = usePage().props;
    const languageName = useLanguageName();
    const name = languageName(course.language, course.language);
    const inSentence = locale === 'en' ? name : name.toLocaleLowerCase(locale);
    const percent = course.lessons_count ? Math.round((course.completed_count / course.lessons_count) * 100) : 0;
    const started = course.completed_count > 0 || course.enrolled;
    const taughtFrom =
        t.app.guided.taughtFrom[course.source_language as keyof typeof t.app.guided.taughtFrom] ??
        languageName(course.source_language, course.source_language);

    return (
        <InsetCard
            className="w-full"
            title={
                <Link href={`/guided/courses/${course.slug}`} className="hover:underline">
                    {course.title}
                </Link>
            }
            description={course.description}
            action={<Badge variant="secondary">{course.cefr}</Badge>}
            footer={
                <span className="flex w-full items-center gap-3">
                    <Progress
                        value={percent}
                        className="max-w-40"
                        aria-label={format(t.app.guided.progress, {
                            done: course.completed_count,
                            total: course.lessons_count,
                        })}
                    />
                    <span className="tabular-nums">
                        {format(t.app.guided.progress, { done: course.completed_count, total: course.lessons_count })}
                    </span>
                </span>
            }
        >
            <p className="text-sm text-muted-foreground">
                {[
                    plural(t.app.guided.units, course.units_count),
                    plural(t.app.guided.lessons, course.lessons_count),
                    taughtFrom,
                ].join(' · ')}
            </p>
            {auth.user?.study_language !== course.language && (
                <p className="text-sm text-muted-foreground">
                    {format(t.app.guided.otherLanguage, { language: inSentence })}
                </p>
            )}
            <Button
                className="self-start"
                nativeButton={false}
                render={<Link href={`/guided/courses/${course.slug}`} />}
            >
                {started ? t.app.guided.continue : t.app.guided.start}
                <ArrowRightIcon />
            </Button>
        </InsetCard>
    );
}
