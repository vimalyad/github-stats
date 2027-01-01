package helpers

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"
)

func GenerateSVG(s *Stats) string {
	return renderCard(s, true)
}

func renderCard(s *Stats, animated bool) string {
	var b strings.Builder
	fmt.Fprint(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="364" viewBox="0 0 1000 364" role="img" aria-labelledby="title">
<title id="title">Public GitHub activity over 365 UTC days</title>
<rect width="1000" height="364" rx="18" fill="#100f19"/>
<g font-family="Verdana, Arial, sans-serif" fill="#f5ead7">
<text x="36" y="41" fill="#e8b55a" font-size="16" letter-spacing="3">PUBLIC ACTIVITY</text>`)
	fmt.Fprintf(&b, `<text x="964" y="41" fill="#c6c0d0" font-size="16" text-anchor="end">%s — %s · UTC</text>`, s.From, s.Through)
	for i, m := range []struct {
		label string
		value int
	}{{"Contributions", s.Contributions}, {"Active days", s.ActiveDays}, {"Current streak", s.CurrentStreak}, {"Longest streak", s.LongestStreak}} {
		x := 36 + 250*i
		fmt.Fprintf(&b, `<text x="%d" y="97" font-size="36" font-weight="bold">%d</text><text x="%d" y="124" font-size="17" fill="#c6c0d0">%s</text>`, x, m.value, x, m.label)
	}
	start, _ := time.Parse(time.DateOnly, s.From)
	for i := 0; i < 365; i++ {
		date := start.AddDate(0, 0, i)
		n := s.Daily[date.Format(time.DateOnly)]
		level := 0
		for _, v := range []int{1, 4, 10, 20} {
			if n >= v {
				level++
			}
		}
		pos := int(start.Weekday()) + i
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="14" height="12" rx="2" fill="%s"><title>%s · %d</title></rect>`, 43+(pos/7)*17, 148+(pos%7)*15, []string{"#292835", "#265454", "#268479", "#43bca5", "#85f1dc"}[level], date.Format(time.DateOnly), n)
	}
	if animated {
		drawSnake(&b)
	}
	fmt.Fprintf(&b, `<text x="36" y="285" font-size="17">%d commits · %d pull requests · %d reviews · %d issues</text>`, s.Commits, s.PullRequests, s.Reviews, s.Issues)
	var keys []string
	total := 0
	for k, n := range s.Languages {
		keys = append(keys, k)
		total += n
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if s.Languages[a] == s.Languages[b] {
			return a < b
		}
		return s.Languages[a] > s.Languages[b]
	})
	fmt.Fprint(&b, `<text x="36" y="330" fill="#e8b55a" font-size="16">By code size</text>`)
	if total > 0 {
		for i, k := range keys[:min(5, len(keys))] {
			label := []rune(k)
			if len(label) > 10 {
				label = append(label[:9], '…')
			}
			fmt.Fprintf(&b, `<text x="%d" y="330" font-size="16" fill="#b8e6df">%s %.0f%%</text>`, 162+164*i, html.EscapeString(string(label)), float64(s.Languages[k])*100/float64(total))
		}
	}
	b.WriteString("</g></svg>\n")
	return b.String()
}

func GenerateStaticSVG(s *Stats) string { return renderCard(s, false) }
