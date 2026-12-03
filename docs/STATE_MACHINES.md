# State machines

Living document. Every part of Omni that moves between states, whether it names them (`State` types) or only implies them
(flags, nil pointers, channels), with its states, the invariants that must hold, and its transitions. Update it in the same
commit as the code it describes; a change that breaks an invariant here needs a test that shows it no longer can.

Notation: `A → B` on `event` [guard] / action. "Any" is every state.

## Contents

1. [The engine's process](#1-the-engines-process-sidecarsupervisor-switch-ondemand) (`sidecar`: `Supervisor`, `Switch`, `OnDemand`)
2. [Wanting the engine](#2-wanting-the-engine-cmdomnimaingo-enginesetupmanager) (`cmd/omni/main.go`, `enginesetup.Manager`)
3. [Indexing](#3-indexing-indexingmanager) (`indexing.Manager`)
4. [The engine's side](#4-the-engines-side-sidecar-api-jobs-pacer) (API readiness, `JobManager`, `Pacer`)
5. [Folder counts](#5-folder-counts-surveymanager) (`survey.Manager`)
6. [Dictation's key](#6-dictations-key-holdkeymachine) (`holdkey.Machine`)
7. [A dictation](#7-a-dictation-dictationservice-cmdomnidictationgo-audiomic) (`dictation.Service`, its runtime, `audio.Mic`)
8. [The speech child](#8-the-speech-child-asrengine) (`asr.Engine`)
9. [The chat model](#9-the-chat-model-llmserver) (`llm.Server`)
10. [A conversation](#10-a-conversation-chatservice) (`chat.Service`)
11. [The timer](#11-the-timer-timertimer) (`timer.Timer`, `focus.Guard`)
12. [The setup guide](#12-the-setup-guide-frontendsrclibsetupflowts) (`frontend/src/lib/setup/flow.ts`)
13. [Settings](#13-settings-settingsstore) (`settings.Store`)

---

## 1. The engine's process (`sidecar`: `Supervisor`, `Switch`, `OnDemand`)

**Supervisor** (`internal/sidecar/supervisor.go`) runs one Python engine and restarts it. Explicit `State`:

| State | Meaning |
|---|---|
| `starting` | a process is being started (initial value of `New`) |
| `warming` | `/health` answers, `ready: false` (model loading) |
| `ready` | `/health` says `ready: true` |
| `restarting` | the process died, hung, or its model failed; waiting `Backoff(attempt)` |
| `failed` | given up; `Message` says why. `Run` has returned |
| `stopped` | `Run`'s context ended. `Run` has returned |
| `off` | set only by `Switch.Off`, after `Run` returned |

Implicit state inside `runOnce`: `ready bool`, `failedPolls`, and across runs `modelFailures` and `attempt`.

| From | Event | Guard | To |
|---|---|---|---|
| Any (in `Run`) | loop start | ctx live | `starting` |
| `starting` | `Start` fails | | `failed` (fatal, missing venv hint) |
| `starting`/`warming` | `/health` ready=false, no error | | `warming` |
| `starting`/`warming`/`ready` | `/health` ready=true | | `ready` (poll slows 10×, `modelFailures=0`) |
| `warming` | `/health` reports a load error | `modelFailures < 3` | `restarting` |
| `warming` | `/health` reports a load error | 3rd in a row | `failed` |
| `ready` | 3 failed polls in a row | | `restarting` (process killed, `attempt=0`) |
| not `ready` | `StartupTimeout` passed | | `restarting` |
| Any running | process exits | output has "reindex required" or exit 2 | `failed` |
| Any running | process exits | otherwise | `restarting` |
| `restarting` | backoff elapsed | | `starting` (`Restarts++`) |
| Any in `Run` | ctx cancelled | | `stopped` (process killed and waited for) |
| `stopped`/`failed` | `Switch.Off` | | `off` |

**Switch** (`switch.go`) is the on/off around one `Supervisor`. Implicit states from `cancel`/`done`:

| Implicit state | `done` | Meaning |
|---|---|---|
| Idle | `nil` | no `Run` |
| Running | open | a `Run` goroutine is live |
| Ended | closed | the last `Run` returned (`failed` or `stopped`) |

| From | Event | To |
|---|---|---|
| Idle / Ended | `On` | Running (new ctx, new `Run`) |
| Running | `On` | Running (nothing) |
| Running | `Off` | Idle (cancel, wait for `Run`, state `off`) |
| Idle / Ended | `Off` | Idle (state `off`) |

**OnDemand** (`ondemand.go`) turns the switch on at a file search and off after `[search] unload_after_minutes`, when
`[search] start = "search"`. Its guards come from `main.go`: `active` (on-demand chosen and the engine wanted), `running`
(`State != off`), `failed` (`State == failed`), `busy` (a job is followed and indexing is not paused, on battery or outside
its hours: a stopped job does not hold the model, and is redone when it goes on).

| Event | Guard | Action |
|---|---|---|
| `Use` (a file search, Rescan, settings that need the engine, indexing going on again) | active, failed, retried under a minute ago | `used = now` |
| `Use` | active, otherwise | `used = now`, `Switch.On` (nothing while a run is live; waits out an `Off` under way, then starts) |
| `Check` (every minute) | limit > 0, active, running, not busy, idle ≥ limit | `Switch.Off` |

**Invariants**

- S1. At most one engine process per launcher: one `Run` at a time per `Supervisor` (they share the port, the token and the index files).
- S2. `off` is reported only when no `Run` is live.
- S3. The status a `Run` publishes comes from that run; an ended run does not overwrite a newer one.
- S4. The port and token are fixed for the supervisor's life, so `Client` stays valid across restarts.
- S5. A `failed` supervisor is started afresh by the next `On`; on demand, by a search at most once a minute.
- S6. `On` during `Off` starts the next run only after the old one has ended (`Off` holds the switch).

## 2. Wanting the engine (`cmd/omni/main.go`, `enginesetup.Manager`)

`enginesetup.Manager` (`internal/enginesetup/install.go`) has implicit states from `running` and the layout on disk:

| State | `running` | `Installed()` | `NeedsUpdate` |
|---|---|---|---|
| Absent | false | false | — |
| Installing | true | any | false (not asked while running) |
| Installed | false | true | false |
| Outdated | false | true | true |
| Failed | false | as before | `Error` set |

`Start` from any non-Installing state → Installing; the install's end → Installed/Outdated/Absent, then `onDone`. `Cancel`
ends an install with `context.Canceled` (no `Error`). `Move` is refused unless Absent with no index.

The engine is *wanted* (`engineWanted` in `main.go`) when `Search.Enabled && Installed && !NeedsUpdate && !Installing`.
Transitions of the switch, driven by the settings subscriber, the install's `onDone` and the `ApplicationStarted` handler, all
in `main.go`:

| Trigger | Condition | Switch |
|---|---|---|
| start-up | enabled, installed, outdated | `Off`, then update install `Start` |
| start-up | wanted, start = launcher | `On` |
| start-up | otherwise | `Off` |
| settings change | wanted → not wanted | `Off` |
| settings change | not wanted → wanted, start = launcher | `On` |
| settings change | stays wanted, start: search → launcher | `On` |
| install finished | enabled | `On` (any start mode: the first sync needs the engine) |
| map extra removed | always | `Off`, then `On` |

**Invariants**

- W1. An engine older than the launcher is never started (its API no longer matches).
- W2. The engine is off while its files are replaced (`TurnOn`/`Update` set `Enabled = false` before `Setup.Start`).

## 3. Indexing (`indexing.Manager`)

`internal/indexing/manager.go`, `sync.go`, `pace.go`. Explicit overall `State`, explicit per-folder `FolderStatus.State`, and
three stop flags (`paused` by the person, `held` on battery, `closed` outside `index_between`).

| State | Meaning |
|---|---|
| `waiting` | the engine is not ready (or not held back); `cycle` polls `ready()` |
| `indexing` | a job is followed; `Root`, `FilesDone`, `FilesTotal` |
| `uptodate` | every root synced; totals |
| `failed` | a sync failed; retried after 1 min, doubling to 15 min |

| From | Event | Guard | To |
|---|---|---|---|
| Any | `cycle` begins | engine not ready | `waiting` |
| `waiting` | engine ready | | (pace and pause pushed) → sync |
| sync | each job poll | | `indexing` |
| sync | every root done | no problems | `uptodate` |
| sync | a job check fails | the engine is no longer ready (stopped on demand, crashed, held) | `waiting` (folder `waiting`, `Rescan` queued) |
| sync | a root or the listing fails | otherwise | `failed` |
| `failed` | retry pause over, or `Rescan` | | new `cycle` |
| `uptodate` | `Rescan`, `SetFolders`, options change | | new `cycle` (all roots) |
| `uptodate` | watcher `Changed(root)` | | new `cycle` (that root) |

Per folder: `waiting` → `indexing` → `uptodate` | `failed`. A root the engine is already indexing (409 with a job id, after a
launcher restart the engine outlived) is followed first, then submitted again.

The stop flags are pushed to the engine as `/pause` or `/resume` whenever their union changes (`pushPause`), and again at the
start of every cycle (`applyPace`), so an engine that restarted learns them.

**Invariants**

- I1. One `cycle` at a time (the `Run` loop is the only caller).
- I2. A folder removed from the settings is dropped from the index by the next full sync; a folder whose parent is gone too
  (an unplugged drive) is not.
- I3. The engine's pause and speed match the manager's after every cycle start.
- I4. An engine that stops under a job is not a failure of the folders: the job is redone when it is back, keeping every file
  it had finished.

## 4. The engine's side (sidecar API, jobs, pacer)

**Readiness** (`sidecar/src/omni_memory/api/app.py`): implicit in `app.state.engine` and `app.state.load_error`.

| State | `engine` | `load_error` | `/health` | other routes |
|---|---|---|---|---|
| Loading | `None` | `None` | ready=false | 503 "still loading" (`/survey`, `/sources` GET answer) |
| Ready | set | `None` | ready=true | answer |
| LoadFailed | `None` | set | ready=false, error | 503 with the error |

Loading → Ready or LoadFailed, once, on the loader thread. No transition leaves LoadFailed: the launcher restarts the process.

**Jobs** (`jobs.py`): `running` → `done` | `failed`. At most one `running` (`submit` refuses with the running job's id);
`delete_source` is refused while that source's job runs; the 50 newest finished jobs are kept, never the running one.

**Pacer** (`pace.py`): `duty` in [0.05, 1] and `paused`. A bulk embedding call checkpoints after it: while `paused` it waits;
otherwise it waits `busy × (1/duty − 1)`. Queries never wait.

## 5. Folder counts (`survey.Manager`)

`internal/survey/survey.go`. Per root, keyed by its excluded folders: `pending` → `running` → `done` | `failed` |
`unavailable` (an engine too old to count). `failed` is asked again after 30 s; `unavailable` is forgotten at the next round
(the engine may have been updated). A change of excluded folders makes the result not current, so the root reads `pending`.
Counting needs the engine `warming` or `ready`.

## 6. Dictation's key (`holdkey.Machine`)

`internal/holdkey/holdkey.go`, fed by a low-level keyboard hook (`hook_windows.go`) that never waits.

| State | Meaning |
|---|---|
| `idle` | nothing |
| `pressed` | the chord went down, recording; hold or tap not yet known |
| `handsFree` | a tap: recording until the chord is pressed again |
| `waitRelease` | done or cancelled; the chord is ignored until all its keys are up |

Alongside: `held` (keys down), `swallowed`, `engaged` (the machine acted during this press: mask Win/Alt's release).

| From | Event | Guard | To | Emits |
|---|---|---|---|---|
| `idle` | key down | the chord exactly held (nothing else) | `pressed` | Start |
| `pressed` | non-chord key down (Esc included) | | `waitRelease` | Cancel |
| `pressed` | chord key up | held < 300 ms | `handsFree` | |
| `pressed` | chord key up | held ≥ 300 ms | `waitRelease` | Stop |
| `handsFree` | Esc down | | `waitRelease` | Cancel |
| `handsFree` | key down | the chord exactly held | `waitRelease` | Stop |
| `waitRelease` | chord key up | no chord key left down | `idle` | |
| Any | key down | `IsDown` says a held key is up | that key forgotten; `waitRelease` → `idle` if no chord key is left | |

Auto-repeat (a key down already held, and down as the system sees it) changes nothing. Injected input is not fed.

**Invariants**

- K1. Every Start is followed by exactly one Stop or Cancel, or the machine stays in `pressed`/`handsFree`.
- K2. `held` matches the keyboard: a release the hook could not see (the secure desktop: Win+L, Ctrl+Alt+Del, an elevation
  prompt) is noticed at the next press through `IsDown` (`GetAsyncKeyState`, which inside the hook answers as of before the
  key being reported).
- K3. The hook answers within the system's time limit: it only decides; a full event channel drops the event, not the hook.

## 7. A dictation (`dictation.Service`, `cmd/omni/dictation.go`, `audio.Mic`)

**Service** (`internal/dictation/service.go`): implicit recording state is `stop != nil`; the published `Phase` is for the
pill. One worker goroutine transcribes and pastes in the order spoken, from a queue that never fills, so `Handle` never
waits and the key's events are never dropped behind the model.

| From | Event | Guard | To | Phase published |
|---|---|---|---|---|
| NotRecording | Start | microphone starts | Recording | `listening` (and levels) |
| NotRecording | Start | microphone fails | NotRecording | `failed` |
| Recording | Start | | Recording | — |
| Recording | Cancel | | NotRecording | `idle` |
| Recording | Stop | under 250 ms | NotRecording | `idle` |
| Recording | Stop | recording failed with nothing heard | NotRecording | `failed` |
| Recording | Stop | otherwise | NotRecording, job queued | `transcribing` |
| NotRecording | Stop/Cancel | | NotRecording | — |
| job | transcribed | error | | `failed` |
| job | transcribed | empty | | `idle` "Nothing was heard" |
| job | pasted | ok / paste failed | | `done` / `failed` (text kept in history) |

**Runtime** (`cmd/omni/dictation.go`): On (hook, microphone set up, pill open) or Off. `Apply`, one at a time, → On when
enabled, supported, and the model installed; otherwise `off()`. `off()` unhooks the key, then cancels a dictation under way,
then closes the microphone, stops the speech child and closes the pill. A new key cancels a dictation under way before the
new key's machine, which starts idle, is hooked.

**Mic** (`internal/audio/capture_windows.go`): Open → Ready ⇄ Recording (`Start`/`Recording.Stop`) → Closed. `Close` during
a recording ends the recording; its `Stop` then returns what was heard.

**Invariants**

- D1. The microphone records only while a dictation runs (Windows shows the microphone in use).
- D2. Switching dictation off, or changing its key, ends any dictation under way and leaves nothing waiting on a key that is
  no longer watched.
- D3. Dictations are pasted in the order they were spoken.

## 8. The speech child (`asr.Engine`)

`internal/asr/engine.go`. Implicit: `c` (child), `model`, `device`, idle `timer`, `gen`. Calls hold `mu`.

| From | Event | To |
|---|---|---|
| NoChild | `Load`/`Transcribe` | Child (started) → Loaded or Child (load error, child kept) |
| Loaded(m) | `Load(m)` | Loaded(m) |
| Loaded(m) | `Load(n)` | Loaded(n) or Child |
| Any with child | a call cannot talk to it | NoChild (crash reported with its last output) |
| Any with child | `Stop`, or the current idle timer fires | NoChild |

Every `Load`/`Transcribe` re-arms the idle timer. **Invariant A1**: only the timer armed last may stop the child (a timer that
fired while a call held `mu` finds `gen` changed).

## 9. The chat model (`llm.Server`)

`internal/llm/server.go`. Explicit `State`: `unloaded`, `loading`, `ready`, `failed`; implicit `loading *load`, `proc`,
`holds`, the idle timer and its `gen`, `cpuOnly`.

| From | Event | Guard | To |
|---|---|---|---|
| `unloaded`/`failed` | `Ensure` | | `loading` (one load shared by every asker) |
| `loading` | started on the card or the processor | not cancelled | `ready` (idle timer armed unless held) |
| `loading` | every device failed | not cancelled | `failed` |
| `loading` | `Unload` | | `unloaded` (start cancelled; a process that started is killed) |
| `ready` | `Unload`, `UseProcessor` | | `unloaded` |
| `ready` | idle timer | not held, timer current | `unloaded` |
| `ready` | the process exits | | `unloaded` ("stopped by itself") |
| `failed` | `Unload` | | `unloaded` |

`Hold` stops the idle clock; the last release re-arms it. **Invariants**: L1 one server at a time; L2 never unloaded by the
idle timer while held; L3 `failed` only for a start that failed, never for one that was cancelled.

## 10. A conversation (`chat.Service`)

`internal/chat/service.go`, `generate.go`. Implicit `busy`, `cancel`, `finished`. Idle → Busy on `Send`/`Regenerate`
(refused while Busy); Busy → Idle when the answer ends, stopped or failed (always with a Done event). `New`, `Open`,
`Delete` of the open one and `ClearHistory` stop the answer and wait for it before replacing the conversation, and stop
again any answer a question started meanwhile, so no answer lands in a conversation that is not its own. Tool
confirmations are a map of waiting channels; a stop answers "no".

## 11. The timer (`timer.Timer`)

`internal/timer/timer.go`. Flags `active`, `paused`, `finished`; `phase` (countdown, focus, short, long), `round`/`rounds`;
`gen` changes with every period start and stop. `running` is a channel closed exactly while `active && !paused && !finished`.

| From | Event | Guard | To |
|---|---|---|---|
| Any | `Start`, `StartFocus`, `StartPomodoro` | d > 0 | Running (new period) |
| Running | `Pause` | | Paused |
| Paused | `Resume` | | Running |
| Running | deadline passed (`advance`) | | Finished (beep) |
| Finished | auto-next and a following period, `gen` unchanged | | Running (next period) |
| Active | `Skip` | a following period | Running (next period) |
| Active | `Skip` (nothing follows), `Stop` | | Inactive |

Pomodoro order: focus(r) → short(r) → focus(r+1) … → focus(rounds) → long → end. `focus.Guard` blocks listed programs only
while `Focusing` (running and phase focus).

## 12. The setup guide (`frontend/src/lib/setup/flow.ts`)

Screens in order: welcome, hotkey, look, models, features, [files], done. `files` is in the walk while file search is
installing, or installed and on (`files` in `Setup.svelte`). `after`/`before` place the current screen by the full order, so a screen
that left the walk (the folders screen of an install that failed or was cancelled while it showed) still moves forward to
`done` and back to `features`.

## 13. Settings (`settings.Store`)

One `Update` at a time; validate, write, then publish; subscribers run in the updating goroutine, in order, and must not call
`Update`. A change that alters nothing is not written or announced. The subscriber in `main.go` is where most transitions
above are driven from; it may run in any goroutine that saves settings (a window, an install finishing).

