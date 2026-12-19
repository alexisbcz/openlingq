# Screenshots

Every screen of OpenLingQ on the web, iOS and Android, captured on the project's Mac mini against a test server with the seeded account.

- **Web:** Chromium through Playwright, 1440×900 (phone shots at 390×844). [`web.mjs`](web.mjs) captures them all again, against a throwaway database: `migrate`, `db:seed`, `courses:import`, then [`web-fixtures.sql`](web-fixtures.sql) for the lessons, the book, the words and the reviews the screens open. Then run `OLQ_URL=http://localhost:8000 OLQ_DATABASE_URL=postgres://… node web.mjs <folder>` (the guided course screens read the right answers from that database; `OLQ_SHOTS=guided` takes only them), and `pngquant --quality=70-90 --force --ext .png <folder>/*.png`.
- **iOS:** the iPhone 17 simulator (and an iPad Air 11-inch), through the UI test in `ios/OpenLingQUITests/ScreenshotTests.swift`. See `ios/README.md`.
- **Android:** a Pixel 7 emulator (and a Pixel Tablet emulator). See `android/README.md`.

## Web

| Home page | Pricing | All languages |
|---|---|---|
| <img src="web/01-landing.png" alt="Home page"> | <img src="web/02-pricing.png" alt="Pricing"> | <img src="web/03-learn-languages.png" alt="All languages"> |

| A language page (Japanese) | Home page in French | Documentation home |
|---|---|---|
| <img src="web/04-learn-japanese.png" alt="A language page (Japanese)"> | <img src="web/05-landing-french.png" alt="Home page in French"> | <img src="web/06-docs.png" alt="Documentation home"> |

| A documentation page | Documentation search (⌘K) | Sign in |
|---|---|---|
| <img src="web/07-docs-page.png" alt="A documentation page"> | <img src="web/08-docs-search.png" alt="Documentation search (⌘K)"> | <img src="web/09-login.png" alt="Sign in"> |

| Create an account | Page not found | Dashboard |
|---|---|---|
| <img src="web/10-register.png" alt="Create an account"> | <img src="web/11-not-found.png" alt="Page not found"> | <img src="web/12-dashboard.png" alt="Dashboard"> |

| Library | Import a text | Import an article |
|---|---|---|
| <img src="web/13-library.png" alt="Library"> | <img src="web/14-import-text.png" alt="Import a text"> | <img src="web/15-import-article.png" alt="Import an article"> |

| Import a YouTube video | Import an EPUB book | Import a podcast or recording |
|---|---|---|
| <img src="web/16-import-youtube.png" alt="Import a YouTube video"> | <img src="web/17-import-e-book.png" alt="Import an EPUB book"> | <img src="web/18-import-podcast.png" alt="Import a podcast or recording"> |

| Reader | Reader with a new word open | Reader with a learning word and its meaning |
|---|---|---|
| <img src="web/19-reader.png" alt="Reader"> | <img src="web/20-reader-word.png" alt="Reader with a new word open"> | <img src="web/21-reader-learning-word.png" alt="Reader with a learning word and its meaning"> |

| YouTube lesson | Article lesson | A lesson whose import failed |
|---|---|---|
| <img src="web/22-reader-youtube.png" alt="YouTube lesson"> | <img src="web/23-reader-article.png" alt="Article lesson"> | <img src="web/24-lesson-failed.png" alt="A lesson whose import failed"> |

| A book and its chapters | A book chapter, with the link to the next one | Vocabulary |
|---|---|---|
| <img src="web/25-course.png" alt="A book and its chapters"> | <img src="web/26-course-chapter.png" alt="A book chapter, with the link to the next one"> | <img src="web/27-vocabulary.png" alt="Vocabulary"> |

| Vocabulary, known words | Vocabulary search | Review, card front |
|---|---|---|
| <img src="web/28-vocabulary-known.png" alt="Vocabulary, known words"> | <img src="web/29-vocabulary-search.png" alt="Vocabulary search"> | <img src="web/30-review.png" alt="Review, card front"> |

