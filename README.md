# Telegram client utilities

A Go Telegram user-account client with QR login.

## Components

- Telegram API handles commands, chat context, and history collection.
- Analytics builds chat statistics and charts.
- LLM supplier connects the AI agent to Responses or Chat Completions endpoints.

## Features

- `!stats` builds statistics for selected chats.
- `!dump-history` exports compressed JSONL with chat, topic, author, message, and attachment metadata.
- `!ai <prompt>` answers with chat context and data tools; configuration and local testing are described in
  [AI.md](AI.md).
