# Public GitHub activity

A Go tool that turns public GitHub activity into a profile card and a daily JSON dataset. Both files are regenerated twice a day by [GitHub Actions](.github/workflows/stats.yml).

![Public activity](stats.svg)

## Counting rules

- The window includes today and the preceding 364 UTC dates. Each cell represents a day, from Sunday at the top to Saturday at the bottom. Brighter cells start at 1, 4, 10 and 20 contributions.
- Count GitHub-attributed commits, opened issues, opened pull requests and submitted pull request reviews grouped by repository. Only repositories with explicit `PUBLIC` visibility qualify. This includes public upstream projects. Anonymous private activity, repository creation and GitHub's combined calendar totals are excluded.
- A day with at least one qualifying contribution extends the streak. Today's streak can continue from yesterday until today ends in UTC. Both streaks are measured within the displayed window.
- The gold snake crosses the public calendar once per cycle. A [static card](stats-static.svg) is available for reduced motion. Repository totals are omitted from the card and the JSON. Language percentages are based on GitHub's byte counts across original public repositories only. Only the five largest languages are shown. Stars and forks received by original projects are recorded in [stats.json](stats.json).
- The collector pages through repositories and splits busy time windows. It stops on incomplete results so the workflow preserves the last successful snapshot. No repository names, event text or tokens are written into the snapshot.

## Run locally

Use the Go version in [go.mod](go.mod). Set `ACCESS_TOKEN` in your shell using a credential manager. Read access to public GitHub data is sufficient.

```sh
go test ./...
GITHUB_USERNAME=vimalyad go run .
```

The scheduled job uses GitHub's built-in workflow token. Write permission is needed to commit the two output files. A separate personal token is unnecessary.
