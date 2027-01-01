package helpers

import (
	"fmt"
	"strings"
)

// Each lane spans 53 week columns. One beat moves the head by a day cell.
// The last 30 beats leave time for the tail to exit and the grid to reset.
func drawSnake(b *strings.Builder) {
	const beats = 400
	pct := func(step int) float64 { return float64(step) * 100 / beats }
	b.WriteString(`<style>
.snake{display:none}
@media (prefers-reduced-motion:no-preference){
.snake{display:inline}
.segment{animation:travel 28s linear infinite backwards}
@keyframes travel{
`)
	for row := 0; row < 7; row++ {
		x, end := 50, 934
		if row%2 != 0 {
			x, end = end, x
		}
		for _, k := range []struct{ beat, x int }{{0, x}, {52, end}} {
			fmt.Fprintf(b, "%.2f%%{transform:translate(%dpx,%dpx)}\n", pct(53*row+k.beat), k.x, 154+15*row)
		}
	}
	b.WriteString(`94%{transform:translate(1036px,244px)}100%{transform:translate(1036px,244px)}}
`)
	for row := 0; row < 7; row++ {
		fmt.Fprintf(b, "@keyframes clear%d{0%%,%.2f%%{transform:scaleX(0)}%.2f%%,96%%{transform:scaleX(1);opacity:.78}100%%{transform:scaleX(1);opacity:0}}\n", row, pct(53*row), pct(53*row+52))
	}
	b.WriteString(`}</style><g class="snake" fill="#100f19">`)
	for row := 0; row < 7; row++ {
		origin := 43
		if row%2 == 1 {
			origin = 941
		}
		fmt.Fprintf(b, `<path d="M43 %dh898v12H43z" style="transform-origin:%dpx 0;animation:clear%d 28s linear infinite"/>`, 148+15*row, origin, row)
	}
	for i := 8; i >= 0; i-- {
		fmt.Fprintf(b, `<g class="segment" style="animation-delay:%dms"><circle r="%.1f" fill="#f4bd60" opacity="%.2f"/>`, i*56, 8.5-float64(i)*.57, 1-float64(i)*.075)
		if i == 0 {
			b.WriteString(`<circle cy="-3.5" r="1.65"/><circle cy="3.5" r="1.65"/>`)
		}
		b.WriteString("</g>")
	}
	b.WriteString("</g>")
}
