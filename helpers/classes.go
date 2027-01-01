package helpers

type Stats struct {
	Username                                                string
	From, Through                                           string
	Stars, ForksReceived                                    int
	Commits, PullRequests, Reviews, Issues                  int
	Contributions, ActiveDays, CurrentStreak, LongestStreak int
	Languages                                               map[string]int
	Daily                                                   map[string]int
}

type repo struct {
	Visibility                string
	IsFork                    bool
	StargazerCount, ForkCount int
	Languages                 struct {
		Edges []struct {
			Size int
			Node struct{ Name string }
		}
		PageInfo struct{ HasNextPage bool }
	}
}

type group struct {
	Repository    struct{ Visibility string }
	Contributions struct {
		Nodes []struct {
			OccurredAt  string
			CommitCount int
		}
		PageInfo struct{ HasNextPage bool }
	}
}
type activity struct {
	Commits, PullRequests, Reviews, Issues []group
}
