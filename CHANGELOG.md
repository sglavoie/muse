# Changelog

All notable changes to muse are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.12.1] - 2026-12-28

### Fixed

- Pressing `Space` to start playback now skips missing files without playing
  an error sound for each one, even with shuffle on. If no tracks are
  available, muse keeps the queue intact and prompts you to check your music
  folders and rescan with `ctrl+r`.

## [0.12.0] - 2026-12-21

### Added

- Press `B` to queue the focused track's entire album or `T` to queue every
  track by its artist in your library. Both shortcuts work in Now Playing,
  where `:` now opens the command palette for these two actions. Your filter
  and selection stay in place. Press `u` once to undo the whole batch.

### Fixed

- Tests and TUI fixtures no longer launch mpv to play notification sounds.

## [0.11.0] - 2026-12-08

### Fixed

- Jumping back or forward within the same Library mode keeps your track
  selection, so Enter still queues every selected track.
- Auto-DJ remembers recent picks across restarts, even when you clear the
  queue before listening to them.
- Auto-DJ now honors the discovery target when every eligible track was
  recently played or picked. A 0% target could previously produce an entire
  batch of discovery tracks even with enough familiar tracks available.
- Restarting muse while a track that appears twice in the queue was playing
  no longer jumps back to its earlier copy. Playback used to resume at the
  first copy and replay every track queued after it, which with Auto-DJ meant
  hearing whole batches from earlier days again. muse now remembers which
  queue row was playing and resumes there.

## [0.10.0] - 2026-11-30

### Added

- `ctrl+e` opens Recent Messages from any view, and pressing it again closes
  it. The `! errors` status indicator now names this key, so you can read an
  error's full text after its banner fades instead of going through `:`.

### Fixed

- Auto-DJ no longer replays the same handful of tracks after a restart. It
  used to remember only the last 30 tracks, so a long session forgot what it
  played earlier, and the same top-ranked tracks came back on the next launch.
  It now avoids anything heard or picked in the past seven days, including
  before a restart. Equally good candidates are also drawn in random order,
  so a session seeded from the whole library no longer favours artists near
  the top of the alphabet. And when every familiar track was heard in the past
  week, as happens with a young play history, the DJ plays fresh discovery
  tracks instead of repeating them; the Preview tab says how many it held
  back. Recently heard tracks still fill in when nothing fresh matches.

## [0.9.0] - 2026-11-12

### Added

- Vim-style jump list: `ctrl+o` returns to the previous place you were —
  another view, a Browse or Library mode, or an opened artist, album,
  playlist, tag, mix or Insights drill-down, with the cursor where you left
  it — and `ctrl+i` moves forward again. Switching views, opening or leaving
  a collection, and the long motions `g`, `G` and `f` record a jump; plain
  cursor moves do not. Navigating somewhere new after going back discards
  the forward jumps, as in Vim. `ctrl+i` needs a terminal that reports it
  separately from `tab` (kitty, Ghostty, WezTerm, foot); elsewhere `tab`
  still switches to the next view.
- `t` now works on Browse collection rows: on an artist, an album, a genre or
  a genre's artist, the tag picker edits every track that row contains, and
  names the scope under its title (for example `Artist: Alice · 12 tracks`).
  A tag some of those tracks already carry shows as partial; Enter adds it to
  all of them, and Enter on a fully applied tag removes it from all of them.
  Undo restores the previous state in one step.

### Fixed

- Playback no longer stutters when the machine is busy. mpv kept only 0.2 s
  of audio queued, so whenever the system stalled every process for longer
  than that (half a second or more is common under heavy load), the audio
  device ran dry and the music skipped. mpv now queues a second of audio.
  At a gapless track change, the new title now shows about a second before
  the new song is heard. An `--audio-buffer` in `mpv_extra_flags` overrides
  the new default.
- The level meter's bars and loudness strip now move with the music instead
  of slightly ahead of it: readings wait for the audio they measured to be
  heard.

## [0.8.0] - 2026-11-09

### Added

- Settings › Display has an **Accent** picker. Enter opens a grid showing
  every accent at once — Blue, Teal, Green, Olive, Yellow, Sand, Orange,
  Brown, Red, Pink, Purple, Grey and White — and the interface repaints live
  as you move through it; Enter keeps the choice and Esc restores the
  previous one. Each accent has its own shade for the Dark and Light themes
  (White is near-black ink on Light). The grid's Custom cell takes a hex
  color, and `primary_color` in `config.toml` accepts the same names.

### Changed

- The status bar's level meter is now a ten-band spectrum analyzer, bass on
  the left and treble on the right, in place of three tiny bars (left
  channel, peak, right channel) that blurred into one block. Narrow windows
  show five bars. With the meter on, audio with more than two channels plays
  downmixed to stereo.
- The color palette gives every color one job. The primary color marks
  what is active: the playing track's row, ▶ marker, progress bar and
  spectrum, the active view, key hints and active playback modes. Focus and
  selection are neutral highlights. Favorites share one rose hue for tracks,
  artists and albums. Green, amber and red appear only for outcomes and
  notices. Title-bar view numbers no longer each have their own color.

## [0.7.1] - 2026-11-06

### Fixed

- 0.7.0 was tagged but never published: its release build stopped on a test
  that failed only on Linux. 0.7.1 ships everything listed under 0.7.0.

## [0.7.0] - 2026-11-05

### Added

- Album art. muse finds each album's cover the first time it is needed, from
  a `cover.jpg`-style image next to the music or the picture embedded in the
  file (via ExifTool, or ffmpeg when installed), and caches it under
  `~/Library/Caches/muse/artwork` on macOS or `$XDG_CACHE_HOME/muse/artwork`.
  Ghostty, kitty and muse.app show the real image through the Kitty graphics
  protocol; other terminals draw it with colored half blocks. Set
  `artwork = "kitty"`, `"blocks"` or `"off"` to choose.
- Now Playing (`I`) is a full-screen view: the cover beside the song, a wide
  progress bar, playback modes, listening history, the next three songs, and
  why Auto-DJ chose the song.
- The interface takes its accent color from the playing song's cover and
  eases into each new one (`artwork_accent = false` keeps `primary_color`).
- The space above the footer shows the focused song's cover, listening
  details and tags; a short Library list adds a one-line summary of the
  collection beneath it.
- Pause and resume fade the audio over about a tenth of a second instead of
  cutting it (`fade_on_pause = false` to turn off).
- A sleep timer (`:` → _Sleep timer…_) pauses playback after 15, 30, 45, 60
  or 90 minutes, at the end of this song, or at the end of the queue. The
  countdown shows in the status bar and Now Playing (`☾ 23m`) across views;
  when it runs out the volume fades over about fifteen seconds before the
  pause and is put back afterwards. Pressing play during the fade cancels it.
  The timer is not kept across restarts.
