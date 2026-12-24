<script lang="ts">
  import { combo } from "./lib/platform";
  import { onMount, tick } from "svelte";
  import { Browser, Clipboard, Events, Window } from "@wailsio/runtime";
  import { Service as Chat } from "../bindings/omni/internal/chat";
  import type { Info, Source, Summary, ToolGroup, View } from "../bindings/omni/internal/chat";
  import { Service as Files } from "../bindings/omni/internal/files";
  import "./lib/settings/forms.css";
  import Card from "./lib/Card.svelte";
  import { look } from "./lib/look.svelte";
  import Planet from "./lib/Planet.svelte";
  import DotText from "./lib/DotText.svelte";
  import History from "./lib/History.svelte";
  import Loader from "./lib/Loader.svelte";
  import LiquidRing from "./lib/LiquidRing.svelte";
  import RoundButton from "./lib/RoundButton.svelte";
  import Icon from "./lib/Icon.svelte";
  import PlusMenu from "./lib/chat/PlusMenu.svelte";
  import Agenda from "./lib/chat/Agenda.svelte";
  import { ringsFor } from "./lib/palettes";
  import { currentLook, hasRing, onLook } from "./lib/theme";
  import { escapeStep, lastQuestion, meter, sends, thoughtFor, unloadsIn, waiting, type Phase } from "./lib/chat/chat";
  import { copyable } from "./lib/chat/copy";
  import { when } from "./lib/format";
  import { render } from "./lib/markdown";
  import "./lib/markdown.css";

  /** chat.Confirm, sent with the chat:confirm event (events carry no generated type). */
  type Confirm = { id: string; title: string; tool: string; input: string };

  const EMPTY: View = { id: "", title: "", messages: [], memory_start: 0, used: 0, room: 8192, unsaved: false, busy: false };

  let view = $state<View>(EMPTY);
  let info = $state<Info | null>(null);
  let draft = $state("");
  let error = $state("");
  // The answer being written: it is shown from the events, and replaced by the finished message when the answer ends.
  let live = $state<{ text: string; thinking: string; phase: Phase; status: string } | null>(null);
  let theme = $state(currentLook().Theme); // the composer's ring is the first ring of the theme
  let ring = $state(hasRing(currentLook()));
  let focused = $state(false); // the composer has the keyboard: its ring moves
  let historyOpen = $state(false);
  let menuOpen = $state(false); // the + menu above the composer
  let asking = $state<Confirm | null>(null); // a tool that changes something, waiting for the person's yes or no
  let history = $state<(Summary & { Modified: number })[]>([]);
  let historyCursor = $state(0);
  let historyLoaded = $state(false);
  let historyQuery = $state("");
  let confirm = $state<string>(""); // the conversation whose delete is waiting for a second click, or "all"
  let opened = $state<Record<number, boolean>>({}); // which answers have their thinking shown
  let now = $state(Date.now());
  let box = $state<HTMLTextAreaElement | undefined>();
  let log = $state<HTMLDivElement | undefined>();
  let stuck = true; // the list follows the end of the answer unless the person scrolled up

  const messages = $derived(view.messages ?? []);
  const busy = $derived(view.busy || live !== null);
  const off = $derived(info !== null && (!info.enabled || !info.installed));
  const unload = $derived(info && info.state === "ready" ? unloadsIn(info.unloads_at, now) : "");
  const lastAnswer = $derived(messages.length > 0 && messages[messages.length - 1].role === "assistant" ? messages.length - 1 : -1);
  const canRetry = $derived(!busy && messages.length > 0 && !off);
  const toolsOn = $derived((info?.tools ?? []).filter((t) => t.on));

  async function toEnd(force = false) {
    if (!force && !stuck) return;
    await tick();
    if (log) log.scrollTop = log.scrollHeight;
  }

  function onScroll() {
    if (log) stuck = log.scrollHeight - log.scrollTop - log.clientHeight < 48;
  }

  function grow() {
    if (!box) return;
    box.style.height = "auto";
    box.style.height = `${Math.min(box.scrollHeight, 150)}px`;
  }

  async function run<T>(action: () => Promise<T>): Promise<T | undefined> {
    try {
      error = "";
      return await action();
    } catch (problem) {
      error = String((problem as Error)?.message ?? problem);
      return undefined;
    }
  }

  function start() {
    live = { text: "", thinking: "", phase: "loading", status: "" };
    stuck = true;
  }

  async function submit() {
    const text = draft.trim();
    if (text === "" || busy || off) return;
    draft = "";
    start();
    const next = await run(() => Chat.Send(text));
    if (!next) {
      live = null;
      draft = text; // not sent: the words are not lost
    } else {
      view = next;
    }
    await tick();
    grow();
    toEnd(true);
  }

  async function ask(text: string) {
    start();
    const next = await run(() => Chat.AskNew(text));
    if (next) view = next;
    else live = null;
    opened = {};
    toEnd(true);
  }

  async function retry() {
    start();
    const next = await run(() => Chat.Regenerate());
    if (next) view = next;
    else live = null;
    toEnd(true);
  }

  async function stop() {
    await Chat.Stop();
  }

  async function newChat() {
    const next = await run(() => Chat.New());
    if (next) view = next;
    live = null;
    opened = {};
    historyOpen = false;
    await tick();
    box?.focus();
  }

  async function openChat(id: string) {
    const next = await run(() => Chat.Open(id));
    if (next) view = next;
    live = null;
    opened = {};
    historyOpen = false;
    toEnd(true);
    await tick();
    box?.focus();
  }

  async function showHistory() {
    historyOpen = !historyOpen;
    confirm = "";
    if (historyOpen) await loadHistory();
  }

  let asked = 0;
  async function loadHistory() {
    const mine = ++asked;
    const found = (await run(() => Chat.List(historyQuery))) ?? [];
    if (mine !== asked) return;
    history = found.map((chat) => ({ ...chat, Modified: chat.modified }));
    historyLoaded = true;
    historyCursor = Math.min(historyCursor, Math.max(0, history.length - 1));
  }

  async function removeChat(id: string) {
    if (confirm !== id) {
      confirm = id;
      return;
    }
    confirm = "";
    const next = await run(() => Chat.Delete(id));
    if (next) view = next;
    await loadHistory();
  }

  async function clearAll() {
    confirm = "";
    const next = await run(() => Chat.ClearHistory());
    if (next) view = next;
    await loadHistory();
  }

  async function toggleSaved() {
    const next = await run(() => Chat.SetUnsaved(!view.unsaved));
    if (next) view = next;
  }

  async function copyAnswer(text: string) {
    try {
      await Clipboard.SetText(text);
    } catch (problem) {
      error = `Not copied: ${String((problem as Error)?.message ?? problem)}`;
    }
  }

  function onBoxKey(event: KeyboardEvent) {
    if (sends(event, draft)) {
      event.preventDefault();
      submit();
    } else if (event.key === "ArrowUp" && draft === "" && !busy) {
      const last = lastQuestion(messages);
      if (last) {
        event.preventDefault();
        draft = last;
        tick().then(grow);
      }
    }
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.ctrlKey && event.key.toLowerCase() === "n") {
      event.preventDefault();
      newChat();
    } else if (event.ctrlKey && event.key.toLowerCase() === "h") {
      event.preventDefault();
      showHistory();
    } else if (event.key === "Escape") {
      if (menuOpen) {
        menuOpen = false;
        box?.focus();
        return;
      }
      const step = escapeStep(busy, historyOpen, draft);
      if (step === "stop") stop();
      else if (step === "history") historyOpen = false;
      else if (step === "close") Window.Close();
    }
  }

  const toggleThinking = () => run(() => Chat.SetThinking(!info?.thinking));
  const toggleWeb = () => run(() => Chat.SetWebSearch(!info?.web_search));
  const toggleTool = (tool: ToolGroup) => run(() => Chat.SetTool(tool.group, !tool.on));

  function openSource(source: Source) {
    if (source.path) Files.Open(source.path, 0);
    else if (source.url) Browser.OpenURL(source.url);
  }

  function answer(allow: boolean) {
    if (!asking) return;
    Chat.Answer(asking.id, allow);
    asking = null;
  }
  const hostOf = (url: string) => {
    try {
      return new URL(url).hostname.replace(/^www\./, "");
    } catch {
      return url;
    }
  };

  function onProseClick(event: MouseEvent) {
    const link = (event.target as HTMLElement).closest("a");
    if (link) {
      event.preventDefault(); // a click must not navigate the chat window itself
      Browser.OpenURL(link.getAttribute("href") ?? "");
    }
  }

  // The address says what the window is for: #chat (the open conversation), #chat/new, or #chat/<id>.
  async function follow() {
    const want = location.hash.split("/")[1] ?? "";
    history_replace();
    if (want === "new") await takePending(true);
    else if (want !== "") await openChat(want);
    else {
      const next = await run(() => Chat.Current());
      if (next) view = next;
      await takePending(false);
    }
    toEnd(true);
  }
  const history_replace = () => window.history.replaceState(null, "", "#chat"); // handled: the next request for the same place is heard

  /** A question that came from the bar waits in Go until a window takes it. */
  async function takePending(fresh: boolean) {
    const text = await Chat.TakePending();
    if (text) await ask(text);
    else if (fresh) await newChat();
  }

  onMount(() => {
    document.documentElement.dataset.surface = "card";
    Chat.Info().then((i) => (info = i));
    // The box has the keyboard as soon as the window is up: a window that is already in front gets no focus event to do it.
    follow().then(() => tick().then(() => box?.focus()));

    const offs = [
      onLook((look) => ((theme = look.Theme), (ring = hasRing(look)))),
      Events.On("chat:model", (e) => {
        info = e.data as Info;
        now = Date.now(); // the countdown to the unload is read against this
      }),
      Events.On("chat:status", (e) => {
        if (!live) return;
        const s = e.data as { phase: Phase; text: string };
        live.phase = s.phase;
        live.status = s.text ?? "";
      }),
      Events.On("chat:delta", (e) => {
        if (!live) return;
        const d = e.data as { text?: string; thinking?: string };
        live.text += d.text ?? "";
        live.thinking += d.thinking ?? "";
        toEnd();
      }),
      Events.On("chat:confirm", async (e) => {
        asking = e.data as Confirm;
        await toEnd(true);
      }),
      Events.On("chat:done", async (e) => {
        const d = e.data as { view: View; error?: string; restore?: string };
        view = d.view;
        live = null;
        asking = null;
        error = d.error ?? "";
        if (d.restore) draft = d.restore;
        await toEnd(true);
        await tick();
        grow();
        box?.focus();
      }),
      Events.On("chat:reset", (e) => {
        view = e.data as View;
        live = null;
        asking = null;
        opened = {};
      }),
      Events.On("chat:ask", () => takePending(true)),
    ];
    const clock = setInterval(() => (now = Date.now()), 20_000);
    const refocus = () => historyOpen || box?.focus();
    const leaving = () => void Chat.Stop(); // the window is closing: an answer nobody reads is not worth the graphics card
    window.addEventListener("hashchange", follow);
    window.addEventListener("focus", refocus);
    window.addEventListener("pagehide", leaving);
    return () => {
      offs.forEach((off) => off());
      clearInterval(clock);
      window.removeEventListener("hashchange", follow);
      window.removeEventListener("focus", refocus);
      window.removeEventListener("pagehide", leaving);
    };
  });
