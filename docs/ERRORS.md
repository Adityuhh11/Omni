# Errors

How Omni says that something went wrong, and how to follow one from a window to its cause.

## The rule

A failure has two readers and each gets its own text.

- **The person** gets one sentence: what happened and what to do. No error text, no package names, no "see the log".
  It shows once and goes away by itself: a note in the window for a few seconds, and a message beside a button clears the same way.
- **The developer** gets the raw error in `omni.log` (Settings, About, Open logs), behind a code:
  `[net.offline] calendar: add the calendar: dial tcp: lookup calendar.google.com: no such host`.
  Search the log for the code or the component, then the source for that component's `problem.Report` call.

## In Go: `internal/problem`

```go
return problem.Report("calendar", "add the calendar", err) // logs the raw error; returns what the window shows
```

- `component` is the package. `action` finishes "Could not ...": it is the whole message when no cause matches, so a failure nobody
  planned for still reads as a sentence and never leaks `dial tcp ...`.
- An error written for the person (a refused hotkey, "give the calendar a name") is **not** reported: return it as it is.
  `Report` is for failures of the system around Omni.
- `problem.Log` writes the line without choosing the words; `problem.Say(err)` is for an error that may already be a sentence for the person
  (a server that "did not accept the key"): the cause's sentence if one matches, otherwise the error's own words.
- A package whose errors need a more specific sentence than the catalog's (`sidecar.Explain`, `chat.Explain`) matches its own
  errors first and falls back to `problem.Explain`.

### Adding a cause

One row in `causes` (`internal/problem/problem.go`): a code, how to recognise the error (`errors.Is/As` first, text only for
what the system words in text), and the sentence. Add the code to the table below; `TestEveryCodeIsInTheDocs` fails until you do.

| Code | When | The person reads |
|---|---|---|
| `net.offline` | the name of a server cannot be looked up, or the network is unreachable | There is no internet connection. Check it and try again. |
| `net.timeout` | a deadline passed or a connection timed out | The server took too long to answer. Try again in a moment. |
| `net.refused` | nothing listens at the address | The server did not accept the connection. Check its address, and that it is running. |
| `net.certificate` | a TLS certificate was refused | The server's security certificate was not accepted. Check the address, and the clock on this computer. |
| `gpu.memory` | the graphics card ran out of memory or was lost | The graphics card ran out of memory or stopped. Close games or other programs that use it and try again. |
| `disk.full` | a write found no space | The disk is full. Free some space and try again. |
| `file.locked` | another process holds the file | Another program is using that file. Close it and try again. |
| `file.denied` | permission refused | Omni was not allowed access to that. Check the permissions of the file, folder or device. |
| `file.missing` | a file or folder is gone | A file or folder was moved or deleted while Omni was using it. |
| `unexpected` | nothing above matches | "Could not <action>. Try again." |

The page writes its own lines (`status.PageError`, at most 50 a run), with the window in them: `[page.unexpected] settings: TypeError ...` for a
script error nobody caught (the person sees "Something went wrong. Try again." with an Open logs button), and `[page.stall] search: 766 ms` for
a freeze of the page.

## In the page: `lib/notice.ts`, `lib/Notices.svelte` and `lib/Fades.svelte`

- `notify(message)` shows a note in the window for a few seconds, then removes it. `notify(message, { log: true })` adds an
  **Open logs** button: for failures that say nothing about what to do (an unexpected script error).
- `<Fades bind:text={error} />` draws nothing: put it beside the markup that shows `error`, and it empties `error` a few seconds later.
  The search bar's own message (`problem`) does the same.
- A state is not an event. "The download failed", an engine that is `failed`, a calendar that is down describe how things are *now*;
  they stay as long as it is true. Only the answer to something the person just did goes away.