- The progress bar glides between position updates, a small level meter
  moves while music plays, the playing row fades in on a track change, and
  dialogs fade in as they open, and switching views eases the new panel in
  below the tab bar. `reduce_motion = true` turns these
  animations off.
- Settings → Display has Cover art, Cover tint, Pause fade, Animations and
  Track card.
- When the song changes on its own or with `n`/`p`, a small card with its
  cover, title and artist appears over the current view for a few seconds,
  away from the focused row and the footer; any key dismisses it
  (`track_change_card = false` to turn off).
- In Now Playing the new cover fades in over the old one when the song
  changes, in block mode; Kitty covers swap at once.
- Now Playing's up-next list wraps around to the start of the queue under
  Repeat all when shuffle is off.
- The status bar's level meter follows the music: mpv measures each channel's
  level with a light audio filter, and the three bars rise and fall with the
  left channel, the loudest peak and the right channel. Silence leaves them
  flat and pausing brings them to rest. Now Playing draws a loudness strip of
  the last few seconds right above the progress bar, in the accent color;
  it is the first thing to go on a short screen. When mpv cannot measure, the
  meter keeps its animation. `level_meter = "off"` (or **Level meter** in
  Settings → Display) leaves the audio alone.
- Browse → Albums shows a grid of album covers, each with its title and
  artist underneath. `h`/`j`/`k`/`l` and the arrow keys move between covers,
  and Enter, favorites, enqueueing and `/` filtering work on the focused
  cover as they do on a list row. Press `c` (or "Toggle album cover grid" in
  the command palette) to switch back to the list; muse remembers the choice.
  Covers load as they come into view, and small or short windows, or
  `artwork = "off"`, keep the list.
- A first-run screen greets you before muse has any music: the muse name,
  what it is, and how to begin. When your system's music folder exists and is
  not configured, Enter adds it, saves the config and starts scanning;
  `ctrl+,` chooses other folders.
- The first scan into an empty library shows its progress in the Library:
  tracks found so far, the folder being read, and covers of the newest albums
  as they turn up. It ends on your Library with "Found N tracks across M
  albums".
- Now Playing shows synced lyrics from an `.lrc` file beside the song, or
  from the lyrics stored in its tags, read in the background the first time
  the view opens for it. The line being sung is bold in the accent color,
  lines already sung are dimmed, and the window eases along with the song,
  or jumps with animations off and after a seek. Lyrics without timings show
  as text that `j`/`k` scroll. `L` in Now Playing shows or hides them and
  remembers the choice (`lyrics = false`, or **Lyrics** in Settings →
  Display); songs without lyrics show no trace of them.
- Covers load ahead of time: once the screen rests, muse looks up the covers
  of the albums just above and below the focused row (Library and Queue) and
  of the next two queued songs, two at a time, so the focused-song card, the
  track card and Now Playing show them without a wait.
- Seeking with the arrow keys previews the target: the progress bar and the
  time in the status bar and Now Playing jump to it at once, marked with an
  arrow (`→ 2:41`), and muse seeks once the keys go quiet for a moment or
  another key is pressed. Holding `←`/`→` speeds up from 5 seconds a
  step to 10 after a second and 30 after two and a half, and the bar no
  longer jumps back while mpv finishes a seek.