| Review, card revealed | Export | AI assistants (API tokens) |
|---|---|---|
| <img src="web/31-review-revealed.png" alt="Review, card revealed"> | <img src="web/32-settings-export.png" alt="Export"> | <img src="web/33-settings-tokens.png" alt="AI assistants (API tokens)"> |

| Billing | Account menu | Dashboard (dark) |
|---|---|---|
| <img src="web/34-settings-billing.png" alt="Billing"> | <img src="web/35-user-menu.png" alt="Account menu"> | <img src="web/36-dashboard-dark.png" alt="Dashboard (dark)"> |

| Library (dark) | Import a text (dark) | Import an article (dark) |
|---|---|---|
| <img src="web/37-library-dark.png" alt="Library (dark)"> | <img src="web/38-import-text-dark.png" alt="Import a text (dark)"> | <img src="web/39-import-article-dark.png" alt="Import an article (dark)"> |

| Import a YouTube video (dark) | Import an EPUB book (dark) | Import a podcast or recording (dark) |
|---|---|---|
| <img src="web/40-import-youtube-dark.png" alt="Import a YouTube video (dark)"> | <img src="web/41-import-e-book-dark.png" alt="Import an EPUB book (dark)"> | <img src="web/42-import-podcast-dark.png" alt="Import a podcast or recording (dark)"> |

| Reader (dark) | Reader with a new word open (dark) | Reader with a learning word and its meaning (dark) |
|---|---|---|
| <img src="web/43-reader-dark.png" alt="Reader (dark)"> | <img src="web/44-reader-word-dark.png" alt="Reader with a new word open (dark)"> | <img src="web/45-reader-learning-word-dark.png" alt="Reader with a learning word and its meaning (dark)"> |

| YouTube lesson (dark) | Article lesson (dark) | A lesson whose import failed (dark) |
|---|---|---|
| <img src="web/46-reader-youtube-dark.png" alt="YouTube lesson (dark)"> | <img src="web/47-reader-article-dark.png" alt="Article lesson (dark)"> | <img src="web/48-lesson-failed-dark.png" alt="A lesson whose import failed (dark)"> |

| A book and its chapters (dark) | A book chapter, with the link to the next one (dark) | Vocabulary (dark) |
|---|---|---|
| <img src="web/49-course-dark.png" alt="A book and its chapters (dark)"> | <img src="web/50-course-chapter-dark.png" alt="A book chapter, with the link to the next one (dark)"> | <img src="web/51-vocabulary-dark.png" alt="Vocabulary (dark)"> |

| Vocabulary, known words (dark) | Vocabulary search (dark) | Review, card front (dark) |
|---|---|---|
| <img src="web/52-vocabulary-known-dark.png" alt="Vocabulary, known words (dark)"> | <img src="web/53-vocabulary-search-dark.png" alt="Vocabulary search (dark)"> | <img src="web/54-review-dark.png" alt="Review, card front (dark)"> |

| Review, card revealed (dark) | Export (dark) | AI assistants (API tokens) (dark) |
|---|---|---|
| <img src="web/55-review-revealed-dark.png" alt="Review, card revealed (dark)"> | <img src="web/56-settings-export-dark.png" alt="Export (dark)"> | <img src="web/57-settings-tokens-dark.png" alt="AI assistants (API tokens) (dark)"> |

| Billing (dark) | Account menu (dark) | Phone: dashboard |
|---|---|---|
| <img src="web/58-settings-billing-dark.png" alt="Billing (dark)"> | <img src="web/59-user-menu-dark.png" alt="Account menu (dark)"> | <img src="web/60-mobile-dashboard.png" alt="Phone: dashboard"> |

| Phone: reader | Phone: word sheet | Phone: vocabulary |
|---|---|---|
| <img src="web/61-mobile-reader.png" alt="Phone: reader"> | <img src="web/62-mobile-reader-word.png" alt="Phone: word sheet"> | <img src="web/63-mobile-vocabulary.png" alt="Phone: vocabulary"> |

