package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/interpret"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// layouts place a spread's positions (by index) on a grid for the Markdown
// diagram. Each cell lists the positions shown in it; nil is an empty cell.
var layouts = map[string][][][]int{
	// The traditional Celtic Cross: the cross on the left (Challenge laid
	// across Present), and the staff of four cards on the right, read from
	// the bottom up.
	"cross": {
		{nil, {4}, nil, {9}},
		{{3}, {0, 1}, {5}, {8}},
		{nil, {2}, nil, {7}},
		{nil, nil, nil, {6}},
	},
}

func printMarkdown(w io.Writer, r spread.Reading, d *deck.Deck, withInterpretation bool) {
	fmt.Fprintf(w, "**%s** · deck: `%s`\n\n", r.Spread.Title, r.Deck)

	if grid, ok := layouts[r.Spread.Name]; ok {
		printGrid(w, r, grid)
		fmt.Fprintln(w)
	}

	for i, g := range r.Groups {
		fmt.Fprintf(w, "**%d · %s**: ", i+1, g.Position)
		cards := make([]string, len(g.Cards))
		for j, c := range g.Cards {
			rev := ""
			if c.Reversed {
				rev = ", reversed"
			}
			cards[j] = fmt.Sprintf("%s **%s**%s *(%s)*", c.Symbol, c.Name, rev, strings.Join(c.Meanings(), " · "))
		}
		fmt.Fprintln(w, strings.Join(cards, " / "))
		if withInterpretation {
			if text, ok := interpret.Group(d, g); ok {
				fmt.Fprintf(w, "> %s\n", text)
			}
		}
		fmt.Fprintln(w)
	}
}

// printGrid renders the layout as a table. The first grid row is used as the
// table header, since GitHub tables require one.
func printGrid(w io.Writer, r spread.Reading, grid [][][]int) {
	for i, row := range grid {
		cells := make([]string, len(row))
		for j, positions := range row {
			parts := make([]string, len(positions))
			for k, p := range positions {
				parts[k] = gridCell(p, r.Groups[p])
			}
			cells[j] = strings.Join(parts, "<br>✚<br>")
		}
		fmt.Fprintf(w, "| %s |\n", strings.Join(cells, " | "))
		if i == 0 {
			fmt.Fprintf(w, "|%s\n", strings.Repeat(":---:|", len(row)))
		}
	}
}

func gridCell(index int, g spread.Group) string {
	symbols := make([]string, len(g.Cards))
	for i, c := range g.Cards {
		symbols[i] = c.Symbol
		if c.Reversed {
			symbols[i] += spread.ReversedMark
		}
	}
	return fmt.Sprintf("<sub>%d · %s</sub><br>%s", index+1, g.Position, strings.Join(symbols, " "))
}
