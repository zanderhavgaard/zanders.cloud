package main

import (
	"fmt"
	"html/template"
	"strings"
)

// glyphs is a 5x5 pixel font: five rows per letter, # for a lit pixel.
var glyphs = map[rune]string{
	'A': ".###. #...# ##### #...# #...#",
	'B': "####. #...# ####. #...# ####.",
	'C': ".#### #.... #.... #.... .####",
	'D': "####. #...# #...# #...# ####.",
	'E': "##### #.... ####. #.... #####",
	'F': "##### #.... ####. #.... #....",
	'G': ".#### #.... #..## #...# .####",
	'H': "#...# #...# ##### #...# #...#",
	'I': "##### ..#.. ..#.. ..#.. #####",
	'J': "..### ...#. ...#. #..#. .##..",
	'K': "#...# #..#. ###.. #..#. #...#",
	'L': "#.... #.... #.... #.... #####",
	'M': "#...# ##.## #.#.# #...# #...#",
	'N': "#...# ##..# #.#.# #..## #...#",
	'O': ".###. #...# #...# #...# .###.",
	'P': "####. #...# ####. #.... #....",
	'Q': ".###. #...# #.#.# #..#. .##.#",
	'R': "####. #...# ####. #..#. #...#",
	'S': ".#### #.... .###. ....# ####.",
	'T': "##### ..#.. ..#.. ..#.. ..#..",
	'U': "#...# #...# #...# #...# .###.",
	'V': "#...# #...# #...# .#.#. ..#..",
	'W': "#...# #...# #.#.# ##.## #...#",
	'X': "#...# .#.#. ..#.. .#.#. #...#",
	'Y': "#...# .#.#. ..#.. ..#.. ..#..",
	'Z': "##### ...#. ..#.. .#... #####",
}

// pixels draws text as big pixel letters, one line per word: an SVG whose rows have the classes
// r0 to r4 for the stylesheet to colour. It's decoration, hidden from screen readers, so a theme
// must also show the text itself. Characters the font lacks are left blank.
func pixels(text string) template.HTML {
	const advance, lineHeight, rowHeight = 6, 7.5, 1.12
	words := strings.Fields(strings.ToUpper(text))
	width := 0
	var rects strings.Builder
	for line, word := range words {
		letters := []rune(word)
		width = max(width, len(letters)*advance-1)
		for i, letter := range letters {
			for y, row := range strings.Fields(glyphs[letter]) {
				for x := 0; x < len(row); x++ {
					n := 0
					for x+n < len(row) && row[x+n] == '#' {
						n++
					}
					if n == 0 {
						continue
					}
					fmt.Fprintf(&rects, `<rect class="r%d" x="%d" y="%.2f" width="%d" height="1"/>`,
						y, i*advance+x, float64(line)*lineHeight+float64(y)*rowHeight, n)
					x += n
				}
			}
		}
	}
	return template.HTML(fmt.Sprintf(`<svg class="pixels" viewBox="0 0 %d %.1f" aria-hidden="true">%s</svg>`,
		width, float64(len(words))*lineHeight-1.9, rects.String()))
}