- Year in review: a full-screen recap of your listening ("Your year in
  muse"), opened with `Y` in Insights or "Show year in review" in the command
  palette. One card per page: listening time and plays against the year
  before, top artists with their album covers, top tracks, the album of the
  year, the hours and weekdays you listen most, your longest streak, your
  biggest discovery, the song you played most in one day, your genre mix, and
  a summary that fits on one screen. Space or `→` turns the page, `←` goes
  back, `[`/`]` switch between years with plays and the last 12 months
  ("Show last 12 months recap" opens there), and `S` saves the period's top
  50 tracks as a playlist. Cover pages take their tint from the cover, and
  pages ease in with their numbers counting up unless `reduce_motion` is on.

### Changed

- When nothing was played in the chosen window, Insights folds the listening
  panels into one line ("Nothing played in this window yet") instead of a
  column of empty ones, and keeps Coverage, its lists and Data Health
  findings.
- Stop after this song (`ctrl+n`) now leaves the next song loaded and paused
  at its start instead of ending the queue, so play carries straight on. With
  gapless playback on, arming it withdraws the song mpv had preloaded, so
  none of it plays; skipping to another song clears it; and it works under
  Repeat one and Repeat all. Now Playing shows **Stops after this song**
  while it is armed.
- Now Playing takes the whole screen: the status bar steps aside and its
  notices show in place of the key hint. The cover and text are centered, on
  a background darkened from the cover's accent color.
- Now Playing shows the title on one bold line in the accent color; a title
  too long for it scrolls slowly, or is shortened with animations off.
- Now Playing's up-next rows read title first, with the artist dimmed after
  it and shortened first.
- The title bar marks the active view with a filled tab instead of brackets,
  and numbers each view in its own color.
- Track lists set titles, artists and albums apart: artists take a tint of
  the accent color and albums a quieter tone, so rows scan title-first.
- Insights shows the numbers alone, without bars, when every bar in a section
  would be completely full or empty.

## [0.6.0] - 2026-10-31

### Added

- Media keys, headset buttons and the system's Now Playing controls drive
  muse. On Linux muse registers as an MPRIS player, so desktop media widgets
  and `playerctl` show the playing track and can play, pause, skip and seek.
  On macOS muse.app shows the track in Control Center's Now Playing and takes
  the keyboard's media keys and AirPods controls. Set `media_controls = false`
  to turn this off.
- Release archives and muse.app include the license notices of every
  third-party component muse ships (`THIRD_PARTY_NOTICES.txt`, plus
  `THIRD_PARTY_NOTICES-macos.txt` for muse.app).

## [0.5.0] - 2026-10-27

### Changed

- The Homebrew cask is now `sglavoie/tap/muse-player`: Homebrew's own,
  unrelated `muse` cask made `brew upgrade` skip muse with "it is disabled
  because it requires a signed download URL". On macOS the cask links the
  notarized `muse` inside muse.app instead of a second, unsigned copy. To
  switch, run `brew uninstall --cask sglavoie/tap/muse`, then
  `brew install --cask sglavoie/tap/muse-player`.

## [0.4.0] - 2026-10-26

### Added

- The Homebrew cask installs muse.app into `/Applications` on macOS, signed
  with a Developer ID and notarized, so Finder, Spotlight and app launchers
  find it. The macOS archive now holds one universal `muse` and muse.app.

## [0.3.1] - 2026-10-26

### Changed

- muse.app quits when muse exits cleanly (`ctrl+c`) instead of hiding its
  window. Preferences > "When muse exits" still offers the old behavior.

## [0.3.0] - 2026-10-26

### Changed

- Library scans run one ExifTool process per CPU core instead of one at a
  time, so scanning a large library is much faster on multi-core machines.
- Startup checks mpv and the metadata backend at the same time, and remembers
  a working ExifTool or ffprobe, so launching muse and opening track info no
  longer re-run the same probes.
- Sorting and searching stay responsive in large libraries: sort keys are
  computed once per track, and searches spread across CPU cores, with the
  same results and order as before.

## [0.2.0] - 2026-10-24

### Added

- Homebrew install on macOS and Linux with
  `brew install --cask sglavoie/tap/muse`, which also installs mpv and
  ExifTool. Tagged releases attach prebuilt macOS and Linux archives with
  checksums.

### Changed

- Playlist and tag name editors label their purpose, show save/cancel hints,
  and keep the cursor visible in long Unicode drafts.
- Track tables preserve title and artist width as windows grow, introducing
  secondary columns only when useful widths fit. Focused-song details use spare
  rows in short windows as well as tall ones.
- Library Help opens with enqueue, playback, filtering, selection, and undo.
- `just review-ui` exports a checked visual gallery, including a dense fixture
  with 240 tracks, scrolling collections, playback, selections, and notifications.

- Auto-DJ keeps warnings and unapplied changes visible in compact windows, marks
  edited controls, explains Discovery and anchoring, and labels empty exclusions
  as none. Tune shows its visible settings range when scrolling.
- The command palette opens with up to eight suggested actions grouped by task;
  typing searches every command, including unavailable and removal actions.
- Metadata editing shows long focused drafts in spare rows, states that audio
  files stay unchanged, and accepts ctrl+s alongside Enter to save.
- Library, Queue, Browse, Playlists, Favorites, and Tags show visible record ranges
  when scrolling, including accurate counts around bucket headings and dividers.

- Broad command searches favor navigation and inspection; explicit action names
  retain their search ranking.
- Track Info opens stored metadata immediately, enriches it with file details,
  and remains useful when inspection fails. Late results cannot reopen a closed
  panel or replace a newer inspection.
- Long metadata inputs show hidden-text indicators, and focused-song details
  wrap into up to four spare rows without displacing the track table.
- Insights charts share columns within each section and cap bar lengths.
- Settings and Auto-DJ share stable frames and pinned footers across tabs.
  Informational dialogs and metadata editors use a consistent top anchor.
- Help, the playback legend, and mode notifications use the status bar's readable
  names. Tab hints consistently spell `shift+tab`.

- Informational overlays retain playback controls while open. Now Playing
  reflects pause and stop immediately; text editors retain their input keys.
- Command palettes use a compact layout at every size, keep Help and Quit in
  the footer and search, and only advertise shortcuts valid in the current view.
- Focused-song details are labeled separately from playback, whose title takes
  visual priority over mode and source labels.
- Album breadcrumbs and favorite-album headings retain the concise,
  disambiguated labels shown in their parent lists.
- Insights Coverage leads with unheard tracks and duration, with shorter,
  neutral headings and no projected library completion date.
- Exiting and reopening muse restores the current browsing location, including
  nested collections, filters, sort, focus, and viewport. Deleted targets fall
  back safely; user input cancels pending restoration without changing playback.

### Security

- Update golang.org/x/text to v0.39.0 to address GO-2026-5970 in Unicode
  normalization, and add a reachable-vulnerability check to CI.

### Added

- Open-source contribution templates, security reporting guidance, dependency
  update automation, and a public-launch checklist.
- `just readme-demo` to generate a sharp, captioned animated SVG from the real
  TUI with fixture data, including reduced-motion support.
- `just mac-demo` to drive and record the desktop app using generated music
  and a disposable library, with text checks for each captured scene.

### Changed

- Mixes uses the same Enter, x/X, and visual selection controls as other track
  lists. Enqueue, play-next, and replace honor hidden selections; dismissal moves
  to d/D, with D restoring the last successful dismissal even after focus moves.
  Help and compact footers describe the new controls.
- Empty-query command palettes put ordinary listening actions first and removal
  actions later, retaining usage ranking within each group and explicit search.
- Auto-DJ preview shortages report actual substitutions and undersized batches;
  single-track summaries use the singular. Visible mode and Insights labels use
  consistent names, with older terminology retained as palette search aliases.
- Empty Library cards, footers, and idle status share recovery guidance for
  unconfigured folders, scanning, empty folders, and scan errors. Scan progress
  remains visible when the queue is empty.
- Filtering avoids per-candidate heap escapes, repeated result-slice growth, and
  individual highlight allocations. Per-keystroke benchmarks cover broad,
  field-specific, and no-match queries alongside complete typing sequences.

- Replace queue commits removal and insertion atomically before changing playback.
  Failed saves preserve the queue and selection; undo restores the previous queue
  with its original identities and provenance, and attempts to resume playback.
- Play next and Replace queue honor selected tracks across track lists, including
  hidden selections and duplicate playlist entries. Palette labels describe their
  scope. Insights and Mixes expose the same queue actions as other track lists.
- Settings and Auto-DJ use spare rows for complete keyboard hints and identify tab
  navigation in their headers. Settings explains focused values and when they apply.
- Auto-DJ Preview leads with proposed tracks, pins the batch summary and discovery
  balance while scrolling, and shows the visible line range.
- Data Health shows repair actions and affected counts instead of bars, with
  advisory findings marked for review and a contextual footer.

- Library enqueue, play-next, and replace actions preserve the filter and focus.
- Enter enqueues selected tracks across Library, Browse, Playlists, Favorites,
  Tags, and Insights, including hidden selections and duplicate playlist entries.
  The palette uses the same scope and footers show the selected count.
- Compact footers prioritize Queue removal, clearing selections, and Library's
  command palette over generic navigation reminders.
- Track rows distinguish focus, selection, and playback simultaneously, including
  without color: `▎` focused, `●` selected, `◉` both, with playback beside them.
- Settings marks changed fields and tabs and counts unsaved changes; restoring
  opening values removes the markers.
- Playlists, Favorites, Tags, and Mixes show collection headings and counts.

- Compact command palettes show six commands at the minimum size, prioritize
  enabled commands for the current view, and retain focus across resize. Help
  and Quit remain searchable and have compact footer shortcuts.
- Compact view footers preserve primary, back, information, and filter actions.
  Mixes no longer advertises filtering before a mix is opened. Focused tracks
  show fuller identity in spare space above the footer in taller windows.
- Smart-playlist tag rules use stable identities, with automatic migration of
  existing rules. Renames and merges preserve references; deleted dependencies
  report how to repair the rule or undo deletion instead of changing its scope.
- Large-library filtering reuses normalized text across keystrokes. Ordinary
  track tables materialize only visible rows, and sorting avoids allocating
  lowercase strings for every comparison.
- CI exercises real mpv playback continuity in a dedicated job. `just
  test-playback` runs it locally; `just bench-ui` measures typing, rendering,
  and sorting with 10,000 and 100,000 tracks.

- Collection drill-downs restore the parent's filter, sort, focused item, and
  scroll position on return, including after resizing or a library refresh.
- All eight numbered navigation shortcuts remain visible at supported widths;
  filter badges occupy the divider without moving tabs.
- Playback modes use readable active-state labels with compact text variants.
- Errors outrank routine confirmations and retain an unread history indicator.
  Long banners leave room for playback; Recent Messages wraps at word boundaries.
- Track tables put Title before Artist with consistent spacing and width
  priorities. Collection counts explicitly label tracks, artists, and albums.


- Settings and Auto-DJ keep commit and exit hints visible in compact windows,
  dropping secondary hints as whole pairs. All Settings tabs and long directory
  lists scroll to keep the focused row and footer visible.
- Settings accepts Tab/Shift+Tab alongside the existing bracket shortcuts;
  inline text editors retain ownership of their keys.
- Browse, Favorites, and Tags footers distinguish opening collections from
  enqueueing tracks, and identify focused-only enqueue actions during selection.
- Collection lists, pickers, and Insights use the same textual focus marker.
- Insights uses a compact panel selector at ordinary terminal heights, retains
  the full briefing in tall windows, and keeps section headings with their rows.
- Album lists omit unnecessary folder paths and use the shortest distinguishing
  folder suffix for same-title releases. Full paths remain in drill-down details
  and searchable labels; release identity and favorites are unchanged.

- Compact track tables prioritize Title and Artist, hiding secondary columns
  and shortening History timestamps before truncating song identities.
- Command palette searches show only matching commands, including Help and
  Quit. Short windows use less padding; result position and Page Up/Down
  navigation make longer result lists easier to explore.
- Empty views show relevant recovery actions. View-specific help leads with
  the current view's controls, and Library advertises the command palette.
- Undo retains the latest reversible action after its notification fades.
  Failed restores remain retryable; tombstone cleanup follows action ownership
  instead of a timer. Undo remains local to the running session.
- The README is a shorter introduction with linked setup, usage, and
  architecture guides. Every committed TUI scenario now gates CI, including
  supported-size resize stress.

### Fixed

- Track and disc numbers are read from FLAC, Ogg, Opus, and M4A files scanned
  with exiftool, including "3 of 12" style values.
- A music directory that is itself a symlink is scanned and watched instead of
  appearing empty and marking its tracks missing.
- Moving or trashing a folder while muse runs removes its tracks right away
  instead of at the next launch.
- Metadata imports keep rows whose empty album artist lost its trailing tab to
  whitespace stripping in chat clients or editors.
- Smart-playlist text rules ignore case for accented and non-Latin letters, so
  "artist contains björk" matches "BJÖRK".
- Excluded folder names only match folders inside a music directory, so
  excluding "Music" no longer hides a library at ~/Music. Excluded full paths
  ignore case on macOS.
- Opening a regular playlist after a failed or superseded smart-playlist load
  no longer treats it as smart, so delete, reorder, and `r` work normally.
- Library search highlighting measures emoji sequences and flags as single
  characters, keeping rows aligned and never splitting them when truncated.
- Deleting the last tag-filtered Library row on disk keeps the cursor on a
  visible row.
- Pressing Enter twice on a Favorites category no longer resets the opened list
  or makes Esc return to the wrong category.
- Favorites help and footer describe `F` as choosing a favorite target on track
  rows; Help's footer consistently reads `? all/view`.
- Insights session rows, Favorites range labels, and Help descriptions measure
  symbols such as `·` and `–` by display width, so rows fill and wrap correctly.
- Pressing `f` explains why the cursor did not move when nothing is loaded or
  the playing track is hidden by the queue filter.
- A muse quitting while another starts no longer deletes the new session's
  `--control` or mpv socket.
- The `--control` socket is never briefly reachable by other users while it
  is created.
- A host request sent while muse is busy now gets "muse did not answer in time"
  instead of hanging.

- Smart-playlist save failures preserve the draft and allow retry. Pending saves
  cannot be submitted twice; a successful write followed by a failed list refresh
  is reported separately.
- Smart-rule numeric values and playlist limits are validated in the editor;
  invalid input remains editable instead of silently becoming a different value.

- Playlist and tag undo failures appear in Recent Messages, retain the original
  retry window, and leave visible state unchanged. Bulk playlist restoration and
  tag-assignment restoration are atomic.

- Manual rescans surface track, genre, and missing-track persistence failures
  in Recent Messages and report success only after those writes finish.
  Canceling a scan prevents a new rescan until its remaining batches drain.

- Open playlist footers advertise enqueue/back actions and distinguish the
  focused track from selected rows.

- Library settings retain invalid directory input and explain missing paths,
  files, and duplicate roots (including symlink aliases), allowing correction.
- Saving unrelated settings preserves the configured startup volume instead
  of replacing it with the current playback volume.
- Browse, Favorites, and Tags track lists interpret the same artist, title,
  album, and genre filter prefixes as Library, including recalled queries.
  Their filter editors also show the interpreted fields.

- Queue summaries count separate album releases using Album Artist or folder,
  matching Browse instead of combining releases with the same title.

- The metadata palette command supports the same targets as `M`, including
  Browse artist/album renaming and Data Health findings, and describes its target.
- Queue's empty filter hint now includes the supported `g:` genre prefix.

- Typing `/` in an active view filter inserts a slash instead of committing
  the query, allowing names such as `AC/DC` to be entered normally.

- Saving unchanged single-track metadata preserves the previous undo action.
  Metadata edits preserve fractional durations unless the duration is edited;
  editor undo also restores the precise original duration.
- Undoing a queue removal or clear reports database failures without changing
  the visible queue or playback, and permits retry within the original undo
  window. Bulk removal undo restores all rows in one transaction.

### Added

- Settings and smart-playlist drafts ask before discarding edits, including
  individual smart-rule drafts. Restoring opening values removes the prompt.
- Smart rules offer duration entry in seconds, `m:ss`, or `h:mm:ss`, a Yes/No
  favorite selector, and searchable tag selection for equals/not-equals rules.

- Edited metadata forms and Auto-DJ drafts offer Keep editing / Discard changes
  when closed with Esc; unchanged forms still close immediately.
- Track filters accept `aa:` / `albumartist:` across views, including combined
  queries and accent-insensitive matching.

- Manual rescan summaries include added and missing track counts, treating
  unchanged-content moves as the same track.
- Metadata duration accepts plain seconds as well as `m:ss` and `h:mm:ss`,
  with a format hint while editing. Album Artist sits beside Artist in both
  display and keyboard order, and the original filename appears when space allows.

- Help retains navigation/search/close hints and scroll position while scrolling.
- A Clear selection palette command includes selected and hidden row counts.
- Track filters match filenames across views and ignore Latin accents while
  preserving the original spelling and highlight positions.
- Album Artist can be edited singly, in bulk, or through metadata TSV import,
  with undo and persistence across rescans. Older exports leave it unchanged.

- Palette copy and reveal commands identify the focused song or file path.
- Palette search accepts “errors” for Recent Messages, “restart song” for
  seeking to the start, and “locate file” for revealing the focused track.

- Open playlists accept the same artist, title, album, and genre filter prefixes
  as Library and Queue, including smart playlists and live metadata corrections.
- Favorites retains selections through filtering and sorting, shows hidden
  selection counts, and includes hidden selections in bulk actions.
- Filter-history save failures appear in Recent Messages once per failure period;
  query recall continues in memory and persistence retries on changed history.

- A **Seek to time…** palette command accepts seconds, `m:ss`, or `h:mm:ss`
  for the loaded track. It preserves pause, validates known duration bounds,
  and refuses a target whose track changed while the prompt was open.
- Open playlists show total and selected duration, counting repeated entries
  and preserving selections hidden by filters; unknown durations use `+`.
- Playlist commands identify their targets and only offer rename and smart-rule
  editing at the appropriate list level. **Refresh smart playlist** is a
  separate command for an open smart playlist.
- Narrow playback status bars preserve room for the title and playback clock
  when artist, album, or playlist names are long.
- Help search accepts literal `/` while typing, matching other text filters.

- Library selection headers show how many selected tracks are hidden from the
  current list, including text and tag filters, while retaining the full selection.

- Queue filters support `g:` / `genre:`, including restored queues and live
  metadata changes, while preserving duplicate rows and playback order.
- Single-track metadata forms support `ctrl+r` to reset the focused field to
  its opening value, leaving other edits intact.

- The playlist destination picker supports searching playlist names, page and
  first/last navigation, and scrolling within the terminal height. Search keeps
  Play Queue and New playlist available, and Esc clears it before dismissing.

- “Browse now-playing…” opens library destinations for the playing or paused
  song, independently of the focused row.
- Sort preferences survive restarts, separately for Library modes and list
  levels, with failures to save reported in Recent Messages.
- The welcome screen opens Library settings with `ctrl+,` for directory setup.
- Single-track metadata edits show changed-field markers; single and bulk
  forms show a count that updates as fields are edited or restored.
- Field-aware filter editors show a compact interpretation alongside their
  key hints when space permits, without changing matching behavior.

- View switching preserves each view's sort order and focus; the existing
  “Sort by default order” palette command resets the current view.
- Queue summaries update while open and mark unknown total durations with `+`.
- Bulk metadata editing supports explicit field clearing with `ctrl+d` and
  restoring the field to unchanged with `ctrl+r`, with a clear preview and undo.
- “Copy now-playing info” copies the playing or paused song independently of
  the focused row; track-copy commands handle missing artist/title values.

- Help search matches section headings and includes all controls in a matching section.
- Seek and volume palette commands show their configured step sizes.
- Successful library scans replace progress with a completion count retained in
  Recent Messages; canceled and incomplete scans retain their distinct feedback.

- Bulk metadata fields distinguish mixed values from empty values with a muted
  “Multiple values — unchanged” placeholder.
- Command-palette search accepts synonyms such as “refresh library”, “EQ”, and
  “tune radio”, with displayed-name matches ranked first.
- Metadata export commands show the unique exportable track count and selection
  scope; the palette can reveal the previous export backup.
- Direct “Sort by” palette commands offer the current view's supported fields
  and identify the selected field and direction.
- Up/Down in view filters recalls the last 20 distinct committed queries across
  views, including after restart, and restores unfinished input.
- Recent Messages shows scroll position and copies its full snapshot with `y`.

- Focused command-palette toggles show their current setting in the existing
  detail line, including the resolved Light/Dark theme and repeat mode.
- Single-track enqueue confirmations distinguish “Queued next” from
  “Added to queue” while retaining the undo hint.

- Disabled command-palette entries explain how to make the selected action
  available, without increasing the dialog height.
- Library and Queue no-match states show separate recovery keys for text and
  tag filters. Empty active tag filters stay empty, including sorted and
  History library views, until cleared.
- File-manager launch and exit errors appear as notifications and in recent
  messages, with the affected path. Linux uses “Open containing folder” in
  the palette instead of “Reveal in Finder”.

- A **Show recent messages** palette command retains the last 50 action results
  and errors for the current session, with wrapping and scrolling.
- Remaining queue duration in the Queue header, using scheduled playback rows
  for shuffle and sequential insertions; unknown durations are marked with `+`.
- Metadata re-exports preserve the previous file as `metadata-export.tsv.bak`.
  If the backup fails, the working export is left untouched.

- muse.app, a standalone macOS app for muse: `just mac-install` builds a
  Release app bundling a muse stamped with its version and build time, signs
  it inside out (an Apple Development identity by default, so privacy grants
  survive reinstalls; `MUSE_CODESIGN_IDENTITY=-` for ad-hoc; Developer ID plus
  `MUSE_NOTARY_PROFILE` to notarize) and installs it to `/Applications`. It
  has its own note icon and menu-bar template icon, asks for access to music
  libraries in Documents, Desktop, Downloads, on external drives and network
  shares, and is documented in `macos/README.md` and the README's "macOS app"
  section.

- A `macos/` skeleton for a standalone muse.app ported from tt: pinned
  GhosttyKit build (`just mac-ghosttykit`), an XcodeGen project, `just mac-app`
  and `just mac-test`. The app runs `muse` from the login shell's PATH in an
  embedded Ghostty terminal with full kitty keyboard support; an optional
  `~/.config/muse-app/ghostty.conf` layers over Ghostty's defaults.

- muse.app finds muse through a `museBinaryPath` override, its bundled copy,
  the `go install` location (preferred when built later than the bundled copy)
  or the login shell's PATH, and forwards the shell's PATH, XDG directories
  and locale so a Finder launch finds mpv and the same database. Closing the
  window hides it while music keeps playing; Quit drains muse so the last
  listen is recorded, and kills its process group (mpv included) if it is
  still running after 12 s. A muse already running in a terminal is named,
  with its PID, under a Relaunch banner.

- muse.app has a menu-bar item (left click shows or hides muse; right click
  opens Show/Relaunch/Preferences/Launch at Login/Quit), a global
  `ctrl+opt+cmd+m` shortcut that needs no Accessibility permission, and a
  Preferences window (⌘,): the shortcut recorder with conflict warnings, Dock
  and menu bar or menu bar only (switched live), Launch at Login, default
  zoom, track-change notifications on/off, the on-exit behavior, the muse
  binary override, environment overrides, and the app's `ghostty.conf`.

- muse.app talks to muse over `--control`: its menu-bar menu shows the
  current track (`Title — Artist`, album) and Play/Pause, Next and Previous,
  the menu-bar tooltip names the track, and each track change posts one
  native notification (clicking it shows muse) unless muse's window is in
  front. muse's `notify_on_track_change` still decides whether to notify; the
  app's toggle can only silence it. Relaunching muse reconnects the controls
  without restarting the app.

- `muse --control PATH` serves a JSON control socket for a host app: playback
  requests, `state` events on each track or pause change, and track-change
  banners as `notify` events instead of through alerter. Hosted sessions also
  set the window title to the playing track. See "Hosting muse" in the README.

- muse paints the terminal background with its theme once it knows the
  terminal's own background, and restores it on quit.

- A hidden `muse build-info` prints `version=`, `revision=` and `time=` for
  launchers that need to compare builds; `just release` now stamps the build
  time.

- muse exits with status 3 when another instance is already running, so a
  launcher can tell that apart from any other failure. The message is
  unchanged.

- A **Toggle theme** command in the command palette switches Dark and Light,
  saving the choice while preserving the custom primary color.

- Selectable Light and Dark themes in Display settings, with automatic terminal
  detection, a customizable primary color, live preview, and saved preferences.
  Both palettes now paint the full app canvas, improve text contrast, and derive
  focus and selection highlights from the primary color.

- A steerable Auto-DJ. Radio mode is now a session you can tune while it plays,
  through a panel on `ctrl+a`:
  - **Tune** — a preset (Familiar 20%, Balanced 40%, Explore 80%, Custom for
    anything in between), the discovery target in ten-point steps, an anchor
    mode (`Anchor` keeps scoring against the track the session started from,
    `Follow` re-anchors on every track change), and include/exclude filters on
    tags, genres, and artists. Applying to a running session rebuilds the queue
    ahead of the track you are listening to without interrupting it.
  - **Preview** — the batch the current draft would add, the reason each track
    was picked, what was ruled out, and any shortage ("only 1 of 3 familiar
    tracks were available; discovery tracks filled the rest"). Read-only:
    looking at a draft changes nothing that is playing or queued.
  - **Recipes** — named settings, saved and reloaded from the database. A recipe
    stores settings only, never a queue or a seed: saving one changes nothing
    that is playing, and loading one edits the draft, which you then start. A
    recipe whose filters name a tag that has since been deleted is reported as
    unusable rather than silently widened.
- Auto-DJ rows are now marked as the DJ's own in the database. A re-tune
  replaces only the rows the DJ added: tracks you queued yourself are left
  alone, and so is the one playing. A session also survives a restart — muse
  restores the settings, the seed, and the discovery balance, and keeps filling
  from where it left off. Ownership is recorded when a row is written and is
  never inferred from its source label, so queue rows left over from an earlier
  version's radio mode are treated as manual entries after the upgrade: a
  re-tune plays around them instead of discarding them.
- `Start Auto-DJ from selection…` in the command palette, seeding a session from
  whatever the active view has selected, alongside the existing `A` starts from
  a mix or an Insights row.
- Eight more audio formats in the library scanner: `.ac3`, `.au`, `.caf`,
  `.dts`, `.m4r`, `.mp4`, `.snd`, and `.w64`. Note that `.mp4` files are indexed
  and played as audio only; exclude them with `excluded_paths` if your music
  directory also holds video.
- ffprobe as a full metadata backend. muse picks a backend at startup —
  ExifTool when it is installed and working, ffprobe otherwise — so a machine
  with FFmpeg but no Perl can run muse. `muse check` prints which backend a
  scan would use, and the fallback is reported as a warning rather than a
  fatal error.
- The track-info overlay (`i`) reads through the active backend too, so it
  shows the raw tags ffprobe returns when ffprobe is the one scanning. On that
  backend it fills in rows ExifTool leaves blank for several containers —
  album artist, bitrate, channels, and sample rate — and reports disc numbers
  and Ogg/Opus durations that ExifTool does not return at all.
- A welcome overlay with setup instructions when no usable music directory is
  configured, so a first run on a machine without `~/Music` lands in a working
  (if empty) UI instead of an error.
- Panic diagnostics for background work. A panic in a background goroutine is
  now recovered and logged with its stack instead of killing the process, and
  a panic inside the TUI leaves a record in the log file rather than only on
  a terminal that has already been restored.
- Startup now reaps an mpv left running by a previous crash. Removing the
  stale IPC socket was never enough on its own: mpv runs with `--idle=yes` and
  survives its parent, so the orphan kept holding an audio device — and kept
  playing — invisibly.

### Changed

- Clearing a text filter preserves the focused row, including duplicate queue
  entries, or restores the pre-search position when there are no matches.
- Empty Recently Added and History views explain their own state and offer
  relevant next actions.
- Queue summaries use the same remaining-time calculation as the Queue header.

- `just fmt`, `just fmt-check` and CI's formatting check skip gitignored Go
  files, so Go sources Zig fetches into `macos/.cache` never fail them.

- SIGHUP now shuts muse down cleanly, as SIGINT and SIGTERM do: closing the
  terminal saves the in-flight listen and flushes the database instead of
  killing muse outright, and mpv is no longer relaunched while muse exits.
- The command palette and Settings hold still. The palette keeps the width of
  the full command list instead of shrinking around whatever the filter leaves,
  and both overlays are anchored to the top of the screen rather than centered,
  so typing a query or switching tabs changes only how far down the box reaches.
- Radio refills are planned off the update loop. Picking the next batch used to
  score the library inline, which froze the interface on a large collection for
  as long as it took — including the keypress that turns radio off. Planning now
  runs as a background command whose result is checked against the state it was
  planned from and discarded if anything moved, so a refill can no longer publish
  a stale batch or delay a gesture.
- ExifTool is no longer a hard startup requirement; it is the recommended
  backend because it scans a batch in one process (about 2.4x faster than
  ffprobe on a real library), but either tool is sufficient. Startup fails
  only when neither is available. A broken ExifTool install — present on
  `PATH` but failing `exiftool -ver`, typically a missing Perl module — is
  treated the same as an absent one and falls back to ffprobe.
- A missing, unreadable, or empty music directory is no longer fatal. muse
  starts, surfaces the problem as a warning with the configuration hint, and
  keeps the remaining directories in the scan.
- The macOS notification group identifier is now `muse.now-playing`.
- `muse volume-up` / `volume-down` help and the README describe the step as
  `volume_increment` (default 5%) rather than a fixed 5%.
- `config.example.toml` and the first-run config document the `eq_bands` range
  and band frequencies, the valid `eq_preset` keys, and the
  `stereo_wide_amount` range.
- Track lists are headed by what is open — "Mixes — <mix>", "Insights —
  <drill>", "Playlists — <playlist>" — matching Tags, instead of "Library" or
  "Tracks".
- Footer and help labels agree with what the keys do: Playlists and Tags both
  read `c create · r rename`, the selection footer says `a remove` where `a`
  removes (Playlists, Favorites), every Settings tab words and orders its hints
  the same way, and the Equalizer reads `s save preset`, which tells it apart
  from `ctrl+s`. Playlist create and rename inputs show the same `+ ` and `r `
  prompts as Tags.
- Mixes and Insights no longer bind `v` and `a`, which did nothing there.
- Dropped two redundant database indexes (migration 026), slightly reducing
  write work when refreshing recommendations and editing playlists.
- CI runs again on pull requests and pushes to `main`: a Linux build, vet,
  format and `go mod tidy` check, race-enabled tests, and the pinned
  golangci-lint.
- `just clean` also removes `coverage.out` and `coverage.html`.

### Fixed

- Esc clears a committed text filter before navigating back in Browse,
  Favorites, Tags, Mixes, and Insights, matching Library and Queue. The palette's
  Clear view filter command works wherever a committed filter is present, and
  Mixes shows the filtered badge too.
- Pausing playback keeps the queue position visible in the status bar.
- The persistent file-watcher warning names `ctrl+r` as the rescan shortcut.
- An open mix's footer advertises `e` to enqueue a track; help now correctly
  describes Enter as opening a mix.

- On-screen hints now name keys that do what they say. The empty Library card
  offers `ctrl+r` rescan instead of `s` (Stop) and a nonexistent import; the
  empty Playlists card offers `c` new instead of `n` (Next) and a nonexistent
  M3U import; the empty Favorites card says `F`, not `f`; and the file-watcher
  warning points at `ctrl+r` rather than `Shift+R` (reset position). The Mixes
  help no longer describes `x` as bulk selection — there it dismisses a
  track from future mixes — and footers no longer offer `/ filter`
  in Playlists, `enter filter-by` in Tags, or `F choose fav` in Favorites.

- Desktop notifications no longer leave a zombie process behind on every track
  change for the rest of the session.

- Notification sounds are written to a private per-user cache directory instead
  of a shared, predictable `/tmp/muse-sounds`.

- Items deleted just before quitting no longer linger: startup purges rows a
  previous run soft-deleted, so re-creating a tag with a deleted tag's name no
  longer fails with a raw "UNIQUE constraint failed", and deleted Auto-DJ
  recipes no longer accumulate forever.

- `muse check` reports a missing mpv and a missing metadata backend in the same
  run instead of stopping at mpv.

- Dropping a large folder into the library while muse runs no longer sends
  every file to a single ExifTool invocation; the watcher batches like a full
  scan does.

- Rescans no longer slow down with queue size: the per-track queue update now
  uses an index on `queue.track_hash`.

- Theme canvas colors now survive nested text-style resets in settings and
  primary views, preventing dark terminal backgrounds from leaking into Light.

- A music directory that has been unmounted, renamed, or deleted no longer
  causes every track under it to be marked missing. The scan skips the
  unreachable root and reports no deletions for it instead of treating an
  unwalked tree as an empty one. That suppression is scoped to the skipped
  directory: files deleted from the music directories that were read are still
  reconciled in the same scan, so one unmounted drive no longer freezes
  missing-file detection for the rest of the library.
- Metadata-backend detection can no longer hang startup or `muse check`: both
  version probes now carry their own deadline, so an ExifTool or ffprobe that
  resolves on `PATH` but never returns is treated as unusable instead of
  blocking on a blank terminal. The deadline is ten seconds per probe rather
  than a tight bound, because a cold or heavily loaded machine can take seconds
  just to start a process — a working ExifTool being rejected for answering
  slowly is worse than a slower startup, since it silently downgrades the
  backend or reports that none is installed. The prerequisite check now sizes
  its own budget from that deadline, so a slow ExifTool can no longer eat the
  time reserved for probing the ffprobe fallback.
- A broken ffprobe is no longer accepted as the metadata backend. ffprobe used
  to qualify on `PATH` presence alone, so an installation that could not
  actually execute — missing shared libraries, a stale symlink into an
  uninstalled FFmpeg — became the backend and scanned every track into
  filename-derived placeholder metadata with no error reported anywhere.
- A recovered panic in a background worker no longer passes for a successful
  result. A metadata worker that died mid-batch used to leave tracks with an
  empty path and no metadata in the library; each file is now recovered
  individually and falls back to filename-derived metadata. A hash worker that
  died could leave the directory walk blocked forever on a channel nobody was
  reading; the last worker to go now drains it. A panic in the library
  pipeline itself reported a clean finish while leaving the scan and watch
  streams open; it now closes them and surfaces the failure as a scan error
  and a degraded watcher status.
- A truncated scan no longer looks like a finished one. The hash stage and the
  duration audit closed their output channels identically whether every file
  had been processed or a worker had died partway, so callers read the close as
  completion; both now hand back an outcome that says which happened. The
  practical consequence was the worst case of all: a manual rescan cut short by
  a hash worker rebuilt a library index missing the files that were never
  hashed, then marked those still-present files missing. It now reports the
  truncation and leaves the deletion reconciliation alone. Panics in the
  watcher-forwarder and diff-walk goroutines are likewise recorded as pipeline
  failures — published as a scan error and a degraded watcher status, with the
  rest of the pipeline cancelled — instead of quietly closing streams behind an
  already-healthy status.
- A configuration where only some music directories are unusable no longer
  claims that no directories were found. Validation now reports which roots are
  usable, so the welcome overlay says some directories could not be read (and
  that the rest are being scanned) instead of announcing an empty library while
  the valid roots are indexing.
- A panic during shutdown no longer skips the rest of the teardown. A single
  recovery around the whole sequence meant a panicking callback ended shutdown
  at that point while still reporting a clean exit, leaving the database open,
  the lockfile held, the mpv socket on disk and the log unflushed. Each teardown
  step now recovers on its own, so every later step still runs and the log names
  the step that failed.
- Prerequisite warnings now reach the TUI. The ffprobe fallback notice and the
  unavailable-notification notice were logged at startup and then discarded, so
  a user launching straight into the player saw a slower scan or silent track
  notifications with no explanation on screen; they now appear in the status bar
  alongside the configuration warnings. `muse check` is unchanged.

- The volume can no longer go above 100%. mpv's own limit is 130%, so repeated
  volume-up presses at "100%" made playback louder than the level shown.
- One unplugged drive or missing directory in `music_directories` no longer
  turns off live library watching for every other directory; only the
  unreachable one is skipped, with a warning.
- Numeric tag values are indexed as written: a tag of `1000000` no longer shows
  as `1e+06`, and `0.10` stays `0.10`.
- The default library order ignores case, so artists, albums, and titles
  starting with a lowercase letter no longer sort after "Z".
- Importing a metadata export no longer reports untouched values as edits when
  the tag itself has surrounding quotes (such as `"Heroes"`) or stray
  whitespace.
- "Unknown Artist" no longer counts as a favorite artist: it is left out of
  Hidden Gems' top artists and the never-played mix's artist affinity, and an
  untagged radio seed no longer boosts every other untagged track.
- Smart playlist "is" / "is not" rules ignore case like "contains" does, and a
  genre rule matches one genre of a multi-genre track ("genre is Rock" now
  matches a track tagged "Rock; Pop").
- The startup duration check no longer re-probes and re-warns about the same
  unreadable files on every launch; they are checked again once the file
  changes.
- Track-change and `muse now-playing` notifications appear for titles or
  artists that start with "-" (such as "-M-"), which `notify-send` and
  `alerter` used to reject as options.
- Saving settings no longer replaces a symlinked `config.toml` (for example one
  managed by stow or chezmoi) with a regular file; the link's target is
  updated instead.
- Saving settings no longer rounds a fractional seek offset (such as 2.5) down
  to a whole second.
- An `[[eq_custom_presets]]` entry keyed `custom` is rejected with a warning
  instead of loading and then vanishing on the next settings save.
- `muse check` and `muse now-playing` print each config warning once instead
  of twice, and out-of-range decimal values are reported exactly as written
  (60.04 no longer shows as "60.0 is out of range (1-60)").
- `muse now-playing` prints why it could not reach mpv (`error: query mpv: …`)
  instead of only reporting that muse is not running.
- `muse --help` lists `-h`/`--help` and `--version` under Flags, which used to
  be empty, and prints to stdout.
- A failed copy to the clipboard names the tool and its error message instead
  of just "exit status 1", and a missing file manager when opening or
  revealing a folder is logged instead of failing silently.
- Selecting rows in Playlists or Tags switches the footer to its selection
  hints and shows the selection count, as every other view already did.
- `E` in Mixes enqueues the open mix instead of doing nothing once a mix is
  open, `/` on the mix list explains that you open a mix to filter it, and `s`
  stops playback on the mix list; it only cycles the sort field inside a mix.
- The empty Tags card suggests `c` to create a tag instead of `t`, which has
  no track to act on there.
- The footer keeps `? help` at narrow widths and drops the hints before it
  instead.
- The help overlay no longer lists the seek keys as ±5s/±30s, since both
  offsets are configurable, and `g`/`G` and `home`/`end` jump to its top and
  bottom.
- Counts of one read "1 track", "1 play", and "1 session" in Mixes and
  Insights, and the Data Health messages read "1 track carries no genre tag"
  instead of "1 tracks carry".
- The command palette only shows its "Recent & frequent" heading once a
  command has been used.

## [0.1.0]

Initial public release. muse had been developed privately before this point, so
this entry describes the feature set as published rather than a diff against an
earlier release.

### Added

- Terminal music player for a local library: mpv over a Unix IPC socket for
  playback, a SQLite index built from ExifTool metadata, and a Bubble Tea TUI.
- Seven primary views — Library, Playlists, Queue, Browse, Favorites, Tags, and
  Mixes — plus an Insights dashboard, a command palette, and a searchable
  keybinding reference.
- Playlists: static plus smart playlists driven by an AND/OR rule editor.
- Playback features: gapless playback via mpv prefetch, a 10-band equalizer
  with seven built-in presets and user-defined custom presets, stereo widening,
  and EBU R128 volume normalization.
- Radio mode (Auto-DJ) that keeps the queue fed by scoring candidates against
  recent listening history, seedable from a mix or an Insights row.
- Recommendation mixes: Rediscover, Hidden Gems, On Repeat, and Deep Cuts, with
  configurable thresholds.
- Library management: an in-app metadata editor that writes to muse's database
  and never modifies your audio files, TSV metadata export/import for bulk
  cleanup, free-form tags with merge and undo, bulk and visual-line selection,
  and favorites for tracks, albums, and artists.
- Insights: listening sessions, momentum, discovery, and a data-health panel
  that surfaces colliding genre spellings, blank fields, and unverified
  durations.
- CLI subcommands: `muse check` for config and prerequisite validation,
  `muse now-playing`, and the remote-control commands `toggle-play`, `next`,
  `previous`, `volume-up`, and `volume-down`, relayed to a running instance
  over a Unix control socket.
- Desktop notifications on track change: `alerter` on macOS and `notify-send`
  on Linux, both optional and reported as warnings by `muse check` when absent.
- First-class Linux support alongside macOS, XDG-correct config, data, state,
  and runtime paths with macOS fallbacks, and an annotated
  [`config.example.toml`](config.example.toml).
- An optional ffprobe-backed background audit that corrects track durations
  metadata got wrong.
- `muse tui-test`, a hidden fixture-backed snapshot harness for the real Bubble
  Tea model, documented in [`docs/tui-testing/README.md`](docs/tui-testing/README.md).
- `muse --version` now falls back to the version embedded by
  `go install`, reporting the module version or the VCS revision instead of
  `dev` when no `-ldflags` value was stamped in.
- Project documentation: README, CONTRIBUTING, and an MIT license.

[Unreleased]: https://github.com/sglavoie/muse/compare/v0.12.1...HEAD
[0.12.1]: https://github.com/sglavoie/muse/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/sglavoie/muse/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/sglavoie/muse/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/sglavoie/muse/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/sglavoie/muse/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/sglavoie/muse/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/sglavoie/muse/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/sglavoie/muse/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/sglavoie/muse/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/sglavoie/muse/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/sglavoie/muse/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/sglavoie/muse/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/sglavoie/muse/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/sglavoie/muse/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/sglavoie/muse/releases/tag/v0.1.0
