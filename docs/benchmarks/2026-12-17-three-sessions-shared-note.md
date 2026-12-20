# 2026-12-17: three sessions, shared note

## Run

| Field | Value |
|---|---|
| Date | 2026-12-17, 19:31Z to 2026-12-20, 05:41Z: a work phase of 35 minutes, two days in review, then the landings |
| upool | 0.8.0 (Homebrew) |
| Unity Editor | 6000.4.11f1 |
| Unity CLI | 1.0.0-beta.13 at the start, 1.0.1 by the end; it was updated during the run, not by it |
| Claude Code | 2.1.345 in the desktop app, in every session; the `claude` CLI that `doctor` checks is 2.1.305; sessions on Opus 5.5 at extra effort, `auto` permissions |

## Machine class

| Field | Value |
|---|---|
| Chip | Apple M1 Max |
| Memory | 64 GB |
| Disk | SSD, APFS |

## Project size class

| Field | Value |
|---|---|
| Library size | 9.1 GB |
| Library files | 72,712 |
| Assets | 6,048 |

## Workload shape

The same project and machine as the first record,
[2026-11-03-three-sessions-shared-prefab.md](2026-11-03-three-sessions-shared-prefab.md): a
networked first-person game. Three sessions, each on one issue, started together in one turn by
the desktop app, each with a worktree so that upool's create hook handed it a slot. Each was
briefed to open its Editor with `upool open`, in the mode its work needed, to close it once its
pull request was open, and to host on its own port. An orchestrating session in the main checkout
measured from outside and opened no Editor.

- **Session A** replaced the colliders on two prefabs with two new mesh assets it generated,
  through its GUI Editor, and checked them in play with a development build of the project as its
  second peer.
- **Session B** added a development-only command that reports what those colliders would stop,
  with a development build as its second peer, in a GUI Editor.
- **Session C** added editor-side validation rules over the project's assets, with limits tuned
  against A's colliders, in a headless Editor. It needed no second peer.

Shared files: all three edited one agent-guidance note; B and C both edited the project's
top-level guidance file. Only A wrote the prefabs and mesh assets; B and C depended on them, B
for what its command reports and C for its limits. Changes landed in the order A, B, C, each
later session merging main in and re-checking against A's colliders before it landed. Every
landing waited on review by the maintainer, so the slots stayed leased for two days.

## Measurements

### Time to ready, per slot

