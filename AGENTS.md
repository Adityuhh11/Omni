# AGENTS.md

Instructions for coding agents working in this repository (Claude Code reads this through `CLAUDE.md`). They are the rules a human
contributor follows too; [`CONTRIBUTING.md`](CONTRIBUTING.md) covers the process around them (issue first, setup, pull requests).
What a check can enforce is a check, not a line here: `internal/repolint`'s tests and the CI `commits` job say why when they fail.

Omni is a local-first launcher for Windows 11 and macOS 13+ (Apple Silicon): a Go core, Wails v3 with a Svelte + TypeScript page for the
UI, and a Python sidecar (the "memory engine") that runs local models for file search.

## Orient first

Read [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) before a non-trivial change: modules, data flow, invariants, and which file is for which
system. [`DESIGN.md`](DESIGN.md) comes first for work in `frontend/`. The engine's HTTP contract is [`docs/api.md`](docs/api.md);
[`docs/README.md`](docs/README.md) indexes the rest.

## Checks

Run what you touched before you say it is done; CI runs all of it on Windows and macOS.

```sh
go vet ./... && go test ./...    # launcher, and the repository's rules (internal/repolint); add -race for concurrent code
cd frontend && npm ci && npm test && npm run check     # page
cd sidecar && uv sync && uv run ruff check && uv run pyright && uv run pytest   # engine
```

Build: `.\scripts\build.ps1` (Windows) or `./scripts/build-mac.sh` (Mac). Tests that need a model or a large index skip themselves.
Retrieval quality: `uv run python -m omni_memory.eval` in `sidecar/` (needs `OMNI_LLAMA_SERVER` and `OMNI_MODEL_DIR`; see `sidecar/eval/README.md`).

## Judgment

- **One package = one job**, with a small API; Windows code in `x_windows.go`, Mac code in `x_darwin.go`, shared logic in `x.go`.
- **Names over comments.** Comment the *why*, never the *what*. Never swallow an error.
- **Fix a bug test-first.** Table tests for logic; trivial glue needs no test.
- **Stay in scope.** Do what the issue asks: no drive-by rewrites, renames or "improvements" across files nobody mentioned.
- **No slop.** No speculative abstractions, no "for later" scaffolding, no unused configuration. A new dependency needs a reason.
- **Measure, don't guess.** A change that affects speed, memory or search quality gets numbers before and after on the same machine
  (`cmd/panelbench` for the hotkey path; the retrieval eval in `sidecar`), in the pull request.
- **Docs follow code.** Update the doc that describes the code in the same commit.

## Constraints

- Models share 6 GB of graphics memory on a laptop GPU and must fit together. Only models use the GPU; index storage and search run on the CPU.
- The hotkey → panel path never waits on a model. The launcher opens in under 100 ms.
- Look at any new window at 125% display scale.
- Privacy: nothing leaves the machine except explicit calls to a configured LLM provider and requests the user starts or switches on. No
  telemetry. The README's privacy table is the full list; do not add to it casually.
- Settings live in `config.toml` in the per-user app folder. API keys go in the system credential store, never in files or git.

## Branches and commits

Branch from `dev`; never push to `main`. Commits are signed off by the human who submits them (`git commit -s`), not by an agent.