| Phone: review | Phone: home page |
|---|---|
| <img src="web/64-mobile-review.png" alt="Phone: review"> | <img src="web/65-mobile-landing.png" alt="Phone: home page"> |

### Guided courses

| Guided courses, with the streak and the daily goal | A course's path of units and lessons | Before a lesson: its tip and new words |
|---|---|---|
| <img src="web/66-guided-courses.png" alt="Guided courses, with the streak and the daily goal"> | <img src="web/67-guided-path.png" alt="A course's path of units and lessons"> | <img src="web/68-guided-intro.png" alt="Before a lesson: its tip and new words"> |

| Choose the right translation | A right answer | Match the pairs |
|---|---|---|
| <img src="web/69-guided-choose.png" alt="Choose the right translation"> | <img src="web/70-guided-choose-checked.png" alt="A right answer"> | <img src="web/71-guided-match.png" alt="Match the pairs"> |

| Match the pairs, all matched | Listen: which sentence do you hear? | Write the translation |
|---|---|---|
| <img src="web/72-guided-match-checked.png" alt="Match the pairs, all matched"> | <img src="web/73-guided-listen-pick.png" alt="Listen: which sentence do you hear?"> | <img src="web/74-guided-translate.png" alt="Write the translation"> |

| A wrong answer, which comes back | Choose the missing word | Build the sentence with tiles |
|---|---|---|
| <img src="web/75-guided-wrong.png" alt="A wrong answer, which comes back"> | <img src="web/76-guided-gap-choose.png" alt="Choose the missing word"> | <img src="web/77-guided-build.png" alt="Build the sentence with tiles"> |

| Say the sentence | The retry round | Lesson results |
|---|---|---|
| <img src="web/78-guided-speak.png" alt="Say the sentence"> | <img src="web/79-guided-retry-round.png" alt="The retry round"> | <img src="web/80-guided-results.png" alt="Lesson results"> |

| After a lesson: the streak and the daily goal | Listen: write what you hear | Latin: the path |
|---|---|---|
| <img src="web/81-guided-streak-goal.png" alt="After a lesson: the streak and the daily goal"> | <img src="web/82-guided-listen-type.png" alt="Listen: write what you hear"> | <img src="web/83-guided-latin-path.png" alt="Latin: the path"> |

| Latin: the first lesson, on sounds and greetings | Latin: an exercise | Greek: the path |
|---|---|---|
| <img src="web/84-guided-latin-intro.png" alt="Latin: the first lesson, on sounds and greetings"> | <img src="web/85-guided-latin-exercise.png" alt="Latin: an exercise"> | <img src="web/86-guided-greek-path.png" alt="Greek: the path"> |

| Greek: the first lesson of the alphabet | Greek: matching letters and words | A course's path (dark) |
|---|---|---|
| <img src="web/87-guided-greek-intro.png" alt="Greek: the first lesson of the alphabet"> | <img src="web/88-guided-greek-exercise.png" alt="Greek: matching letters and words"> | <img src="web/89-guided-path-dark.png" alt="A course's path (dark)"> |

| An exercise (dark) | Guided courses in French | A course's path in French |
|---|---|---|
| <img src="web/90-guided-exercise-dark.png" alt="An exercise (dark)"> | <img src="web/91-guided-courses-fr.png" alt="Guided courses in French"> | <img src="web/92-guided-path-fr.png" alt="A course's path in French"> |

| An exercise in French | Phone: a course's path | Phone: an exercise |
|---|---|---|
| <img src="web/93-guided-exercise-fr.png" alt="An exercise in French"> | <img src="web/94-guided-path-mobile.png" alt="Phone: a course's path"> | <img src="web/95-guided-exercise-mobile.png" alt="Phone: an exercise"> |

### Levels up to C1, and courses for French and Spanish speakers

