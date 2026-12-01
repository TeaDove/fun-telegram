# AI command

Use `!ai <prompt>` or `/ai <prompt>` in the current chat or Saved Messages.
The command preserves quotes, newlines, and flag-like words in the prompt.
Only commands sent by the account owner are executed.

The only automatic Telegram context is the command sender's display name and username.
Send a `.jsonl.zip` document with `!ai <prompt>` as its caption, or reply with the command to a document
in the same chat, including a forwarded one. The command attachment takes priority over a reply attachment.
The archive must contain one regular UTF-8 `.jsonl` file. Limits are 8 MiB compressed and 16 MiB uncompressed.
The model receives the full JSONL as text in a single request, subject to the provider's context limit.
Use `!dump-history` to produce a compatible archive.

Responses are quoted and followed by `in Xm, Y tokens, Z$`.
Long answers are split across Telegram messages, with the usage footer on the final part.

## Providers

The generic supplier contract is independent of the model and transport.
The HTTP supplier supports `responses` and `chat_completions` protocols.

GPT-6.2 Sol defaults to Responses with low reasoning effort.
Configure `FUN_LLM__API_KEY` and `FUN_LLM__BASE_URL` for the intended API endpoint.
The example environment uses the official OpenAI endpoint; deployments using a proxy must set their proxy base URL.

For a local OpenAI-compatible server, configure:

```dotenv
FUN_LLM__PROTOCOL=chat_completions
FUN_LLM__MODEL=qwen2.5:7b-instruct
FUN_LLM__REASONING_EFFORT=default
FUN_LLM__TEMPERATURE=0
FUN_AI__INPUT_PRICE=0
FUN_AI__CACHED_INPUT_PRICE=0
FUN_AI__OUTPUT_PRICE=0
FUN_AI__LONG_CONTEXT_THRESHOLD=0
```

Set `FUN_LLM__BASE_URL` to the local server's API base URL.
An API key is optional for servers that do not require authentication.
Reasoning effort `default` omits the setting and lets the provider choose its behavior.

## Usage and cost

Usage is reported for the single model request.
Reported output tokens include the model's reasoning tokens when the provider includes them in output usage.
The USD amount is an estimate based on provider usage and the configured prices per million tokens.

Default rates are GPT-6.2 Sol Standard rates: input 2, cached input 0.1, and output 10 USD per million tokens.
Above 272,000 input tokens per request, input and cached rates double and the output rate is multiplied by 1.5.
For other providers, configure the rates and set `FUN_AI__LONG_CONTEXT_THRESHOLD=0` to disable this surcharge.
Optional cache-write or provider-specific fees are not included.
