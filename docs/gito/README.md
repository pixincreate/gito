# Pull requests and reviews

Gito reads the GitHub repository from `origin`.
Use `--repo owner/repo` to select another repository.
By default, Gito uses authenticated `gh` or falls back to `curl` with `GITHUB_PAT`.
Use `--backend=gh` or `--backend=curl` to select one.

## Review a pull request

```sh
gito pr list --state open --limit 10
gito pr view 42
gito pr diff 42
gito pr reviewers 42
gito pull comments 42 --output review.txt
```

`list` shows one page of PRs, by default 30 open PRs.
`reviewers` lists pending requests.
`comments` shows one page of inline comments and overwrites the output file if specified.
For paginated history, use the [contribution collector](contributions.md).

## Make changes

To reply, use the number after `#discussion_r` in the original comment URL.

```sh
gito pull replies 42 12345 --body "I added a check for empty responses."
```

Push your branch before creating a PR.
Only `gh` applies `--label`, `--assignee`, and `--reviewer`.

```sh
gito --backend=gh pr create "Handle empty responses" --head fix/empty --base main --label bug
```

Run `gito pr merge 42 --method squash` to merge or `gito pr close 42` to close without merging.
Merge methods are `merge` (default), `squash`, and `rebase`.
Do not use `--delete-branch` for forks.
It deletes the branch name in the target repository.
If a command fails after a write, check the PR before you retry.
