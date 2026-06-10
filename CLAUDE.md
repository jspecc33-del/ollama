# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Ollama is a Go server that runs large language models (LLMs) locally. It exposes a REST API on `localhost:11434` by default and manages model downloading, scheduling, and inference via backends including llama.cpp, MLX, and an experimental native Ollama engine.

## Build and Run

**Run the server (development):**
```shell
go run . serve
```

**Build native acceleration libraries first (Linux/macOS/Windows):**
```shell
cmake -B build
cmake --build build
go run . serve
```

> If CGO gets out of sync with native code, run `go clean -cache` before building.

**Docker:**
```shell
docker build .
# ROCm variant:
docker build --build-arg FLAVOR=rocm .
```

**MLX engine (Apple Silicon):**
```shell
cmake -B build --preset MLX
cmake --build build --preset MLX --parallel
cmake --install build --component MLX
```

## Testing

**Run all tests:**
```shell
go test ./...
```

**Run a single test:**
```shell
go test ./server/ -run TestScheduler
go test ./api/ -run TestClientChat
```

**Run with synctest (required for some concurrency tests; CI always uses it):**
```shell
GOEXPERIMENT=synctest go test ./...
```

To enable synctest permanently:
```shell
go env -w GOEXPERIMENT=synctest
```

**Integration tests** live in `integration/` and require a running server.

## Linting

```shell
golangci-lint run
```

The linter config is in `.golangci.yaml`. Formatters `gofmt` and `gofumpt` are enabled. Several staticcheck checks are disabled (see `.golangci.yaml` for the list). The `errcheck` linter is disabled project-wide.

## Architecture

```
main.go           → cmd.NewCLI()          (Cobra CLI entry point)
cmd/              → CLI commands (run, pull, push, list, serve, bench, launch…)
server/           → HTTP API server (gin-based), model scheduler, blob/image storage
  routes.go       → All REST endpoint handlers
  sched.go        → Model scheduler: loads/evicts models across GPUs
api/              → Shared request/response types (client.go, types.go)
llm/              → LLM subprocess management; spawns runner processes via os/exec
runner/           → Dispatches to llamarunner, ollamarunner, mlxrunner, imagegen
  llamarunner/    → llama.cpp backend runner subprocess
  ollamarunner/   → Native Ollama engine runner subprocess
llama/            → CGO bindings to the llama.cpp library
model/            → Model loading, tensor I/O, architecture-specific implementations
  models/         → Per-architecture model definitions (llama, gemma, qwen, …)
convert/          → SafeTensors/PyTorch → GGUF conversion for many architectures
discover/         → GPU discovery (CUDA, ROCm, Vulkan, Metal, CPU fallback)
openai/           → OpenAI-compatible API translation layer
anthropic/        → Anthropic-compatible API translation layer
envconfig/        → All environment-variable configuration (config.go)
template/         → Prompt template rendering (Go text/template based)
kvcache/          → KV cache management
sample/           → Token sampling logic
tokenizer/        → Tokenizer implementations
tools/            → Tool/function-call parsing and formatting
thinking/         → Thinking/reasoning token handling
auth/             → Authentication (ed25519 keypair, SSH-style)
fs/ggml/          → GGML file format reading
manifest/         → OCI-style model manifest handling
parser/           → Modelfile parser
format/           → Size/duration formatting utilities
progress/         → Download progress tracking
x/               → Experimental features (image generation, MLX runner, agent, create)
integration/      → End-to-end integration tests
```

### Request Flow

1. Client sends HTTP request to `server/routes.go`
2. Routes call the `Scheduler` (`server/sched.go`) to get a loaded model runner
3. Scheduler manages model loading/eviction across GPUs via `discover/`
4. Loaded runner is an `llm.LlamaServer` interface backed by a subprocess in `llm/server.go`
5. The subprocess (one of the `runner/` variants) performs actual inference
6. Responses stream back through the HTTP handler as JSON objects

### API Compatibility

- Native Ollama API: `POST /api/generate`, `POST /api/chat`, `POST /api/embed`, etc.
- OpenAI-compatible: `POST /v1/chat/completions`, `POST /v1/embeddings`, etc. (translated in `openai/`)
- Anthropic-compatible: messages API (translated in `anthropic/`)

Model names use `model:tag` format (e.g., `llama3.2:8b`). Untagged names default to `latest`.

## Key Environment Variables

All configuration is in `envconfig/config.go`:

| Variable | Default | Purpose |
|---|---|---|
| `OLLAMA_HOST` | `127.0.0.1:11434` | Server bind address |
| `OLLAMA_MODELS` | `~/.ollama/models` | Model storage path |
| `OLLAMA_KEEP_ALIVE` | `5m` | How long models stay loaded |
| `OLLAMA_LOAD_TIMEOUT` | `5m` | Timeout for model loading |
| `OLLAMA_DEBUG` | `false` | Enable debug logging |
| `OLLAMA_FLASH_ATTENTION` | `false` | Enable flash attention |
| `OLLAMA_KV_CACHE_TYPE` | `` | KV cache quantization type |
| `OLLAMA_SCHED_SPREAD` | `false` | Schedule across all GPUs |
| `OLLAMA_NEW_ENGINE` | `false` | Use native Ollama engine |
| `OLLAMA_CONTEXT_LENGTH` | `0` (model default) | Default context length |
| `OLLAMA_ORIGINS` | localhost variants | Allowed CORS origins |
| `OLLAMA_AUTH` | `false` | Enable client-server auth |
| `OLLAMA_VULKAN` | `false` | Enable Vulkan backend |

## Conventions

**Commit message format** (from CONTRIBUTING.md):
```
<package>: <short description starting with lowercase>
```
The package is the most affected Go package name (e.g., `server`, `llm/backend/mlx`). The description should complete the sentence "This changes Ollama to…".

**Tests:** Test behavior, not implementation. Use `testify` assertions.

**Dependencies:** Add sparingly; explain why existing approaches were insufficient.

**API compatibility:** Do not break backwards compatibility in the Ollama or OpenAI-compatible APIs.

**Acceleration library detection:** At runtime, Ollama looks for shared libraries relative to the `ollama` executable: `./lib/ollama` (Windows), `../lib/ollama` (Linux), `.` (macOS), or `build/lib/ollama` (development).
