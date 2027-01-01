package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const repoQuery = `query($login:String!,$cursor:String){
 user(login:$login){repositories(first:50,after:$cursor,ownerAffiliations:OWNER,privacy:PUBLIC){
 nodes{visibility isFork stargazerCount forkCount languages(first:100){edges{size node{name}} pageInfo{hasNextPage}}}
 pageInfo{hasNextPage endCursor}}}}`

const daysQuery = `query($login:String!,$from:DateTime!,$to:DateTime!){
 user(login:$login){activity:contributionsCollection(from:$from,to:$to){
 commits:commitContributionsByRepository(maxRepositories:100){repository{visibility} contributions(first:100){nodes{occurredAt commitCount} pageInfo{hasNextPage}}}
 pullRequests:pullRequestContributionsByRepository(maxRepositories:100){repository{visibility} contributions(first:100){nodes{occurredAt} pageInfo{hasNextPage}}}
 reviews:pullRequestReviewContributionsByRepository(maxRepositories:100){repository{visibility} contributions(first:100){nodes{occurredAt} pageInfo{hasNextPage}}}
 issues:issueContributionsByRepository(maxRepositories:100){repository{visibility} contributions(first:100){nodes{occurredAt} pageInfo{hasNextPage}}}
 }}}`

type user struct {
	Repositories struct {
		Nodes    []repo
		PageInfo struct {
			HasNextPage bool
			EndCursor   string
		}
	}
	Activity activity
}
type client struct{ token, login string }

func (c client) query(q string, v map[string]any) (*user, error) {
	v["login"] = c.login
	b, err := json.Marshal(map[string]any{"query": q, "variables": v})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub returned %s", resp.Status)
	}
	var result struct {
		Data   struct{ User *user }
		Errors []struct{ Type string }
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 || result.Data.User == nil {
		return nil, fmt.Errorf("GitHub returned incomplete data (%d errors)", len(result.Errors))
	}
	return result.Data.User, nil
}
func (s *Stats) addRepo(r repo) error {
	if r.Visibility != "PUBLIC" {
		return nil
	}
	s.Repositories++
	if r.IsFork {
		s.Forks++
		return nil
	}
	if r.Languages.PageInfo.HasNextPage {
		return fmt.Errorf("language list truncated")
	}
	s.Stars += r.StargazerCount
	s.ForksReceived += r.ForkCount
	for _, e := range r.Languages.Edges {
		s.Languages[e.Node.Name] += e.Size
	}
	return nil
}
func (a activity) truncated() bool {
	for _, groups := range [][]group{a.Commits, a.PullRequests, a.Reviews, a.Issues} {
		if len(groups) >= 100 {
			return true
		}
		for _, g := range groups {
			if g.Repository.Visibility == "PUBLIC" && g.Contributions.PageInfo.HasNextPage {
				return true
			}
		}
	}
	return false
}
func (s *Stats) addActivity(a activity) error {
	counts := []*int{&s.Commits, &s.PullRequests, &s.Reviews, &s.Issues}
	for i, groups := range [][]group{a.Commits, a.PullRequests, a.Reviews, a.Issues} {
		for _, g := range groups {
			if g.Repository.Visibility != "PUBLIC" {
				continue
			}
			for _, event := range g.Contributions.Nodes {
				at, err := time.Parse(time.RFC3339, event.OccurredAt)
				if err != nil {
					return err
				}
				day := at.UTC().Format(time.DateOnly)
				if day < s.From || day > s.Through {
					continue
				}
				n := 1
				if i == 0 {
					n = event.CommitCount
				}
				*counts[i] += n
				s.Daily[day] += n
				s.Contributions += n
			}
		}
	}
	return nil
}

// Split busy windows rather than accepting a truncated contribution list.
func (c client) collect(s *Stats, start, end time.Time) error {
	u, err := c.query(daysQuery, map[string]any{"from": start.Format(time.RFC3339), "to": end.Add(-time.Second).Format(time.RFC3339)})
	if err != nil {
		return fmt.Errorf("activity from %s: %w", start.Format(time.DateOnly), err)
	}
	if !u.Activity.truncated() {
		return s.addActivity(u.Activity)
	}
	if end.Sub(start) <= time.Second {
		return fmt.Errorf("activity exceeds GitHub query limits")
	}
	mid := start.Add((end.Sub(start) / 2).Truncate(time.Second))
	if err = c.collect(s, start, mid); err != nil {
		return err
	}
	return c.collect(s, mid, end)
}
func (s *Stats) streaks(today time.Time) {
	run := 0
	for i := 364; i >= 0; i-- {
		if s.Daily[today.AddDate(0, 0, -i).Format(time.DateOnly)] > 0 {
			run++
			s.ActiveDays++
			if run > s.LongestStreak {
				s.LongestStreak = run
			}
		} else if i != 0 {
			run = 0
		}
	}
	s.CurrentStreak = run
}
func FetchStats(token, login string, now time.Time) (*Stats, error) {
	c := client{token, login}
	today := now.UTC().Truncate(24 * time.Hour)
	start, end := today.AddDate(0, 0, -364), today.AddDate(0, 0, 1)
	s := &Stats{Username: login, From: start.Format(time.DateOnly), Through: today.Format(time.DateOnly), Daily: map[string]int{}, Languages: map[string]int{}}
	var cursor any
	for {
		u, err := c.query(repoQuery, map[string]any{"cursor": cursor})
		if err != nil {
			return nil, err
		}
		for _, r := range u.Repositories.Nodes {
			if err = s.addRepo(r); err != nil {
				return nil, err
			}
		}
		page := u.Repositories.PageInfo
		if !page.HasNextPage {
			break
		}
		if page.EndCursor == "" || cursor == page.EndCursor {
			return nil, fmt.Errorf("invalid repository cursor")
		}
		cursor = page.EndCursor
	}
	for start.Before(end) {
		next := start.AddDate(0, 0, 28)
		if next.After(end) {
			next = end
		}
		if err := c.collect(s, start, next); err != nil {
			return nil, err
		}
		start = next
	}
	s.streaks(today)
	return s, nil
}
