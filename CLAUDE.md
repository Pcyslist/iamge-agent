# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

- Build: `./build.sh` — installs `golangci-lint v1.64.8` if missing, runs `go mod tidy -v`, `go fmt`, `go vet`, then builds `./cmd/agent/main.go` → `./main`. The script sets `GOPROXY=http://cloudartifact.ipd.hihonor.com/artifactory/go-remote/` and `GOSUMDB=off` (internal Hihonor proxy). `golangci-lint run` itself is commented out in the script.
- Quick build (skip lint/tidy): `go build -ldflags="-w -s" -o main ./cmd/agent/main.go`
- Run: `./main` — reads `agent.yaml` from CWD; override with `CONFIG_PATH=/path/to/yaml`.
- The service listens on `server.port` in `agent.yaml` (default 8080).
- No test suite exists yet — `go test ./...` will find nothing. End-to-end verification is by `curl`-ing the live endpoints and reading the structured access/HTTP-client logs.

## Endpoints

- `GET  /agent/v1/hello` — health check
- `POST /agent/v1/process` — main agent pipeline; body is `model.AgentRequest`

## Architecture

The service is a thin HTTP orchestrator fronting a Triton inference server and an OpenAI-compatible LLM. The full request flow lives in `internal/service/agent_service.go` `Process()`:

1. **Preprocess** — POST the request (with each `Tool` converted via `Tool.ConvertToLLMFormat`) to Triton's KServe `v2/.../infer` endpoint. The payload is wrapped inside `inputs[0].data[0]` (`datatype=BYTES`, `name=INPUT_DATA`) with a `PROCESS_TYPE: "preprocess"` discriminator. Triton returns `messages` + `tools` ready for the LLM.
2. **CallLLM** — POST `{model, messages, tools, tool_choice:"auto", max_tokens, temperature}` to `{llm.url}/chat/completions` (OpenAI-compatible). Provider is picked by `llm.provider` in `agent.yaml` (`doubao` or `qianwen`); `config.GetActiveLLM()` returns the active block. LLM `tool_calls` are flattened to `[[name, paramsMap], ...]`.
3. **Postprocess** — POST those tool calls (with `PROCESS_TYPE: "postprocess"`) back to the **same** Triton endpoint; Triton dispatches by `PROCESS_TYPE`. Response is unmarshaled into `model.FinalResponse`.

### Key implementation notes

- **Triton must NOT go through HTTP proxy** — Triton is on internal IP (`10.78.8.9`). Use `httpx.GetNoProxyClient()` for Triton calls; use `httpx.GetClient()` for the LLM. Both clients live in `pkgs/httpx/client.go` and are pre-wrapped with a `RoundTrip` logger that emits `HttpClientLog` zerolog lines per call. Don't construct new `req.Client` instances inline — reuse these singletons.
- **Triton I/O is double-encoded**: the real JSON payload is a string inside `inputs[0].data[0]`, and the response JSON is a string inside `outputs[0].data[0]`. `callTriton` handles both directions transparently.
- **Tool schema convention** (`internal/model/request.go` `Tool.ConvertToLLMFormat`): the client's `InputSchema.Properties` is treated as a **flat parameter list** (not a wrapper with one nested object). Each `PropertySchema` may carry an `Enum []interface{}` (mixed string/number) which is passed through to the LLM `parameters.properties[k].enum`. `Tool.UnderageControl` is parsed but currently not forwarded to the LLM. See `docs/tools_definition.MD` for the canonical client-input and Triton-input shapes.
- **HTTP server stack**: `pkgs/httpx/server.go` `NewServer(name)` returns a Gin engine with `gin.Recovery` + OTEL `otelgin.Middleware` + an access-log middleware that captures the first 1 KB of request body (via `util.LimitedBuffer`) and emits `HttpServerLog`. Logging goes through `pkgs/log` (zerolog wrapper; use `log.I(ctx)`, `log.W(ctx)`, `log.E(ctx)` to get level-tagged events).
- **Context propagation**: `Process`, `Preprocess`, `CallLLM`, `Postprocess`, `callTriton` all take a `context.Context` (threaded from the Gin handler). Always pass it through to `req.R().SetContext(ctx)` on new HTTP calls so trace IDs and access logs correlate.
- **Always `defer resp.Body.Close()`** after `req` calls — existing call sites do this and the access logger relies on `Close()` firing to emit the final latency line.
- Config is loaded once at startup from `agent.yaml` (or `$CONFIG_PATH`); no hot reload. `agent.yaml` contains real API keys — don't commit changes to those values.

## Code Layout

- `cmd/agent/main.go` — wires config → service → handler → Gin router (`pkgs/httpx.NewServer`)
- `internal/config` — YAML config + `GetActiveLLM()` provider switch (`doubao` | `qianwen`, default `doubao`)
- `internal/handler` — Gin handler; thin, just binds JSON and delegates
- `internal/service` — the 3-stage pipeline above; all external HTTP lives here
- `internal/model` — client API types, Triton wire types, LLM wire types, and `Tool.ConvertToLLMFormat`
- `pkgs/httpx` — shared `req` clients (proxy/no-proxy) and Gin server factory with middleware
- `pkgs/log` — zerolog context wrappers (`I`/`W`/`E`/`WithLevel`)
- `pkgs/util` — small helpers (e.g. `LimitedBuffer` for capped request-body capture)
- `docs/` — Chinese-language specs: `服务接口.MD` (client-facing API), `算法接口.MD` (Triton contract), `tools_definition.MD` (canonical tools-field structure). Consult these before changing request/response shapes.
- `agent.yaml` — runtime config; contains real API keys
- `app_define.json` — application manifest (deployment metadata)