Captured with [`web-levels.mjs`](web-levels.mjs) (`OLQ_URL=… node web-levels.mjs <folder> 96`) on the same throwaway database, after marking the seeded account's lessons done up to the level shown (rows of `guided_lesson_completions` with `tested_out`): `es-en` and `de-es` to unit 24, `de-en` to unit 36, `it-fr` to unit 12.

| The path by level: A1 to B1 done and folded, B2 open | A B2 lesson: its tip and new words (Spanish) | A B2 exercise |
|---|---|---|
| <img src="web/96-guided-levels.png" alt="The path by level: A1 to B1 done and folded, B2 open"> | <img src="web/97-guided-b2-intro.png" alt="A B2 lesson: its tip and new words (Spanish)"> | <img src="web/98-guided-b2-exercise.png" alt="A B2 exercise"> |

| A C1 lesson: its tip and new words (German) | A C1 exercise | Guided courses in French: the courses taught in French first |
|---|---|---|
| <img src="web/99-guided-c1-intro.png" alt="A C1 lesson: its tip and new words (German)"> | <img src="web/100-guided-c1-exercise.png" alt="A C1 exercise"> | <img src="web/101-guided-courses-fr.png" alt="Guided courses in French: the courses taught in French first"> |

| Italian for French speakers: the path at B1 | Italian for French speakers: a B1 lesson | Italian for French speakers: an exercise |
|---|---|---|
| <img src="web/102-guided-path-it-fr.png" alt="Italian for French speakers: the path at B1"> | <img src="web/103-guided-it-fr-intro.png" alt="Italian for French speakers: a B1 lesson"> | <img src="web/104-guided-it-fr-exercise.png" alt="Italian for French speakers: an exercise"> |

| Guided courses in Spanish: the courses taught in Spanish first | German for Spanish speakers: the path at B2 | German for Spanish speakers: a B2 lesson |
|---|---|---|
| <img src="web/105-guided-courses-es.png" alt="Guided courses in Spanish: the courses taught in Spanish first"> | <img src="web/106-guided-path-de-es.png" alt="German for Spanish speakers: the path at B2"> | <img src="web/107-guided-de-es-intro.png" alt="German for Spanish speakers: a B2 lesson"> |

| German for Spanish speakers: an exercise |
|---|
| <img src="web/108-guided-de-es-exercise.png" alt="German for Spanish speakers: an exercise"> |

## iOS

| Server address | Server address with an invalid address | Sign in | Choose the language you're learning |
|---|---|---|---|
| <img src="ios/01-server.png" alt="Server address"> | <img src="ios/02-server-invalid.png" alt="Server address with an invalid address"> | <img src="ios/03-sign-in.png" alt="Sign in"> | <img src="ios/04-language-picker.png" alt="Choose the language you're learning"> |

| Home | Library | Import a text | Import an article |
|---|---|---|---|
| <img src="ios/05-home.png" alt="Home"> | <img src="ios/06-library.png" alt="Library"> | <img src="ios/07-import-text.png" alt="Import a text"> | <img src="ios/08-import-article.png" alt="Import an article"> |

| Import a YouTube video | A lesson being prepared | A book and its chapters | A book chapter, with previous and next |
|---|---|---|---|
| <img src="ios/09-import-youtube.png" alt="Import a YouTube video"> | <img src="ios/10-library-processing.png" alt="A lesson being prepared"> | <img src="ios/12-course.png" alt="A book and its chapters"> | <img src="ios/13-reader-chapter-navigation.png" alt="A book chapter, with previous and next"> |

| Reader | Word sheet, new word | Word sheet, learning word with a meaning | Lesson finished |
|---|---|---|---|
| <img src="ios/14-reader.png" alt="Reader"> | <img src="ios/15-reader-word-new.png" alt="Word sheet, new word"> | <img src="ios/16-reader-word-learning.png" alt="Word sheet, learning word with a meaning"> | <img src="ios/17-lesson-finished.png" alt="Lesson finished"> |

