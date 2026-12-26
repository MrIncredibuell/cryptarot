// Package interpret writes short, plausible interpretations for card pairs.
//
// A pair is an upright "aspect" card followed by a reversed "shadow" card.
// Each position has several sentence templates. The template, and which of
// each card's meanings fills it, are chosen from the position and the two
// cards, so a given pair in a given position always reads the same way.
package interpret

import (
	"hash/fnv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/MrIncredibuell/cryptarot/spread"
)

// Template placeholders:
//
//	{A} {S}   aspect / shadow card name, e.g. "King"
//	{a} {s}   one aspect upright / shadow reversed meaning
//	{a^} {s^} the same meaning, capitalized (for the start of a sentence)
//
// Templates should treat meanings as keyword-style noun phrases and avoid
// making them the subject of a verb ("thorns is..." breaks for plurals).
var templates = map[string][]string{
	"Present": {
		"Right now, everything turns on {a}. Yet the reversed {S} card hints at {s} beneath the surface.",
		"The {A} card puts {a} at the heart of the matter. Watch for {s}; the reversed {S} card says it is close at hand.",
		"The current running through this moment is {a}. Its shadow is {s}, so don't let it take hold.",
	},
	"Challenge": {
		"What crosses you is {a}, a force that can help or hinder. Left unchecked, it curdles into {s}.",
		"Your obstacle wears the face of the {A} card: {a}. Getting past it means facing {s} head-on.",
		"The challenge is to embrace {a} without sliding into {s}.",
	},
	"Foundation": {
		"Beneath this question lies {a}, the root everything else grows from. But that root is tangled with {s}, deeper than you might think.",
		"The {A} card forms the foundation here, speaking of {a}. Its reversed partner hints at {s}, planted long ago.",
		"At bottom, this is about {a}. Beneath it lingers a trace of {s}, shaping more than you realize.",
	},
	"Past": {
		"Behind you lies a time of {a}. What it left behind was {s}, and that still echoes.",
		"The {A} card marks your past with {a}. You may still be carrying {s} from those days.",
		"Recently, {a} shaped your path. Its shadow, {s}, is fading now, or should be.",
	},
	"Potential": {
		"At its best, this could become {a}. Aim for it, but know that the price of overreaching is {s}.",
		"The {A} card crowns the reading with {a}, the highest outcome within reach. The reversed {S} card warns against {s}.",
		"What you are reaching for is {a}. Keep {s} out of the picture and it is yours to claim.",
	},
	"Near Future": {
		"Soon, expect a turn toward {a}. It may come tangled up with {s}, so meet it with open eyes.",
		"The {A} card is next on the road, bringing {a}. Close behind it, the reversed {S} card hints at {s}.",
		"In the days ahead, look for {a}. How you handle {s} will decide whether it stays.",
	},
	"Self": {
		"You bring {a} to this question, whether you know it or not. Be honest about any pull toward {s}, too.",
		"The {A} card reflects you: {a}. Its reversed partner is the part of you inclined toward {s}.",
		"Your strength here is {a}. Your blind spot is {s}.",
	},
	"Environment": {
		"The people and forces around you carry {a}. Not all of it is friendly; some of it is {s}.",
		"Your surroundings are colored by the {A} card: {a}. Someone nearby may be bringing {s}.",
		"Around you, there is a feeling of {a} in the air. Watch for {s} in the company you keep.",
	},
	"Hopes & Fears": {
		"You hope for {a}, and you fear {s}. Often they are two sides of the same coin.",
		"The {A} card speaks to your hopes: {a}. The reversed {S} card names the fear behind them: {s}.",
		"Part of you longs for {a}. Another part dreads {s}, and that dread may be steering you.",
	},
	"Outcome": {
		"If things continue as they are, this ends in {a}. What you must finally let go of is {s}.",
		"The {A} card closes the reading with {a}. Only {s}, the shadow it casts, stands between you and that ending.",
		"All of this points toward {a}. Make peace with {s} and the outcome is yours.",
	},
}

// fallback is used for positions without their own templates.
var fallback = []string{
	"The {A} card brings {a} into play here. The reversed {S} card adds a note of {s}.",
	"Here, {a} is the theme, shadowed by {s}.",
	"Look to {a} in this position, and be wary of {s}.",
}

// HasTemplates reports whether position has its own templates (rather than
// using the generic fallback).
func HasTemplates(position string) bool {
	_, ok := templates[position]
	return ok
}

// Pair interprets an aspect/shadow pair dealt to position.
func Pair(position string, aspect, shadow spread.Draw) string {
	ts, ok := templates[position]
	if !ok {
		ts = fallback
	}

	h := fnv.New64a()
	h.Write([]byte(position))
	h.Write([]byte{0, aspect.Value, shadow.Value})
	seed := h.Sum64()

	t := ts[seed%uint64(len(ts))]
	am := pick(aspect.Meanings(), seed>>16)
	sm := pick(shadow.Meanings(), seed>>32)

	return strings.NewReplacer(
		"{A}", aspect.Name,
		"{S}", shadow.Name,
		"{a^}", capitalize(am),
		"{s^}", capitalize(sm),
		"{a}", am,
		"{s}", sm,
	).Replace(t)
}

// Group interprets a dealt group. It returns false for groups that aren't
// pairs, which this package does not yet interpret.
func Group(g spread.Group) (string, bool) {
	if len(g.Cards) != 2 {
		return "", false
	}
	return Pair(g.Position, g.Cards[0], g.Cards[1]), true
}

func pick(ms []string, n uint64) string {
	if len(ms) == 0 {
		return ""
	}
	return ms[n%uint64(len(ms))]
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
