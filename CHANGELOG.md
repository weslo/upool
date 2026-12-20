# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The second benchmark record, `docs/benchmarks/2026-12-17-three-sessions-shared-note.md`: three
  sessions on the first run's project and machine, all three editing one guidance note and two
  depending on a third's prefabs, run on 0.8.0. None of the first run's eleven items recurred as
  friction; it records a headless Editor at twice its charge under heavy work, and a merge whose
  local branch deletion deleted a slot.

## [0.8.0] - 2026-12-09

### Changed

- `upool init` opens the project once in a headless Editor before it writes anything, whether or
  not its Library is stale, and refuses what that open changed in the checkout, naming the files,
  for you to commit before running `init` again (#311; docs/contracts.md A52). Unity's first open
  of a project, such as one just made from a template, rewrites tracked files and adds others; a
  pool made before they were committed handed every slot the old ones, each slot's first Editor
  open rewrote them, and its release parked it. `init` now always needs the Unity CLI and an
  Editor; it says on stderr that it opens the project, and a stale Library's refresh is that same
  open.

### Fixed

- `upool take` and `upool run` hand out a `needs-reset` slot when none is `ready`: they reset it as
  `refresh` does, then lease it, as docs/contracts.md A5 and (f) transition 19 have it (#310).
  Before, they skipped it and, since a needs-reset slot was to be handed out first, cloned nothing
  either, so a pool at `max_slots` whose only free slot was `needs-reset` failed with `no slot …
  is ready` until `upool refresh` ran. A slot that is dirty now is not reset, as `refresh` leaves
  one, and `take` says so and clones as for a full pool.

- `upool close` reads the scene listing and the one-scene save from Pipeline 1.0.1's `unity command
  eval` reply, which holds the string the code returned at `data.result` itself rather than at
  `data.result.result` (#305). It reads both shapes. Before, on 1.0.1, which a project made with
  `unity projects create --with-pipeline` gets, every close warned that it could not list the
  scenes and fell back to `save_all`, which in a GUI Editor with an Untitled scene opens the Save
  panel #280 avoids. On 1.0.1 a code that does not compile, or throws, fails the whole reply,
  which upool reports as before. New captures record the listing, both failures and `unity test`'s
  refusal on 1.0.1.
- `upool deinit` keeps a `.upool` that git tracks, saying so, and reports it as `kept_repo_file`
  under `--json` (#306). It deleted the file, though a committed `.upool` is the repository's: the
  one that names a project in a subfolder (#302), or shares its settings. An untracked `.upool`,
  which `init` wrote, is still removed.
- The upool skill, and the design's "Done" gate, say that `unity test` refuses a project an Editor
  has open, so a session closes its Editor with `upool close` before it tests that way (#307).
  docs/contracts.md (c) records the refusal, and (d) both eval reply shapes; M7's check 13 gains
  the step that captures them.

## [0.7.0] - 2026-12-07

### Added

- A Unity project in a subfolder of its repository can be pooled: `project = "Game"` in the
  repository's `.upool` names the folder, relative to the root, and `upool init` pools it instead
  of refusing it (#302; docs/contracts.md A51). Every path that reaches Unity is then the folder in
  the slot, or in the main checkout: the `UNITY_PROJECT_PATH` the session-start hook exports and
  `upool run` sets, the Editor `open` launches and `close` closes, the ledger entry `status`,
  `doctor`, `prune`, `take` and the seed choice match, the staleness check, the Library the clone
  copies and strips, the scene list, `unity cache key` and the define-order noise. Git, the
  lease, the reset's `git clean -fd`, `.claude/` and the agent files stay at the slot's root, and
  the clone skips `Temp`, `Logs`, `obj` and `Builds` in the project alone, so the repository's own
  folders of those names at the root are copied. Without the key nothing changes. `init` refuses a
  `project` that is not a Unity project, or not inside the repository, naming the folder, and its
  refusal of a project below the root now names the line to add; it never writes the line itself.
  The key is the repository's alone: the user config refuses it. `init` records the folder in
  `state.json`'s new `project`, at `schema_version` 4, which an earlier upool refuses with a
  message to upgrade; a pool registered before the key changed keeps its folder, with a warning,
  until `upool deinit` and `upool init`. The instruction block and the skill say that
  `UNITY_PROJECT_PATH` names the slot's Unity project, and how a subagent finds it after
  `upool take`. Only a real Editor and the desktop app show that such a slot opens warm and that a
  session compiles and tests there: `docs/manual-gates/M7.md` check 13.
- The first benchmark record, `docs/benchmarks/2026-11-03-three-sessions-shared-prefab.md`:
  three sessions on a 9 GB Library, two of them editing the same two prefabs, with the
  measurements, what the sessions reported, and what the run changes for upool.
- `upool status` marks the slot the working directory is in, as `upool which` finds it, with
  `(here)` after its name, and with `"here": true` on that slot under `--json`, with `--all` or
  without (#283). A session runs status from its slot, so it can now tell which lease is its own:
  the lease's holder, for a desktop session the app's ID, is not the session's own
  (docs/contracts.md (a); (e), the lease's `holder`). Outside every slot nothing is marked, and the
  output is unchanged. Plain `status` shows its pool as `--all` does, every slot, `creating` and
  `warming` ones included, and the running refresh, and is now tested to, from the main checkout
  and from inside a slot.
- `upool close --force` saves nothing and closes the slot's Editor with `unity close <slot>
  --force`, then removes the instance files a forced close leaves, as A45 has it, and puts back a
  headless Editor's scene list (#280; docs/contracts.md A48, as amended). It is the way out of an
  Editor that will not close when nothing in it is unsaved, and it discards anything that is. It
  says `closed slot-N's Editor without saving`, reports `"saved": false` under `--json`, and times
  the close as its one step. Every close's `--json` now reports `saved`.
- Each run of `upool hook <event>` whose request belongs to a pool is logged in the pool's hook
  log, `~/.upool/pools/<repo-key>/hooks.jsonl`, beside its state (#278; docs/contracts.md (e), "The
  hook log"): one JSON line as the hook starts its work and one as it ends, with the event, the
  kind of request, the path it names, the hook's process and the time, and on the end line what
  the hook did, such as `needs-reset`, `parked`, or `failed` with its error. So whether the desktop
  app ran the remove hook when it let a slot go, and in what order to the slot's removal, now has
  an answer on the machine. A hook that is killed still leaves its first line; one held before
  upool's own code runs, as macOS can hold it under `~/Documents` (#286), leaves none. `doctor`
  reads the log: for each slot the app's record no longer names, a `hook-log` line gives the
  slot's last `WorktreeRemove` and its outcome, or warns that none came for the desktop session
  it was handed while that session's lease is still on it. The hook log is a file of its own, not
  lines in the timings log, which has a line for each timed operation once it has ended, where the
  hooks time nothing. Contract (a) gains a table of the archive paths as captured so far, and
  docs/manual-gates/M7.md check 7 re-captures the four on the current app build.
- A slot's session is told to close its Editor once its work is done (#281; docs/contracts.md (b),
  "Context for the session"): to open the Editor when the work needs it, close it with
  `upool close` once a pull request is open and nothing is left to verify, rather than leave it
  running while it waits on review, and reopen it for a follow-up. On the first benchmark run two
  sessions kept their GUI Editors, about 12 GB and two of three seats, open 2 h 50 min after their
  work was done.
- `upool status` says how long each Editor it lists has been open, since `upool open` saw it ready,
  `open for 45m`, and flags one open longer than 2 h, `open for 2h50m, over 2h: close it with
  upool close once its session's work is done` (#281; docs/contracts.md (e), the Editor ledger;
  (h), the open-for flag). Under `--json` each Editor carries `ready_at`, and `open_long: true`
  when flagged. It is time open, not time idle: a session drives its Editor with the Unity CLI
  itself, and upool hears none of those calls, so a session still at work after two hours is
  flagged too. The flag is a constant, not a setting, and closes nothing. The Editor ledger,
  `~/.upool/editors.json`, records the time as each Editor's `ready_at`, at `schema_version` 2:
  an existing ledger is migrated on its next write, its Editors with no ready time, which status
  lists as before, and an earlier upool refuses the migrated file with a message to upgrade.
- `upool doctor` has a `documents-access` check, which it runs last on macOS, and `upool init` runs
  it as its last step (#286). It has the desktop app's helper,
  `Claude.app/Contents/Helpers/disclaimer`, run the upool the project's create hook runs as
  `upool hook worktree-create --dry-run`, with a desktop session's create request for the main
  checkout, for at most 10 s: the dry run makes the pooled branch's git call and stops, taking no
  slot and writing nothing to the hook log. So macOS's prompt asking whether upool may access the
  Documents folder comes up while someone is at the keyboard, rather than under a session's start,
  where it holds the hook in Go's start-up, before upool's own code runs. macOS records the answer
  for upool's binary by its path, so once it is allowed the hook's start-up passes too; a Homebrew
  upgrade puts upool at a new path, so run `upool doctor` after each one. The check passes once the
  hook answers; warns while the prompt is open, saying to answer it and run `upool doctor` again;
  fails when macOS denies upool the folder, naming System Settings → Privacy & Security → Files and
  Folders, even when the answer came within the 10 s after the hook said it was waiting, or when
  the hook fails otherwise; and warns, naming where it looked, when the helper is not there.
  Reading the TCC log needs an admin account; from a standard one the check cannot tell a prompt
  from a stall, and warns that macOS may be asking, saying to answer the prompt if it is showing
  and run `upool doctor` again, and naming the other causes. `init` reports a pass as its last line
  and anything else as a warning, and under `--json` as `documents_access`.
  docs/manual-gates/M7.md check 11 raises the prompt on a real Mac.

### Changed

- Every Editor upool opens is launched with `-automated` (#279; docs/contracts.md A33, as amended).
  `upool open --gui` runs `unity open <slot> --args "-automated"`, and a headless `upool open`,
  refresh's re-warm and the stale-seed refresh run `unity open <slot> --args "-batchmode
  -automated"`. On the first benchmark run a GUI Editor opened without `-automated` held
  `upool close` on a native Save panel. Unity's documentation does not say what `-automated`
  suppresses, so whether it keeps such a panel from blocking the Editor, and whether the CLI hands
  a headless Editor both arguments, are checks in docs/manual-gates/M7.md, not yet run.
- `upool open --help` says what each mode is for: headless, the default, for imports, builds and
  tests, and `--gui` for play mode and captures. The instructions a slot's sessions get at start
  say the same in one line, with `upool close` to close the Editor (#279; docs/contracts.md (b),
  "Context for the session").
- The instructions a slot's sessions and their subagents get at start say, in one line that names
  the pool's base, that the main checkout has the base checked out, so `git checkout <base>` must
  never run there (#284; docs/contracts.md (b), "Context for the session"). A session whose slot is
  still detached as it was handed out is also told how to branch: the slot starts detached at the
  base, the session makes its branch with `git fetch origin`, then `git switch -c <name>
  origin/<base>`, or from `<base>` itself in a repository with no `origin/<base>`, and a commit
  left on the detached HEAD parks the slot when the session ends. Once the session has made its
  branch, or committed on the detached HEAD, later starts such as a compaction no longer say so,
  and a subagent never hears it: a branch from base would leave the session's work behind. On the
  first benchmark run each session made its branch itself, and an issue skill's `git checkout
  main` could not run in a slot. The handout itself is unchanged: a slot is still handed out
  detached, and confirming it checks out no branch (A18). Whether a session in the desktop app
  gets the line and acts on it is docs/manual-gates/M7.md check 12, not yet run.
- The RAM budget charges an Editor by its mode, so that a refusal means memory is short (#287;
  docs/contracts.md (h), A9 as amended). The first benchmark run measured three GUI Editors at
  work, with their children, at 19.0 GB together, against the 7.5 GB the single 2.5 GB charge gave
  them.
  - Two user settings replace `editor_ram_gb`: `editor_ram_gb_gui`, default 6, and
    `editor_ram_gb_headless`, default 2.5. A config that sets `editor_ram_gb` keeps it as the GUI
    charge; where a layer sets both names, `editor_ram_gb_gui` wins.
  - `editor_ram_budget_gb` defaults to a third of physical RAM, not a quarter: 21.3 GB at 64 GB,
    which admits three GUI Editors (2 + 3 × 6 = 20 GB). At a quarter it would have admitted two.
  - `max_editors`, unset, is derived at the smaller of the two charges, reserving only what a cold
    import costs over it, so that it refuses no Editor the budget has room for: 6 at 64 GB, where
    it was 3, and the budget decides between GUI and headless Editors. The old formula admitted no
    Editor below 36 GB of RAM; the new defaults admit one from about 20 GB.
  - A cold import is charged 4.5 GB, or its mode's charge where that is larger, so a GUI Editor's
    charge no longer rises when its import ends.
  - The refusal, and the wait behind a cold import, name the charge the Editor would have had,
    such as `editor_ram_budget_gb refuses another Editor, a gui one charged 6.0 GB: the Editors
    would be charged 14.0 GB, over its 10.0 GB`.
  - `upool status` lists, after each pool's slots, each Editor the ledger charges in it with its
    mode, process and charge, and `--json` has them under the pool's `editors`, a key left out
    when there are none.
  - Which opens are admitted changes with the defaults: on a 64 GB Mac a third GUI Editor still
    fits, and beside three GUI Editors a fourth of either mode is refused by the budget, while up
    to six headless Editors are admitted where three were.

### Fixed

- A leased slot whose holder is dead and whose directory is gone no longer wedges the pool (#277).
  On the first benchmark run, archiving three sessions through the desktop app's session tool
  deleted each one's slot and sent upool no `WorktreeRemove`; with the three left `leased` at
  `max_slots`, `take` could neither reclaim them nor clone, and `doctor --fix` and `prune` changed
  nothing. Now `take`'s reclaim, `refresh` before its top-up, and `doctor --fix` drop such a slot
  from `state.json` when the desktop app's record does not name it, pruning a registration git
  still has, so that a clone can replace it within `max_slots` (docs/contracts.md (f) transition
  24). `take` and `refresh` say `dropped slot-N from the pool, since its holder, process <pid>, is
  gone and its directory is not on disk`, and `refresh --json` lists the slot under `dropped`.
  Until then `status` shows the slot `missing` rather than `leased`, and `doctor` names the fix.
  A dead holder's slot still on disk is reclaimed as before, by `take` and `doctor --fix`.
- `upool open` no longer prints `upool: warning: Warning: "<slot>" was not found in the Hub
  project registry, opening as a file path.`, the Unity CLI's warning with the prefix doubled, on
  every open (#285). No slot is ever in the Hub's project registry, since upool opens a slot by
  its path and never registers it with the Hub (docs/design.md, "Why not `unity vcs git worktree
  add --seed`, symlinks, or the Accelerator"), so the warning is dropped whenever upool opens a
  slot's Editor, by `upool open` or by refresh's re-warm, under `--json` too. Where upool still
  passes a warning of `unity open`'s on, as when a clone first refreshes a stale seed, it prints
  once, after upool's own prefix and without the CLI's `Warning: ` (docs/contracts.md (d)).
- `upool close` can no longer be hung by a native Save panel (#280). On the first benchmark run,
  `save_all` opened one for an open scene with no path, which a development build's restore had
  left, and held the Editor until a person dismissed it. `close`, and `release` for an Editor upool
  opened, now list the Editor's open scenes first, with `unity command eval`. When one has no path,
  they skip save_all, which cannot be told to pass a scene over. They save each scene that has a
  path and unsaved changes on its own instead, and a warning on stderr names each scene they did
  not save. A listing that fails any other way than a timeout is a warning, and save_all saves
  every scene as before. Each call that lists or saves is bounded at 20 s. A save that runs out,
  or whose re-query meets the main-thread timeout again, fails the close. For a GUI Editor, the
  message names a native panel as the likely cause: press Cancel in the slot's Editor and run the
  command again, or `upool close --force` if nothing is unsaved. A headless Editor, which has no
  window, gets the plain failure (docs/contracts.md (d); A48, as amended). The replies of the
  listing, of the one-scene save and of a `save_all` a panel holds are not yet captured from a
  real Editor: `docs/manual-gates/M7.md` checks the close and adds them.
- `upool open` reports ready only once an import in flight has settled, or says that it has not
  (#282). On the first benchmark run, after a merge brought new assets into a slot, `open --gui`
  printed `ready` while they were still importing, and the session's next Unity call was refused
  as still settling. Once `unity status --until-ready` reports the Editor ready, open now probes
  it with the read-only `unity command eval "return Application.unityVersion;"` once a second,
  each probe bounded at 10 s, until one answers, and takes any failed probe for the Editor still
  settling, since the refusal's reply is not captured. It waits within its own timeout, 120 s from
  the launch or 300 s for a cold import (docs/contracts.md A37), and its `ready` step includes the
  wait. When the timeout runs out first, open still succeeds, prints
  `ready; importing, expect a short settle` in place of `ready`, and reports `settled: false`
  under `--json`, where a settled Editor reports `settled: true`; an Editor whose process is gone
  meanwhile fails the open, as before ready. Refresh's re-warm does not wait. docs/contracts.md (d)
  says what is and is not recorded ("An Editor still settling after ready"), and
  docs/manual-gates/M7.md checks 8 and 9 capture the refusal and check open against a real Editor.
- The create hook's pooled branch bounds its git call in the main checkout (#286;
  docs/contracts.md (a), the "Process running the hook" row). The desktop app runs the hook
  through its helper, so macOS asks about upool itself, by its resolved path, whether it may
  access the Documents folder, and holds it until someone answers. The hook now gives
  `git worktree list` 2 s; then it reads the unified log's TCC lines from the last hour for a
  Documents prompt about its own binary with no answer. With one, it keeps waiting, for at most
  4 min 55 s, the app's 300 s start bound less 5 s, writing `upool: waiting: macOS is asking
  whether upool may access Documents; answer the prompt` on stderr every 5 s. With none, it ends
  git and fails at once, naming the folder and the likely causes, so that the app's
  `WorktreeCreate hook failed` line says why. Reading the log needs an admin account; from a
  standard one the hook cannot tell, so it still ends git and fails at once, but says it could not
  read the log, that macOS may be asking, to answer the prompt if it is showing and then run
  `upool doctor`, and the other likely causes. A git that answers within 2 s is unaffected. A hook
  the app starts with its working directory under `~/Documents` and no `$PWD` naming it is held
  earlier, in Go's start-up, before any of this runs, as the first benchmark run's was, and can
  neither wait through the prompt nor report it: `doctor` and `init` raising it are the fix there.

## [0.6.1] - 2026-11-03

### Fixed

- A re-warm's close no longer leaves the slot `warming` with its Editor live (#273). A plain
  `unity close` that leaves the ready re-warm Editor running, as one sent within seconds of ready
  did on the first benchmark run with `PROJECTS_CLOSE_UNREACHABLE`, is sent again every 2 s while
  the Editor lives, and the Editor is closed with `--force` two minutes from the first close, as
  the seed refresh already did (docs/contracts.md A48; A40 as amended). `upool refresh` also
  closes, before its top-up, the Editor an earlier re-warm left live in a `warming` slot whose
  owner died, when it is one upool opened headless, and then checks the slot again ((f)
  transition 22): it reports each such slot on stdout and under `recovered` in `--json`, and times
  the close as a `close` step naming the slot ((d), the `refresh` row). An Editor upool did not
  open is a warning, and the slot stays `warming`.

## [0.6.0] - 2026-11-03

### Added

- `take`, `take --confirm`, `release`, `refresh`, `open` and `close` report how long each of their
  steps took, in milliseconds, with the operation's total (#266; docs/contracts.md (d), "upool's
  own envelope"). Under `--json` the envelope has a `timings` object; without it one line on
  stderr says the same, such as `upool: timings: take slot-3: clone slot-3 25912 ms, handout 41
  ms; total 25962 ms`, so `take`'s stdout is still the path alone. Each operation, failed or not,
  also appends one JSON line with when it started, its slot, whether it succeeded and its steps to
  `~/.upool/pools/<repo-key>/timings.jsonl`, beside the pool's state ((e), the timings log), which
  `doctor`'s `state-volume` check names. The timings are always on. The background top-up, being
  `upool refresh`, logs there too; the hooks' own take and confirm, and `upool run`, time nothing.
- A benchmarking process (#267). The `upool-benchmark` skill, at
  `skills/upool-benchmark/SKILL.md`, says how to benchmark a body of work by running its sessions
  on upool slots: what to describe, by shape and never by name; what to measure from outside the
  sessions, with upool's own numbers read from the timings log, which has no `take` or `release`
  line for a session the desktop app's hook gave a slot, an Editor's memory counted with its
  children's, and the lane guard named as blind to an Editor's own saves (#270); how to run the
  sessions and what each one's brief says; and the scrub before a record leaves the project. A
  project installs it with `npx skills add weslo/upool --skill upool-benchmark`; `upool init`
  does not write it, and the binary does not embed it. `docs/benchmarking.md` says what a
  benchmark is for and holds the run record's template, and each run's record lands under
  `docs/benchmarks/` by pull request, naming no project, machine or person. README.md links the
  document and names the skill. upool's commands and output are unchanged.

### Changed

- The repository's settings file is now `.upool`, renamed from `.upool.toml` (#263). Its keys
  (`ready`, `max_slots` and `base`), its TOML format, its place in the precedence and its "unknown
  keys are errors" rule are as before. upool no longer reads `.upool.toml`, and neither moves nor
  removes one: `upool deinit` leaves it, and `upool init` in a repository it has not registered
  writes `.upool` beside it. A pool registered already keeps its base but takes `ready` and
  `max_slots` from the user config or the defaults until its `.upool.toml` is renamed to `.upool`
  (`git mv .upool.toml .upool`), since `upool init` writes no settings file in a registered
  repository.

## [0.5.0] - 2026-10-27

### Fixed

- A desktop session's slot is no longer reclaimed, or handed to another session, while the desktop
  app can still resume the session into it (#192; docs/contracts.md A50). Quitting the app or a
  crash ends its sessions' processes without a remove hook. The app keeps each session's worktree
  in its record, `~/Library/Application Support/Claude/git-worktrees.json`, and refuses that path
  to every other session. A dead-PID reclaim by `take` or `doctor --fix` then reset such a slot and
  handed it out. The app refused it to each new session, the lease expired and the slot was handed
  out again, or a resumed session shared it with the slot's new holder. Now:
  - the create hook and `take` pass over a slot the app's record names, and the reclaim leaves a
    dead holder's lease on one. `take` and `doctor` say so, naming the session and its worktree,
    and say to archive that session with the app's Archive button to give the slot back. The
    top-up clones around such a slot;
  - while the app's record cannot be read, a slot handed out and left unconfirmed twice in a row
    is quarantined: neither the create hook nor `take` hands it out, the top-up clones around it,
    `status` and `doctor` say why, and `doctor --fix` clears it. `state.json` is now at
    `schema_version` 3, which an earlier upool refuses with a message to upgrade;
  - a session start found by its `cwd` alone no longer takes up a lease no session holds, such as
    a Terminal `take`'s, or a live process's.

## [0.4.0] - 2026-10-26

### Added

- `upool deinit [--yes]` takes upool out of a project, the inverse of `upool init` (#191). Like
  `prune` it only lists what it would remove unless `--yes`. It refuses, naming each slot and
  changing nothing, while a slot is leased to a holder it cannot show dead, is being cloned or
  warmed by a live upool, is parked or dirty, has an Editor open, holds another worktree or is
  locked in git with no lease it ends, and while a top-up runs; each message says how to clear
  it. Otherwise it removes every slot and every clean subagent worktree with
  `git worktree remove`, without `--force`; the pool's directory under `~/.upool/pools/` and its
  entry in `~/.upool/registry.json`; upool's hook handlers in `.claude/settings.local.json`, with
  any group, event or `hooks` object they leave empty, every other key kept in order; the skill
  under `.claude/skills/upool/` and `.agents/skills/upool/`; upool's block in `CLAUDE.md` and
  `AGENTS.md`, with the blank line `init` put before it, a file left empty deleted; and
  `.upool.toml`. It keeps the `.gitignore` line, every branch and upool itself, and leaves a dirty
  subagent worktree as the ordinary git worktree it is. A lease it ends unlocks its slot if an
  earlier upool locked it (A27), and a slot whose directory is gone is pruned from git. The
  registry entry goes only once every slot has: a slot it cannot remove stops it with the pool
  still working, for a second `upool deinit --yes` to finish.

- `upool prune` collects subagent worktrees (#102), which nothing else releases (docs/design.md,
  "Route Claude Code's worktrees through the pool"). One is due once its parent, the session's
  CLI, is gone, or once it is older than `agent_ttl` (24 h). A due worktree that is clean as (f)
  defines it, so that no commit on its detached HEAD is lost, with no Editor in it and no
  worktree inside it, is listed and, with `--yes`, removed, its entry and its worktree; one that
  is not is listed as kept, with why. The parent's start time is not recorded, so any process at
  its PID keeps it alive, the safe mistake. One whose directory is gone, or that git does not
  list, is left out.

- `max_disk` (#101): an optional machine setting, in GB, in the user file or `UPOOL_MAX_DISK`,
  which `.upool.toml` does not take. With it set, `upool prune` also lists, least recently used
  first, idle ready slots past the `ready` it keeps, whatever their age, while the pool's disk use
  is over it: the sum of its slots' private sizes, as `status --du` measures them (A32), less the
  slots already listed. The same rules hold as for `shrink_after`: only idle, clean, merged ready
  slots with no Editor, and never below `ready` ready slots. prune's candidates are now listed
  least recently used first. A `max_disk` that is not a finite number of 0 or more, `nan` and
  `inf` included, is refused before prune looks at any slot, and so is any `max_disk` off macOS,
  where no private size can be read to measure the pool by.

- `upool prune [--all] [--yes]` (#100): lists, and with `--yes` removes, the ready slots beyond
  `ready` that are idle, merged and clean (docs/contracts.md (f) transition 15; A31). The `ready`
  most recently used idle slots are kept; each of the rest is listed, with why, once it has been
  idle for `shrink_after`, no Editor has its Library open (by the ledger or its instance files),
  it is clean but for define-order noise, it holds no other worktree (a session's pass-through or
  subagent worktree), and its HEAD is merged into base. Leased, parked and every other state are
  never listed, and a slot whose directory is gone or that git does not list is left to `doctor`.
  Without `--yes` nothing changes. A removal takes the slot's entry out of `state.json` first, so
  that no `take` hands it out, checks it again, and runs `git worktree remove` without `--force`;
  if git refuses, the entry is put back, and if git let go of the worktree part way, the entry
  stays out and prune names what is left to delete. `--all` spans every pool, and `--json`
  reports each candidate. A negative `ready` is refused.
- A clone no longer takes a slot name whose directory is still on disk, as one prune is removing
  is, or one left behind.

- `upool status --du` (#99): each slot's disk use, its private size beside its apparent size, and
  each pool's sums, with `--all` for every pool and `--json` (`disk.private_bytes` and
  `disk.apparent_bytes`). The private size is the sum over the slot's regular files of APFS's
  `ATTR_CMNEXT_PRIVATESIZE`, the bytes no other clone shares, which deleting the slot frees; `du`
  counts a clone's shared blocks in full (docs/contracts.md A32). A slot whose directory is gone
  shows `-`. Off macOS, `--du` fails.

- A stale seed is refreshed before it is cloned, rather than refused (#98; docs/contracts.md (g)
  step 1). The clone recipe opens the seed's Editor headless, charged in the ledger, waits until it
  is ready, closes it without `save_all`, puts back the scene list the headless Editor empties, and
  checks the Library again: the clone goes on if it is current and fails if it is still stale. A
  seed with `reimport_pending` set, or with no `Library/`, is refreshed as a cold import, with the
  300 s wait, and a refresh that brings a slot current clears its flag; any other waits 120 s. The
  seed choice refreshes a stale candidate the same way while it holds it, and passes it over for
  the next candidate if the refresh fails, leaves it stale or leaves it dirty; one left dirty, or
  with an Editor that could not be closed, stays `warming` until the cloner has exited and no
  Editor is in it. An Editor still running when the wait runs out is closed, and one whose close
  fails stays in the ledger. An Editor is opened in each seed at most once a run, so that
  `take --timeout` does not open Editor after Editor in a seed its refresh left stale; a refresh
  the ledger refused opened none, and is tried again.

- `upool refresh --fetch`, and the move to base in every `upool refresh` (#97). After the top-up,
  refresh moves each ready slot that no lease holds, no Editor has open and whose HEAD is not at
  base to base: the pool's base or, with `--fetch`, `origin/<base>` after `git fetch origin
  <base>`. Each such slot is marked `warming` with refresh as its owner, so that `take` skips it;
  checked out with `git checkout --detach`, the cache key compared across the checkout; re-warmed
  with a headless Editor, opened, made ready and saved and closed as `upool open` and `upool
  close` do, charged in the ledger, as a cold import when the key changed, and given the
  cold-import timeout, 300 s, whatever its charge; and returned to `ready`. A slot is moved only
  forward, to a commit its HEAD is an ancestor of, so a plain refresh leaves a slot that `--fetch`
  moved ahead of the local base where it is (A41). stdout says which slots were moved and how long
  each re-warm took. A failed checkout is a warning, and the slot stays where it was; a failed
  re-warm is a warning, and the slot is ready at base with `reimport_pending` set, its Editor
  closed without `save_all` if it was still running, or, if that close fails, kept in the ledger
  with the slot `warming` until it exits (A40). A failed fetch fails the refresh. After the moves
  the top-up runs again, so that a handout during a move is topped up.
- `take`, `status` and `doctor` check a `warming` slot again once its owner, the refresh or the
  clone holding it, is gone and no live Editor in the ledger has it open: a clean slot goes back to
  `ready` and a dirty one is parked, each with a line on stderr (docs/contracts.md (f) transition
  22).

- upool honours a project's `.worktreeinclude`, Claude Code's list of gitignored files to copy into
  a new worktree, which Claude Code does not process for the worktrees upool's hook makes (#233;
  docs/contracts.md A44). The top-up that each session start launches, and `upool release`, mirror
  the files it names from the main checkout into every free slot: one that is missing or differs
  is copied as an APFS clone, and one the main checkout no longer has is deleted. A subagent's
  worktree gets them when the hook makes it. Only files git ignores are touched, by Claude Code's
  rule for a directory ignored as a whole, so a slot's `Library/` is left alone and no slot is
  made dirty. `refresh --json` and `release --json` report the slots under `mirrored`.

- `upool hook session-start` gives a session in a slot upool's instructions as context on every
  start (`startup`, `resume`, `clear`, `compact`), as Claude Code's `additionalContext`, and a new
  `upool hook subagent-start` gives them to that session's subagents, which do not see their
  session's context (#229; docs/contracts.md A43). The context is printed even when the startup
  confirm fails. `upool init` registers the new hook; run `upool init` again in each project after
  upgrading, which `upool doctor` reports until then.

### Changed

- A tag with a pre-release suffix, such as `v0.4.0-rc.1`, is published as a GitHub pre-release,
  its Homebrew formula still written, so that a milestone's gate can install from the tap before
  the version is tagged (#106; docs/design.md, versioning).
- README.md describes upool as M0 to M4 shipped it (#105): `upool init` clones the first slot;
  a session's slot opens within a couple of seconds, and with every slot taken the session waits
  up to 20 seconds and then fails, saying to run `upool refresh`; a slot's Editor opens in well
  under a minute; a slot holding a commit no branch holds is parked as well as one with
  uncommitted work; and `upool prune` collects a subagent's worktree. A test runs the
  quickstart's commands as written, and checks its `brew install` against the formula the release
  publishes.
- The clone recipe records a new slot's `last_used` as it marks it ready, so that its idle time
  starts at its clone; a slot cloned before that, with none, counts as idle since its directory
  was made (docs/contracts.md A42).
- `upool init` refreshes a stale Library in the main checkout, as the clone recipe refreshes a
  stale seed, before it writes anything to the project, rather than refusing it (#98). A Library
  the refresh does not bring current is refused as before, saying how to bring it current by hand.
- The Editor wrappers `upool open` and `upool close` use, the launch, the wait until ready and the
  close, moved into `internal/unity` (docs/design.md, the layout), where the clone recipe's
  refresh uses them too. Their behaviour is unchanged.

- `upool take --confirm`, which each session start runs, no longer copies `CLAUDE.md`,
  `AGENTS.md`, `.agents/` and `.claude/` from the main checkout into the slot (#233). Where git
  saw those files, the copy made the slot dirty, and the slot was parked when its session was
  archived. List the gitignored files a slot should keep current in `.worktreeinclude` instead.
- `upool init` writes nothing into a project's agent files: no block in `CLAUDE.md` or
  `AGENTS.md`, and no skill under `.claude/skills/` or `.agents/skills/` (#230; docs/contracts.md
  A43). `.claude/settings.local.json`, `.upool.toml` and the `.gitignore` line are all it writes.
  Run again after upgrading, it takes out the block and skill an earlier upool wrote: the block by
  its markers, deleting a file the block alone filled, and a `SKILL.md` only when upool wrote it,
  with its directory if nothing else is in it. It never writes into a file git tracks: a block or
  skill there stays, and `init` warns, naming the file, for you to take it out in a commit. A
  `CLAUDE.md` or `AGENTS.md` whose upool markers do not pair is left as it is, with a warning,
  where `init` used to refuse. `upool deinit` removes the block and skill under the same rules,
  never from a tracked file, and still refuses a file whose markers do not pair. `init --json`
  drops `claude_md_block`, `agents_md_block` and `skills` for `retired`.

- upool's session-start hook now exports `UNITY_PROJECT_PATH` for the session's slot on a
  `claude -p --resume` launched from the main checkout too, as on every other start (#245;
  docs/contracts.md A47). Claude Code reports such a resume's `cwd` as the main checkout, but a
  capture showed it takes the session back into its slot. The hook finds the slot by the session's
  `session_id`, as it already did to record the resumed CLI process as the lease's holder (#244).
  The resumed session also keeps the export its first start made, which had been its only one.

### Fixed

- refresh closes an Editor that is not ready with `unity close <slot> --force`: the re-warm's
  after A37's 300 s, and the seed refresh's (#224; docs/contracts.md A40). Plain `unity close`
  cannot reach a headless Editor in the middle of a cold import, so it left the Editor running and
  the slot warming. `upool close` and `release`, which save first, still close gracefully.

- upool's instructions now reach every start of a session in a slot, wherever Claude Code reports
  its `cwd` (#244; docs/contracts.md A46). Before, only a start whose `cwd` was the slot itself got
  them. A subagent with `isolation: worktree`, one started after the session ran `cd`, and the
  compaction after that `cd` got none. The startup confirm now records the session's `session_id`
  on the lease, and later starts, and every subagent's, find the slot by it. A start whose
  `session_id` names no lease falls back to the slot that contains its `cwd`. `state.json` is now
  at `schema_version` 2, which an earlier upool refuses with a message to upgrade. A version-1 file
  is migrated on its next write.

- A Library refresh no longer leaves the checkout looking open (#243; docs/contracts.md A45). Every
  stale-seed refresh closed its headless Editor with `unity close --force`. That left
  `Library/EditorInstance.json` and `Temp/UnityLockfile` behind, so no clone could seed from the
  checkout and the next `upool init` refused it. upool now:
  - closes an Editor that is ready without `--force`;
  - after a forced close, once the Editor is gone and `unity status` lists none, removes the files
    it left;
  - counts an instance file only when the process it names is running and is a Unity Editor, so a
    file an Editor that crashed or was force-quit left no longer blocks `init`, a clone or `prune`.
    A `Library/ProtocolInstance.json` alone no longer refuses `init`.

- A seed refresh no longer leaves its Editor running when a plain close cannot close it yet (#252;
  docs/contracts.md A48). In the M4 gate's third run, a headless Editor of the main checkout,
  closed as soon as it was ready, timed out the close and kept running: no clone could seed from
  the checkout. The refresh now sends the close again 2 s after each failure, and closes the
  Editor with `--force` once two minutes have passed, clearing the instance files that leaves.

- upool no longer clones from a checkout whose Editor is still starting (#255; docs/contracts.md
  A49). It knew such an Editor only by its `Library/EditorInstance.json`, which comes several
  seconds after the launch: in the M4 gate's fourth run, a `take` in that window cloned the main
  checkout while its Editor was loading it. A checkout now counts as open too while a running Unity
  Editor has it as its `-projectpath` or holds its `Temp/UnityLockfile` open, as one does from its
  first second. Seeds, `prune` and `init` all judge a checkout this way.

## [0.3.0] - 2026-10-22

### Added

- `internal/unity`: the verb table every Unity CLI call goes through (docs/contracts.md (c)). Each
  of the twelve verbs (`command`, `status`, `recompile`, `list`, `job`, `mcp`, `open`, `test`,
  `run`, `build`, `close` and `cache key`) runs through `Client.Call`, which:
  - sets `UNITY_PROJECT_PATH` to the slot, replacing any value the environment had;
  - runs in the slot;
  - puts the slot after the verb for `open`, `test`, `run`, `build`, `close` and `cache key`;
  - never passes `--project-path`;
  - decodes the `--format json` reply with its exit code.

  `Runner` and `Exec` mirror `internal/git`'s, and `Exec` finds `unity` on the given environment's
  `PATH`, reporting `ErrNoUnity` when it is missing.
  - The table is tested against (c) as `docs/contracts.md` writes it, one subtest per row.
  - `CacheKey` now runs through the table, so `unity cache key` runs in the slot with
    `UNITY_PROJECT_PATH` set.
- `internal/ledger`: admission against the RAM budget (docs/contracts.md (h); A9).
  - `NewBudget` reads the budget from the config. When `max_editors` is unset, it is derived as
    floor((`editor_ram_budget_gb` − `helper_ram_gb` − 4.5 × `max_cold_imports`) / `editor_ram_gb`),
    3 at 64 GB.
  - `Admit` charges an Editor 4.5 GB while it cold-imports, instead of `editor_ram_gb`, and adds
    the helper charge once while any Editor is up. It refuses an Editor that would go past
    `max_cold_imports`, `max_editors` or `editor_ram_budget_gb`, with a `Refusal` naming the
    limit.
  - `Remove` and `EndColdImport` take an Editor out, and end its cold import, giving back its
    place and charging `editor_ram_gb` from then on.
  - Each runs under `~/.upool/lock`, after dropping the Editors whose process is gone, and their
    charge with them.
- `docs/manual-gates/M3.md`, with its first check, "Capture the M3 replies" (#86). It records:
  - the `PreToolUse` stdin the lane hook reads;
  - a headless `unity open <slot> --args "-batchmode"` (A33: the CLI has no headless flag of its
    own);
  - `license status`, `projects verify --strict`, and `vcs doctor --fix` and `merge-setup`;
  - which stream `unity open`'s registry warning is on;
  - the exit codes the spike did not record.

  The hook classification test now checks a `pretooluse-<tool>` capture's event and tool.
- Lanes (docs/design.md, "Lanes: scripts in parallel, scenes one at a time, `.meta` never
  regenerated"). `take --lane script|scene` puts the lease in a lane, `script` by default, and
  `run --lane` passes it on.
  - Any number of script leases coexist.
  - A project has one scene lease at a time. While one is held, another `--lane scene` take waits
    as for a full pool until `--timeout`, cloning nothing, and its skip reasons name the holder's
    lease. It then fails naming that lease again.
  - `status` gains a LANE column, and `which --json` and `status --json` give each lease's `lane`.
- `internal/unity`: Unity CLI failures map to upool's errors and exits (docs/contracts.md (d); A1;
  A2; A3). `Reply.Err` decides that a reply failed by its `errors[].code`, never by the exit code,
  and passes the CLI's code and every message through.
  - A failure (d) records with exit 6 exits 6: `STATUS_NO_INSTANCES`, `AMBIGUOUS_EDITOR`, and
    `COMMAND_FAILED` for no Pipeline instance or not a Unity project.
  - `INVALID_COMMAND_ARGS` exits 1. So does the main-thread timeout, whose error also wraps
    `ErrMayHaveRun`: its code may have run, so a caller re-queries rather than retrying.
  - A code or message (d) does not list exits 6 when the CLI did, and 1 for any other exit, 7
    included.
  - A reply that is not JSON is a failure, whatever the exit, carrying the raw stdout and stderr;
    it used to be a plain error.
  - `unity cache key` failures go through the same mapping, so a reply that succeeded is no longer
    refused for a non-zero exit.
- `internal/unity`: `Client.SaveAll`, the `save_all` wrapper `upool close` will run before closing
  an Editor. When `save_all` fails with the first-call main-thread timeout, whose code may have run
  anyway, it runs `save_all` once more as the re-query (A29); the second call's result is its own.
  Any other failure is returned as it is, with no second call. `docs/manual-gates/M3.md` gains the
  check "First-call timeout".
- `upool release` runs `unity projects verify --strict <slot>` before it resets or parks the slot
  (docs/design.md, "Lanes: scripts in parallel, scenes one at a time, `.meta` never regenerated").
  - When verify fails, the failure and each finding, with its hint, are warnings on stderr and in
    the `--json` envelope's `warnings`. The slot is released anyway and release exits 0 (A34), so
    `upool run`'s release on exit never holds a slot over it.
  - Without `unity` on `PATH`, release verifies nothing and says nothing, as the cache key
    comparison does.
  - The verb table and docs/contracts.md (c) gain `projects verify`, with the slot positional.
- `upool doctor` reports the repository's VCS set-up as `unity vcs doctor <repo>` sees it,
  check-only and never with `--fix` (A35).
  - Each finding is a `warn` line named `vcs`, with its code, severity and message.
  - A last `vcs` line names `unity vcs doctor --fix` and `unity vcs merge-setup` as the commands
    that would act on them; upool runs neither.
  - Without `unity` on `PATH`, or when the call fails, the `vcs` line warns and says why. None of it
    fails `doctor`.
  - `upool init` runs none of Unity's VCS set-up. The verb table and docs/contracts.md (c) gain
    `vcs doctor`, with the repository positional.
- `upool open [--headless|--gui]`, from inside a slot, opens the slot's Editor, headless unless
  `--gui` (A36).
  - It charges the Editor ledger first, as a cold import when the slot has no `Library/` or its
    `reimport_pending` is set (A20).
  - A refusal by `max_editors` or `editor_ram_budget_gb` fails at once, naming the limit, and
    launches nothing. A refusal by `max_cold_imports` waits for the running cold import, up to
    300 s (A38).
  - It runs `unity open <slot>`, with `--args -batchmode` when headless (A33), and records the
    Editor under the `launchedPid` the CLI reports.
  - It waits with `unity status --until-ready`, 120 s or 300 s for a cold import (A37), while it
    checks that the Editor is still running. An Editor that exits fails at once, and one not
    ready in time fails with exit 6; either way its ledger entry is taken out.
  - Once the Editor is ready, a cold import ends: its charge drops to `editor_ram_gb` and
    `reimport_pending` is cleared (A39).
- docs/contracts.md records A36 to A39, the answers #89 raised. docs/manual-gates/M3.md gains the
  check "Open".
- `upool close`, from inside a slot, saves every open scene of the slot's Editor with `save_all`,
  and only then closes it with `unity close <slot>`, which on its own discards unsaved scenes.
  - If the save fails, close stops there and exits 1, closing nothing. A first-call timeout is
    re-queried once (A29).
  - After the close, it waits for the Editor's process to be gone, up to 30 s, then takes the
    slot's Editor out of the ledger. An Editor still running fails close and stays charged.
  - docs/manual-gates/M3.md gains the check "Save then close".
- A headless session keeps the slot's scene list (A8). A headless Editor closed gracefully empties
  `Library/LastSceneManagerSetup.txt`, so the slot's next GUI Editor would open an Untitled scene.
  - `upool open --headless` keeps the file in `~/.upool/pools/<repo-key>/`, named after the slot,
    and drops the copy if the open fails.
  - `upool close` puts it back once a headless Editor upool opened has exited, then deletes the
    copy, and says so in `scene_list_restored`. GUI sessions do neither.
  - docs/manual-gates/M3.md gains the check "Scene list".
- `upool release` saves and closes the Editor upool opened in the slot, as `upool close` does,
  before it judges the slot clean. The Editor's unsaved work lands in the slot, which a change then
  parks.
  - A running Editor upool did not open fails release, which closes only Editors it opened.
  - A save that fails stops release with the slot still leased.
  - `--json` gives the closed Editor as `editor`.
- `upool take` skips a slot whose Editor the ledger records as running (`editor-running`).
  docs/manual-gates/M3.md gains the check "Release with an Editor".
- `upool doctor` checks the ledger's Editors against the process table, as `editors` lines. An
  Editor whose process is gone fails, since the ledger still charges it.
  - With `--fix`, doctor takes it out of the ledger. It deletes its slot's `Temp/`, whose leftover
    lock file makes Unity refuse the project, only when `unity status` lists no Editor in the slot.
  - doctor also reports `unity license status` as a `unity-licence` line: information, which warns
    only when the licence is not active.
  - The verb table and docs/contracts.md (c) gain `license status`. docs/manual-gates/M3.md gains
    the check "Crash recovery".
- The lane guard: `upool hook pre-tool-use`, which `upool init` registers in the project's
  `.claude/settings.local.json` for `Edit|Write|NotebookEdit`, with `"onFailure": "block"` (A26).
  - It denies a write to a `.unity`, `.prefab`, `.asset` or `.meta` file in a slot whose lease is in
    the script lane, with a reason naming `upool take <branch> --lane scene`. It lets everything
    else through, paths outside every slot included.
  - A hook that fails exits 1, which `onFailure` turns into a denial. Shell commands that write
    files are not seen.
  - A project registered earlier gets the guard from `upool init` run again; until then `doctor`
    fails `hook-settings` naming it.
  - docs/manual-gates/M3.md gains the check "Lane guard".
- `docs/manual-gates/M3.md`, M3's manual gate, in run order, on the spike's Mac and project.
  - "Before you start" builds upool, allows a fourth slot with `UPOOL_MAX_SLOTS=4`, and runs
    `upool init`, which registers the lane guard.
  - Checks 1 to 6 and 10 and 11 are the M3 issues' own: VCS set-up, open, save then close,
    first-call timeout, scene list, crash recovery, lane guard, and release with an Editor.
  - Checks 7 to 9 are the end-to-end ones:
    - three Editors open, and a fourth refused naming `max_editors`;
    - each desktop session's `unity command eval` landing in its own slot's Editor while three run;
    - a second cold-import open waiting for the first.
  - #86's capture procedure is kept as an appendix.

## [0.2.0] - 2026-10-21

### Added

- `upool init` registers upool's hooks in the project's own `.claude/settings.local.json`, for
  `WorktreeCreate`, `WorktreeRemove` and `SessionStart`: one matcher group each, with no matcher,
  whose handler runs `upool hook <event>` in exec form (`"args": ["hook", "<event>"]`, so no shell
  splits upool's path), by the path this binary was found through on `PATH`, symlinks kept, so a
  Homebrew install's `/opt/homebrew/bin/upool` survives `brew upgrade`. No script stands between the
  hook and upool: the desktop app's helper runs a binary under `~/Documents`, though it cannot read
  a file there (#163; docs/contracts.md A24), and it runs the hooks a project registers, skipping
  only its config overlay and auto-trust (A26; #172). Every other key, group and hook in the file is
  kept, in the order written; upool's own earlier entries, any handler that runs `upool hook` by any
  path, in exec or shell form, are replaced where the first of them was. The write is atomic, keeps
  the file's mode (0600 for a new one) and goes through a link to the file it links to. A file that
  is not JSON, or whose `hooks` is not an object of arrays, is refused before `init` writes
  anything, as is a `PATH` with no `upool` that is the binary running and a `HOME` in a `Documents`,
  `Desktop` or `Downloads` folder, where the hook helper could not read the state under `~/.upool`.
  `init` registers the hooks last, after the registry, and never writes `~/.claude/settings.json`.
- `upool init` installs the upool skill, `assets/skill/upool/SKILL.md`, in the project at
  `.claude/skills/upool/SKILL.md` and `.agents/skills/upool/SKILL.md`, and upserts upool's marked
  block into its `AGENTS.md` as into its `CLAUDE.md`; the confirm's agent-file copy carries them
  into the slots. The skill is short and operational: pass `UNITY_PROJECT_PATH` positionally to
  `unity test`, `run`, `build`, `close` and `cache key`; `save_all` before `close`; no hand-edited
  scene YAML while a live Editor is reachable; re-query after a timeout before retrying; open your
  scene explicitly after a headless session; and a subagent that needs Unity takes its own slot with
  `upool take` and releases it. An `AGENTS.md` whose markers do not pair is refused before anything
  is written. On an already registered repository `init` installs the blocks, the skill and the
  hooks again, rewriting only what differs, so an upgraded upool refreshes them, and does nothing
  else. There is no `upool setup` (A26): `~/.config/upool/config.toml` is read when it exists, and
  nothing writes it.
- `upool doctor` checks the hook installation of the pool it runs in: `hook-settings` fails unless
  the project's `.claude/settings.local.json` registers `upool hook <event>` for each event, in exec
  form with upool an absolute path, and each upool it registers is an executable file, wherever it
  is; and `hook-provenance` warns when `~/.claude/settings.json` registers upool's hooks, which
  would run for every repository and twice in a pool, or when a registered repository's committed
  `.claude/settings*.json` does (A26).
- `upool run <name> -- <cmd...>`, the agent-agnostic launcher: it takes a slot as `take <name>`
  does, runs the command in it with the slot as its working directory and `UNITY_PROJECT_PATH`
  (and `PWD`) set to it, forwards SIGINT and SIGTERM to it, releases the slot when it exits with
  `--if-lease-id` of its own lease (clean → ready, dirty → parked), and exits with the command's
  status, or 128 plus the signal's number when a signal ended it. The lease's holder is `run`'s
  own process, so a `run` that is killed leaves a lease the next `take` can reclaim; off macOS,
  where process start times are unsupported, the lease has no holder. The command keeps upool's
  standard streams; `run` says what it took and released on stderr. A command that does not
  start fails `run`, and its slot is still released.
- `upool hook worktree-create` decodes the request on stdin leniently and tells a subagent's,
  by `prompt_id`, from a session's, desktop or CLI by `transcript_path` (docs/contracts.md (a)).
  A subagent gets an ordinary worktree, detached at the repository's HEAD, at
  `<cwd>/.claude/worktrees/<name>`, as Claude Code would have made it; if `cwd` is in a
  registered pool, matched as A13 says, the pool's `state.json` records it under
  `agent_worktrees` with its parent session and the hook's parent PID, and a worktree that cannot
  be recorded is removed again. The hook prints only the path. `registry.Containing` is the A13
  match: a registered main checkout or any directory in it but its `.claude/worktrees`, the
  innermost of nested ones.
- `upool hook worktree-create` routes a session's request by its `cwd`, matched as A13 says. A
  session in a repository upool does not manage, or in one of a pool's slots, gets the
  pass-through worktree, `git -C <cwd> worktree add <cwd>/.claude/worktrees/<name>` on a branch
  named `<name>`, as Claude Code would have made it, and the hook prints its path; it opens no
  file in the repository, since the desktop app's hook helper could run only git and stat paths
  under `~/Documents`.
- `upool hook worktree-create` gives a session in a pool one of its slots: the first ready slot, or
  else a `needs-reset` one (A5), that is still on disk and in `git worktree list`, leased
  unconfirmed with the stdin `session_id` as holder (any `local_` prefix stripped) and its `name` as
  `name_hint`. It prints only the slot's path, and first ends the pool's unconfirmed leases older
  than `confirm_timeout`. With no slot free it tries again once a second for 20 s (A11), then exits
  1, which aborts the session, with a message naming `upool refresh`. It opens no file under the
  repository: slots are checked by a stat and git alone, and `confirm_timeout` comes from the user
  file, the environment or the default, never from `.upool.toml`.
- `upool refresh`, the top-up after a handout, run from a pool's checkout. It records itself as the
  pool's `refresh_job` (its PID and start time) and clears it when it ends; with a live job already
  recorded it exits 0 and does nothing. It resets each `needs-reset` slot to `ready` (define-order
  noise reverted, `git checkout --detach <base>`, `git clean -fd`, the cache key compared across
  it), under `~/.upool/lock` so that the create hook cannot hand the slot out meanwhile, and leaves
  one that has become dirty as it is, saying so. Then it clones, seeding as `take` does, until the
  pool has `ready` slots ready, counting `creating` and `warming` ones, or `max_slots` slots, or no
  seed qualifies, and says which stopped it. The session-start hook starts it after each startup it
  confirms, detached in the pool's main checkout, in a session of its own, with stdin from
  `/dev/null` and its output appended to `~/.upool/pools/<repo-key>/refresh.log`. `status` shows the
  job while its process is alive, and `status --json` gains `refresh_job` in every pool. The seed
  chooser's reset of a `needs-reset` seed is now the same reset, so it too leaves a dirty slot alone
  and compares the cache key.
- `upool hook worktree-remove` ends a slot's lease when the desktop app archives its session: it
  finds the slot by its canonical path, which the app may hand back lowercased, judges it with git
  reads alone (`git status --porcelain`, and `git for-each-ref --contains HEAD`, so a commit on no
  branch is dirty), and marks a clean slot `needs-reset` and a dirty one `parked`, each status line
  on stderr, clearing the lease and setting `last_used`. Define-order noise counts as clean but is
  left for the deferred reset: git writes from the app's hook helper are untested. The hook exits 0
  whatever happens, its errors on stderr. `pool.DirtyBesideNoise` is the clean test without the
  revert.
- `upool hook worktree-remove` removes a pass-through worktree, any worktree that is no pool's
  slot, when it is clean as a slot would be: `git -C <cwd> worktree remove <worktree_path>`,
  without `--force`, after reverting define-order noise, so git still refuses anything else. Its
  branch and commits stay. A dirty one is kept, with a line on stderr per reason, and a path that
  is already gone is nothing to remove; the hook exits 0 every way (A22).
- `internal/pool` gains the create hook's take, `UnconfirmedTake`, for the hook's pooled branch
  (#78): it hands out a ready slot, or else a `needs-reset` one (A5), never clones, and leases it
  unconfirmed with no holder PID and the request's name as `name_hint`. A lease on a `needs-reset`
  slot is marked with the new `reset_pending` key, the maintainer's answer to the question #75
  raised (A23).
- An unconfirmed lease older than `confirm_timeout` (default 60 s) now ends whenever `take`,
  `status` or `doctor` reads its pool: its slot goes back to `ready`, or to `needs-reset` when
  `reset_pending` says its deferred reset never ran, and a line says so (a warning from `status` and
  `doctor`, progress from `take`). `status` and `doctor` therefore write `state.json` when they end
  a lease, and only then. state.json gains `reset_pending` in every lease; an older upool refuses
  the unknown key.
- `upool take --confirm <path>` confirms the create hook's lease on the slot at path, matched by its
  canonical path, as the SessionStart hook will run it: it runs the deferred reset of a slot handed
  out from `needs-reset` (define-order noise reverted, `git checkout --detach <base>`,
  `git clean -fd`, the cache key compared across it), makes the lease `leased` and confirmed with
  upool's parent, the session's CLI, as its holder, and replaces the slot's `CLAUDE.md`,
  `AGENTS.md`, `.agents/` and `.claude/` (all but `.claude/worktrees`) with the main checkout's,
  copied with `cp -cR`, so an entry the main checkout lacks goes and relative links stay relative. A
  confirmed lease confirms again and re-copies again. It prints the slot's path; a path that is no
  leased slot exits 1, and so does a slot owed a reset that is not clean, with nothing reset.
- `upool hook session-start` reads the session's slot from stdin `cwd`, matched by canonical path,
  and does nothing for a session in no slot. On `startup` it runs `take --confirm`'s confirm
  in-process, then appends `export UNITY_PROJECT_PATH='<slot>'` to the file `CLAUDE_ENV_FILE` names,
  once however often it runs for the session. On `resume`, `clear` and `compact` it exports the
  variable and, while the slot has a lease, records its parent, the session's CLI, as the lease's
  holder, re-copying no agent file and running no reset (A14). It exports the slot even when the
  confirm fails, prints nothing on stdout, which Claude Code adds to the session's context, and
  exits 0 on every path, with any failure on stderr.
- `docs/manual-gates/M2.md`, M2's manual gate, in run order with the spike's project on the
  spike's Mac: "Before you start" builds upool and makes a pool of two slots; checks 1 to 9 are the
  M2 issues' own (registration, skill, a desktop session landing in a slot, the environment, the
  top-up, archive, subagent worktrees, pass-through and its archive); checks 10 to 13 are the
  end-to-end ones: three sessions in a row, each in a slot at base with the main checkout's
  settings, two live sessions with no unconfirmed lease left a minute later, every handout's
  `worktree=` under 200 ms, and the create hook's wait as #148 measured it. #148's capture
  procedure is kept as an appendix.

### Changed

- No lease takes a `git worktree lock` any more: `upool take` and `upool run` no longer lock the
  slot they lease. The desktop app refuses to remove a locked worktree when its session is archived,
  and runs no `WorktreeRemove` hook for it, so a locked slot never left `leased` (docs/contracts.md
  A27; #181). `release`, the dead-PID reclaim and an unconfirmed lease's expiry still unlock a slot
  git has locked, which frees one an earlier upool locked. `git.Client` loses `WorktreeLock`.

### Fixed

- A release's notes are its section of this file. v0.1.0 was published with an empty body,
  because `.goreleaser.yaml` disabled GoReleaser's changelog step, which is where the notes file the
  release workflow passes with `--release-notes` is loaded (#150).

## [0.1.0] - 2026-10-20

### Added

- `upool --version` prints the version. Any other invocation prints usage to stderr and exits 1;
  until now every invocation printed the version and exited 0.
- `internal/paths`: `Key`, the canonical form every path upool compares goes through (absolute,
  symlinks resolved on the longest existing prefix, cleaned, lowercased on a case-insensitive
  volume), and `Within` for comparing keys. Nothing calls it yet.
- `internal/proc`: `Start`, a process's start time to the microsecond from sysctl
  `kern.proc.pid` (an unsupported error off macOS), and `Alive`, which counts a process alive only
  while its PID and start time both match, so a reused PID reads as dead. The `Checker` interface
  lets later tests inject liveness. Nothing calls it yet.
- `internal/statefile`: `Lock`, the one `flock` on `~/.upool/lock` (creating `~/.upool` with mode
  0700), which waits for the holder and gives up when its context ends; `Update`, a read-modify-write
  of a state file under that lock that writes a temporary file, syncs it and renames it over the
  old one; and `Read`, which needs no lock because every write is a whole-file rename. Nothing calls
  it yet.
- `internal/registry`: the `~/.upool/registry.json` type, decoded strictly (an unknown key is an
  error, and a `schema_version` above 1 is refused with a message to upgrade upool); `Key`, the
  `<repo-key>` (the path's last element, `-`, and 8 hex digits of its SHA-256); `Lookup`, an exact
  match on the canonical path; and `Add`, which registers a path idempotently under the lock.
  Nothing calls it yet.
- `internal/pool` and `internal/ledger`: the `~/.upool/pools/<repo-key>/state.json` types (the
  pool, its slots with the seven lifecycle states as constants, leases, agent worktrees and the
  refresh job) and the `~/.upool/editors.json` type, each with `Load` and an `Update` that rewrites
  the file under the lock. Both decode strictly and refuse a `schema_version` above 1, as the
  registry does; nullable fields round-trip `null`, empty arrays are written as `[]`, and every
  timestamp is written in UTC. The `refresh_job` object's keys, which the contract had left
  unnamed, are `pid` and `pid_start`. Nothing calls them yet.
- `internal/pool`: `Next`, the slot lifecycle of docs/contracts.md (f) as a pure function from a
  slot and an event to the slot's next state: one of the seven states, or `removed` or `missing`.
  The events are the causes in (f), each carrying the facts `Next` cannot read from the slot
  (clean or dirty, holder alive, Editor live, a ready slot available); an event (f) gives no
  transition for is an error naming the state and the event. Nothing calls it yet.
- `internal/git`, the only way upool runs git: a `Runner` interface and its default, `Exec`, which
  runs `git -C <dir>` with `UNITY_SKIP_HOOKS=1` in an environment the caller passes, and refuses a
  relative directory rather than depend on the working directory. On top of it, `Status` parses
  `status --porcelain=v1 -z` (with untracked files listed whatever `status.showUntrackedFiles`
  says), `WorktreeList` parses `worktree list --porcelain -z` (path, HEAD, branch or detached,
  bare, locked and prunable with their reasons), and `HeadReachable` reports whether
  `for-each-ref --contains HEAD` prints a ref, the second half of a clean slot. Nothing calls it
  yet.
- `internal/config`: `Load` resolves each setting from a flag, its `UPOOL_*` variable
  (`UPOOL_MAX_SLOTS`), the repository's `.upool.toml`, `~/.config/upool/config.toml`, then its
  default, and records which one set it. The defaults are `ready` 1, `max_slots` 3,
  `max_cold_imports` 1, `editor_ram_budget_gb` physical RAM / 4, `editor_ram_gb` 2.5,
  `helper_ram_gb` 2, `shrink_after` 14d, `agent_ttl` 24h and `confirm_timeout` 60s; `base` and
  `max_editors` have none. Durations are a whole number and one unit, s, m, h or d. An unknown key
  in either file is an error naming the file and the key, and so is any key in `.upool.toml` but
  `ready`, `max_slots` and `base`. The TOML parser is `github.com/BurntSushi/toml`, upool's first
  dependency. Nothing calls it yet.
- `internal/output`: `Fail` and `NoTarget`, the errors commands return, which carry the exit code
  (`ExitFailure` or `ExitNoTarget`), an upool error code (`COMMAND_FAILED`, the Unity CLI's
  catch-all, or `NOT_IN_SLOT`; every code is a constant there) and a message, and keep both
  through `fmt.Errorf` wrapping. `Render` prints a command's result and returns its exit code: with
  `--json`, only the envelope on stdout, indented as the Unity CLI's are, with the error as its
  one `errors[]` entry; otherwise the data's human form on stdout and each warning and the error
  on stderr after `upool: `. Any other error renders as `COMMAND_FAILED` with exit 1. Nothing
  calls it yet.
- `upool hook worktree-create`, `upool hook worktree-remove` and `upool hook session-start`, what
  the hook scripts will run, print `not implemented` on stderr and nothing on stdout until M2.
  `worktree-create` exits 1; the other two exit 0, as Claude Code's hooks need
  (docs/contracts.md (d)). On success a hook will print exactly the worktree path and a newline.
- The command dispatcher every command plugs into: a table of commands, each with its own flags
  accepted before or after its arguments (`upool take x --json`) and ending at `--`, and `--json`
  on every command, including for a bad flag. Usage lists only the commands that work, so it is
  unchanged for now.
- `internal/unity/fake`, the fake `unity` tests run in place of the Unity CLI: the test binary
  itself, which `fake.Main` turns into the CLI when it runs as `unity`. `fake.Install` puts a
  `unity` symlink to it first on a PATH for the code under test, with a script of replies, each a
  capture from `testdata/captures/unity/` with its variables filled, an exit code and optional
  stderr. Each call logs its arguments, `UNITY_PROJECT_PATH` and working directory, which
  `Calls` returns, and takes the next reply; a call beyond the script fails the test. It never
  chooses an Editor. Nothing uses it yet.
- `internal/testenv`, the harness later tests run upool in: `New(t, opts...)` makes a temporary
  HOME (holding only an empty `.config`) and, beside it, a git repository with one commit on
  `main` holding a fake Unity project: `ProjectVersion.txt` (`6000.4.11f1`), two scripts under
  `Assets/Scripts`, a `ProjectSettings.asset` with a `scriptingDefineSymbols` line, a gitignored
  `Library/` whose `ScriptAssemblies` are newer than every script, and gitignored `CLAUDE.md`,
  `AGENTS.md`, `.claude/settings.local.json` and `.agents/skills/x` with the relative
  `.claude/skills/x` link. `.claude/worktrees` is not ignored, which is `upool init`'s job. Options
  give a stale Library, an open Editor (`Library/EditorInstance.json`), uncommitted changes, and
  a second commit on a `feature` branch so HEAD is one commit past `main`. Paths are canonical;
  `Getenv`, `Setenv` and `Environ` hold the environment (HOME, this process's PATH, no system git
  config and a fixed git identity), and `SetMtime`, `WriteFile` and `Git` change the project.
  Nothing uses it yet.
- `docs/manual-gates/M0.md`, M0's manual gate, with its first check, "Capture the M1 replies":
  the commands that record `unity --version`, `unity cache key` and `claude --version` as new
  captures for M1's `doctor` and staleness checks, and what each must show. `testdata/README.md`
  lists the three captures as pending until a human runs the check and adds them.
- `docs/manual-gates/M0.md`, M0's other four checks, run in order after the first: with the real
  Unity CLI and Hub installed, `go test -race -shuffle=on ./...` passes and starts no Unity
  process; the darwin tests in `internal/paths`, `internal/proc` and `internal/statefile` pass on
  the home volume, which `internal/paths` reports case-insensitive; the tests leave `~/.upool` and
  `~/.config/upool` as they found them; and the M1 captures are committed, with
  `make check-paths check-captures` passing. A last section says what to record on the Build plan
  issue.
- `upool init [--json]`, run inside a Unity project's git repository, registers the project as a
  pool without cloning a slot yet. It refuses, changing nothing, outside a git repository, when
  `ProjectSettings/ProjectVersion.txt` is not at the repository's root (naming a project it finds
  in a subdirectory), when git tracks anything under `Library/`, and while an Editor has the
  project open (`Library/EditorInstance.json` or `ProtocolInstance.json` present). Otherwise it
  adds `.claude/worktrees/` to `.gitignore` unless git already ignores it; takes `base` from
  `UPOOL_BASE`, `.upool.toml` or `~/.config/upool/config.toml`, or else uses origin's default
  branch, or else the current branch, and says which; writes `.upool.toml` with `ready`,
  `max_slots` and `base` if there is none; creates `~/.upool/pools/<repo-key>/state.json` with no
  slots, keeping one already there for the repository; and adds the repository to
  `~/.upool/registry.json`. A repository already registered is reported, and init exits 0.
  Usage now lists it.
- `upool init` refuses a stale Library, changing nothing: when `Library/ScriptAssemblies` is
  missing, or a `.cs` file under `Assets/` is newer than the Editor's last compile, the newest
  assembly in `Library/ScriptAssemblies` or in the build cache's Editor DAG,
  `Library/Bee/artifacts/<hash>E….dag/`, whichever is newer. The build cache counts because the
  Editor copies an assembly into `ScriptAssemblies` only when its content changed, so a pull or
  branch switch that gave scripts new mtimes and no new content left init refusing after any
  number of refreshes (#144); a player build's DAG does not count. The message names the script,
  the assemblies it compared against, and both times, and says to open the project in Unity, let it finish importing
  and compiling, and quit it before running init again. Uncommitted changes do not count as stale.
  `internal/clone` holds the check, which also reads the checkout's HEAD and whether
  `git status --porcelain` is empty, for the clone recipe to record later.
- `upool init` clones the pool's first slot, `slot-1`, from the main checkout once its checks pass,
  and before it registers the repository, using the clone recipe in `internal/clone`
  (docs/contracts.md (g)). The recipe writes the slot to `state.json` as `creating`, owned by the
  running process, before `git worktree add --no-checkout --detach` at the main checkout's HEAD.
  It then runs `/bin/cp -cR` on every top-level entry except `.git`, `Temp`, `Logs`, `obj` and
  `Builds`, and copies `.claude` without `worktrees`. It strips `Library/EditorInstance.json`,
  `ProtocolInstance.json` and `Library/Pipeline`, and runs `git reset -q`. If the main checkout
  had uncommitted changes it reverts them in the slot with `git checkout -- .` and `git clean -fd`,
  and it checks out `base` detached if HEAD is elsewhere. It marks the slot `ready`, recording
  `seed_head` and `seed_dirty`, only once the slot's status is empty, its HEAD is `base`, its
  `.git` file points into `<repo>/.git/worktrees/`, and `git worktree list` lists it. The
  `.gitignore` line and `.upool.toml` that init itself writes are among the changes reverted, so
  the slot has neither until they are committed to `base`. A clone that fails part-way leaves the
  slot `creating`. A pool that already has slots, as after a lost registry, keeps them and gets no
  new one; init lists them. init now also refuses, changing nothing, a `base` that names no commit,
  such as origin's default branch with no local branch of that name. Cloning needs macOS: elsewhere
  init fails when it reaches the clone.
- `upool which [--json]` prints the path of the slot containing the working directory, in any
  registered pool, comparing canonical paths, so `/var` and `/private/var` spell the same slot.
  `--json` gives the slot's `name`, `path` and `state`, its `lease` (`holder`, `lease_id`,
  `confirmed`, `acquired_at`) or `null`, and the pool's `repo`. Anywhere else, including the main
  checkout and an agent worktree, it exits 1 with `NOT_IN_SLOT`. It reads `registry.json` and
  `state.json` under `~/.upool/lock` and writes neither; it takes the lock only when a registered
  main checkout contains the working directory, so it never creates `~/.upool`. It refuses
  arguments. Usage now lists it. `internal/registry` gains `List`, every registered repository.
- `upool status [--all] [--json]` shows the pool containing the working directory (from its main
  checkout, anywhere under it, or inside a slot): a line naming the main checkout and its base,
  then a table of its slots with their state, lease holder, lease age (two units, such as `45s`,
  `1h5m` or `2d3h`) and whether the lease is confirmed, `-` where a slot has no lease. `--all`
  shows every registered pool, in the order they were registered, separated by blank lines, and
  says `no pools are registered` when there are none. `--json` gives `pools`, each with `repo`,
  `base` and `slots`, each slot with `name`, `path`, `state` and the `lease` `which` reports, or
  `null`; one pool and `--all` have the same shape. Outside every registered pool, status without
  `--all` exits 1 with `COMMAND_FAILED`. Like `which`, it compares canonical paths, writes nothing
  and never creates `~/.upool`. Usage now lists it.
- `upool init` adds upool's instruction block to the repository's `CLAUDE.md`, creating the file
  if there is none: take a slot with upool, never `git worktree add`; `upool which` finds your
  slot; `UNITY_PROJECT_PATH` is exported and passed positionally to `unity test`, `run`, `build`,
  `close` and `cache key`; `unity command save_all` before `unity close`. The block sits between
  `<!-- upool:begin v1 -->` and `<!-- upool:end v1 -->` lines and is appended after a blank line.
  A later init replaces a copy of the same or an older version in place, keeps one of a newer
  version, and leaves every byte outside the markers as it was; a symlinked `CLAUDE.md` stays a
  link. A `CLAUDE.md` whose markers do not pair into one block is refused, naming the lines,
  before init writes anything. `--json` reports `claude_md_block`: `created`, `inserted`,
  `replaced`, `unchanged` or `kept_newer`. A tracked `CLAUDE.md` that init changes is reverted in
  the first slot with init's other uncommitted edits until the block is committed. The block's
  text is `assets/claude-md-block.md`, embedded by the new `assets` package, and the upsert is
  `internal/block`.
- `internal/pool`: the define-order noise rule. `Noise` reports whether a worktree's only change is
  the Editor reordering `scriptingDefineSymbols`: `ProjectSettings/ProjectSettings.asset` is the
  only path `git status` reports, modified in the worktree and not staged, every changed line is an
  entry of its `scriptingDefineSymbols` mapping, and each platform has the same symbols in another
  order. A define added, removed or replaced, any other changed line, spacing or indentation in that
  file, a staged change, or a change or untracked file anywhere else is not noise. `RevertNoise`
  checks that one file out when it is noise and changes nothing otherwise. `internal/git` gains
  `DiffSides`, the index's and the worktree's versions of a file read through one full-context
  `git diff` (so the rule needs nothing but git, as the remove hook will), and `CheckoutPath`.
  Nothing calls them yet; `release` and the remove hook will.
- `upool doctor [--json]` checks the pool containing the working directory, found as `status`
  finds it, and prints the main checkout and then one line per check: `pass`, `warn` or `fail`,
  its name and a one-line reason. Any failure exits 1 with `COMMAND_FAILED` naming the failed
  checks; a warning alone exits 0. `--json` gives `repo` and `checks`, each with `name`, `result`
  and `reason`. The checks are:
  - `gitignore`: git ignores `.claude/worktrees`.
  - `library`: git tracks nothing under `Library/`.
  - one per slot: the slot is a directory on disk, `git worktree list` lists it, and its `.git`
    points back into the main checkout's `.git/worktrees/`. `creating` slots are skipped.
  - `clone-sharing`, on macOS only: `.claude/worktrees` is on APFS and on the main checkout's
    device, and a `cp -c` clone of a 128 MB scratch file there costs less than half of it in free
    space: the median of three clones, so that one disturbed by other disk activity does not
    decide. Every scratch file is removed afterwards.
  - `state-volume`: warns when `~/.upool` resolves into `~/Library/CloudStorage` or
    `~/Library/Mobile Documents`, or, on macOS, sits on a network volume, where `flock` is advisory.
  - `leases`: warns about a lease with no holder PID older than `agent_ttl`.

  Outside every registered pool, doctor exits 1. `internal/paths` gains `StatVolume` (macOS), and
  `internal/clone` gains `ProbeSharing` (macOS) and exports `CheckBacklink`. Usage now lists
  doctor.
- `upool doctor --fix` repairs what is safe to repair. A `creating` slot is now checked by its owner
  process. It passes while that process is alive at its recorded start time, and fails as an
  interrupted clone once the process is gone. `--fix` removes an interrupted clone: its worktree
  registration with `git worktree remove --force` if git lists it, its directory, and its entry,
  refusing any path outside `.claude/worktrees`. A `ready` slot with no lease whose directory is
  gone fails, as before, and the reason now says `--fix` drops it. `--fix` runs
  `git worktree prune` and drops the entry, so that a later clone replaces it. A fixed check
  passes with a reason that starts `fixed:`. `--fix` never touches a leased, unconfirmed, parked
  or `needs-reset` slot, nor a slot whose directory is still on disk. `internal/git` gains
  `WorktreeRemove` and `WorktreePrune`.
- `upool doctor` checks the Unity CLI's and Claude Code's versions. It runs `unity --version` and
  `claude --version`, found on the caller's `PATH` and bounded at 10 s each, and reads the version
  as the captures print it (`1.0.0-beta.13`, `2.1.299 (Claude Code)`). The checks `unity-cli` and
  `claude-code` fail below 1.0.0-beta.13 and 2.1.295, compared by semantic-versioning precedence:
  beta.12 is below beta.13, beta.100 above it, and 1.0.0 above every 1.0.0 prerelease. They also
  fail when the version cannot be read or `--version` fails, and warn when the tool is not on
  `PATH`. The fake `unity` in tests (`internal/unity/fake`) now also answers as `claude`, from
  `testdata/captures/claude/` (`InstallClaude`), and `Reply.Replace` replays a copy of a capture
  with a value substituted.
- `upool take <name> [--base REF] [--holder ID] [--timeout S] [--json]` leases a ready slot of the
  pool containing the working directory and prints its path and nothing else. `--json` gives
  `path`, `slot`, `branch`, `lease_id` and `repo`. `<name>` is a branch: take checks it out in the
  slot, creating it from `--base`, or the pool's base, when it does not exist. A name git would
  refuse is refused first. So is a branch git already has checked out in a worktree, the main
  checkout included: the error names that worktree, and nothing is leased.
  - **Choosing a slot.** Under `~/.upool/lock`, take hands out the first `ready` slot whose
    directory exists, which `git worktree list` lists, and whose backlink checks out.
  - **The lease** gets a random `lease_id`, `holder` from `--holder`, the slot's
    `worktree_path`, no holder PID, `acquired_at`, `confirmed` true and `lane` `script`. With
    the lock dropped, take runs `git worktree lock --reason "upool lease <id>"`. If the lock or
    the checkout fails, the lease is undone.
  - **When no slot is ready,** take prints each slot's skip reason to stderr: `creating`,
    `warming`, `leased`, `unconfirmed`, `parked`, `needs-reset` or
    `missing-from-worktree-list`. It retries once a second until `--timeout` seconds
    (default 0) have passed, then exits 1.

  take does not clone a slot yet. Usage now lists it. `internal/git` gains `CheckBranchName`,
  `BranchExists`, `CheckoutBranch`, `CheckoutNewBranch`, `WorktreeLock` and `WorktreeUnlock`.
- `upool path <name> [--json]` prints the path of the slot that has the branch `<name>` checked out,
  found in `git worktree list` in the main checkout of the pool containing the working directory
  and compared by canonical path, so `/var` and `/private/var` spell the same slot. `--json` gives
  what `which` gives for that slot. With no slot on the branch, including when only the main
  checkout or a worktree that is not a slot has it, path exits 1 with the new `NO_SUCH_SLOT` code,
  naming the worktree that has it. It writes nothing. Usage now lists it.
- `upool release [path|name] [--if-lease-id ID] [--force] [--json]` returns a leased slot to the
  pool.
  - **The target** is a path (an argument naming an existing directory), a branch checked out
    in a slot, or the slot containing the working directory.
  - **Refusals.** It refuses a slot that is not leased. It refuses a lease whose holder process
    is alive unless `--if-lease-id` names that lease or `--force` is given. With `--if-lease-id`
    naming another lease, it changes nothing and exits 1.
  - **Clean or dirty.** It reverts define-order noise, then judges the slot clean as
    docs/contracts.md (f) defines it.
  - **A clean slot** is checked out at base detached and gets `git clean -fd` (never `-x`, so
    the ignored `Library/` stays). It is unlocked and marked `ready` with its lease cleared and
    `last_used` set. The branch it was on is kept, commits and all.
  - **A dirty slot** is parked: unlocked, lease cleared, and nothing in it changed. A warning on
    stderr names each `git status --porcelain` line, or "HEAD is on no branch".

  `--json` gives `slot`, `path`, `state`, `repo` and, for a parked slot, `dirty`. Usage now
  lists it.
- A lease whose holder process died is reclaimed. A clean slot gets the release reset and is
  marked `ready`; a dirty one is `parked` and unlocked, with nothing in it changed.
  - **When:** `upool take` reclaims before each try at choosing a slot, and says on stderr what
    it reclaimed or parked. `upool doctor --fix` reclaims too, and reports `fixed:` on the
    slot's line.
  - **Reporting only:** without `--fix`, doctor warns on the slot's line that the next take or
    `--fix` reclaims it. `status` reclaims nothing.
  - **What counts as dead:** a holder is dead when `internal/proc` finds no process with its PID
    at its recorded start time, so a reused PID counts as dead.
  - **What is never reclaimed:** a lease with no holder PID (a bare `take`), a lease with no
    recorded start time, and a slot that `~/.upool/editors.json` shows a live Editor in.

  `internal/pool` gains `Reclaimer`, and `Dirty`, `ResetToBase` and `Unlock`, the reset that
  release and the reclaim now share.
- `upool take` clones a slot when it can hand none out, `--no-create` was not given, no slot is
  `needs-reset`, and the pool is below `max_slots`. It then leases the new slot.
  - **The seed** is chosen as docs/contracts.md (g) step 0 and A19 say: the first candidate with
    no live Editor (by `~/.upool/editors.json` or the Editor's instance files) whose Library
    passes the staleness check. Candidates come in this order: the freshest ready slot (the one its
    Editor compiled last, as the staleness check reads it), a `needs-reset` slot after its reset, then the main checkout.
  - **A slot seed** is held `warming`, owned by take, while it is copied, then returns to
    `ready`.
  - **The clone** releases the lock during the copy and reports progress on stderr.
  - **No clone:** with no seed qualifying, or at `max_slots`, take says why on stderr once and
    waits or fails as for a full pool.

  `--no-create` keeps the wait-or-fail behaviour. `internal/clone` gains `Seeder` (`Choose`,
  `Done`, `ErrNoSeed`). `Recipe` gains `MaxSlots`, which refuses a clone past `max_slots` under
  the lock with `ErrPoolFull`. `internal/ledger` gains `LiveIn`, which the reclaim now uses too.
- The clone recipe's step 7 and `release`'s reset compare the slot's `unity cache key` before and
  after the checkout.
  - **The call** is `unity cache key "<slot>" --format json`, with the path positional and never
    `--project-path`, which `cache key` rejects.
  - **A changed key** sets the slot's `reimport_pending` and warns that its next open is a large
    reimport, on stderr from `take` and in the warnings of `init` and `release`.
  - **A key that cannot be read** leaves `reimport_pending` as it was, with a warning.
  - **No `unity` on `PATH`:** nothing is compared, and nothing is said, since `doctor` reports a
    missing Unity CLI.

  `internal/unity` gains `CacheKey`, this one verb's entry point until M3's verb table.
  `internal/clone` gains `KeyCheck` and `Recipe.Keys` and `Recipe.Warn`. `internal/testenv` now
  puts only git on its `PATH`, so that no test reaches this machine's Unity CLI.
- `upool init --slots N` clones N slots now, from 1 to `max_slots`.
  - **Seeds:** slot-1 comes from the main checkout, and the rest are seeded as A19 says, normally
    from slot-1, which is held `warming` while it is copied.
  - **Config:** it writes nothing about N to `.upool.toml` or the user config; keeping slots
    ready is `ready`'s job.
  - **Refused, before init writes anything:** `--slots` outside 1 to `max_slots`.
  - **Output:** the human form names each slot's seed. `--json` now gives `slots`, a list, each
    with its `seed`, in place of `slot`.

  Every command now answers `-h` and `--help` with its usage line and flags on stdout, exiting 0;
  `init`'s says that slots beyond `ready` become `prune` candidates once idle for `shrink_after`.
- `docs/manual-gates/M1.md`, M1's manual gate. Seven checks, run in order with the spike's
  project on the spike's Mac:
  1. `upool init` clones slot-1 in about 26 s for under 100 MB, clean and with the agent files.
  2. slot-1's first batch open imports about one asset and compiles nothing.
  3. `status`, `take`, `which`, `path` and `doctor` agree.
  4. `release` resets a clean slot, keeping the branch's commit and the Library, and parks one
     with an untracked file.
  5. `take` clones nothing while the main checkout's Editor is open, and clones slot-2 from it
     once it is closed.
  6. `release` parks a commit on no branch.
  7. `doctor` reports a clone interrupted with Ctrl-C, and `doctor --fix` removes it.

  Sections before and after say how to start, what to record on the Build plan issue, when to
  tag `v0.1.0`, and how to resolve the two slots the gate leaves parked.
