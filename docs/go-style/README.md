# Go style

Follow the [Google Go Style Guide](https://google.github.io/styleguide/go/) and [Effective Go](https://go.dev/doc/effective_go).

## Where to make changes

- [cmd](../../cmd) defines commands, flags, and output.
- [internal/cli](../../internal/cli) selects the client and uses [internal/config](../../internal/config) to identify the repository.
- [internal/command](../../internal/command) runs external programs.
- [internal/github](../../internal/github) shares REST requests and response handling across backends.
- [internal/contributions](../../internal/contributions) collects evidence, verifies archives, and builds reports.

## Conventions

Keep flags local to the command constructor.
Pass the command context to external programs.
Keep diagnostics on stderr and data on stdout.
Return errors from `RunE` and use `%w` to add context.
Check writes and closes, and use `errors.Join` if both fail.
Test visible behavior with temporary files and local fixtures for remote writes.

## Checks

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build ./...
golangci-lint run --max-same-issues=0 --max-issues-per-linter=0
typos
git diff --check
```

`gofmt -l .` must print no paths.
Fix warnings instead of disabling checks.
