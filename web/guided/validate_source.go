package guided

import (
	"fmt"
	"slices"
	"strings"
)

// checkCourseLevels checks the course's and units' cefr, and the names the
// course gives its levels: every unit at a level, the levels in order along
// the path, and the course's own range wide enough for its units.
func (v *validator) checkCourseLevels() {
	c := v.course
	first, last, ok := levelRange(c.CEFR)
	switch {
	case c.CEFR == "":
		v.warn("cefr", "give the course the range of levels it covers, such as A1%sB1", LevelDash)
	case !ok:
		v.fail("cefr", "%q is not a level: use %s, or a range such as A1%sB1 (with an en dash)", c.CEFR, strings.Join(Levels, ", "), LevelDash)
	}

	used := map[string]bool{}
	previous := -1
	for _, unit := range c.Units {
		where := fmt.Sprintf("units (%s)", unit.ID)
		if unit.CEFR == "" {
			v.problems = append(v.problems, Problem{File: unit.File, Where: "cefr", Message: "give the unit its level, such as A1: the path groups units by level", Warning: true})
			continue
		}
		from, to, valid := levelRange(unit.CEFR)
		if !valid {
			v.problems = append(v.problems, Problem{File: unit.File, Where: "cefr", Message: fmt.Sprintf("%q is not a level: use one of %s, or a range of two such as A1%sA2 (with an en dash)", unit.CEFR, strings.Join(Levels, ", "), LevelDash)})
			continue
		}
		used[Levels[from]] = true
		if from < previous {
			v.problems = append(v.problems, Problem{File: unit.File, Where: "cefr", Message: fmt.Sprintf("the unit is at %s after a unit at %s: order the units by level, so each level is one section of the path", unit.CEFR, Levels[previous]), Warning: true})
		}
		previous = from
		if ok && (from < first || to > last) {
			v.warn(where, "the unit is at %s, outside the course's %s: widen the course's cefr", unit.CEFR, c.CEFR)
		}
	}

	for _, level := range sortedKeys(c.Levels) {
		where := "levels." + level
		switch {
		case !slices.Contains(Levels, level):
			v.fail(where, "%q is not a level: name one of %s", level, strings.Join(Levels, ", "))
		case !used[level]:
			v.fail(where, "no unit of the course is at %s", level)
		case strings.TrimSpace(c.Levels[level]) == "":
			v.fail(where, "the name is blank: leave the level out to show its usual name")
		default:
			v.sourceTitle(where, c.Levels[level])
		}
	}
}

// sourceText checks the typography of a text in the language the course is
// taught from, as the translations' is checked.
func (v *validator) sourceText(where, text string) {
	if strings.TrimSpace(text) != "" {
		v.typography(where, v.course.From, text)
	}
}

// sourceTitle checks a title or a short text in the language the course is
// taught from, Spanish question and exclamation marks included.
func (v *validator) sourceTitle(where, text string) {
	v.sourceText(where, text)
	v.invertedMarks(where, v.course.From, text)
}

// invertedMarks warns when a Spanish question or exclamation lacks its
// opening mark (¿Cómo te llamas?).
func (v *validator) invertedMarks(where, locale, text string) {
	if locale != "es" {
		return
	}
	if strings.Count(text, "¿") < strings.Count(text, "?") {
		v.warn(where, "%q: Spanish opens a question with ¿", text)
	}
	if strings.Count(text, "¡") < strings.Count(text, "!") {
		v.warn(where, "%q: Spanish opens an exclamation with ¡", text)
	}
}

// checkSourceTexts checks the typography of the parts of an exercise that are
// in the language the course is taught from: the prompts, answers and
// choices the learner reads in their own language, and the translations.
func (v *validator) checkSourceTexts(e Exercise, where string) {
	c := v.course
	if c.From == "en" {
		return
	}
	inSource := e.PromptLanguage(c) == c.From
	answersInSource := e.AnswerLanguage(c) == c.From

	switch e.Type {
	case Choose, Translate, Build:
		if inSource {
			v.sourceTitle(where+".prompt", e.Prompt)
		}
		if !answersInSource {
			break
		}
		if e.Answer != "" && e.Type != Choose {
			v.sourceTitle(where+".answer", Display(e.Answer))
		}
		for _, answer := range e.Answers {
			v.sourceTitle(where+".answers", Display(answer))
		}
		if e.Type == Choose {
			for _, choice := range e.Choices {
				v.sourceTitle(where+".choices", choice)
			}
		}
	case Match:
		for i, pair := range e.Pairs {
			v.sourceTitle(fmt.Sprintf("%s.pairs[%d]", where, i), pair[1])
		}
	case Gap, Listen, Speak:
		v.sourceTitle(where+".translation", e.Translation)
	}
}
