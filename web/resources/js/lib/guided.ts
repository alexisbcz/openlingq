import type { PathSection, PathUnit } from '@/types/guided';

/** Groups a path's units into its level sections, in order. */
export function pathSections(units: PathUnit[]): PathSection[] {
    const sections: PathSection[] = [];
    for (const unit of units) {
        const last = sections.at(-1);
        if (last && last.level === unit.level) {
            last.units.push(unit);
        } else {
            sections.push({ level: unit.level, title: unit.level_title, units: [unit] });
        }
    }

    return sections;
}