| YouTube lesson | A lesson whose import failed | Vocabulary, learning | Vocabulary, known |
|---|---|---|---|
| <img src="ios/18-reader-youtube.png" alt="YouTube lesson"> | <img src="ios/19-lesson-failed.png" alt="A lesson whose import failed"> | <img src="ios/20-vocabulary-learning.png" alt="Vocabulary, learning"> | <img src="ios/21-vocabulary-known.png" alt="Vocabulary, known"> |

| Vocabulary, ignored (empty) | Vocabulary, all words | Vocabulary search | Edit a word |
|---|---|---|---|
| <img src="ios/22-vocabulary-ignored.png" alt="Vocabulary, ignored (empty)"> | <img src="ios/23-vocabulary-all.png" alt="Vocabulary, all words"> | <img src="ios/24-vocabulary-search.png" alt="Vocabulary search"> | <img src="ios/25-term-edit.png" alt="Edit a word"> |

| Review, card front | Review, card revealed | Review session done | Settings |
|---|---|---|---|
| <img src="ios/26-review-front.png" alt="Review, card front"> | <img src="ios/27-review-revealed.png" alt="Review, card revealed"> | <img src="ios/28-review-done.png" alt="Review session done"> | <img src="ios/29-settings.png" alt="Settings"> |

| Sign out | Change the study language | Documentation in the app | Offline, with changes waiting to sync |
|---|---|---|---|
| <img src="ios/30-sign-out-confirmation.png" alt="Sign out"> | <img src="ios/31-settings-language.png" alt="Change the study language"> | <img src="ios/32-settings-docs.png" alt="Documentation in the app"> | <img src="ios/33-offline.png" alt="Offline, with changes waiting to sync"> |

| Home, dark | Library, dark | Reader, dark | Word sheet, dark |
|---|---|---|---|
| <img src="ios/34-home-dark.png" alt="Home, dark"> | <img src="ios/35-library-dark.png" alt="Library, dark"> | <img src="ios/36-reader-dark.png" alt="Reader, dark"> | <img src="ios/37-reader-word-dark.png" alt="Word sheet, dark"> |

| Vocabulary, dark | Review, dark | Settings, dark | Home in French |
|---|---|---|---|
| <img src="ios/38-vocabulary-dark.png" alt="Vocabulary, dark"> | <img src="ios/39-review-dark.png" alt="Review, dark"> | <img src="ios/40-settings-dark.png" alt="Settings, dark"> | <img src="ios/41-home-fr.png" alt="Home in French"> |

| iPad: reader with the word sheet |
|---|
| <img src="ios/42-ipad-reader.png" alt="iPad: reader with the word sheet"> |

| Word sheet, mining a sentence | Word sheet, sentence saved for review | Review, fill the gap | Review, fill the gap checked |
|---|---|---|---|
| <img src="ios/43-reader-mine-sentence.png" alt="Word sheet, mining a sentence"> | <img src="ios/44-reader-mined.png" alt="Word sheet, sentence saved for review"> | <img src="ios/45-review-cloze.png" alt="Review, fill the gap"> | <img src="ios/46-review-cloze-checked.png" alt="Review, fill the gap checked"> |

| Sign in, with Google | Sign in, with Google, dark |
|---|---|
| <img src="ios/47-sign-in-google.png" alt="Sign in, with Google"> | <img src="ios/48-sign-in-google-dark.png" alt="Sign in, with Google, dark"> |

| Home: streak, daily goal and the guided course | Guided courses | A course's path | A lesson's tip and new words |
|---|---|---|---|
| <img src="ios/49-home-guided.png" alt="Home: streak, daily goal and the guided course"> | <img src="ios/50-guided-courses.png" alt="Guided courses"> | <img src="ios/51-guided-path.png" alt="A course's path"> | <img src="ios/52-guided-intro.png" alt="A lesson's tip and new words"> |

| Choose the right translation | Write the translation | Build the sentence with tiles | Match the pairs |
|---|---|---|---|
| <img src="ios/53-guided-choose.png" alt="Choose the right translation"> | <img src="ios/54-guided-translate.png" alt="Write the translation"> | <img src="ios/55-guided-build.png" alt="Build the sentence with tiles"> | <img src="ios/56-guided-match.png" alt="Match the pairs"> |

