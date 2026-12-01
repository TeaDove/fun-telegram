@README.md

## Project

- This is a Go Telegram user-account client using gotgproto and gotd, with QR login and commands in Saved Messages
  or the current chat.
- Telegram commands and history collection live in internal/apis/telegramapi; export records live in
  internal/dtos/tgdtos; analytics and charts live in internal/services and internal/utils.
- History dumps are ZIP archives containing JSONL. Keep records compact and preserve chat and topic identity.

## Agent workflow

- Make all repository changes on the dev-agent branch. Switch to it before editing; create it if it does not exist.
- After each completed change, run the relevant checks and commit that change on dev-agent.
- At task completion, push dev-agent and open a pull request against the default branch. Reuse an existing open
  pull request for dev-agent rather than creating duplicates.
- After opening or updating that pull request, self-review all changes relative to its base using the repository's
  review rules. Report findings and propose concrete fixes; do not apply fixes as part of the review itself.

## README

- Include only brief C1/C3-level component descriptions and a feature list, with at most one sentence per
  component and per feature. An optional opening may describe the project in three or four sentences.
- Before any README.md edit, read the entire file and check every statement against the current project.

## Verification

- Before committing Go changes, run go build ./..., go test ./..., and pre-commit run -a.
- Verify Telegram command behavior with mocked API calls, including Saved Messages and source-chat replies.
- When changing Dockerfile, build the image and exercise the affected build path.
- Keep command names, repeated chat-name selection, quiet mode, progress formatting, and dump records consistent
  between !stats and !dump-history.
- Use cockroachdb/errors for wrapped errors and dotted event names in zerolog Msg calls.
