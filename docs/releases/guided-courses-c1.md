# Guided courses up to C1, from English, French and Spanish

The guided courses no longer stop at A2. Every course now goes from your first words to C1, and every language is taught from English, French and Spanish: twenty courses in all.

## What is new

- **Four levels more.** Each course has about 48 units in four bands: A1–A2, then B1 (narration, opinions, plans, the remaining tenses and moods: the subjunctive, conditionals, the passive, reported speech, aspect), B2 (argument, the news, work and study, society, register and idioms) and C1 (abstract and specialised topics, style, irony, formal and literary language, complex syntax). Readings grow from short texts to 200–400 words at B1, 400–700 at B2 and 700–1,000 at C1, with comprehension questions.
- **Harder exercises as you go.** Fewer tiles and more typed translation both ways, gap fills on grammar and collocations, and listening at a natural pace for the languages with a voice.
- **Courses for French and Spanish speakers.** Spanish, Italian, German, Russian, Ukrainian, Greek and Latin are taught from French (`es-fr`, `it-fr`, `de-fr`, `ru-fr`, `uk-fr`, `el-fr`, `la-fr`) and every language but Spanish from Spanish (`it-es`, `de-es`, `ru-es`, `uk-es`, `el-es`, `la-es`). Each is written for that speaker, not translated: the accepted answers are what a French or Spanish speaker would type, and the tips deal with their own difficulties and false friends.
- **The path by level.** A course's path groups its units under one header per level (A1 Beginner, A2 Elementary, B1 Intermediate, B2 Upper intermediate, C1 Advanced), with each level's progress. A finished level is folded.
- **Course texts in your interface language.** A course's description, unit titles and descriptions, lesson titles and tips are shown in English, French or Spanish, whichever your interface uses, whatever language the course is taught from.
- **Latin up to the classics.** After A1–A2, the Latin courses go on through simple prose and adapted classical texts to Caesar, Cicero, Ovid and Virgil in the original. Latin has no CEFR use, so its bands carry these names instead of B1, B2 and C1.

| Course | Taught from | Levels | Units | Lessons | Exercises |
| --- | --- | --- | --- | --- | --- |
| `es-en` | English | A1–C1 | 48 | 240 | 3,586 |
| `es-fr` | French | A1–C1 | 48 | 240 | 3,586 |
| `it-en` | English | A1–C1 | 48 | 240 | 3,196 |
| `it-fr` | French | A1–C1 | 48 | 240 | 3,197 |
| `it-es` | Spanish | A1–C1 | 48 | 240 | 3,196 |
| `de-en` | English | A1–C1 | 48 | 241 | 3,378 |
| `de-fr` | French | A1–C1 | 48 | 241 | 3,378 |
| `de-es` | Spanish | A1–C1 | 48 | 241 | 3,378 |
| `ru-en` | English | A1–C1 | 48 | 240 | 3,537 |
| `ru-fr` | French | A1–C1 | 48 | 240 | 3,537 |
| `ru-es` | Spanish | A1–C1 | 48 | 240 | 3,537 |
| `uk-en` | English | A1–C1 | 48 | 240 | 3,456 |
| `uk-fr` | French | A1–C1 | 48 | 240 | 3,461 |
| `uk-es` | Spanish | A1–C1 | 48 | 240 | 3,456 |
| `el-en` | English | A1–C1 | 47 | 235 | 3,849 |
| `el-fr` | French | A1–C1 | 47 | 235 | 3,849 |
| `el-es` | Spanish | A1–C1 | 47 | 235 | 3,849 |
| `la-en` | English | A1–A2, then simple prose, adapted classics, the classics | 47 | 235 | 2,728 |
| `la-fr` | French | the same | 47 | 235 | 2,728 |
| `la-es` | Spanish | the same | 47 | 235 | 2,728 |

## What the operator needs to do

- **Import the courses again**: `./openlingq courses:import` after `migrate` (Docker Compose does both on start). It only changes what changed and keeps everyone's progress, so learners who finished the A2 units carry on into B1.
- Nothing else: no new setting and no new voice. The new courses use the voices already set up for their languages.

## Known limitations

- The courses were written and reread carefully, but not yet by native teachers; some points are marked for a native speaker to confirm.
- The readings are original texts in the style of real genres. The Latin C1 readings quote the classical authors only in short lines, marked as quotations.
- The course format still has the limits listed in the [first release note](guided-courses.md): words with several roles share one gloss, a hyphenated word is two tiles, and tips are not checked against the glossary.