| Fill in the gap | Listen and write | Say the sentence | A wrong answer, which comes back |
|---|---|---|---|
| <img src="ios/57-guided-gap.png" alt="Fill in the gap"> | <img src="ios/58-guided-listen.png" alt="Listen and write"> | <img src="ios/59-guided-speak.png" alt="Say the sentence"> | <img src="ios/60-guided-wrong.png" alt="A wrong answer, which comes back"> |

| A right answer | The retry round | Lesson results | The unit test |
|---|---|---|---|
| <img src="ios/61-guided-right.png" alt="A right answer"> | <img src="ios/62-guided-retry-round.png" alt="The retry round"> | <img src="ios/63-guided-results.png" alt="Lesson results"> | <img src="ios/64-guided-unit-test.png" alt="The unit test"> |

| The unit's reading in the reader | Listening without a voice: the meaning instead | Settings: the daily goal | A course's path, dark |
|---|---|---|---|
| <img src="ios/65-guided-reading.png" alt="The unit's reading in the reader"> | <img src="ios/66-guided-listen-without-voice.png" alt="Listening without a voice: the meaning instead"> | <img src="ios/67-settings-daily-goal.png" alt="Settings: the daily goal"> | <img src="ios/68-guided-path-dark.png" alt="A course's path, dark"> |

| An exercise, dark | A course's path in French | An exercise in French |
|---|---|---|
| <img src="ios/69-guided-exercise-dark.png" alt="An exercise, dark"> | <img src="ios/73-guided-path-fr.png" alt="A course's path in French"> | <img src="ios/74-guided-exercise-fr.png" alt="An exercise in French"> |

| iPad: a course's path | iPad: an exercise | iPad: guided courses |
|---|---|---|
| <img src="ios/70-ipad-guided-path.png" alt="iPad: a course's path"> | <img src="ios/71-ipad-guided-exercise.png" alt="iPad: an exercise"> | <img src="ios/72-ipad-guided-courses.png" alt="iPad: guided courses"> |

## Android

| Server address | Server address with an invalid address | Sign in | Choose the language you're learning |
|---|---|---|---|
| <img src="android/01-server.png" alt="Server address"> | <img src="android/02-server-error.png" alt="Server address with an invalid address"> | <img src="android/03-sign-in.png" alt="Sign in"> | <img src="android/04-language-picker.png" alt="Choose the language you're learning"> |

| Home | Home: stats and the 30-day chart | Library | Lesson menu: rename or delete |
|---|---|---|---|
| <img src="android/05-home.png" alt="Home"> | <img src="android/06-home-progress.png" alt="Home: stats and the 30-day chart"> | <img src="android/07-library.png" alt="Library"> | <img src="android/08-library-menu.png" alt="Lesson menu: rename or delete"> |

| Rename a lesson | Delete a lesson | Import a text | Import an article |
|---|---|---|---|
| <img src="android/09-rename-dialog.png" alt="Rename a lesson"> | <img src="android/10-delete-dialog.png" alt="Delete a lesson"> | <img src="android/11-import-text.png" alt="Import a text"> | <img src="android/12-import-article.png" alt="Import an article"> |

| Import a YouTube video | A lesson being prepared | A book and its chapters | A book chapter, with previous and next |
|---|---|---|---|
| <img src="android/13-import-youtube.png" alt="Import a YouTube video"> | <img src="android/14-processing.png" alt="A lesson being prepared"> | <img src="android/15-course.png" alt="A book and its chapters"> | <img src="android/16-chapter-reader.png" alt="A book chapter, with previous and next"> |

| Reader | Word sheet, new word | Word sheet, learning word with a meaning | Word sheet: root form, context and dictionary links |
|---|---|---|---|
| <img src="android/17-reader.png" alt="Reader"> | <img src="android/18-word-sheet-new.png" alt="Word sheet, new word"> | <img src="android/19-word-sheet-learning.png" alt="Word sheet, learning word with a meaning"> | <img src="android/20-word-sheet-more.png" alt="Word sheet: root form, context and dictionary links"> |

