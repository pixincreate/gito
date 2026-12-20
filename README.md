# Gito

Manage GitHub pull requests, reply to review comments, and track contributions across repositories.

## Install

```sh
go install github.com/pixincreate/gito@master
gh auth login
```

To build from this checkout, run `make build` and use `./dist/gito`.

## Start

```sh
gito pr list --repo owner/repo
gito pull comments 42 --repo owner/repo
gito contrib collect --dry-run
```

- [Pull requests and reviews](docs/gito/README.md)
- [Contribution archives and reports](docs/gito/contributions.md)
- [Go style and checks](docs/go-style/README.md)

## License

Copyright 2026 pixincreate.
Licensed under the [Apache License, Version 2.0](LICENSE).
Individual files and third-party material can specify different terms.
Material published under CC0 1.0 Universal remains available under CC0.
This includes unchanged material in later versions.
