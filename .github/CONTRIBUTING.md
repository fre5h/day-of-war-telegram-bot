# Contributing

Thank you for contributing to **Day of War Telegram Bot**. This guide covers what you need to get a change merged.

## Contents

- [Ways to contribute](#ways-to-contribute)
- [Development setup](#development-setup)
- [Project layout](#project-layout)
- [Making changes](#making-changes)
- [Commit messages](#commit-messages)
- [Pull requests](#pull-requests)
- [Reporting bugs and requesting features](#reporting-bugs-and-requesting-features)
- [Security](#security)
- [License](#license)

## Ways to contribute

- Report a bug or suggest a feature in [Issues](https://github.com/fre5h/day-of-war-telegram-bot/issues).
- Fix a bug or implement an issue someone has already reported.
- Improve tests, documentation, images or translations.

Before you start on a large change, such as a new command or a redesign of an image, open an issue so we can agree on the approach first.

## Development setup

### Requirements

- [Go](https://go.dev/dl/) 1.27 or newer
- [golangci-lint](https://golangci-lint.run/welcome/install/) v2.14.0, the version CI uses
- `make` and `zip`, to build the Lambda archive

### Get the code

```sh
git clone https://github.com/<your-username>/day-of-war-telegram-bot.git
cd day-of-war-telegram-bot
go mod download
```

### Common tasks

```sh
make test                   # run all tests with the race detector
golangci-lint run           # lint, the same check CI runs
make aws_lambda             # build archive.zip for a linux/arm64 Lambda
make aws_lambda ARCH=amd64  # the same for an x86_64 Lambda
```

### Previewing images

Every command answers with an image, so look at the result, not only at the tests. Render an image locally without running the bot:

```sh
go run ./cmd/preview                                    # /day, saved to day.png
go run ./cmd/preview -kind infographics                 # /infographics
go run ./cmd/preview -kind infographics -lang en        # /infographics_en
go run ./cmd/preview -date 2022-03-10 -o early.png      # the image for another date
```

Check both languages, and an early date as well as today: text length and timeline lengths change with the date.

The bot avatar and the BotFather description picture are generated too:

```sh
go run ./cmd/avatar                      # assets/avatar.png
go run ./cmd/avatar -format svg          # assets/avatar.svg
go run ./cmd/avatar -kind description    # assets/description.png
```

### Running the bot yourself

The bot reads two environment variables:

| Variable                  | Purpose                                                                |
|---------------------------|------------------------------------------------------------------------|
| `TELEGRAM_BOT_TOKEN`      | Bot token from [@BotFather](https://t.me/BotFather)                    |
| `TELEGRAM_WEBHOOK_SECRET` | Secret Telegram sends in the `X-Telegram-Bot-Api-Secret-Token` header  |

Use a separate test bot for development, never the production one. Do not commit tokens, secrets or `.env` files.

## Project layout

```
cmd/lambda/          entry point: Lambda bootstrap and wiring
cmd/preview/         renders command images locally
cmd/avatar/          renders the bot avatar and description picture
internal/bot/        webhook handler and command handling
internal/card/       image rendering: /day, /infographics, avatar, texts in both languages
internal/telegram/   Telegram Bot API client
internal/util/       day counting and duration formatting
```

## Making changes

1. Fork the repository and create a branch from `main`:
   ```sh
   git checkout -b fix/short-description
   ```
2. Make your change and keep it focused: one fix or feature per pull request.
3. Add or update tests. Every change in behaviour needs a test.
4. Format your code and check that everything passes:
   ```sh
   gofmt -s -w .
   go vet ./...
   golangci-lint run
   make test
   ```
5. If you change an image, render it with `cmd/preview` and attach before and after screenshots to the pull request.
6. If you change commands, configuration or build steps, update `README.md`.

### Code style

- Follow [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
- Keep packages under `internal/`. They are not a public API.
- Return errors with context (`fmt.Errorf("send photo: %w", err)`) instead of logging and continuing.
- Avoid new dependencies unless they are clearly needed. Explain why in the pull request.
- Write code comments in English.

### Days and texts

- Days are counted in Kyiv time (`Europe/Kyiv`), and the start date counts as day 1, both in day numbers and in durations. Keep it that way, and cover edge cases around midnight in tests.
- User-facing texts exist in Ukrainian and English (`internal/card/lang.go`). A text change needs both versions, with correct Ukrainian plural forms.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>: <short summary in the imperative mood>
```

Common types:

| Type       | Use for                                   |
|------------|-------------------------------------------|
| `feat`     | a new feature or command                  |
| `fix`      | a bug fix                                 |
| `test`     | adding or changing tests only             |
| `refactor` | code changes that do not change behaviour |
| `docs`     | documentation only                        |
| `build`    | build, CI, Docker or dependency changes   |
| `chore`    | anything else                             |

Examples:

```
feat: add Korean War to /infographics
fix: count the day in Kyiv time after midnight UTC
```

Rebase your branch on `main` before you open a pull request, and squash commits such as `fix tests` or `wip` into meaningful ones.

## Pull requests

Before you open a pull request, check that:

- [ ] the branch is up to date with `main`
- [ ] `make test` and `golangci-lint run` pass locally
- [ ] new behaviour has tests
- [ ] changed images are attached as screenshots, in both languages
- [ ] `README.md` is updated if needed
- [ ] the description explains **what** changed and **why**, and links the issue (`Closes #123`)

CI runs tests, lint and build on every pull request. A pull request is merged once CI is green and a maintainer has approved it. Every push to `main` is deployed to the production Lambda. Reviews may ask for changes. This is a normal part of the process.

## Reporting bugs and requesting features

When you report a bug, include:

- the command you sent to the bot
- what you expected and what happened instead, with a screenshot of the image if it looks wrong
- the date and time you sent it, since the images depend on the date
- the bot version or commit, if you run your own instance

## Security

Do not report vulnerabilities in public issues. Use [GitHub private vulnerability reporting](https://github.com/fre5h/day-of-war-telegram-bot/security/advisories/new) instead.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](../LICENSE) of this project.

Thank you! 💙💛