| Saving a phrase | Lesson finished | YouTube lesson | A lesson whose import failed |
|---|---|---|---|
| <img src="android/21-phrase-sheet.png" alt="Saving a phrase"> | <img src="android/22-lesson-finished.png" alt="Lesson finished"> | <img src="android/23-youtube-lesson.png" alt="YouTube lesson"> | <img src="android/24-failed-lesson.png" alt="A lesson whose import failed"> |

| Vocabulary, all words | Vocabulary, learning | Vocabulary, known | Vocabulary, ignored (empty) |
|---|---|---|---|
| <img src="android/25-vocabulary.png" alt="Vocabulary, all words"> | <img src="android/26-vocabulary-learning.png" alt="Vocabulary, learning"> | <img src="android/27-vocabulary-known.png" alt="Vocabulary, known"> | <img src="android/28-vocabulary-ignored.png" alt="Vocabulary, ignored (empty)"> |

| Vocabulary search | Edit a word | Review, card front | Review, card revealed |
|---|---|---|---|
| <img src="android/29-vocabulary-search.png" alt="Vocabulary search"> | <img src="android/30-term-edit.png" alt="Edit a word"> | <img src="android/31-review-front.png" alt="Review, card front"> | <img src="android/32-review-revealed.png" alt="Review, card revealed"> |

| Review session done | Nothing to review | Settings | Sign out |
|---|---|---|---|
| <img src="android/33-review-done.png" alt="Review session done"> | <img src="android/34-review-empty.png" alt="Nothing to review"> | <img src="android/35-settings.png" alt="Settings"> | <img src="android/36-sign-out-confirm.png" alt="Sign out"> |

| Offline, with changes waiting to sync | Home, dark | Library, dark | Reader, dark |
|---|---|---|---|
| <img src="android/37-offline.png" alt="Offline, with changes waiting to sync"> | <img src="android/38-home-dark.png" alt="Home, dark"> | <img src="android/39-library-dark.png" alt="Library, dark"> | <img src="android/40-reader-dark.png" alt="Reader, dark"> |

| Word sheet, dark | Vocabulary, dark | Review, dark | Settings, dark |
|---|---|---|---|
| <img src="android/41-word-sheet-dark.png" alt="Word sheet, dark"> | <img src="android/42-vocabulary-dark.png" alt="Vocabulary, dark"> | <img src="android/43-review-dark.png" alt="Review, dark"> | <img src="android/44-settings-dark.png" alt="Settings, dark"> |

| Home in French | Tablet: home with the navigation rail | Tablet: reader |
|---|---|---|
| <img src="android/45-home-fr.png" alt="Home in French"> | <img src="android/46-tablet-home.png" alt="Tablet: home with the navigation rail"> | <img src="android/47-tablet-reader.png" alt="Tablet: reader"> |

| Word sheet, mining a sentence | Word sheet, sentence saved for review | Review, fill the gap | Review, fill the gap checked |
|---|---|---|---|
| <img src="android/48-mine-sentence.png" alt="Word sheet, mining a sentence"> | <img src="android/49-mine-saved.png" alt="Word sheet, sentence saved for review"> | <img src="android/50-review-cloze.png" alt="Review, fill the gap"> | <img src="android/51-review-cloze-checked.png" alt="Review, fill the gap checked"> |

| Sign in, with Continue with Google | Sign in with Google, dark |
|---|---|
| <img src="android/52-sign-in-google.png" alt="Sign in, with Continue with Google"> | <img src="android/53-sign-in-google-dark.png" alt="Sign in with Google, dark"> |

### Guided courses

| Home: streak, daily goal and the guided course | Guided courses | Guided courses: the week, streak freezes and the daily goal | A course's path of units and lessons |
|---|---|---|---|
| <img src="android/54-home-streak.png" alt="Home: streak, daily goal and the guided course"> | <img src="android/55-courses.png" alt="Guided courses"> | <img src="android/56-courses-goal.png" alt="Guided courses: the week, streak freezes and the daily goal"> | <img src="android/57-path.png" alt="A course's path of units and lessons"> |

