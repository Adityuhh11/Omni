# Documentation index

New here? The repository's [`README.md`](../README.md) explains what Omni is and how to install it; `GUIDE.md` has the rest.
To contribute, read [`CONTRIBUTING.md`](../CONTRIBUTING.md), then `ARCHITECTURE.md`.

| Doc | Answers |
|---|---|
| `GUIDE.md` | For users: every command and key, file search, `config.toml`, where Omni keeps its files, updating, and how it works. |
| `ARCHITECTURE.md` | How the system fits together: modules, data flow, on-disk formats, invariants, and which code is for Windows and which for a Mac. |
| `ERRORS.md` | How a failure is told to the person (one sentence, once) and written for the developer (the raw error behind a code); how to add a cause. |
| `STATE_MACHINES.md` | Every state machine in the code (named or implied): states, invariants and transitions. |
| `api.md` | The HTTP contract the Go launcher codes against: process contract, routes, status codes. |
| `ROADMAP.md` | What comes next, and what is not planned. |
| `RELEASING.md` | How versions are numbered and how a release is cut. |
| `SCRIPTS.md` | Script commands: the `@omni` lines, how scripts run, and scripts as Omni AI tools. |
| `INSTALL-MAC.md` | Installing, updating and removing Omni on a Mac, and the permissions macOS asks for. |
| `/DESIGN.md` | The visual system of the launcher panel (read before changing `frontend/`). |
| `/sidecar/eval/README.md` | The retrieval-quality eval: the public corpus, the golden queries and the baseline. |

Docs that describe code change in the same commit as the code.
