# Telegram client utilities

A Go Telegram user-account client with QR login.

## Components

- Telegram API handles commands, document downloads, and history collection.
- Analytics builds chat statistics and charts.
- LLM supplier connects the AI command to Responses or Chat Completions endpoints.

## Features

- `!stats` builds statistics for selected chats.
- `!dump-history` exports ZIP-compressed JSONL with chat, topic, author, message, and attachment metadata.
- `!ai <prompt>` answers using the sender name and optional attached history, as described in [AI.md](AI.md).
