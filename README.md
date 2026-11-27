# Testgent

A Go command-line agent that uses an LLM to choose tools and answer a question.
Requires Go 1.24 or newer. The Python tool also requires a running Docker
daemon and the Python image below.

## Run

The included [config.json](config.json) selects DeepSeek Flash. Set
`DEEPSEEK_API_KEY` in your shell and run this from the project directory.

```sh
docker pull python:3.13-slim
go run . "Read location.txt for the coordinates, fetch the current temperature, then write and run a Python script to convert it to Fahrenheit. Report both temperatures."
```

## Configuration

The agent uses [go-openai](https://github.com/sashabaranov/go-openai) with any
OpenAI-compatible Chat Completions endpoint that supports function calling.

| Field | What to set |
| --- | --- |
| `base_url` | Inference API base URL, such as `https://api.deepseek.com` or `https://api.openai.com/v1`. The client appends `/chat/completions`. |
| `model` | The model ID at that endpoint. |
| `api_key_env` | The environment variable holding the API key. Omit for a local endpoint that needs no key. |
| `max_tokens` | Optional output token limit for providers that accept `max_tokens`. |
| `reasoning_effort` | Optional provider setting. Keep `none` for direct DeepSeek so it uses non-thinking mode. |

Use `go run . -config other.json "your question"` to select another config.

## How it works

Go sends the question and tool definitions to the model. When the model requests a
tool, Go executes it and sends the result back under the corresponding call ID.
The loop ends with an answer or after eight model requests. Tool names appear on
stderr and the answer appears on stdout.

The loop lives in `agent.go`. Each tool in `internal/tools` implements
`Tool` with its function schema and a `Run` method.

| Tool | What it can do |
| --- | --- |
| `read_file` | Read a UTF-8 file up to 16 KiB inside `data/`. |
| `run_python` | Run Python source supplied by the model and return its output. |
| `get_weather` | Fetch the current temperature from Open-Meteo using numeric coordinates. |

Python runs as an unprivileged user in a disposable container with no network
access or host mounts. It can write temporary files inside the container.
Each script has a 5-second runtime limit and an 8 KiB output limit. Use
`print()` to return a result that the agent can use in its answer.

Use files you are comfortable sending to the configured model provider, since
file contents read by the agent become tool results.