| Path: the unit test and the unit's reading, locked | Before a lesson: its tip and new words | Choose the right translation | Choose, checked |
|---|---|---|---|
| <img src="android/58-path-test-reading.png" alt="Path: the unit test and the unit's reading, locked"> | <img src="android/59-lesson-intro.png" alt="Before a lesson: its tip and new words"> | <img src="android/60-choose.png" alt="Choose the right translation"> | <img src="android/61-choose-correct.png" alt="Choose, checked"> |

| Fill the gap | Translate | Match the pairs | Build the sentence with tiles |
|---|---|---|---|
| <img src="android/62-gap.png" alt="Fill the gap"> | <img src="android/63-translate.png" alt="Translate"> | <img src="android/64-match.png" alt="Match the pairs"> | <img src="android/65-build.png" alt="Build the sentence with tiles"> |

| Write what you hear | Right, with a note on the accents | Say this sentence | Speaking, recorded on the device |
|---|---|---|---|
| <img src="android/66-listen-type.png" alt="Write what you hear"> | <img src="android/67-listen-accents.png" alt="Right, with a note on the accents"> | <img src="android/68-speak.png" alt="Say this sentence"> | <img src="android/69-speak-recording.png" alt="Speaking, recorded on the device"> |

| The retry round: mistakes once more | Lesson complete, with what to look at again | Unit test | Unit test passed |
|---|---|---|---|
| <img src="android/70-retry-round.png" alt="The retry round: mistakes once more"> | <img src="android/71-results.png" alt="Lesson complete, with what to look at again"> | <img src="android/72-unit-test.png" alt="Unit test"> | <img src="android/73-test-passed.png" alt="Unit test passed"> |

| Path: a unit complete | Path: the unit's reading open | The unit's reading in the reader | Settings: daily goal |
|---|---|---|---|
| <img src="android/74-path-unit-done.png" alt="Path: a unit complete"> | <img src="android/75-path-reading-open.png" alt="Path: the unit's reading open"> | <img src="android/76-unit-reading.png" alt="The unit's reading in the reader"> | <img src="android/77-settings-goal.png" alt="Settings: daily goal"> |

| Home with the streak, dark | Guided courses, dark | Path, dark | Lesson intro, dark |
|---|---|---|---|
| <img src="android/78-home-dark.png" alt="Home with the streak, dark"> | <img src="android/79-courses-dark.png" alt="Guided courses, dark"> | <img src="android/80-path-dark.png" alt="Path, dark"> | <img src="android/81-intro-dark.png" alt="Lesson intro, dark"> |

| Choose with word meanings, dark | Match, dark | A wrong answer, dark | Home with the streak in French |
|---|---|---|---|
| <img src="android/82-choose-dark.png" alt="Choose with word meanings, dark"> | <img src="android/83-match-dark.png" alt="Match, dark"> | <img src="android/84-wrong-dark.png" alt="A wrong answer, dark"> | <img src="android/85-home-fr.png" alt="Home with the streak in French"> |

| Guided courses in French | A lesson in French | Latin: no voice, so no listen buttons | Listen: which sentence do you hear? |
|---|---|---|---|
| <img src="android/86-courses-fr.png" alt="Guided courses in French"> | <img src="android/87-player-fr.png" alt="A lesson in French"> | <img src="android/88-latin-intro.png" alt="Latin: no voice, so no listen buttons"> | <img src="android/89-listen-no-voice.png" alt="Listen: which sentence do you hear?"> |

| Tablet: guided courses | Tablet: path | Tablet: a lesson |
|---|---|---|
| <img src="android/90-tablet-courses.png" alt="Tablet: guided courses"> | <img src="android/91-tablet-path.png" alt="Tablet: path"> | <img src="android/92-tablet-player.png" alt="Tablet: a lesson"> |