</script>

<svelte:window onkeydown={onKeydown} />

<Card>
  <main>
    <header>
      <h1><DotText text="Omni AI" field /></h1>
      <div class="tools">
        <RoundButton icon="plus" label="New chat" title={`New chat (${combo("Ctrl+N")})`} onclick={newChat} />
        <RoundButton icon="history" label="Past chats" title={`Past chats (${combo("Ctrl+H")})`} on={historyOpen} pressed={historyOpen} onclick={showHistory} />
        <RoundButton icon="close" label="Close" title="Close (Esc)" onclick={() => Window.Close()} />
      </div>
    </header>

    {#if historyOpen}
      <div class="history">
        <History
          icon="history"
          items={history}
          key={(chat) => chat.id}
          loaded={historyLoaded}
          bind:query={historyQuery}
          bind:cursor={historyCursor}
          placeholder="Search past chats"
          onsearch={loadHistory}
          onpick={(index) => openChat(history[index].id)}
          none={{ title: "No past chats yet", hint: "What you ask is kept here, on this computer." }}
          nothing="No chat has “{historyQuery}” in it"
        >
          {#snippet row(chat)}
            <div class="entry">
              <span class="title">{chat.title}</span>
              <span class="when">{when(chat.modified)}</span>
            </div>
          {/snippet}
          {#snippet acts(chat)}
            <button type="button" class={confirm === chat.id ? "sure" : "drop"} aria-label="Delete {chat.title}" onclick={() => removeChat(chat.id)}>
              {#if confirm === chat.id}Delete?{:else}<Icon name="close" size={14} />{/if}
            </button>
          {/snippet}
          {#snippet foot()}
            {#if confirm === "all"}
              <span class="asking">Delete all past chats? This cannot be undone.</span>
              <span class="choices">
                <button type="button" class="btn danger" onclick={clearAll}>Delete all</button>
                <button type="button" class="btn quiet" onclick={() => (confirm = "")}>Keep</button>
              </span>
            {:else}
              <span>{historyLoaded ? `${history.length} ${history.length === 1 ? "chat" : "chats"}${historyQuery ? " found" : ""}` : ""}</span>
              {#if !historyQuery && history.length > 0}
                <button type="button" class="btn quiet" onclick={() => (confirm = "all")}>Clear all…</button>
              {/if}
            {/if}
          {/snippet}
        </History>
      </div>
    {/if}

    {#if off}
      <div class="unavailable" role="status">
        <h2>Omni AI is off</h2>
        <p>A small language model that runs on this computer. Turning it on downloads about 1 GB, once; nothing you ask leaves the computer.</p>
        <button type="button" class="btn primary" onclick={() => Chat.OpenSettings()}>Open Settings</button>
      </div>
    {:else}
      {#if look.style === "eclipse" && messages.length === 0 && !live && !historyOpen}<Planet />{/if}
      <div class="log" bind:this={log} onscroll={onScroll} role="log" aria-live="polite" aria-label="Conversation">
        {#if messages.length === 0 && !live}
          <div class="empty">
            <p class="hello"><DotText text="Ask anything" /></p>
            <p class="note">It runs on this computer. It is a small model: check anything that matters.</p>
          </div>
        {/if}
        {#each messages as message, i (i)}
          {#if i === view.memory_start && i > 0}
            <div class="memory" role="separator"><span>Earlier messages are no longer in the model's memory</span></div>
          {/if}
          {#if message.role === "user"}
            <div class="row user"><div class="bubble">{message.text}</div></div>
          {:else}
            {@const html = render(message.text)}
            {@const events = message.sources?.filter((s) => s.event) ?? []}
            {@const links = message.sources?.filter((s) => !s.event) ?? []}
            <div class="row ai">
              {#if message.thinking}
                <button type="button" class="thought" aria-expanded={!!opened[i]} onclick={() => (opened[i] = !opened[i])}>
                  <span class="chev" class:down={opened[i]} aria-hidden="true">›</span>{thoughtFor(message.thinking_ms ?? 0)}
                </button>
                {#if opened[i]}<div class="thinking">{message.thinking}</div>{/if}
              {/if}
              {#if message.text}
                <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
                <div class="prose" use:copyable={html} onclick={onProseClick}>{@html html}</div>
              {/if}
              {#if message.stopped}<p class="stopped">Stopped</p>{/if}
              {#if events.length}<Agenda {events} />{/if}
              {#if links.length}
                <div class="sources" aria-label="Sources">
                  {#each links as source (source.url || source.path)}
                    <button type="button" class="source" title="{source.title}: {source.url || source.path}" onclick={() => openSource(source)}>
                      {#if source.path}<Icon name="file" size={12} />{source.title}{:else}<Icon name="web" size={12} />{hostOf(source.url ?? "")}{/if}
                    </button>
                  {/each}
                </div>
              {/if}
              <div class="actions">
                {#if message.text}<button type="button" class="btn quiet" onclick={() => copyAnswer(message.text)}>Copy</button>{/if}
                {#if i === lastAnswer && canRetry}<button type="button" class="btn quiet" onclick={retry}>Try again</button>{/if}
              </div>
            </div>
          {/if}
        {/each}
        {#if live}
          {@const html = render(live.text)}
          <div class="row ai">
            {#if live.thinking && !live.text}<div class="thinking live">{live.thinking}</div>{/if}
            {#if live.text}
              <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
              <div class="prose" use:copyable={html} onclick={onProseClick}>{@html html}</div>
            {/if}
            {#if asking}
              <div class="ask" role="alertdialog" aria-labelledby="ask-title">
                <p id="ask-title" class="ask-title">Run {asking.title}?</p>
                {#if asking.input}<pre class="ask-input">{asking.input}</pre>{/if}
                <div class="actions">
                  <button type="button" class="btn primary" onclick={() => answer(true)}>Run</button>
                  <button type="button" class="btn quiet" onclick={() => answer(false)}>Don't run</button>
                </div>
                <p class="ask-hint">Omni AI asks before a tool changes something. Settings, Omni AI can let it run without asking.</p>
              </div>
            {/if}
            <!-- A model that wrote a few words before it used a tool still shows where it is. -->
            {#if !asking && (!live.text || live.phase === "web" || live.phase === "tool")}
              <Loader text={waiting(live.phase, live.status)} />
            {/if}
          </div>
        {:else if error}
          <div class="row ai">
            <p class="error">{error}</p>
            {#if canRetry}<div class="actions"><button type="button" class="btn quiet" onclick={retry}>Try again</button></div>{/if}
          </div>
        {/if}
      </div>
    {/if}

    <div class="dock">
      <!-- The composer floats over the end of the conversation. Its rim is the search card's ring; it moves only while the box
           has the keyboard or an answer is coming, and rests as a still metal edge otherwise. -->
      <form class="composer" onsubmit={(event) => { event.preventDefault(); submit(); }}>
        {#if ring}<LiquidRing speed={busy ? 1.5 : 0.6} running={focused || busy} metal={ringsFor(theme)[0]} radius={27} />{/if}
        {#if info?.thinking || info?.web_search || toolsOn.length}
          <!-- What is switched on floats over the box's top edge, so it takes no room in the row: a click turns it off. -->
          <div class="pills">
            {#if info?.thinking}
              <button type="button" class="pill" title="Thinking is on. Click to turn it off" aria-label="Thinking is on. Click to turn it off" onclick={toggleThinking}>
                <Icon name="brain" size={14} />
              </button>
            {/if}
            {#if info?.web_search}
              <button type="button" class="pill" title="Web search is on. Click to turn it off" aria-label="Web search is on. Click to turn it off" onclick={toggleWeb}>
                <Icon name="web" size={14} />
              </button>
            {/if}
            {#if toolsOn.length}
              {@const names = toolsOn.map((t) => t.title).join(", ")}
              <button type="button" class="pill" title="On: {names}. Click to choose" aria-label="Tools on: {names}. Click to choose" onclick={() => (menuOpen = true)}>
                <Icon name="spark" size={14} />
              </button>
            {/if}
          </div>
          {/if}
        <div class="plate">
          <div class="line">
            <PlusMenu bind:open={menuOpen} thinking={info?.thinking ?? false} web={info?.web_search ?? false} tools={info?.tools ?? []} disabled={off} onthinking={toggleThinking} onweb={toggleWeb} ontool={toggleTool} />
            <textarea
              bind:this={box}
              bind:value={draft}
              oninput={grow}
              onkeydown={onBoxKey}
              onfocus={() => (focused = true)}
              onblur={() => (focused = false)}
              rows="1"
              placeholder={off ? "Turn Omni AI on to ask" : "Ask anything…"}
              disabled={off}
              spellcheck="true"
              aria-label="Message"
            ></textarea>
            {#if busy}
              <RoundButton icon="stop" look="solid" label="Stop (Esc)" onclick={stop} />
            {:else}
              <RoundButton icon="send" look="solid" type="submit" label="Send (Enter)" disabled={off || draft.trim() === ""} />
            {/if}
          </div>
        </div>
      </form>
      <div class="under">
        <button
          type="button"
          class="saved"
          class:unsaved={view.unsaved}
          disabled={off || (info !== null && !info.keep_history)}
          aria-pressed={view.unsaved}
          onclick={toggleSaved}
          title={info && !info.keep_history ? "History is off in Settings" : view.unsaved ? "Save this chat" : "Do not save this chat"}
        >
          {view.unsaved ? "Not saved" : "Saved"}
        </button>
        <span class="meter" title="How much of the model's memory this chat uses">{meter(view.used, view.room)}{unload ? ` · ${unload}` : ""}</span>
      </div>
    </div>
  </main>
</Card>

<style>
  main {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    max-width: none;
    color: var(--text);
  }
  header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px 8px 24px;
    --wails-draggable: drag; /* the window is moved by holding the header anywhere but on a button */
    user-select: none;
  }
  h1 {
    margin: 0;
    font: 620 var(--t-l)/1 var(--sans);
    letter-spacing: -0.005em;
  }
  .tools {
    display: flex;
    gap: 4px;
    margin-left: auto;
  }
  .log {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding: 12px max(24px, calc((100% - 640px) / 2)) 170px;
    overflow-y: auto;
    /* Messages scroll under the header through a soft edge and fade out under the composer. A mask, not a band of the plate's
       colour: the card is glass, and a painted band would show as a darker stripe. */
    -webkit-mask-image: linear-gradient(to bottom, transparent, #000 22px, #000 calc(100% - 150px), transparent calc(100% - 57px));
    mask-image: linear-gradient(to bottom, transparent, #000 22px, #000 calc(100% - 150px), transparent calc(100% - 57px));
    user-select: text;
    cursor: auto;
  }
  .empty {
    display: grid;
    flex: 1;
    place-content: center;
    gap: 6px;
    padding-bottom: 60px;
    text-align: center;
  }
  .hello {
    margin: 0;
    font: 540 var(--t-2xl)/1.3 var(--display);
    letter-spacing: -0.01em;
  }
  .note {
    margin: 0;
    font-family: var(--read);
    color: var(--text-3);
    font-size: var(--t-m);
    line-height: 1.5;
  }
  .row {
    display: flex;
    flex: none;
    flex-direction: column;
    margin-bottom: 18px;
  }
  .row.user {
    align-items: flex-end;
  }
  .bubble {
    max-width: 88%;
    padding: 9px 14px;
    border-radius: var(--r-xl) var(--r-xl) var(--r-xs) var(--r-xl);
    background: var(--lift);
    font-family: var(--read);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    line-height: 1.5;
  }
  .row.ai {
    align-items: stretch;
  }
  .prose {
    font-family: var(--read);
    line-height: 1.58;
    overflow-wrap: anywhere;
  }
  .prose :global(p),
  .prose :global(ul),
  .prose :global(ol),
  .prose :global(blockquote),
  .prose :global(pre) {
    margin: 0 0 10px;
  }
  .prose :global(> :last-child) {
    margin-bottom: 0;
  }
  .prose :global(h1),
  .prose :global(h2),
  .prose :global(h3),
  .prose :global(h4) {
    margin: 14px 0 6px;
    font: 620 var(--t-l)/1.3 var(--sans);
  }
  .prose :global(li > :is(p, pre, ul, ol, blockquote, .md-table)) {
    margin: 4px 0;
  }
  .prose :global(ul),
  .prose :global(ol) {
    padding-left: 22px;
  }
  .prose :global(li) {
    margin: 2px 0;
  }
  .prose :global(code) {
    padding: 1px 5px;
    border-radius: var(--r-xs);
    background: var(--tile);
    font: 450 var(--t-m)/1.4 var(--mono);
  }
  .prose :global(pre) {
    position: relative;
    padding: 12px 14px;
    border: 1px solid var(--line);
    border-radius: var(--r-m);
    background: var(--tile);
    overflow-x: auto;
  }
  .prose :global(pre code) {
    padding: 0;
    background: none;
    font-size: var(--t-m);
    line-height: 1.55;
    white-space: pre;
  }
  .prose :global(pre .copy) {
    position: absolute;
    top: 6px;
    right: 6px;
    height: 24px;
    padding: 0 8px;
    border: 0;
    border-radius: var(--r-pill);
    background: var(--lift);
    color: var(--text-2);
    font: 540 var(--t-s)/1 var(--sans);
    cursor: pointer;
    opacity: 0;
    transition: opacity var(--fast);
  }
  .prose :global(pre:hover .copy),
  .prose :global(pre .copy:focus-visible) {
    opacity: 1;
  }
  .prose :global(blockquote) {
    padding-left: 12px;
    border-left: 2px solid var(--line);
    color: var(--text-2);
  }
  .prose :global(a) {
    color: var(--text);
    text-decoration: underline;
    text-decoration-color: var(--text-3);
    text-underline-offset: 2px;
    cursor: pointer;
  }
  .prose :global(hr) {
    border: 0;
    border-top: 1px solid var(--line);
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 2px;
    margin: 4px 0 0 -10px;
    opacity: 0;
    transition: opacity var(--fast);
  }
  .row.ai:hover .actions,
  .row.ai:focus-within .actions {
    opacity: 1;
  }
  :global(main .actions .btn) {
    height: 26px;
    padding: 0 9px;
    font-size: var(--t-s);
  }
  .stopped {
    margin: 6px 0 0;
    color: var(--text-3);
    font-size: var(--t-s);
  }
  .thought {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    width: fit-content;
    margin: 0 0 6px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--text-3);
    font: 540 var(--t-m)/1.2 var(--sans);
    cursor: pointer;
  }
  .thought:hover {
    color: var(--text-2);
  }
  .chev {
    display: inline-block;
    transition: transform var(--fast);
  }
  .chev.down {
    transform: rotate(90deg);
  }
  .thinking {
    margin: 0 0 10px;
    padding-left: 12px;
    border-left: 2px solid var(--line);
    color: var(--text-3);
    font-size: var(--t-m);
    line-height: 1.55;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .thinking.live {
    max-height: 7.5em;
    overflow: hidden;
  }
  .error {
    margin: 0;
    color: var(--danger);
    font-size: var(--t-m);
    line-height: 1.5;
  }
  .memory {
    display: flex;
    flex: none;
    align-items: center;
    gap: 10px;
    margin: 4px 0 18px;
    color: var(--text-3);
    font-size: var(--t-s);
  }
  .memory::before,
  .memory::after {
    content: "";
    flex: 1;
    height: 1px;
    background: var(--line);
  }

  .unavailable {
    flex: 1;
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 10px;
    padding: 24px 32px 120px;
    text-align: center;
  }
  .unavailable h2 {
    margin: 0;
    font: 620 var(--t-xl)/1.3 var(--sans);
  }
  .unavailable p {
    margin: 0 0 6px;
    max-width: 38ch;
    color: var(--text-2);
    font-size: var(--t-m);
    line-height: 1.55;
  }

  .dock {
    position: absolute;
    right: 0;
    bottom: 10px;
    left: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 5px;
    pointer-events: none;
  }
  .dock > * {
    width: min(580px, calc(100% - 80px));
    pointer-events: auto;
  }
  .composer {
    position: relative;
    padding: var(--ring); /* the metal of the ring around the plate */
    border-radius: var(--r-box);
  }
  .plate {
    position: relative;
    display: flex;
    flex-direction: column;
    padding: 6px;
    border-radius: calc(var(--r-box) - var(--ring));
    background: var(--well);
    -webkit-backdrop-filter: var(--glass-blur);
    backdrop-filter: var(--glass-blur);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ink) var(--well-edge), transparent);
  }
  .line {
    --one: 40px; /* what one line of text makes the box, in any theme's font */
    display: flex;
    align-items: flex-end;
    gap: 8px;
  }
  /* The buttons stay at the bottom as the box grows, centred on its last line: half of what the box has over a button, beneath each. */
  .line > :global(:not(textarea)) {
    margin-bottom: calc((var(--one) - 34px) / 2);
  }
  .pills {
    position: absolute;
    bottom: calc(100% + 6px);
    left: calc(var(--r-box) * 0.55); /* clear of the box's corner, whatever it is */
    display: flex;
    gap: 6px;
  }
  .pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 26px;
    width: 26px;
    padding: 0;
    border: 0;
    border-radius: var(--r-pill);
    background: var(--lift);
    color: var(--text-2);
    font: 540 var(--t-s)/1 var(--sans);
    cursor: pointer;
    --wails-draggable: no-drag;
  }
  .pill:hover {
    color: var(--text);
    background: var(--tile);
  }
  .pill:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: 2px;
  }
  .ask {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px 14px;
    border: 1px solid var(--line);
    border-radius: var(--r-l);
    background: var(--tile);
  }
  .ask-title {
    margin: 0;
    font: 540 var(--t-l)/1.3 var(--sans);
  }
  .ask-input {
    margin: 0;
    max-height: 120px;
    overflow: auto;
    font: 450 var(--t-s)/1.45 var(--mono);
    white-space: pre-wrap;
    word-break: break-word;
    color: var(--text-2);
  }
  .ask-hint {
    margin: 0;
    color: var(--text-3);
    font: 450 var(--t-s)/1.35 var(--sans);
  }
  .sources {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 8px;
  }
  .source {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    max-width: 100%;
    height: 24px;
    padding: 0 9px;
    border: 1px solid var(--line);
    border-radius: var(--r-pill);
    background: none;
    color: var(--text-3);
    font: 540 var(--t-s)/1 var(--sans);
    cursor: pointer;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .source:hover {
    color: var(--text);
    background: var(--tile);
  }
  .source:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: 2px;
  }
  textarea {
    flex: 1;
    box-sizing: border-box; /* grow() sets the height to scrollHeight, which already holds the padding */
    min-width: 0;
    min-height: var(--one);
    max-height: 150px;
    padding: calc((var(--one) - 1lh) / 2) 2px;
    border: 0;
    outline: 0;
    resize: none;
    background: transparent;
    color: var(--text);
    font: 450 var(--t-l)/1.45 var(--read);
    user-select: text;
  }
  textarea::placeholder {
    color: var(--text-3);
  }
  .under {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px;
    color: var(--text-3);
    font-size: var(--t-s);
    font-variant-numeric: tabular-nums;
  }
  .saved {
    padding: 2px 0;
    border: 0;
    background: none;
    color: var(--text-3);
    font: inherit;
    cursor: pointer;
  }
  .saved:hover:not(:disabled) {
    color: var(--text-2);
  }
  .saved.unsaved {
    color: var(--text-2);
  }
  .saved:disabled {
    cursor: default;
  }
  .saved:focus-visible,
  .thought:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: 2px;
  }

  .history {
    position: absolute;
    inset: 50px 0 0;
    z-index: 3;
    display: flex;
    flex-direction: column;
  }
  /* The conversation steps aside for it: a plate over it would cut off whatever light falls on the card. */
  .history ~ :is(.log, .dock, .unavailable) {
    opacity: 0;
    pointer-events: none;
  }
  .entry {
    display: flex;
    align-items: baseline;
    gap: 12px;
    padding-right: 30px;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 540 var(--t-l)/1.4 var(--sans);
  }
  .when {
    flex: none;
    color: var(--text-3);
    font-size: var(--t-s);
    font-variant-numeric: tabular-nums;
  }

  @media (prefers-reduced-motion: reduce) {
    .chev {
      transition: none;
    }
  }
</style>
