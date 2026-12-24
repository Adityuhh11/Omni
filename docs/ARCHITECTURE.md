# Architecture

Living document. Update it in the same commit as the code it describes.

## Overview

Omni is a local-first, AI-native launcher for Windows. Two processes cooperate:

- the **Go launcher** (`cmd/omni`, `internal/`): hotkey, tray, indexing manager, UI (Wails v3 + Svelte), calls the sidecar;
- the **Python sidecar** (`sidecar/`): the *memory engine* that indexes files and answers search queries.

They talk over authenticated localhost HTTP. The GPU hosts only models: the embedding model, which runs in a llama.cpp server the
engine owns (about 1.1 GB of VRAM), and, when the person turns Omni AI on, a chat model in a second llama.cpp server the launcher owns (about 1.2 GB);
index storage and search run on the CPU. The engine is installed under
`%LOCALAPPDATA%\Omni\engine\` and is optional: the launcher works without it.

## Launcher packages (`cmd/omni`, `internal/`)

`cmd/omni/main.go` is the only place that wires packages together: it loads the settings, builds each service, registers them
with Wails (the Svelte page calls them as bound methods) and subscribes to settings changes. Everything else is one package, one
job. The hotkey to panel path touches none of the slow parts: apps, tags, pins and the web are answered in-process, files come from
the engine only after the page asks.

| Package | Job |
|---|---|
| `panel` | The search bar window: global hotkey, cloaked (not hidden) window, keyboard hand-back to the previous program, and the place the person last dragged it to |
| `palette`, `rank`, `apps`, `web`, `state`, `snippets`, `clipboard` | What the bar answers instantly: ranking (`rank`), the Start Menu list and launching (`apps`), web and quicklinks (`web`), launch history, tags and pins (`state`), pasted text (`snippets`, `clipboard`); `palette` decides which rows show and what Enter does, and fills the quick-open row beside the bar (`quickopen.go`: the slots set by hand, then `suggest`, then common apps) |
| `suggest` | Which apps someone is about to want, for the quick-open row: the launch times `state` keeps (at most 20 per app) scored by frecency, lifted by how many fall near this time of day on this kind of day. It keeps nothing of its own and reads nothing else |
| `notes`, `timer`, `calc`, `system` | Quick markdown notes kept as `.md` files (a small note window that edits them with CodeMirror 6, rendering as you type, and a history window that lists them: `frontend/src/lib/notes/`, `NotesHistory.svelte`), the countdown and pomodoro (its state lives in Go; `Timer.svelte` only shows it, and `TimerSet.svelte`, a window of its own, sets one), arithmetic and unit conversion, and the system actions the bar offers (lock, sleep, hibernate, display off, sign out, restart, shut down, Task Manager, Recycle Bin, Windows Settings; the three that end the session take a second Enter within 5 s). `palette` turns each into rows; `settingsui.Window` is the one host of the settings, setup, notes, timer and dictation windows (the pill is `passive`: an overlay at the bottom middle, made once and never hidden, `WS_EX_NOACTIVATE` added to Wails' own style after creation, and cloaked through DWM whenever there is nothing to show, as the bar is, so it is out of sight and out of the mouse's way and showing it never takes the keyboard; replacing Wails' style made a layered window that drew as a white box; the history is a card like the notes') |
| `focus` | `Look` reads the program and the site in front once, for dictation's history. While a focus period runs (`timer.Focusing`), looks at the window in front once a second (with no timer running it sleeps on `timer.WhenRunning`, as the timer's own loop does) and hides it when its program or the site its browser shows is on the person's list (`[timer] block_sites`, `block_apps`); `main.go` then shows the timer |
| `calendar` | The calendars. Subscribed ones are read only: each is a subscription address (iCalendar) in the credential store (`calendar-<id>`); fetched every 15 minutes into `<data>\calendar\<id>.ics` and held parsed in memory, so the bar's `cal` and `join` rows, the calendar window and Omni AI's `calendar_events` tool never wait for the network. `ics.go` reads the feed, `expand.go` lists the occurrences in a window of time (recurrence through `rrule-go`, moved and cancelled occurrences, meeting links). Omni's own calendar (`own.go`) is the one the window can change: its events are kept as an iCalendar file, `<data>\calendar\omni\events.ics`, written by `writeICS` (UTC times, all-day dates, escaped and folded lines), so Settings' Export copies it as it is for Google Calendar to import; `Save` and `Delete` refuse an event that is not Omni's, and Omni's events come back from `Between` with `Own` set, drawn in the accent |
| `search`, `files` | File search from the launcher's side: ask the engine, place each hit on disk, open or reveal it (only inside indexed folders; a moment in a recording opens in VLC, mpv or Media Player Classic at that moment), thumbnails |
| `soundoffer` | When the bar offers to search the sound of audio files and videos (file search on, the choice left at file names): next to a file search, with what it would cost for the person's folders; "not now" is remembered for a month |
| `survey`, `estimate` | Count what the folders hold (the engine's `POST /survey`, in the background) and say how long indexing them will take on this computer, per folder, per choice and per speed |
| `indexing`, `watcher` | Keep the engine's index in step with the folders: sync every root when the engine is ready and on Rescan, sync just the changed root after the watcher's debounce, speed and pause |
| `sidecar`, `enginesetup` | Run the engine (supervised process tree, typed HTTP client, on/off switch; `OnDemand` starts it at the first file search and stops it after `[search] unload_after_minutes` idle (10 by default, 0 never) when `[search] start = "search"`, never while indexing; the supervisor polls `/health` every 500 ms until the engine is ready, then every 5 s, a crash being seen at once through the process itself; the engine runs with `OPENBLAS_NUM_THREADS=4`, which commits 260 MB less than one thread per core at the same search speed; the engine and the chat model's server run below normal priority, which what they start inherits, so a model loading or a sync never takes the processor from the bar's page; started with the launcher, the engine waits a minute (`cmd/omni/enginestart.go`), keeping its model load and first sync off the bar's first opens after sign-in, and a file search in that minute starts it at once through `OnDemand`) and install it (pinned downloads, resumable, manifest written last) |
| `atlas` | The map of the index (its own window, opened from File search settings): every chunk as a dot in 3D, laid out by the engine's UMAP (`omni_memory/atlas.py`, the optional `map` extra this package has installed the first time the map is built, and removes on request: it stops the engine, which keeps the library locked on Windows, syncs without the extra and starts the engine again). Relays the points with their file, reading order, type and age (`atlas_facts.py`) and the named regions (`atlas_topics.py`), a point's chunk and where a query lands; the page (`IndexMap.svelte`, `lib/map/`) draws them with WebGL2 and its own orbit camera |
| `config`, `settings`, `settingsui` | `config.toml` (validated, unknown keys are errors), the live store that notifies subscribers, and the Settings window's service |
| `glass` | Frosted glass behind the cards while the Glass theme is chosen on Windows: each page reports its card's box and radius (`frontend/src/lib/glass.ts`), and the system blurs the desktop there. On Windows a Windows.UI.Composition visual filled with the host backdrop brush and clipped to the rounded rectangle, behind the page (Windows' own acrylic covers the whole window with its own corners); `Shape` reports what the glass is: `blur`; `tint` while energy saver stops the blur (the plate nearly opaque); or `off` with Transparency effects off (opaque). A page may ask for several shapes: the card and the bar's quick-open tiles (a container visual on the window, a blurred piece per shape). Windows only: a Mac has the launcher's Liquid Glass instead (`panel`, `settingsui`) and the page never asks. |
| `atomicfile` | Replaces a file so a crash or power cut leaves the old content or the new, never an empty file (written aside, flushed, renamed); used by the settings, notes, chats, state, clipboard history and the app list |
| `audio` | The microphone for dictation, as 16 kHz mono float32 (the system converts from the device's format). `DecodeWAV` reads a recording for the transcription tools: 8 to 32-bit PCM or float, any number of channels, resampled linearly to 16 kHz. `Open` sets the default device up once, which took 230-600 ms and would cut off the first word; `Start` on a set-up device takes 1-8 ms. A device that is set up but not started is not "in use" to Windows (measured: no microphone-use record, so no indicator). An unplugged or replaced default device is set up again at the next start; closing the microphone ends a recording under way |
| `asr` | Speech-to-text for dictation: Parakeet and Whisper GGUF models through transcribe.cpp (one ggml runtime for every speech model, MIT), on the graphics card through Vulkan or Metal, or on the processor. The library is called through its C API without cgo (`lib_windows.go`: only integers and pointers cross, and the struct layout is checked against the library's own `transcribe_abi_struct_size` before use). It runs only in the speech child, `omni asr <lib folder>` (`serve.go`: gob requests on stdin and stdout, stdin closing ends it; a model is warmed with a second of silence and falls back to the processor if the graphics card fails), because registering a GPU backend runs driver code. `Engine` is the launcher's side: starts the child when needed (`TranscribeLong` cuts a long recording into pieces of at most 30 s at their quietest 50 ms, so a dictation gets its turn between pieces), loads the chosen model, restarts the child after a crash, stops it when idle. Parakeet can also write words down while they are spoken (`live.go`: `StartLive`, then `FeedLive` with 560 ms at a time, which returns every word so far with its times; about a second behind on a laptop on battery, only on a graphics card). Dictation shows them in the Loud style's pill (`internal/dictation/live.go`, which measures how loud each word was); what is pasted is always the transcription of the whole recording, which ends a live one. `Setup` downloads the pinned runtime and the chosen model into `<data>\dictation` (`pins.go`: Parakeet Light, Parakeet, Whisper Large v3 Turbo, with their published words per error). `cmd/asrbench` measures a model: load, first and warm transcription, memory, and with `-live` how late a live word is |
| `llm`, `chat` | Omni AI. `llm` is the model as a process: it installs the pinned llama.cpp (b11970, Vulkan) and LFM3-1.7B (QAD Q4_0), picks the graphics card by name (the processor if it fails or runs out of memory), starts `llama-server` on a loopback port behind a random key, and ends it after the idle time the person chose. `llm.Switch` hands the chat that server's endpoint, or, if the person chose one, an OpenAI-style server of their own. `chat` is the conversations (one JSON file each in `%APPDATA%\Omni\chats`), the context window (whole turns, newest kept, trimmed from the front; exact token counts from the server), the streaming client for the OpenAI-style `/v1/chat/completions` (thinking per request, `</think>` as a stop when it is off) and the `Service` the chat window calls. With web search switched on the service also runs a tool loop (`tools.go`, `internal/websearch`). It needs nothing of the engine; `palette` adds the `ask:` mode, `settingsui.OmniAI` the settings page, `hotkey` the chat's own hotkey |
| `aitools`, `scripts`, `mcp` | Omni AI's local tools: `aitools` turns the file index, clipboard history, notes, launches, calendars, the dictation history and speech model (`search_dictations`, and `transcribe_audio`, which reads a WAV file) and scripts into `chat.Local` tools (the calendar tool works out free time between 9:00 and 18:00 itself and returns its events as `chat.Source`s with an `Event`, which the chat window draws as an agenda); `scripts` reads the scripts folder's `@omni` lines (`ForDictation` picks the script whose `@omni.dictation` phrase begins what was said, or one marked `always`), runs a script and writes a new one from Settings' Add script dialog (`docs/SCRIPTS.md`); `mcp` serves the tools that read, in the groups chosen on the AI apps page (`[chat] mcp_tools`), to other AI apps on a loopback address, and `omni mcp` relays an app's stdio to it |
| `websearch` | Omni AI's web search when the person switches it on: `Search` finds pages on DuckDuckGo, `Read` fetches one page and keeps its readable text (Wikipedia's API when DuckDuckGo asks for a check); `guard.go` refuses addresses on this computer or its network |
| `browsers` | Reads the history and bookmarks of Zen, Firefox, Chrome, Edge and Brave for Omni AI's `browser` tool group: a copy of each browser's database and write-ahead log is read with pure-Go SQLite (`modernc.org/sqlite`), Chromium's `Bookmarks` file as JSON; only the folders differ per system (`paths_windows.go`, `paths_darwin.go`) |
| `secrets` | API keys in the system credential store (Credential Manager through `advapi32`; the Keychain through the `security` command, the secret on its standard input), by a short name; `Get`, `Set`, `Delete` (`secrets_windows.go`, `secrets_darwin.go`) |
| `mcpconnect` | Settings > AI apps: adds Omni to, or removes it from, the MCP settings file of Claude Desktop, Cursor, VS Code and Windsurf on the person's button press, keeping every other server and the original as `.omni-backup`; a file that is not plain JSON is refused. The table of files is shared (`targets.go`), only the settings folder differs (`targets_windows.go`, `targets_darwin.go`) |
| `dictation` | Speaking text into whatever has the cursor. `Service` runs a dictation: the key's Start opens the recording at once and warms the model and reads what is in front (`focus.Look`) meanwhile; Stop hands the audio to one worker, so dictations are transcribed and pasted in the order they were spoken; a recording shorter than 250 ms is a slip of the key. Text that cannot be pasted is still kept. `Rewrite` (main: the scripts folder) hands what was said to a dictation script first: what it prints is pasted instead, nothing when it prints nothing, and what was said when it fails; the history keeps what was said. `History` is SQLite with FTS5 over the text, the program and the site (`<data>\dictation\history.db`): prefix search with every word quoted, delete, clear, prune by age. Paste goes through the clipboard: the whole clipboard is saved first and put back after (`clipboard.Save`, `Restore`), and the dictated text is marked so clipboard histories, Windows' own included, do not keep it |
| `speechapi` | The speech model for programs on this computer, in the shape of OpenAI's transcription API (`POST /v1/audio/transcriptions` with a WAV in `file`; `json`, `text` or `verbose_json`; `GET /v1/models`). Off until `[dictation] api`, on `127.0.0.1:<api_port>` (8178) only, behind a key in the credential store (`speech-api-key`, made on first use, replaced from Settings); a request with an `Origin` is refused, so a web page cannot use it. `cmd/omni/speechapi.go` starts and stops it; it transcribes through the dictation runtime's `Transcribe`, which needs the model set up but not dictation on |
| `cmd/omni` (`dictation.go`) | Dictation's wiring, out of `main.go`: switches it on and off as `[dictation]` changes (the key hooked, the microphone set up, the pill shown; the speech child stopped when the model or device changes), sends the pill `dictation:status` (loudness at most every 50 ms) and uncloaks it for as long as a dictation and its result need (120 ms after the start, so a key that turns into another shortcut never flashes it), loads the model as soon as dictation is switched on or the model or device changes, and prunes the history daily. What needs the system is `dictation_windows.go` (`holdkey.Hook`, `audio`, `clipboard.PasteThrough`) and `dictation_darwin.go` (not yet). The Settings page is `settingsui.Dictation`, the history window's service `dictation.HistoryService` |
| `holdkey` | Dictation's key: hold the chord to talk and let go to stop, tap it to talk hands-free until the next press, Esc to cancel. A state machine (`holdkey.go`, table-tested) fed by a low-level keyboard hook on its own thread that only decides and never waits, or Windows removes it. A chord that turns into another shortcut (Ctrl+Win+D) cancels; Win's and Alt's release after use is masked with an unassigned key so Start and menu bars stay shut; injected input, Omni's own Ctrl+V included, is ignored; a release the hook cannot see (the lock screen, Ctrl+Alt+Del) is noticed at the next press through `GetAsyncKeyState`. A chord is modifiers, function keys, Caps Lock, Pause, Scroll Lock, Insert, or a letter, digit or Space with Ctrl, Alt or Win (`parse.go`: alone or with Shift such a key could never be typed again). The settings record a new key through the same hook (`Capture`, `record.go`): it keeps every key pressed from the programs, so Win opens no Start, names the keys held together when the last is let go (a modifier alone keeps its side, `RightCtrl`), and gives the keyboard back on Esc, a cancel or after 10 s; dictation's own hook is off meanwhile. `config` refuses a dictation key with the same keys as another hotkey, since its keys are kept from the program in front. Its states and those of the rest of the program are in `STATE_MACHINES.md` |
| `hotkey` | One extra global hotkey that can be moved while the program runs (the chat's, the notes'), and `Set`, the hotkeys the person made for apps, scripts and the like (`[[shortcut]]`): each runs a row of the bar through `palette.Do`; `Apply` registers only what changed, so a combination another program owns fails alone |
| `problem` | How a failure is told: `Report(component, action, err)` logs the raw error behind a code (`[net.offline] calendar: ...`) and returns the one sentence the window shows; a catalog of causes (`causes`) holds the sentences. The page side is `lib/notice.ts`, `Notices.svelte` and `Fades.svelte`. Both in `ERRORS.md` |
| `update`, `autostart`, `tray`, `status` | Release check (`/releases/latest`, or with `beta_updates` the newest of the recent releases by version, betas included, never a draft) and one-click update, start at sign-in, the notification-area icon, the status line |
| `testpath`, `repolint` | For tests only: `testpath.P` turns the Windows paths tests are written with into paths of the system they run on; `repolint`'s tests check the repository's own rules (package docs, the platform split, this document's tables, the notices, wrapped errors, file size) |

Settings changes flow one way: the page calls a `settingsui` method, which validates and saves through `settings.Store`, whose
subscribers in `main.go` apply it (rebinding the hotkey is the exception: it registers first and saves only if that worked).
Where each one-time and recurring network call happens is listed in the README's privacy table.

## Memory engine modules (`sidecar/src/omni_memory/`)

Dependencies point downward only. Status is `planned` or `built`.

| Module | Job | Status |
|---|---|---|
| `types.py` | Plain data: `Chunk`, `ChunkKind`, `Filters`, `VectorHit`, `chunk_id` | built |
| `config.py` | `Settings`: paths, model id, dimensions, batch sizes | built |
| `embedding/` | `Embedder` contract (`embed_documents`, `embed_images`, `embed_audio`, `embed_query`); `LlamaEmbedder` (real: EmbeddingGemma 2, Q8_0 GGUF, through a `llama-server` that `LlamaServer` starts on a loopback port behind an API key, on the discrete GPU through Vulkan or on the CPU), `FakeEmbedder` (tests), `SerializedEmbedder` (lets the job thread and request threads share one model; bulk calls run in small slices and queries go first). Images go to the server two at a time, which overlaps its image decoding with the GPU, and so do audio clips (16-bit WAV in an `input_audio` part; the audio encoder is in the projector file) | built |
| `store/` | `FlatStore`: metadata + keyword index (SQLite) and exact vector search (memory-mapped file) | built |
| `sources/` | `rules` (secret deny list, file routing), `folder` (gitignore-aware scanner, never follows links) | built |
| `chunking/` | Line-window and Markdown-section chunks, PDF pages (text, and a picture when the `pdf_pages` choice says so), images, videos (`video.py`: a name chunk, and eight frames by seeking with PyAV), audio (`audio.py`: a name chunk and, with the `audio` choice, 30 s windows every 15 s of an audio file or a video's soundtrack, decoded as a stream through PyAV, silence skipped) | built |
| `indexer.py` | `Indexer.sync`: scan, diff against the files table, chunk, embed, store, newest files first; embeds only what changed: a chunk already stored keeps its vector, and a moved, renamed or copied file takes its picture vectors (images, PDF pages, video frames) from the identical file already indexed. Takes `IndexOptions` (PDF pages, photos, videos); a change of options re-processes only the kinds concerned | built |
| `jobs.py` | `JobManager`: one background index job at a time, with progress | built |
| `search/` | `Searcher`: vector, bm25 and path search (the last two while the query is embedded) blended into one score (`fusion.py`), `confident` flag against a noise ceiling the index measures itself (`calibration.py`), audio windows calibrated apart and shifted onto the same scale, filters | built |
| `eval/` | Golden queries, metrics, runner/CLI (`uv run python -m omni_memory.eval`), baseline gate | built |
| `api/` | FastAPI app: bearer auth, host check, background model load, `/health` `/sources` `/jobs` `/search` `/survey`; see `api.md` | built |
| `__main__.py` | `python -m omni_memory`: reads token and port from the environment, serves on `127.0.0.1` | built |

## Data flow

Indexing: source file -> chunks -> embeddings (768-d unit vectors; text is embedded with its file name as title) -> `FlatStore.upsert`.
Search: query -> embedding, bm25 query (words, identifiers, path words, phrases) and path substring -> three candidate lists -> one blended score (`cosine + 0.02 x relative bm25 + 0.2 if the query is in the path`) -> hits plus a `confident` flag.
API: the Go launcher calls `POST /sources` (a background `JobManager` job runs the indexer) and `POST /search` over authenticated localhost HTTP; the contract is in `api.md`.

## On-disk format

Index directory `%LOCALAPPDATA%\Omni\memory\` (tests and tools use `OMNI_MEMORY_DIR`):

- `meta.db` (SQLite, WAL, `synchronous=FULL`), schema version 3: `meta(key, value)` holds `schema_version`,
  `model_id` and `dim` (opening with different values raises `IndexMismatchError`: reindex required);
  `chunks(rid, id, vec_row, source_id, uri, kind, locator, content_hash, mtime_ns, text, identifiers, path_words)`;
  `chunks_fts` (FTS5 external-content over `text`, `identifiers` and `path_words`, bm25 weights 1.0 / 0.5 / 2.0, kept in
  sync by triggers) and `chunks_path_tri` (FTS5 trigram over `uri`: substring match on file names and paths). The FTS table is
  keyed by `rid`, an explicit integer primary key, so it survives `VACUUM`.
- `vectors.f32`: 64-byte header (`OMNIVEC1`, version, dim, capacity) then `capacity` rows of `dim` float32, row r
  at byte 64 + r*dim*4. Grows by doubling; freed rows are reused lowest-first. The file handle is unbuffered:
  on Windows a buffered handle makes `close()` fail after the file was mapped and fsynced.

Write order for a batch: vectors are written and flushed, then one SQLite transaction commits the metadata. A
vector row with no `chunks` entry is garbage and is ignored by search. All store methods hold one lock, because
growing the file remaps it; the one exception is `live_count`, the total `/health` reports, so a health check never
waits behind an indexing batch (that wait got a busy engine restarted). Search is one float32 matrix multiply on the CPU (4.3 ms at 100k, 47 ms at 1M measured), ties broken by chunk id. Crash safety is tested by killing a real process during an upsert, both
before the metadata commit and inside the vector flush (`tests/test_flat_crash.py`).

Opening is strict about the vector file. If chunks are indexed and `vectors.f32` is missing, unreadable, or too short
for a recorded row, `FlatStore` raises `IndexMismatchError` ("reindex required") rather than returning zero scores.
If nothing is indexed, any leftover vector file (including one cut short while first created) is recreated. A failed
growth (for example disk full) rolls the store back to its previous size and stays usable. `delete` and `get` reject a
bare string, which would otherwise be treated as a list of one-character ids.

Schema version 3 adds `path_words` and `chunks_path_tri`; version 2 added `sources(id, root, last_scan_ns)` and `files(source_id, uri, size, mtime_ns, sha256)`. `FlatStore.replace_file` upserts a file's new chunks, deletes its stale ones, and writes the `files` row last, so an interrupted sync leaves the file stale and it is redone. An index from another schema version, model or dimension is refused (`reindex required`); there is nothing to migrate. `source_options(source_id, options)` (JSON of the index options of the source's last finished sync) is created with `IF NOT EXISTS` and needs no version change: an index without a row counts as built with `pdf_pages = all, photos = content`. A video's `files.sha256` hashes its size and its first and last mebibyte, not the whole file.

## Invariants

1. **Determinism.** Chunk ids are content-derived; every ranked list breaks *exact* ties by chunk id (two chunks with identical vectors may differ by one float32 step on some processors, so their order follows their position in the vector file, not their id); tests never depend on the GPU or the real model unless marked `model`.
2. **Privacy.** Nothing leaves the machine. `.env*`, keys and similar files are never read (deny list in `sources/rules.py`).
3. **SQLite is the source of truth** for what exists in the index; vector rows without a metadata entry are garbage.
4. **GPU = models only.** Index and search live on the CPU.
5. **Embedder output** is float32, shape (n, 768), rows unit length to 1e-5. The model is the Q8_0 GGUF of EmbeddingGemma 2;
   measured against the torch bf16 model it replaced, vectors agree to cosine 0.9999 (text) and 0.994 or better (images and
   pages), the golden set gives identical results on the GPU and on the CPU, and an index built with torch answers the same
   under the new query vectors (measured when the engine moved to llama.cpp). Real-model tests are marked `model`
   (`OMNI_LLAMA_SERVER` and `OMNI_MODEL_DIR` set; `uv run pytest -m model`).
6. **Sync safety.** Denied files are never opened; links are never followed; a directory that cannot be read never causes its indexed files to be deleted; a missing source root is an error.
7. **Retrieval quality is gated.** `sidecar/eval/baseline.json` holds the accepted metrics for the public corpus in `sidecar/eval/testdata/`; `uv run python -m omni_memory.eval` fails if any metric drops more than 0.02 or a `forbid` query surfaces a file it must not.
8. **The API is local and authenticated.** It binds 127.0.0.1, rejects foreign `Host` headers before anything else, and refuses to start without a token of at least 16 characters; every route including `/health` needs the token.
9. **The API never blocks on the model.** The port opens immediately; `/health` reports `ready: false` while the model loads and every other route answers 503.

10. **One score, comparable across kinds.** Text, PDF pages and images are ranked by cosine plus small boosts, never by rank fusion (an image has no keyword text and lost every fusion). Weights and the confidence threshold live in `search/fusion.py` and are measured by the eval.
11. **An index is tied to its model, dimension and schema.** Documents are embedded with their file name as title; changing the model, the dimension, the schema or the document format means rebuilding the index (open refuses a mismatch).

## Platform code: what is for Windows and what is for a Mac

Omni runs on Windows 11 and on macOS for Apple Silicon. The two are kept
visibly apart so a bug can be sent to the right system by looking at the file name.

**The rule.** A package's shared logic lives in `x.go`. Code that calls the system lives in `x_windows.go` (Win32, the registry, PowerShell)
or `x_darwin.go` (`open`, `pmset`, Cocoa through cgo). Go builds each only on its own system, and the shared file never names a system API.
A file that is plain Go but only makes sense on one system also takes the suffix (`parse_windows.go` reads the Start Menu's JSON). Tests follow:
`x_test.go` runs on both, `x_windows_test.go` and `x_darwin_test.go` on one. There is no `x_other.go`: two systems are supported, and a stub
for a third would only pretend. The CI jobs `launcher` and `engine` run on Windows, `launcher-macos` and `engine-macos` on a Mac (the Mac code
is Objective-C through cgo, which cannot be compiled from Windows, so that runner is its only compiler).

**Choosing by system inside one file is the exception**, kept to a few lines and labelled where the engine is Python (`embedding/llama_server.py`:
`choose_device`, Metal on a Mac, and the offload flags).

**The pairs.** Where a Mac file says "not yet", it answers honestly (an error or an empty result) and names the milestone that fills it in.

| Package | Shared | Windows | macOS |
|---|---|---|---|
| `config` | settings, validation | `paths_windows.go`: data in `%LOCALAPPDATA%\Omni`, log in `...\Omni\logs`, the focus list's default programs (`discord.exe`) | `paths_darwin.go`: `~/Library/Application Support/Omni`, log in `~/Library/Logs/Omni`, the focus list's default programs (`Discord`) |
| `apps` | `Index`, `Catalog`, `icons.go` (HTTP, cache) | Start Menu through PowerShell (`list_`, `parse_`, `launch_`, `focus_`, `icon_windows.go`) | scan of `.app` bundles, `open` (`list_`, `launch_darwin.go`), icons from `NSWorkspace` (`icon_darwin.go`/`.m`), refreshed when the bar opens |
| `system` | `Run`, `Command` | lock, `shutdown.exe` for sign out, restart, shut down and hibernate; sleep and display off through `powrprof` and `user32` (`power_windows.go`: on a Modern Standby computer sleep turns the screen off, as the Start menu does); Task Manager, Recycle Bin, Settings | lock, `pmset` for sleep and display off, System Events for log out, restart and shut down; Activity Monitor, Trash, System Settings |
| `focus` | rules, the watch loop | foreground window, process name, the address bar through UI Automation (`uia_windows.go`), minimize | System Events and the browser through `osascript`, hide |
| `power` | doc | `GetSystemPowerStatus` | `pmset -g batt` |
| `browsers` | reading the databases, bookmarks as JSON | profile folders under `%LOCALAPPDATA%` and `%APPDATA%` (`paths_windows.go`) | under `~/Library/Application Support` (`paths_darwin.go`) |
| `mcpconnect` | the table of apps, merging and backing up their settings (`targets.go`) | settings under `%APPDATA%` (`targets_windows.go`) | under `~/Library/Application Support` (`targets_darwin.go`) |
| `secrets` | `Get`, `Set`, `Delete` by short name | Credential Manager through `advapi32` (`secrets_windows.go`) | the Keychain through `security`, the secret on its standard input (`secrets_darwin.go`) |
| `web` | `Web`, quicklinks | registry App Paths, `ShellExecute`, `-search` on Firefox-based browsers | `.app` lookup, `open -a`; searches by address |
| `files` | `Service`, `Player` arguments, the safe-to-open list | `ShellExecute`, `explorer /select`, VS Code and players by registry and folders | `open`, `open -R`, VS Code and players (VLC, IINA, mpv) |
| `autostart` | doc | `HKCU\...\Run` | Wails login item (SMAppService) |
| `clipboard` | history, filters, order of a paste | Win32 clipboard, `SendInput` Ctrl+V, elevation check; dictation's paste through a saved and restored clipboard (`snapshot_windows.go`, `through_windows.go`) | `NSPasteboard`, `CGEvent` Cmd+V, secure input and the Accessibility permission (`source_darwin.go`, `paste_darwin.go`, `pasteboard_darwin.m`) |
| `watcher` | debounce, filter, the tests | `ReadDirectoryChangesW` | FSEvents through one stream (`watch_darwin.go`, `.m`) |
| `sidecar` | supervisor, client | `taskkill /T`, Job Object | process groups and the reaper (`reaper_darwin.go`, `omni --reaper`) |
| `enginesetup` | download, `Unzip`, `Untar`, install steps | `uv.exe`, `Scripts\python.exe`, zip pins | `uv`, `bin/python`, `.tar.gz` pins (one folder dropped, links kept) |
| `asr` | `Backend`, the child and its protocol, `Engine`, `Setup`, the models | `transcribe.dll` through `x/sys/windows` (`lib_windows.go`), the Vulkan build's pin, no console window | not yet: `Open` says so (`lib_darwin.go`); the Metal build comes with dictation's Mac milestone |
| `audio` | loudness for the meter | WASAPI through COM vtables, shared mode with the system's converter (`capture_windows.go`) | not yet: comes with dictation's Mac milestone |
| `holdkey` | the chord's state machine, reading a chord, the recorder | `WH_KEYBOARD_LL` hook, the settings' capture and the `SendInput` mask (`hook_windows.go`) | not yet: an event tap comes with dictation's Mac milestone |
| `llm` | server, setup | Vulkan device by name, `.exe` | Metal, every layer on the GPU, no `--device` |
| `update` | check, download, swap | zip of `omni.exe`, rename-aside | the check only: no installer until the app is signed |
| `settingsui` | the pages' services | Known Folders and OneDrive, Alt+Space filter, no folder permission; no window glass (`glass_windows.go`) | home-folder names, no filter, the folder permission the system asks for (`access_darwin.go`); the Glass blur behind the card windows (`glass_darwin.go`, `.m`) |
| `scripts` | headers, folder, output | interpreters by extension, no console window (`run_windows.go`); a `.bat` gets its input only as `OMNI_INPUT` | interpreters by extension, an executable file runs by its `#!` (`run_darwin.go`) |
| `panel` | placement, hotkey, state | Win32 and DWM cloak (`win32_windows.go`); the page scale follows the monitor's DPI; the Glass theme's blur is `internal/glass`'s | non-activating `NSPanel`, ordered in and out; the page zoomed to the screen's density (a large low-density monitor draws the bar smaller, never below 0.8); Liquid Glass (`NSGlassEffectView`, macOS 26+, else a masked `NSVisualEffectView`) under the Glass theme's card and quick-open tiles, kept in CSS pixels and placed again when the zoom changes (`native_darwin.go`/`.m`) |
| `dock` | the count of ordinary windows | nothing | Dock icon, ⌘Tab and menu bar while a window is open (`dock_darwin.go`) |
| `glass` | `Service`, `Rect`, `Glass` | composition visual with the host backdrop, rounded clip, called by method slot (`glass_windows.go`) | `NSVisualEffectView` with a stretched rounded mask (`glass_darwin.go`, `.m`) |
| `tray` | the menu | colour icon (`tray_windows.go`) | template image (`tray_darwin.go`) |
| `cmd/omni` | `main.go`, `dictation.go` | `platform_windows.go`, `migrate_windows.go`, `dictation_windows.go` | `platform_darwin.go`, `migrate_darwin.go`, `dictation_darwin.go` (not yet) |
| `cmd/panelbench`, `cmd/asrbench` | | all of it (`main_windows.go`) | |
| build and release (`scripts/`, `build/`) | the version rules | `build.ps1`, `release.ps1` (zip, Inno Setup installer), `test-installer.ps1`, `build/windows/` (icon, manifest) | `build-mac.sh`, `release-mac.sh` (`Omni.app`, ad-hoc signature, zip), `install.sh`, `test-package-mac.sh`, `build/darwin/` (Info.plist, icon) |
