# Contribution archives

Run `gito contrib collect --dry-run` for prompts and an access check.
GitHub collection requires Git and an authenticated `gh` account with repository and project read access.
For Git history only, use an `ssh://` URL and supply the commit email.

```sh
gito contrib collect --username octocat --repo owner/api --repo owner/web
```

## Save settings

Pass `--config local.json` to use a file.
Keep settings and output private.
Records can contain email addresses, comments, and code.

```json
{
  "username": "octocat",
  "repos": ["owner/api", "owner/web"],
  "emails": ["dev@example.org"],
  "aliases": ["Git Name"],
  "out": "contributions",
  "themes": {"Reliability": ["retry", "timeout"]}
}
```

Flags override settings.
`--repo` replaces all sources.
Repeat `--email` or `--alias` for additional identities.

```sh
gito contrib collect --config local.json --dry-run
gito contrib collect --config local.json
gito contrib verify contributions/archive
```

Repeat the collection command to resume.
Use `--refresh` to move the old archive to `previous-<timestamp>` and scan again.
`verify` checks saved files against checkpoints and reports known gaps.

## Read the results

Gito scans Git history, pushes, and visible PRs and issues, including open ones.
It checks assignments, comments, reviews, review requests you sent, commits, and merges.
Each match has a `data.json` file under `archive/<owner>/<repo>/<kind>/<number-or-sha>/`.
Name-only matches and conflicting identities do not confirm authorship.
Push-only records identify pushes when the commit is unavailable.

Collection writes `summary.json` and `report.md`.
To filter one archive offline, use a separate output directory.

```sh
gito contrib report contributions/archive --config local.json \
  --since 2026-01-01 --until 2026-06-30 --out contributions/first-half
```

Both UTC dates are inclusive.
The filter uses activity dates, so a review on an older PR counts but undated evidence does not.
Reports count submitted reviews and distinct PRs reviewed separately.
The first theme in alphabetical order that matches the title or commit subject sets the group.
