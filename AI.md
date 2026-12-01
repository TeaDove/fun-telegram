# AI command

Use `!ai <prompt>` or `/ai <prompt>` in the current chat or Saved Messages.
The command preserves quotes, newlines, and flag-like words in the prompt.
Only commands sent by the account owner are executed.

The initial context includes the chat, topic, sender, command, reply, and available forward information.
The model can read current-chat history, individual messages, and participants through read-only functions.
History and participant pages contain at most 200 entries.
The runner limits model rounds, tool calls, output tokens, and elapsed time.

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

Usage includes every model turn, including requests made after tool results.
Reported output tokens include the model's reasoning tokens when the provider includes them in output usage.
The USD amount is an estimate based on provider usage and the configured prices per million tokens.

Default rates are GPT-6.2 Sol Standard rates: input 2, cached input 0.1, and output 10 USD per million tokens.
Above 272,000 input tokens per request, input and cached rates double and the output rate is multiplied by 1.5.
For other providers, configure the rates and set `FUN_AI__LONG_CONTEXT_THRESHOLD=0` to disable this surcharge.
Optional cache-write or provider-specific fees are not included.

## Local workflow test

Start an OpenAI-compatible model server, then supply its API base URL and model identifier:

```sh
LLM_TEST_BASE_URL="$FUN_LLM__BASE_URL" \
LLM_TEST_MODEL="$FUN_LLM__MODEL" \
LLM_TEST_TRANSCRIPT=/tmp/ai-workflow.md \
go test ./internal/apis/telegramapi -run '^TestAICommandToolWorkflow$' -count=1 -v
```

This runs the real model through the production supplier, agent loop, Telegram command, and history tool.
Telegram is simulated with a fictional chat.
The model must request history and return the latest decision in the required JSON format.
The Markdown transcript includes instructions, tools, context, model calls, history results, and Telegram output.
Without the model environment variables, the same test uses an HTTP model fixture for the regular test suite.
