// Package interpret writes short, plausible interpretations for card pairs.
//
// A pair is an upright "aspect" card followed by a reversed "shadow" card.
// An interpretation is usually two sentences, one about each card, drawn
// from per-position pools that are designed to combine freely. Five aspect
// sentences and five shadow sentences give 25 readings per position from 10
// lines of content. A few "whole" templates cover both cards in a single
// sentence.
//
// Every choice (sentences and which of each card's meanings to use) comes from
// a hash of the position and the two cards, so a given pair in a given
// position always reads the same way.
//
// A deck may also supply bespoke, hand-written interpretations for some or
// all pairs (see deck.Deck.WithPairs); those replace the generated ones.
package interpret

import (
	"hash/fnv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// Template placeholders:
//
//	{A} {S}   aspect / shadow card name, e.g. "King"
//	{a} {s}   one aspect upright / shadow reversed meaning
//	{a^} {s^} the same meaning, capitalized (for the start of a sentence)
//
// Writing guide. Meanings are keyword-style phrases ("crash", "the pack",
// "cold feet", "a rigged game"), so the safest slots:
//   - follow a colon: "...the reversed {S} card: {s}."
//   - follow "of", "toward", "with", "about": "a trace of {s}".
//   - are the subject of a past-tense or modal verb ("{a} shaped", "{a} may"),
//     which reads fine whether the meaning is singular or plural.
//
// Avoid present-tense verbs after a meaning ("{s} is...") and slots where a
// bare noun needs an article ("you face {s}" with "crash").
//
// Aspect sentences must make sense before any shadow sentence of the same
// position, and vice versa. They may refer back with "it" only to the aspect
// as a whole.
type pool struct {
	Aspect []string // use {A}, {a}
	Shadow []string // use {S}, {s}
	Whole  []string // use both; a complete interpretation on its own
}

var positions = map[string]pool{
	"Present": {
		Aspect: []string{
			"Right now, everything turns on {a}.",
			"The {A} card sits at the heart of the matter, speaking of {a}.",
			"The present moment is colored by the {A} card: {a}.",
			"What matters most today is a question of {a}.",
			"At the center of things stands the {A} card, and with it, {a}.",
		},
		Shadow: []string{
			"Yet the reversed {S} card hints at {s} beneath the surface.",
			"Watch for signs of {s}.",
			"Underneath it all, there is a current of {s}.",
			"Don't let any hint of {s} take root.",
			"Something less welcome stirs as well: {s}.",
		},
		Whole: []string{
			"The present is a tug-of-war between the {A} card and the reversed {S} card: {a} on one side, {s} on the other.",
		},
	},
	"Challenge": {
		Aspect: []string{
			"What crosses you is {a}, a force that can help or hinder.",
			"Your obstacle wears the face of the {A} card: {a}.",
			"The trouble here grows out of {a}, perhaps more of it than you can handle.",
			"Standing in your way is the {A} card, and with it, {a}.",
			"The challenge is knowing what to do with {a}.",
		},
		Shadow: []string{
			"Left unchecked, it could curdle into {s}.",
			"The trap to avoid is shown by the reversed {S} card: {s}.",
			"Mishandled, it could lead you toward {s}.",
			"Getting past it means confronting a pull toward {s}.",
			"The reversed {S} card shows how it could go wrong: {s}.",
		},
		Whole: []string{
			"The challenge is to embrace {a} without sliding into {s}.",
		},
	},
	"Foundation": {
		Aspect: []string{
			"Beneath this question lies {a}, the root everything else grows from.",
			"The {A} card forms the foundation here, speaking of {a}.",
			"At bottom, this is about {a}.",
			"Everything here was built on a bedrock of {a}.",
			"Dig deep enough and you will find the {A} card: {a}.",
		},
		Shadow: []string{
			"But it is tangled up with {s}, deeper than you might think.",
			"The reversed {S} card hints at something planted long ago: {s}.",
			"Beneath it lingers a trace of {s}, shaping more than you realize.",
			"There are cracks, though, and they point toward {s}.",
			"Hidden deeper still is the reversed {S} card: {s}.",
		},
	},
	"Past": {
		Aspect: []string{
			"Behind you lies a time of {a}.",
			"The {A} card marks your past with {a}.",
			"Recently, {a} shaped your path.",
			"Not long ago, the {A} card held sway: {a}.",
			"Your story so far has been one of {a}.",
		},
		Shadow: []string{
			"It left a mark, too, in the form of {s}.",
			"You may still be carrying a measure of {s} from those days.",
			"Its shadow, {s}, has begun to fade, or should.",
			"The reversed {S} card names the price you paid: {s}.",
			"Not all of it was kind; the reversed {S} card recalls {s}.",
		},
		Whole: []string{
			"Your past holds both {a} and {s}; the {A} card and the reversed {S} card were dealt together for a reason.",
		},
	},
	"Potential": {
		Aspect: []string{
			"At its best, this could become a story of {a}.",
			"The {A} card crowns the reading with {a}, the highest outcome within reach.",
			"What you are reaching for is {a}.",
			"If all goes well, {a} could be yours.",
			"The brightest possibility here is the {A} card: {a}.",
		},
		Shadow: []string{
			"Aim for it, but know the price of overreaching: {s}.",
			"The reversed {S} card warns against {s}.",
			"Keep any trace of {s} out of the picture and it is yours to claim.",
			"Chase it too hard, though, and you may find {s} instead.",
			"The shadow side of that promise is {s}.",
		},
	},
	"Near Future": {
		Aspect: []string{
			"Soon, expect a turn toward {a}.",
			"The {A} card is next on the road, bringing {a}.",
			"In the days ahead, look for {a}.",
			"Something is coming, and it carries the mark of {a}.",
			"Just around the corner waits the {A} card: {a}.",
		},
		Shadow: []string{
			"It may come tangled up with {s}, so meet it with open eyes.",
			"Close behind it, the reversed {S} card hints at {s}.",
			"How you handle any hint of {s} will decide whether it stays.",
			"Be ready for {s}, too; the two often travel together.",
			"Beware the reversed {S} card on its heels: {s}.",
		},
	},
	"Self": {
		Aspect: []string{
			"You bring {a} to this question, whether you know it or not.",
			"The {A} card reflects you: {a}.",
			"Your strength here is {a}.",
			"Others see {a} in you, even when you don't.",
			"In this matter, you embody the {A} card: {a}.",
		},
		Shadow: []string{
			"Be honest about any pull toward {s}, too.",
			"The reversed {S} card is the part of you inclined toward {s}.",
			"Your blind spot is a tendency toward {s}.",
			"The reversed {S} card shows what you'd rather not admit: {s}.",
			"Your shadow self leans toward {s}.",
		},
	},
	"Environment": {
		Aspect: []string{
			"The people and forces around you carry {a}.",
			"Your surroundings are colored by the {A} card: {a}.",
			"Around you, there is a feeling of {a} in the air.",
			"Those closest to you bring a measure of {a}.",
			"The world around this question leans toward {a}.",
		},
		Shadow: []string{
			"Not all of it is friendly; some of it carries {s}.",
			"Someone nearby may bring a touch of {s}.",
			"Watch for signs of {s} in the company you keep.",
			"At the edges, the reversed {S} card warns of {s}.",
			"Some of that energy could sour into {s}.",
		},
	},
	"Hopes & Fears": {
		Aspect: []string{
			"The {A} card speaks to your hopes: {a}.",
			"Part of you longs for {a}.",
			"Deep down, you are wishing for {a}.",
			"What you want most here is the promise of the {A} card: {a}.",
			"You hope this leads toward {a}.",
		},
		Shadow: []string{
			"What you fear, though, is {s}.",
			"The reversed {S} card names the fear behind that hope: {s}.",
			"Beneath that hope sits a fear of {s}, and it may be steering you.",
			"Yet you dread any hint of {s}; often the two are sides of the same coin.",
			"The fear that shadows it is {s}.",
		},
		Whole: []string{
			"You hope for {a} and fear {s}, and the two may be closer than you think.",
		},
	},
	"Outcome": {
		Aspect: []string{
			"If things continue as they are, this ends in {a}.",
			"The {A} card closes the reading with {a}.",
			"All of this points toward {a}.",
			"Where this road leads is the {A} card: {a}.",
			"In the end, the {A} card promises {a}.",
		},
		Shadow: []string{
			"What you must finally let go of is {s}.",
			"Only one thing stands in the way: {s}.",
			"Make peace with {s} and the outcome is yours.",
			"The reversed {S} card is the last hurdle: {s}.",
			"The final warning comes from the reversed {S} card: {s}.",
		},
	},
}

// sharedShadow lines suit any position; they are mixed into every pool for
// extra variety at no per-position cost.
var sharedShadow = []string{
	"Reversed, the {S} card adds a warning: {s}.",
	"The reversed {S} card casts its shadow here: {s}.",
}

// fallback is used for positions without their own pool.
var fallback = pool{
	Aspect: []string{
		"The {A} card brings {a} into play here.",
		"Here, the theme is {a}.",
		"Look to the {A} card in this position: {a}.",
	},
}

// HasTemplates reports whether position has its own templates (rather than
// using the generic fallback).
func HasTemplates(position string) bool {
	_, ok := positions[position]
	return ok
}

// Pair interprets an aspect/shadow pair dealt to position. If deck d (which
// may be nil) has a bespoke interpretation of the pair, that is used;
// otherwise one is generated from the position's templates.
func Pair(d *deck.Deck, position string, aspect, shadow spread.Draw) string {
	h := fnv.New64a()
	h.Write([]byte(position))
	h.Write([]byte{0, aspect.Value, shadow.Value})
	seed := mix(h.Sum64())

	t, ok := d.PairText(position, aspect.Value, shadow.Value)
	if !ok {
		t = template(position, seed)
	}

	seed = mix(seed)
	am := pick(aspect.Meanings(), aspect.Name, seed)
	sm := pick(shadow.Meanings(), shadow.Name, seed>>32)

	return strings.NewReplacer(
		"{A}", aspect.Name,
		"{S}", shadow.Name,
		"{a^}", capitalize(am),
		"{s^}", capitalize(sm),
		"{a}", am,
		"{s}", sm,
	).Replace(t)
}

// template picks the generated template for position from seed.
func template(position string, seed uint64) string {
	p, ok := positions[position]
	if !ok {
		p = fallback
	}
	shadows := append(append([]string(nil), p.Shadow...), sharedShadow...)

	pairs := uint64(len(p.Aspect) * len(shadows))
	n := seed % (pairs + uint64(len(p.Whole)))
	if n < pairs {
		return p.Aspect[n/uint64(len(shadows))] + " " + shadows[n%uint64(len(shadows))]
	}
	return p.Whole[n-pairs]
}

// Group interprets a dealt group using deck d's bespoke interpretations, if
// any (d may be nil). It returns false for groups that aren't pairs, which
// this package does not yet interpret.
func Group(d *deck.Deck, g spread.Group) (string, bool) {
	if len(g.Cards) != 2 {
		return "", false
	}
	return Pair(d, g.Position, g.Cards[0], g.Cards[1]), true
}

// mix is the splitmix64 finalizer; it spreads FNV's output so every bit of
// the seed is usable for independent choices.
func mix(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

// pick chooses one of ms, avoiding a meaning that just repeats the card's
// name ("the Peace card: peace") when there is an alternative.
func pick(ms []string, name string, n uint64) string {
	var usable []string
	for _, m := range ms {
		if !strings.EqualFold(m, name) {
			usable = append(usable, m)
		}
	}
	if len(usable) == 0 {
		usable = ms
	}
	if len(usable) == 0 {
		return ""
	}
	return usable[n%uint64(len(usable))]
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
