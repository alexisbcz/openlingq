package guided

import (
	"slices"
	"strings"
)

// Levels are the CEFR levels a unit can be at, in order. Latin, which has no
// CEFR use, takes the same codes for its bands of reading and names them in
// the course's levels.
var Levels = []string{"A1", "A2", "B1", "B2", "C1"}

// LevelDash joins the two ends of a range of levels (A1–A2).
const LevelDash = "–"

// levelRange reads a cefr: one level (B1), or a range of two (A1–A2).
func levelRange(cefr string) (first, last int, ok bool) {
	from, to, isRange := strings.Cut(cefr, LevelDash)
	first, last = slices.Index(Levels, from), slices.Index(Levels, from)
	if isRange {
		last = slices.Index(Levels, to)
	}
	if first < 0 || last < 0 || isRange && last <= first {
		return 0, 0, false
	}

	return first, last, true
}

// Level is the section of the path a unit's cefr puts it in: its level, or
// the first of its range (A1–A2 is in A1). It is "" for a cefr that isn't
// one.
func Level(cefr string) string {
	first, _, ok := levelRange(cefr)
	if !ok {
		return ""
	}

	return Levels[first]
}

// LevelIn is the name of a level in an interface language: the course's own
// name for it, translated where it can be, else "".
func (c Course) LevelIn(level, locale string) string {
	if locale != c.From {
		if name := c.Translations[locale].Levels[level]; name != "" {
			return name
		}
	}

	return c.Levels[level]
}