| Slot | Session start to Editor ready | `open`'s `ready` step, when `upool open` opened it |
|---|---|---|
| A | about 78 s (lease 3.4 s after the start call; the rest the session's reading, then the open) | 37,446 ms (gui) |
| B | about 5.4 min, almost all of it the session's reading and planning before it opened the Editor | 28,621 ms (gui) |
| C | about 69 s, likewise | 24,401 ms (headless) |

The three sessions were started at about 19:33:27Z. The hook log has the three `WorktreeCreate` runs
ending at 19:33:30.80, .84 and .86, 16 to 21 ms each, with outcome `slot`, and the three
`SessionStart` runs half a second later with outcome `context`.

### Probe latency

Not measured. The orchestrator ended its turn after starting the sessions and was woken only once
all three had finished their first round, so neither the one-Editor nor the three-Editor probe
was taken. Nothing in the sessions' reports suggests a slowdown: none reported a Unity call that
timed out or ran slow for upool's sake.

| Editors up | Call 1 | Call 2 | Call 3 |
|---|---|---|---|
| 1 | not measured | not measured | not measured |
| all (3) | not measured | not measured | not measured |

### Memory per Editor

Budget, all defaults with no user config: `editor_ram_budget_gb` 21.3 (a third of 64 GB),
`editor_ram_gb_gui` 6, `editor_ram_gb_headless` 2.5, `helper_ram_gb` 2, `max_editors` 6
(derived). Refused: none. Queued: none; every `admit` took 5 to 8 ms. The two GUI Editors and the
headless one were charged 14.5 GB, plus the 2 GB helper allowance, against 21.3.

Each cell is the Editor's resident size with its children's, one level down, summed, in GB.
"All ready" is 19:38:47Z, as B's Editor came up; "midway" 19:45:22Z; "before the end" 19:51:34Z,
eleven seconds before the first pull request opened.

| Editor | All ready | Midway | Before the end |
|---|---|---|---|
| A (gui) | 4.72 | 5.04 | 4.66 |
| B (gui) | 2.24 | 5.13 | 4.92 |
| C (headless) | 2.19 | 2.34 | 4.34 |
| total | 9.2 | 12.5 | 13.9 |

The 30-second sampler's peak total over the whole run was 14.7 GB, at 19:46:23Z, against 14.5
charged. Peaks per Editor: A 5.88 GB (gui); B 5.38 GB (gui, in its landing round) and 1.97 GB
(headless, in its review round); C 5.00 GB (headless). Both GUI charges held. C's did not: its
headless Editor ran every validation rule over every asset, sampling each animation clip of each
character and drawing contact sheets on the GPU, and stood above its 2.5 GB charge in 56 samples
across its rounds, about 28 minutes in all, at up to twice the charge. The total held only because the GUI
Editors ran under theirs.

### The shared files

- **The agent-guidance note (A, B and C).** Each session edited it, a paragraph of its own plus
  the note's verification stamp. A landed first. B merged main in when asked: git reported one
  conflict, in the stamp paragraph, which B's session resolved by keeping both sides, about a
  minute and a half after the message (merge commit at 00:18:28Z). C merged main in, now holding
  both A's and B's lines, when asked: one conflict in the same paragraph, resolved the same way
  about a minute after the message (00:56:33Z). The orchestrator read each merged note and found
  both earlier sessions' lines kept, each once.
- **The top-level guidance file (B and C).** No conflict: C's edit was made after it had merged
  B's.
- **The prefabs and mesh assets (A, read by B and C).** Only A wrote them, through its Editor. B
  and C each re-ran their checks against them after A landed: B its command on both peers, which
  agreed between the peers on the new colliders; C its rules, whose fit limit it changed to
  a measure the new colliders could meet. That was a data dependency, not a shared write, and
  nothing in upool sees it; the landing order and the briefs carried it.
- **The lane guard** saw 46 `Write` and `Edit` calls, all outcome `none`; every asset write was
  the Editor's, which it does not see.

### Second peers

A and B each built a development build of the project and joined it to their own Editor as host,
each on its own port; C needed none. In the work phase a player was up from 19:46:23Z to 20:06:13Z,
and both sessions' players were up at the same time from 19:48:30Z to 19:50:33Z, with all three
Editors up. In the review and landing rounds A's peer ran from 23:37Z to 23:44Z with A's GUI
Editor and B's headless one up, and B's from 00:20:55Z to 00:22:57Z with its own GUI Editor alone.
Nothing refused or delayed a peer; no session's game joined another's. The sampler counts any
player of the project, so the players it saw on the two days between, with no slot Editor up, were
outside the run.

### upool's step timings

All of the run's lines from the timings log. `refresh` lines have no slot; the hooks' take and
release log nothing. The work phase ran 19:33Z to 20:08Z on 12-17; the review round 23:13Z on
12-19 to 00:04Z on 12-20; the landings after that; C's last round, after review, at 02:06Z.

| Time (Z) | Operation | Slot | Steps (name: ms) | Total ms |
|---|---|---|---|---|
| 19:31:11 | refresh --fetch, `UPOOL_READY=3` | - | mirror 1280, clone 26018, clone 24326 | 52,754 |
| 19:33:31 | refresh (hook top-up) | - | mirror 0 | 40 |
| 19:33:31 | refresh (hook top-up) | - | mirror 0 | 58 |
| 19:33:31 | refresh (hook top-up) | - | mirror 0 | 33 |
| 19:34:07 | open, gui | A | admit 5, ready 37446 | 37,452 |
| 19:34:12 | open, headless | C | admit 7, ready 24401 | 24,414 |
| 19:38:23 | open, gui | B | admit 5, ready 28621 | 28,626 |
| 19:51:55 | close | B | save_all 1283, close 1734 | 3,018 |
| 19:59:41 | close | C | save_all 326, close 1069 | 1,396 |
| 20:08:40 | close | A | save_all 975, close 1315 | 2,292 |
| 23:23:43 | open, gui | A | admit 8, ready 38049 | 38,058 |
| 23:39:28 | open, headless | B | admit 7, ready 17060 | 17,075 |
| 23:47:21 | close | A | save_all 1054, close 1628 | 2,683 |
| 00:03:39 | close | B | save_all 88, close 982 (an untitled scene skipped) | 1,070 |
| 00:18:54 | open, gui | B | admit 8, ready 24787 | 24,795 |
| 00:24:08 | close | B | save_all 1156, close 5008 | 6,166 |
| 00:56:33 | open, headless | C | admit 8, ready 19362 | 19,377 |
| 01:06:54 | close | C | save_all 1284, close 1610 | 2,894 |
| 02:06:09 | open, headless | C | admit 6, ready 23466 | 23,479 |
| 02:15:12 | close | C | save_all 1332, close 1566 | 2,898 |
| 05:41:15 | refresh (after the archives) | - | reset 850, reset 859, mirror 1884 | 3,647 |

Both clones were seeded from a warm slot, at 24.3 and 26.0 s, as on the first run (26.5 s). Every
close succeeded, in 1.1 to 6.2 s; the slowest followed a development build and play on two peers.

## Against the first run

| | First run | This run |
|---|---|---|
| Stops before the first session | two (a re-warm's failed close; the create hook held an hour by a consent prompt) | none |
| Lease after the start call | 24 s and 41 s | 3.4 s, all three at once |
| Session start to Editor ready | 84 s, 5.5 min, 8 min | 69 s, 78 s, 5.4 min |
| `open`'s `ready`, first open | headless 8.6 s; gui 20.8 and 21.2 s | headless 24.4 s; gui 28.6 and 37.4 s |
| `open`'s `ready`, reopens | gui 6.7 to 12.8 s | headless 17.1 to 23.5 s; gui 24.8 and 38.0 s |
| Probe | under 0.13 s after the first call, with one Editor or three | not measured |
| Peak memory, all Editors | 19.0 GB, three GUI Editors at 6.1 to 6.5 GB each | 14.7 GB: two GUI Editors under their 6 GB charge, one headless at 4.3 GB against 2.5 |
| Closes | 1.3 to 11.2 s, one failed on a Save panel | 1.1 to 6.2 s, none failed |
| Editors left open after a pull request | two, for 2 h 50 min | none; each closed 5 to 22 s after its pull request |
| End of run | archives deleted the slots and wedged the pool | archives released two slots; one already gone was dropped by `refresh` |

### The first run's eleven items

Each line names the upool issue the first run's friction became, and whether this run met it
again.

- **#277, reclaim a leased slot whose holder is dead and whose directory is gone.** Did not recur;
  exercised. A slot whose directory a merge had deleted (see Observations) showed as `missing` in
  `status` once its session was archived, `doctor` named it and the fix, and the next `refresh`
  dropped it: `dropped slot-1 from the pool, since its holder, process N, is gone and its directory
  is not on disk`. No state was edited by hand.
- **#278, log hook invocations; the app's archive behaviour.** Did not recur. The hook log answered
  "did the hook run" for every create, remove and session start. Archiving the three sessions
  through the app's session tool ran `WorktreeRemove` for each within a second, and the app kept
  the two slot directories that still existed.
- **#279, `-automated` and the modes of `open`.** Did not recur. Each session chose its mode for its
  work: GUI for play and builds, headless for tests and the validation runs. The two Editor logs
  left on the machine, both of headless opens, show `-batchmode -automated`; the GUI opens' logs
  were overwritten before they were read.
- **#280, `close --force` and scenes with no path.** Did not recur; exercised once. B's close at
  00:03:39Z printed `warning: not saving open scene 1 of 1 in slot-2's Editor, which is Untitled:
  it has no path, and saving it would open a Save panel; it has no unsaved changes` and closed in
  1.1 s. No Save panel appeared, and no close needed `--force`.
- **#281, close the Editor when the work is done; flag idle Editors.** Did not recur. Every session
  closed its Editor 5 to 22 s after opening its pull request, and again at the end of each later
  round. No Editor was charged during the two days in review.
- **#282, `ready` once an import has settled.** Did not recur: no session reported a call refused
  as still settling after an open. One session saw a single `No Pipeline instance found for
  project` while `unity status` listed its Editor ready, and the retry worked; whether that came
  right after an open was not recorded.
- **#283, creating slots, the refresh and the session's own slot in plain `status`.** Did not
  recur. Each session found its slot marked as its own, and `status` listed each Editor with its
  mode, charge and how long it had been open.
- **#284, branching in a slot.** Did not recur as friction: every session branched as upool's start
  line says, and none ran `git checkout main` in its slot. The branch living in the main
  checkout's refs is what let a merge delete a slot (see Observations), which is new.
- **#285, the Hub warning.** Did not recur: no open printed it.
- **#286, the Documents consent prompt.** Did not recur: every create hook answered in 16 to 21 ms,
  and `doctor`'s `documents-access` check passed before the run.
- **#287, charge by mode.** Did not recur as friction: the budget refused and queued nothing, and
  the total stayed within the charges. The headless charge did undercount one Editor doing heavy
  work, by up to a factor of two (see What this changes for upool).

## Observations

**No stop and no hand for upool.** No session stopped on upool, asked for help with it or retried
a Unity call for its sake, and the orchestrator edited no upool state.

**The merge deleted a slot.** The maintainer's merge of A's pull request, run by the orchestrator
from the main checkout as `gh pr merge --squash --delete-branch` (gh 2.103.3), deleted A's slot
from disk and from `git worktree list`, nine seconds after the merge and before the pull that
followed. The pull request's branch was the branch checked out in that slot, and a slot is a git
worktree of the main checkout, so deleting the merged branch "locally" took the worktree, and its
9 GB Library, with it. No `WorktreeRemove` ran, so upool kept A's lease, and `doctor` failed the
slot as not on disk. No work was lost, since the merge was of the session's pushed head. The cause
was inferred from the timing and git's state, not read from gh's source. B's and C's merges ran
without `--delete-branch`, GitHub's own branch deletion on merge removed the remote branches, and
both slots survived.

**The end of the run returned the pool.** The three sessions were archived through the app's
session tool, one call each. `WorktreeRemove` ran for each within a second:

- for A's missing slot, outcome `failed`, with git's `cannot change to '<slot path>': No such file
  or directory`; `status` then showed it as `missing`;
- for B's and C's, outcome `needs-reset`, the directories kept.

The next `refresh` dropped A's slot and reset the other two in 3.6 s; the pool then had two slots
`ready` on main, and the merged branches could be deleted.

**Slots were held for two days in review.** All three slots stayed `leased` from the pull
requests, on 12-17, to the merges, on 12-20, with no Editor charged between rounds. The cost was
only capacity: with `max_slots` 3 and `ready` 1, a fourth session in that time would have found no
slot.

**Compaction re-gave the context.** Each slot session's context was compacted during the review
and landing rounds, and each `SessionStart` of kind `compact` in a slot ended with outcome
`context`, naming the slot.

**From the sessions' own reports.**

- A session's own poll held an Editor about 23 minutes: B's script waited for test results in JSON
  but the CLI printed a table, so it ran its whole loop for a one-second test run, with its
  headless Editor open at 2.0 GB. upool cannot see why an Editor is open, only that it is.
- Stack traces in a slot named the main checkout's paths: the slot's Library, cloned from a warm
  seed, holds assemblies compiled there.
- The game's player log on this OS is one file for every player of the project, so a session could
  not read its own build's log apart from another session's.
- B's Editor was missing from `unity status` for one sample each at 19:42:50Z and 19:48:30Z, at the
  sampler's 30-second grain, around its play-mode checks; not investigated.

**Smaller.** The hook log's `PreToolUse` lines name the path but carry no `slot` field, unlike the
other events' lines. Not upool's: the GitHub API answered with TLS handshake timeouts several times
on the landing evening, and the orchestrator's CI watcher retried through them.

## What this changes for upool

- **The headless charge fits a light headless Editor, not a heavy one.** Headless Editors running
  tests sat at 1.9 to 2.3 GB, under 2.5; one rendering contact sheets and sampling every
  animation clip reached 5.0 GB, twice its charge, for about half an hour in all. The GUI charge held (peaks
  5.4 and 5.9 GB). The call: keep the defaults, and let the ledger raise a running Editor's charge
  to its sampled size, so the next admission sees what is in use; a fixed charge cannot know what
  a headless Editor will be asked to do.
- **Merging with a local branch deletion can delete a slot.** The call: the hook's skill text, and
  the benchmark skill's landing step, should say to merge without deleting the local branch while
  a slot holds it, or to archive the session first. upool could also make the loss cheaper to
  read: `WorktreeRemove` on a slot whose directory is gone and whose holder is the session being
  removed could drop the slot and say so, rather than fail on git's error, since the next
  `refresh` drops it anyway.
- **Review holds slots.** Two days of three leased slots with no Editor is the normal shape of a
  review cycle. No change to the defaults, but the docs on sizing a pool could say that
  `max_slots` has to cover the sessions in review, not only the ones working.
- **Opens were slower than the first run's.** First GUI opens took 28.6 and 37.4 s to `ready`
  against 20.8 and 21.2 s, and headless ones 17 to 24 s against 8.6 s. Some of that is #282's
  settle wait, which the M6 gate measured at about 2 s; the rest is not explained. The call: log
  the settle as its own step of `open`, so a record can tell the Editor's start from the wait for
  imports.
- **Add the `slot` field to the `PreToolUse` hook lines,** as the other events have.
- **Nothing to change for the eleven items:** none recurred as friction, and #277, #278 and #280
  were exercised on a real pool and held.
- **The probe still has one data point,** the first run's. The next run should take it before the
  orchestrator ends its first turn.
