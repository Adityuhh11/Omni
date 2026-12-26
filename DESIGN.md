# Design

The visual system of the launcher panel, recorded from the built page (`frontend/src`) on 2026-10-15. Tokens live in
`frontend/src/theme.css`.

## World

Pure black and chrome. The plate is flat `#000`, like an OLED screen or black paint on a sports car: no gradient,
no texture (a brushed grain, a band of light, a graphite gradient and frosted glass were all tried on 2026-10-16 and
dropped; they read as stray lines or turned the plate grey). The premium comes from a lit top rim and a hairline edge, and
from the ring. It is opaque, so it stays black whatever is behind the panel. The interface has one accent hue,
ember orange until the person picks another (emphasis is weight and brightness); the only other colour is the ring, a metal that changes every time the panel closes.

Choices in Settings, Look change this, and every window follows at once (`ui:look`):

- **Glass theme**: Liquid Glass, the owner's pick of the two glass studies (2026-11-26; the first Glass, a frosted plate with floating
  lights, is gone). A clear plate over a blur of what is behind the window. On a Mac the system's `NSGlassEffectView` (macOS 26+) under the
  bar, its quick-open tiles and the card windows, the plate at 20% in the bar and 60% in Settings and the cards, where text must stay
  readable over busy windows. On Windows the compositor's blur (`internal/glass`), which has no tint of its own: the plate at 50% with a
  faint text shadow. Where the system cannot blur (Windows' energy saver: nearly opaque) or the person asked for less transparency
  (opaque), the plate is dense again. What floats inside a card is denser and blurs what it covers (`--glass-raised`, `--glass-blur`).
  No ring: the bar is slimmer (50 px), its edge a hairline in the accent (`[ui] bar_border` turns it off), and its rim lit brightest at
  the top left. Motion is three accent blobs of light, slow (a pass across the row takes 30 to 53 seconds, at a walking pace for liquid), brighter while the bar has the keyboard and
  while you type (opacity 0.18 at rest, 0.45 typing). They cross the card, results and all, and go on through the quick-open tiles: the card
  and each tile run a copy, started on the same clock (`inStep`), so it reads as one flow. `[ui] liquid` ("Liquid light" in Settings, Glass
  only) turns it off, and then nothing of it is in the page. A blob is a wide ellipse that falls away as (1 - r^2)^3, soft in the picture itself, with no
  blur filter: a faint two-stop gradient showed its steps on Windows, where nothing tinted sits behind the glass, and the blur that hid
  them cost frames. Three properties move it on separate, unrelated periods (`translate` across, `transform` up and down, `scale`), all on the
  compositor. A faint light follows the pointer; the results pour in, sliding down out of a 6 px blur as they fade in (one filter on the
  results panel, which costs nothing measurable). It stops for reduced motion. What cost frames, on 2026-11-26, was a blur on every blob, a
  gradient that turned, a shape that changed outline every frame, a sweep band and a copy of all of it in each tile: 104 fps idle and
  85 typing against 144 and 138 without them, on a 144 Hz screen. The tile copies are back, without the blur or the changing outline, and their
  frame cost has not been measured on a 144 Hz screen yet. Keep what moves to transforms and opacity, which the compositor runs
  without repainting, and measure a new effect on its own before keeping it. The panel is 840 wide: with the quick-open tiles the bar fills what they leave (611 px beside three), without them it is the 680 px it was before the tiles, in the middle. The quick-open tiles are the bar's height, plain panes of the same glass with the accent hairline; they do not grow
  on hover, which would pull them off the glass behind them.
- **Sand** (`#17100a`), a desert at night: warm dark brown with bone-coloured text, with its own rings (dune, spice, dust, copper, twilight).
- **Yellow** (`#ffdb1f`), a loud light theme with black type, with its own rings (ink, tape, tomato, cobalt, grape). It counts as a light theme:
  accents wear their deep shade on it.
- **Burgundy** (`#1a0609`), a deep dark red among the dark themes, with its own rings (garnet, ruby, wine, rose gold, ember).
- **The ring** can be switched off: the bar and the chat's box then have a plain hairline edge and the plate fills the card.
- **An accent** takes the place of the chrome where it marks something: focus, the caret, the bar's icon and edge, filled buttons,
  switches, the text selection, and a little of it in the selected row. Ember orange (`#f2601d`) is the default, chosen by the owner on
  2026-11-26; blue, violet, green, amber and rose are the other presets, "Chrome" keeps the interface without a hue, and any colour
  can be picked (`[ui] accent` holds a preset's name or `#rrggbb`). A light shade on the dark themes, a deep one on the light themes;
  a colour of the person's own is used as picked, with dark or white text on filled buttons, whichever reads better.
  In Settings the accents are round swatches, the chosen one ringed in its own colour, and the last opens our own picker (a saturation
  and brightness square, a hue slider and a hex field, `lib/settings/ColorPicker.svelte`; the browser's own would be unstyled): it
  previews as it moves, saves when it lets go, and opens over the swatches when there is no room beneath them. The themes are small
  previews of their plate and type, the chosen one ringed in the accent.

## Styles

A **style** is the shape and movement of every window; a theme and an accent are its colours. The three are chosen apart (`[ui] style`,
`theme`, `accent`), so every style wears every theme and accent. What holds for all of them: everything lies still like a print, and one
living thing moves, only when it means something.

- **Classic**: rounded plates, the metal ring, a lift under what is picked. The rest of this document describes it.
- **Matrix**: a terminal made of dots. Titles are drawn in a 5 by 7 dot matrix in the accent (`lib/DotText.svelte`; a title with a letter that has no
  drawing, such as a month in another alphabet, stays ordinary type) and run on in dots to the end of the header. What works (rows, buttons, the sidebar) is
  set in the fixed-width face, corners are nearly square, there is no metal, and what is picked is a solid block of the accent. What is alive is
  light over dots: the end of the search bar, where each key sends a ring out from the last letter and a search sweeps
  (`lib/RippleField.svelte`; at rest it draws no frames), the waiting sign, the voice, progress, the timer's digits. **Words never lie on
  dots**: the dots start clear of the last letter, and text to read at length (an answer, a note, an explanation) keeps the reading face
  (`--read`). On the accent, everything takes the one colour that reads on it (`--on-accent`). A first Matrix changed only corners and the picked
  row (2026-12-23) and was dropped: it read as Classic with square corners.
- **Eclipse**: every window is a dark body and the accent is the light behind it. The sun is never shown whole except where time is told; what
  shows is its edge. Light comes over the top of a card and of the search box, at the place the sun has at that hour (`lib/sun.ts`: left at six in the morning, right at
  six in the evening); a thread and a breath of light lie on the line under the search bar's words, always below the last letter
  (`lib/Horizon.svelte`; a bright sun there was too much beside words one is typing); an empty chat is the limb of a planet (`lib/Planet.svelte`).
  The timer is a sun with the moon crossing it, total when the time is up; setting one lights the ring of an eclipse as far as the time goes round an hour
  (`lib/Corona.svelte`). The voice is first light: a low glow at the foot of a plain dark pill that rises with it, each sound travelling
  from the middle out to both ends, and goes from side to side while
  the words are written down (`lib/FirstLight.svelte`). A corona round the pill was tried twice and dropped: always bright, whatever was said, lost
  on a white desktop, and good in few colours. Titles are thin capitals set wide, digits thin and without leaves. **Light falls away without an edge**, like
  (1 - r²)³: plain two-stop gradients showed their shape. It is wherever it is for a reason, so nothing glows for decoration, and it lies beneath
  words, not over them. **One light to a window**: a card with a sun of its own (a planet, a corona) has no dawn, a picked row is a quiet plate,
  and today in the calendar is a plain ring beside the hour's sun. Backlit rows, glowing buttons and a second glow
  behind the chat's box were tried and fought each other. The search box has its light round it and in its plate, never on its rows; with only the
  thread under the words it was no eclipse any more. **It moves as light does**: the moon is placed at every frame from the milliseconds
  left, and the voice, heard 30 times a second, is followed by an eased value (`lib/ease.ts`), never drawn as it comes. On a light theme it is
  the accent's colour as a stain, with no white core.
- **Loud**: made of letters, with one voice for each part. Wide and black is only for the one thing a window is about (the picked result, the timer's
  digits, a word said loudly, the chat's greeting); headings are tall, narrow and in the accent; labels small and wide; what is picked or yours
  (today, your question) is a solid block of the accent; what you type in and groups of settings are a tint of it. The first Loud set all of these
  in the same wide black (2026-12-24): a heading, the sidebar's choice beside it and the title over it all shouted the same thing. It is set in Anybody, a
  typeface that stretches from half to one and a half times its width and from thin to black (the one face Omni ships, Latin only; other
  alphabets fall back to the system's), and the type is what moves. The picked result is pulled across the whole bar (`lib/Fit.svelte`: size
  first, then width; every line is given the same height, so the list does not jump). In a list or a sidebar picking only changes the
  colour, at once: type that swelled under a click was tried and moved what was beside it. The timer's digits are a tank of the accent that drains
  (`lib/Tank.svelte`). The voice pill shows what is
  said while it is said, each word as heavy, wide and large as it was loud against the words before it, the loudest in the accent (`lib/loud.ts`, `lib/Shout.svelte`), the
  last two lines of it. Until the first word, and where words do not come live (Whisper, a computer without a graphics card), the letters of
  LISTENING are the meter. The words have no plate: they lie on the desktop as captions do, white (the loudest a light shade of the accent) with a
  dark outline, so that they read on anything behind them; the theme's own colours are made for its plate and would not. Text to read at length keeps the reading face.

A box and what sits in it have corners that follow each other: the chat's box is `--r-box`, its buttons are 6 px in from the edge, so their
`--r-round` is about that much less.

How a style is made, so that the next one is cheap: components name steps of a scale and never numbers (`--t-*` text, `--r-*` corners, `--fast`,
`--base`, `--slow`, in `theme.css`), and mark what is picked with `data-pick`. A style is then one file of tokens (`styles/matrix.css`, `styles/eclipse.css`, `styles/loud.css`), its name
in `config.Styles` and `lib/theme.ts`, and a drawing in each shared component that has a living part and asks `lib/look.svelte.ts` which style
is on: `Loader` (waiting), `Leaf` (a digit), `Empty` (nothing here), `DotText` (a title), and
the search bar's `RippleField` or `Horizon`. `Timer`, `TimerSet` and `Pill` ask as well, since the clock and the voice are drawings, and the two
kinds of result row, whose picked name Loud stretches. No window has rules for a style of its own.

## Shape and motion

- **Capsule to card.** At rest the bar is a 680 x 65 capsule (radius 32.5 px, a perfect semicircle end). Results grow it
  into a card of the same width and the same corner radius; only the height animates (240 ms, exponential ease-out), and the
  list fades in and drops 6 px as it appears (not on every keystroke). Opening, the card is there at once and its content rises
  5 px into it (200 ms); the notes, chat, settings and calendar pages rise 4 px into their cards (110 ms), and Settings' sections rise
  4 px into the page when chosen (100 ms): motion here is short, because a window that is slow to appear is worse than one with
  no animation. The settings and calendar windows are built ahead of time, hidden, once they have been opened (`warm` in
  `internal/settingsui/window.go`), so every opening after the first shows a page that is already loaded: the card is up in about
  50 ms instead of 200. Where Windows' energy saver stops the blur the glass is the nearly opaque plate. Only the
  content moves: the glass is the system's and cannot be animated. All of it fills backwards only, so no opacity or transform
  stays on the text, and none of it with reduced motion.
  The window around it is clear and transparent (`BackgroundTypeTransparent`), 20 px wider on each side and 12 px above
  and 40 px below the card, for the shadow. The shadow (`--shadow`) must fit inside those margins (blur minus spread under
  the margin on every side); a larger one is cut off by the window edge as a hard straight line, which showed over white pages.
- **The ring.** Our own WebGL shader (`lib/ringShader.ts`, run by Paper's vanilla `ShaderMount`) draws on the whole card; the
  plate sits 2.5 px inside it, so only the rim shows. The light is laid along the distance travelled
  round the card's outline, not across it as Paper's liquid-metal stripes do (on a thin rim those seemed to come and go from
  different sides): it circulates clockwise only, two fronts on opposite sides keep the whole outline lit, and a slow wobble in
  the phase makes the bands breathe; the colour channels sit a hair apart for coloured fringes. The metal is one of ten in `lib/palettes.ts` (chrome, copper, ember,
  gold, ice, violet, emerald, rose, and two two-colour ones, sunset and aurora, whose highlights are another hue). A new one is
  chosen, never the same twice in a row, at the moment the panel loses the keyboard, so the colour never changes while it is
  looked at. Speed settles at 0.6, or 1.5 while you type or a
  search is in flight and for 0.7 s after; every change eases in over about 350 ms (a ring that lurches with each keystroke
  looks broken), and the ring starts from rest each time the panel opens. It stops completely, with no animation frames,
  when the panel does not have the keyboard or the user prefers reduced motion. Rendered at 1 pixel per CSS pixel, 700k pixels at most.
- **Rows.** Four kinds share one list, in this order: a quicklink the text triggers (`gh rust`), apps (their own icon on the
  plate, name, "Application" at the right), files (tile, name, folder, the matching chunk) and last the web search ("Search the
  web for ...", a globe tile), which is the fallback and always the last row. When apps and files both show, each group has a
  small label. A strong app match is the selected row, so Enter launches it. Beside apps, files without a confident match
  are not shown. Alt+Enter searches the web for the text from any row.
- **Mode chip.** The chip at the right of the bar says what a search covers: nothing for everything, "Apps", "Files", "Web" or "Tags" when Tab
  chose it (Shift+Tab backwards, a prefix such as `app:` does the same), or the file kind a `code:` prefix chose. Esc leaves the
  mode, then clears the text, then closes; closing the bar always returns to everything.
- **Tags.** Ctrl+T on a file, an app or a tagged file opens the tag picker, the action panel's own list with the tags that
  exist (a check marks those the row has) and, for text typed that is not a tag yet, "Add the tag ...": choosing a tag
  toggles it, and the panel stays open to add more. A row shows its tags as small `#tag` chips before its kind. `#work` (or
  the Tags chip) lists everything tagged work, apps and files together, `#work budget` narrows it by name, `#` alone or a
  partial name lists the tags; Enter on a tag row fills in `#name ` to show what carries it.
- **Action panel.** Ctrl+K opens a small panel above the footer with what can be done with the selected row, filtered by typing,
  each action with the key that does it directly. It acts on the row that was selected when it opened and owns the keyboard
  while open (Esc or Ctrl+K closes it). The card keeps room for it however few rows there are.
- **Search glyph.** A hairline lens (1.3 px stroke), a short detached handle and a small glint inside the lens. The glint
  is the only moving part: still at the top left, circling once every 1.1 s while a search is in flight.
- **Loader.** The one waiting sign of every window (the bar, the chat, the map): a turning orb in the theme's own ink and the words under way, each letter breathing a beat after the last (90 ms stagger,
  1.8 s). Used for "Warming up" and "Indexing". Everything animated pauses via `html[data-active="false"]`.
- **Content.** The list fades in 60 ms after the card starts growing; old results dim to 55% while a new search is in
  flight; the window grows at once and shrinks 280 ms after the card. A list that has just appeared brings its first rows
  in 25 ms apart (never on a keystroke). The card itself does not overshoot: the window is already its final height, so
  an overshoot would cut the shadow.
- **Selection and press.** One highlight lies under the selected row and slides to the next (220 ms, `--spring`, a small
  overshoot); a new answer places it at once. Pressing a row darkens the highlight and sinks the icon tile to 90%, which
  springs back on release. Only the tile scales, never text. None of it with reduced motion.

## Color

| Token | Value | Use |
|---|---|---|
| `--plate` | `#000` | the plate, flat |
| `--glass` | the plate; plate at 55% in Glass | the cards' fill |
| `--card-rim`, `--card-edge` | 16%, 10% of ink (24%, 14% in Glass) | the cards' lit top rim and hairline edge |
| `--bar-rim`, `--bar-edge` | 13%, 4.5% (22%, 8% in Glass; edge 12% without the ring) | the bar's rim and edge |
| `--well`, `--well-edge` | 5% of ink on the plate, 0% (12% without the ring) | the chat's box inside its ring |
| `--ring` | 2.5px (0 without the ring) | how much of the card the ring takes |
| `--glass-raised` + `--glass-blur` | the plate, no blur; plate at 84% and the page's own blur in Glass | what floats inside a card: the action panel, an event's details, the chat's history |
| `--menu` | 8% of ink on the plate, always solid | menus that open over anything |
| `--lift` | `rgba(255,255,255,.075)` | selected row |
| `--tile` | `rgba(255,255,255,.055)` | icon tiles, count and key chips |
| `--line` | `rgba(255,255,255,.07)` | hairlines between bar, list and hints |
| `--text` | `#eceef2` | names, input |
| `--text-2` | `#aaacb2` | snippets, notes |
| `--text-3` | `#8a8c93` | placeholder, paths, locations (5:1 on the plate) |
| `--chrome` | `#e6e8ec` | caret, focused glyph, selected tile |
| `--danger` | `#e0877f` | problems only |

## Type

The system's own typeface everywhere (SF Pro on a Mac, Segoe UI Variable on Windows; Cascadia Mono or SF Mono for paths, locations,
counts and key caps, which are measurement and data only), chosen by the owner on 2026-11-26 from Glass's look in place of Geist and
Sora. Nothing is bundled or loaded from a network, and the OS picks the Text or Display cut by size. The bar's input is 16.5 px / 400,
tracking -0.01em. One scale of seven sizes (`--t-xs` 11 to `--t-3xl` 28: 11, 12, 13, 14, 16, 20, 28) and three weights: 450 to read, 540 for a
name or a control, 620 for a title.

## Components

- **Bar:** 60 px tall, search glyph (drawn, 1.6 stroke), input, loader chip at the right.
- **Row:** 44 px tile (kind icon, `PDF` in mono for PDFs, or the image's thumbnail), name with the matched words in
  weight 620 and white, the last two folders as a front-trimmed path, up to two lines of snippet with its location, `+N`
  chip for further matches. Selected: lifted plate with a 1 px top highlight. Expanded matches indent under the file.
- **Scope chip:** `Code`, `Images`, `PDFs` or `Documents` at the right of the bar when the query began with `code:`, `img:`,
  `pdf:` or `notes:` (a mono chip on `--tile`). Typing only the scope says what to do next.
- **Hints:** one row of key caps (`↑↓`, `Enter`, `Ctrl+Enter`, `→` when the file has more matches, `Esc`), with the
  index status at the right while indexing.
- **Notes:** one line each above the results (hotkey taken, engine failed, nothing matched, no strong match).
- **Settings pages:** a page is titled groups (`.group-title`, `.group`) of rows (`.item`): the name on the left, its control on the
  right, a line under the name (`.sub`) only when it changes a decision (what is sent, what is deleted, how much space), a hint for
  the whole group under it (`.group-note`). On and off is a switch (`input.switch`), never a checkbox. The sidebar is in three parts
  (General and Look; Features; Intelligence) and About. A field above it finds a setting by its name or by other words for it (Ctrl+F;
  `lib/settings/find.ts`): picking one opens its page, scrolls to it and lights it for a moment. What few people change waits in a closed
  `details` at the end of its page (memory, storage, the API), which finding a setting opens. The shared styles are in `lib/settings/forms.css`.
- **Calendar window:** a week grid (an hour is 46 px), today's date in a chrome disc and a thin red line at the time now, events
  as tinted blocks with a 2 px bar of their calendar's colour. The calendar colours are the one exception to "no accent hue":
  they tell calendars apart, so they are data, and they are muted metals (`lib/calendar.ts`) from the ring's family.
  An event opens a panel at the bottom right: the title beside a 3 px bar of its colour, then time (with "in 12 min" or "Now"),
  place and calendar as icon rows, a wide Join button tinted with the event's colour that names the service (Zoom, Google Meet,
  Teams, Webex), and the notes rendered as markdown (HTML from Google or Outlook is turned into markdown first).
  Omni's own events are drawn in the accent (it is the person's calendar, so it wears their colour) and listed as Omni in the legend.
  The header's round accent "+" (as in Notes), N, or a double-click on a day at a half hour makes one; the same panel becomes the
  editor: the title as a field beside the bar, Starts and Ends as a day and a time, an All day switch, a place, notes, and Save
  (primary), Cancel and Delete (a second press). Moving the start moves the end with it. A subscribed calendar's event says "read
  only, change it there" and has no Edit. With no subscribed calendars the grid still shows, with one quiet line that says how to
  make an event and links to adding a calendar.
- **Notes** are two windows, so a note can stay small in a corner while history stays out of the way (the owner, 2026-11-26: a first
  two-pane window was too big to write in). **The note** is a small card (560 by 460 to start, down to 300 by 200, above other windows until
  unpinned): a slim header (History, a round accent "+" for a new note, Delete, Pin, Close), the note, a word count. It reopens on the
  note it had. The note renders as you type, as in Obsidian's live preview (CodeMirror 6, `lib/notes/live.ts`): headings are large, bold
  is bold, links, tasks (a box that ticks), bullets and rules are drawn, and the markup shows only on the line or in the span the caret
  is in. The text stays the note's markdown, character for character. Enter goes on with a list. A link opens with Ctrl (Cmd on a Mac)
  held. Tables stay as written, in the mono face. **History** is a card of its own, opened from the note's History button (see Histories; its rows are the title, two
  lines of the text, when), with a round accent "+"; picking a note shows it in the note window and closes history. Select turns the rows into tick circles (accent when ticked; Shift-click ticks a range, Ctrl+A all) and the footer into a count, All and a danger Delete that asks once; a note deleted while it is open in the note window is dropped there too, so its next autosave cannot bring it back.
- **Dictation pill:** one box at the bottom middle of the screen, above the taskbar: a rounded plate (no shadow) holding a dot matrix,
  41 columns by 7 rows, every dot always there and faint, lit in the accent and drawn on a canvas (`lib/matrix.ts` for the dots,
  `lib/wave.ts` for the motion). Listening, the middle row rests lit; the voice lights each column outward from the middle row (up fast,
  down a little slower; the loudness' square root, past a floor and with a gain measured on a laptop microphone, so typical speech
  fills about half the column and louder speech all of it; a lit dot swells a little, so the voice blooms), and what it said travels out to both ends, the columns
  dimmer toward the edges, so when you stop the middle settles to the resting line while the last of it fades out. Writing it down: a band
  of light sweeps from end to end and back. Pasted: the same box narrows to an accent check and how many words went in (or "Sent to Todo" when a dictation script took it), then it goes; a
  failure widens it to the message with a danger edge and dot. It shows 120 ms after the key goes down (the microphone opens at once), so
  a key that turns into another shortcut never flashes it. It never takes the keyboard. Before the matrix it was bare accent bars with no
  plate; an accent dot with a breathing halo, a glowing capsule and a blurred blobby line were tried and dropped.
- **Dictation settings:** the models are cards, one per model: a radio ring (dashed while not downloaded, the accent filled in for the one in
  use), the name with neutral chips (In use, Graphics card), what it is for, and its size and accuracy. Clicking a downloaded card uses it;
  a model not downloaded has its Download button out; everything else (Use, Download, Licence, Delete with a second press) is in the
  card's ⋯ menu, so nothing that removes or leaves is one stray click away. A download's progress is a thin accent line along the card. The key is a hotkey field like the others' (caps and Change, Reset to Ctrl+Win): clicking it listens through the keyboard hook, so one key held alone (Right Ctrl) or Win counts, and the person holds the keys and lets go; quiet buttons beside it offer Right Ctrl, Right Alt and F8.
- **Histories** (dictations, notes, past chats) are one component, `lib/History.svelte`: a title with an accent badge (left out inside the chat,
  which has its own), a round search field, days as headings, a tile for each thing, and a footer that counts them and asks before it
  deletes. The arrow keys move, Enter picks; what a row offers shows on the row the cursor is on.
- **Setting a timer:** a flip clock set by hand: scroll, drag or type over the minutes or the seconds (a leaf falls for each step), or press a quick
  length. Countdown, Focus and Pomodoro share it; a pomodoro's lengths are the settings', so its clock only shows them. The same clock, small, is
  the corner card while it runs, and it ends on DONE.
- **Dictation history:** each dictation is a tile (the text whole, then a chip with the program, the site in mono, how long it was spoken and when); Copy and Delete
  appear on the tile under the pointer. Clicking a tile or pressing Enter copies it (a click that ends a text selection does not), Delete removes.
  The bar finds the window by `dictation`.
- **Map window:** night (`#0e0f12`) whatever the look, so every hue reads the same. Each chunk is a solid dot with a thin dark rim,
  coloured by its folder or its file type: the eight categorical hues of the dark data palette in a fixed order (validated
  on the night for colour-blind separation and contrast), grey for a ninth group on, "other" and a folder no longer
  searched; the legend (bottom left, a group hides on a click) and the hover card name it, so colour never carries it
  alone. By age it is the upper part of viridis from the oldest file to the newest, placed by rank so a few old files do not
  flatten the rest, with the dates under the ramp. Named regions float over the map in the ink with a night halo, larger for
  a larger region, fading toward the far side; L or the Labels button hides them. Clicking a dot lights every piece of its
  file and joins them with a thin white line in reading order; a card at the top right names the file and opens it. Dots are opaque and
  depth-tested: a near dot covers a far one, so a dense region stays a crowd of dots, not a haze of light. The camera eases
  toward where input puts it (never jumps),
  turns slowly by itself after 4 s untouched in 3D, and draws no frames when nothing moves. 3D and 2D are one camera: 2D
  squeezes the third axis to nothing and looks straight down it, animated. A query lands as a white pulsing ring among its
  hits, which grow and light up while the rest dim. Reduced motion: no turning, no easing, no pulse.
- **Browser surfaces:** themed selection, caret and scrollbar; no focus ring on rows (selection is the focus).

## Rules

- Nothing animated may run while the panel is closed; nothing may delay the hotkey path (the opening rise starts once the panel
  is shown and focused, and the input takes keys at once).
- One accent colour in the interface, the person's, and only where the chrome would be. Emphasis by weight and
  brightness; the ring is the one other coloured thing.
- The ring is real shader output, never a CSS imitation (the static gradient behind it is only the no-WebGL fallback). It is masked to
  its rim, so it never shows through the glass.
- Nothing inside a card paints a band of the plate's colour to fade content (it shows as a stripe on glass): fade with a mask.
