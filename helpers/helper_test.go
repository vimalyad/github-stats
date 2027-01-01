package helpers

import (
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

func TestPublicOnly(t *testing.T) {
	s := Stats{From: "2026-01-01", Through: "2026-12-31", Daily: map[string]int{}, Languages: map[string]int{}}
	var a activity
	err := json.Unmarshal([]byte(`{"commits":[{"repository":{"visibility":"PUBLIC"},"contributions":{"nodes":[{"occurredAt":"2026-12-30T19:00:00Z","commitCount":4},{"occurredAt":"2025-12-31T18:00:00Z","commitCount":40}]}},{"repository":{"visibility":"PRIVATE"},"contributions":{"nodes":[{"occurredAt":"2026-12-29T10:00:00Z","commitCount":17}]}}],"pullRequests":[{"repository":{"visibility":"PUBLIC"},"contributions":{"nodes":[{"occurredAt":"2026-12-31T01:00:00+05:30"}]}}],"issues":[{"repository":{"visibility":"INTERNAL"},"contributions":{"nodes":[{"occurredAt":"2026-12-31T10:00:00Z"}]}}]}`), &a)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.addActivity(a); err != nil {
		t.Fatal(err)
	}
	today, _ := time.Parse(time.DateOnly, s.Through)
	s.streaks(today)
	if s.Contributions != 5 || s.Daily["2026-12-30"] != 5 || s.ActiveDays != 1 || s.CurrentStreak != 1 || s.LongestStreak != 1 {
		t.Fatalf("%+v", s)
	}
	for _, r := range []repo{{Visibility: "PRIVATE", StargazerCount: 15}, {Visibility: "PUBLIC", IsFork: true, StargazerCount: 20}, {Visibility: "PUBLIC", StargazerCount: 3}, {}} {
		if err = s.addRepo(r); err != nil {
			t.Fatal(err)
		}
	}
	if s.Stars != 3 {
		t.Fatal(s)
	}
}
func TestStreak(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		offsets          []int
		current, longest int
	}{{nil, 0, 0}, {[]int{0, 1, 2, 4}, 3, 3}, {[]int{1, 2, 3}, 3, 3}, {[]int{2, 3, 4}, 0, 3}, {[]int{0, 3, 4}, 1, 2}, {[]int{364, 365}, 0, 1}} {
		s := Stats{Daily: map[string]int{}}
		for _, i := range c.offsets {
			s.Daily[now.AddDate(0, 0, -i).Format(time.DateOnly)] = 1
		}
		s.streaks(now)
		if s.CurrentStreak != c.current || s.LongestStreak != c.longest {
			t.Fatal(c)
		}
	}
}
func TestCard(t *testing.T) {
	s := Stats{From: "2026-01-01", Through: "2026-12-31", Languages: map[string]int{"A&B": 1, "<test>": 1}}
	card := GenerateSVG(&s)
	if strings.Contains(GenerateStaticSVG(&s), "animation:") {
		t.Fatal("static card has motion")
	}
	if err := xml.Unmarshal([]byte(card), new(any)); err != nil {
		t.Fatal(err)
	}
	if strings.Count(card, "<rect ") != 366 || !strings.Contains(card, "A&amp;B") || card != GenerateSVG(&s) {
		t.Fatal("inconsistent SVG")
	}
}
func TestTruncation(t *testing.T) {
	if !(activity{Commits: make([]group, 100)}).truncated() {
		t.Fatal("missing repository cap")
	}
	var g group
	g.Repository.Visibility = "PUBLIC"
	g.Contributions.PageInfo.HasNextPage = true
	if !(activity{Reviews: []group{g}}).truncated() {
		t.Fatal("missing page")
	}
}

func TestPublicCardPresentation(t *testing.T) {
	s := Stats{}
	data, err := json.Marshal(s)
	card := GenerateSVG(&s)
	if strings.Contains(GenerateStaticSVG(&s), "animation:") {
		t.Fatal("static card has motion")
	}
	if err != nil || strings.Contains(string(data), "\"Repositories\"") || strings.Contains(string(data), "\"Forks\"") || strings.Contains(card, "Public repos") {
		t.Fatal("repository count leaked")
	}
	if strings.Count(card, "@keyframes clear") != 7 || !strings.Contains(card, "prefers-reduced-motion:no-preference") || !strings.Contains(card, "@keyframes travel") {
		t.Fatal("missing snake or motion preference")
	}
}
