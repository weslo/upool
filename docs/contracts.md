# upool contracts

The external behaviour `upool` depends on, extracted from [design.md](design.md) and
[spike-report.md](spike-report.md). Every row cites its source. Where the two documents disagree,
the spike report wins and a footnote says so. Fixture names refer to files under
[`testdata/captures/`](../testdata/README.md), except those starting `evidence/`, which are under
[`docs/evidence/`](evidence/README.md). Nothing here is new design except the maintainer's answers
to open questions, cited A4 to A7, A10, A11, A13 to A15 and A17 to A26: they settle what both
documents leave open, and the tables follow them. Every other gap is listed under
[Open questions](#open-questions), not filled.

Citation keys:

| Key | Section |
|---|---|
| D-intro | design.md, opening section "Clone the Checkout, Lease Managed Slots, Budget Editors by RAM" |
| D-commands | design.md, "One binary, a dozen commands, one JSON file per pool" |
| D-clone | design.md, "Why clone the whole checkout rather than check out and clone the Library" |
| D-lifecycle | design.md, "Slot lifecycle: seed only from a Library current at HEAD, refresh on handout, reset without `-x`" |
| D-disk | design.md, "Disk: 0.4 GB per persistent slot; disk is not what limits the count" |
| D-editors | design.md, "Editors: budget by RAM, serialize cold imports as a courtesy, target by variable and by path" |
| D-route | design.md, "Route Claude Code's worktrees through the pool: three branches in one hook" |
| D-env | design.md, "Environment, confirmation and release" |
| D-leases | design.md, "Leases that survive crashes and never reclaim a live tree" |
| D-lanes | design.md, "Lanes: scripts in parallel, scenes one at a time, `.meta` never regenerated" |
| D-unverified | design.md, "What remains unverified" |
| D-build | design.md, "Build in four phases, with the clone recipe first" |
| S§n X | spike-report.md section n, step X (for example S§8 A.7 is §8, row A.7) |
| An | this document, the answer to open question n under [Open questions](#open-questions) (maintainer decision, 2026-10-18) |

## (a) WorktreeCreate and WorktreeRemove stdin

### WorktreeCreate fields by request kind

| Field | Desktop session | CLI `--worktree` session | Subagent | Source |
|---|---|---|---|---|
| `session_id` | UUID of the app's session (the app's log writes it `local_<uuid>`)[^1]; differs from the same session's `SessionStart` `session_id` | CLI session UUID; equal to that session's `SessionStart` `session_id` | the parent CLI session's UUID; same for every subagent of that session | S§2 TB; S§8 "A, session ids"; S§5; S§9 F.3 |
| `transcript_path` | `""` | set, keyed by the repo path | set, the parent's, keyed by the repo path | S§9 "How to tell the requests apart" |
| `cwd` | main checkout | main checkout | main checkout | S§5; S§9 F.3 |
| `hook_event_name` | `"WorktreeCreate"` | `"WorktreeCreate"` | `"WorktreeCreate"` | S§5 |
| `name` | generated from the first prompt plus a 6-hex suffix (`env-project-status-6b702e`); a hint only | user-given (`probe`) | `agent-` plus 17 hex (`agent-a59f8e76142da8348`) | S§7 item 4; S§9 F.3 |
| `scratchpad_dir` | absent | absent | present | S§9 F.3 |
| `prompt_id` | absent | absent | present; equal across subagents of one prompt | S§9 F.3 |
| `agent_id`, `agent_type`, `worktree_name` | absent | absent | absent | S§2 T7.5; S§9 F.3 |
| Process running the hook | parent `Claude.app/Contents/Helpers/disclaimer`, grandparent `Claude.app/Contents/MacOS/Claude`; under `~/Documents` only `ls -d` and `git` worked. A binary there runs, upool's included; a file there cannot be read, so a script there fails (A24). With desktop app 3.1623.0 the hook's parent was `Claude.app/Contents/MacOS/Claude` itself. With 4.4212.0 the hook ran disclaimed: TCC, macOS's privacy framework, asked about upool itself, its responsible process, not about the app; 4.16336.0 keeps the helper at `Contents/Helpers/disclaimer`. The first time upool reads under `~/Documents` there, macOS asks whether upool may access the Documents folder, naming it by its resolved path (a Homebrew install's `Cellar/upool/<version>/bin/upool`, so a new version's binary may be asked about again), and the hook blocks until someone answers, 45 minutes in the benchmark of 2026-11-03. Go's start-up reads the working directory (the `os` package's `Getwd` at init) unless `$PWD` names it, so a hook started with its working directory under `~/Documents` and no such `$PWD` blocks before `main`, as the benchmark's did by the log, with no git request after its own; a git under the hook blocks the same way. The unified log records the prompt as `AUTHREQ_PROMPTING` and its answer as `AUTHREQ_RESULT`, by the request's `msgID`; a request made while the prompt is open logs no prompt of its own. Reading those lines needs an admin account, which reads them without sudo, from the helper too: the log's store, `/var/db/diagnostics`, is `root:admin` mode 750. A platform binary run through the helper, such as `/usr/bin/git`, is denied with no prompt: `Operation not permitted`. The app cancels a session start that has not started within 300 s, and logged the held hook as failed, with no output, 600 s after it began. Inside `main`, the pooled branch gives its first git call 2 s, waits through a prompt the log shows open, for at most 300 s less 5 s, saying so on stderr every 5 s, and otherwise fails at once naming the likely causes. Without an admin account the log cannot be read, which means upool cannot tell, not that no prompt is open: the hook still ends git at its patience and fails at once, but says it could not read the log, which needs an admin account, that macOS may be asking whether upool may access the Documents folder, to answer the prompt if it is showing and then run `upool doctor`, and the other likely causes; and `doctor`'s `documents-access` check reports such a failure, or a dry run its bound ended with no waiting line, as a warning that the prompt may be pending, while a denial still fails it (decision on #286, 2026-11-04, on #298's review). A hook held in Go's start-up `Getwd`, its working directory under `~/Documents` with no `$PWD` naming it, as the app's helper launches it, runs none of that: it can neither wait through the prompt nor report it, and writes nothing to the hook log ((e), "The hook log"). macOS records the answer for upool's binary by its path, so once `doctor`'s `documents-access` check or `init`, which runs it last, has raised the prompt and it is allowed, the hook's start-up `Getwd` succeeds too; that is the fix for the start-up hold, and a new binary, such as each Homebrew upgrade's new `Cellar` path, needs it again (#286; decision on #286, 2026-11-04) | the CLI | the bundled CLI binary (`…/claude.app/Contents/MacOS/claude`), full file access | S§2 TB; S§9 F.2–3; A24; `evidence/exec-probe/hook.txt`; `tcc/documents-prompting.ndjson`, `tcc/documents-result-pending.ndjson`, `tcc/documents-result-allowed.ndjson`; `git/helper-worktree-list.stderr.txt`; `evidence/logs/desktop-consent-stall-main.log`; `evidence/consent-probe/startup.txt`; #286 |
| `CLAUDE_ENV_FILE` | unset | not recorded | not recorded | S§7 (desktop probe log) |
| Fixtures | `hooks/desktop-session-create.json`, `-refused`, `-reuse`; `hooks/sibling-*-create.json`; `hooks/desktop-probe-create.json` | `hooks/cli-session-create.json` | `hooks/subagent-create.json`, `hooks/subagent-create-2.json` | testdata/README.md |

### Telling the kinds apart

| Kind | Distinguishing field | Test | Source |
|---|---|---|---|
| Subagent | `prompt_id` | present; corroborated by `scratchpad_dir` present and `name` matching `agent-<17 hex>` | S§9 F.3; S§9 "What this changes (updated)", subagent row; D-route |
| Desktop session | `transcript_path` | `""` and no `prompt_id` | S§9 "How to tell the requests apart" |
| CLI `--worktree` session | `transcript_path` | non-empty and no `prompt_id` | S§9 "How to tell the requests apart" |

These tests are for `WorktreeCreate`. A session's other requests can carry a `prompt_id` too: the
CLI's `WorktreeRemove` and `SessionEnd`, and `SessionStart` after `/compact`
(`hooks/cli-session-remove.json`, `hooks/cli-session-end.json`, `hooks/session-start-compact.json`;
#148), so a `prompt_id` marks a subagent on a create only.

The hook's three branches (D-route) key on subagent versus not, then on whether `cwd` is inside a
repository in `~/.upool/registry.json` (A13): subagent → `git worktree add --detach
<repo>/.claude/worktrees/<name>`; pooled session → `upool take --no-create --holder <session_id>
--timeout 20`, with the wait A11 sets; anything else → pass-through
`git -C <cwd> worktree add <cwd>/.claude/worktrees/<name>`.
Desktop versus CLI does not change the branch; it is why leases correlate by worktree path, never
by `session_id` (S§7 item 3; D-route).

### WorktreeCreate output and app behaviour

| Rule | Source |
|---|---|
| stdout carries the worktree path and nothing else; every other byte goes to stderr. The app treats a path "selected from multi-line output" as not vouched | D-route; D-commands; `evidence/logs/desktop-probe-main.log` |
| Any non-zero exit aborts the session with `worktree_hook_failed`; there is no fallback to the app's own creation | S§2 T7.6; S§8 A.7; S§8 "What this changes (updated)", hook scope row |
| A path held by a live session is refused: `WorktreeCreate hook failed: hook printed "<path>", which is already in use by worktree "<name>"`, then `worktree_hook_failed`; no `WorktreeRemove` follows a refusal | S§8 A.7; S§9 E.7; `evidence/logs/sibling-slot-main.log`, `evidence/logs/managed-slot-main.log` |
| The app records each session's worktree in `~/Library/Application Support/Claude/git-worktrees.json`, under `worktrees`, keyed by the worktree's name, with its `path` and `leasedBy` the session. The entry is removed when the session is archived or deleted, and kept through a quit and a crash, after which the session can be resumed into the worktree. The app refuses a recorded path to every other session, so the pooled branch passes over a slot the record names (A50) | #192; `evidence/session-end-probe/`; `evidence/session-end-probe/git-worktrees-shape.json`; `evidence/logs/desktop-session-end-main.log` |
| Only a path inside `<repo>/.claude/worktrees` gets the config overlay and auto-trust ("Auto-trusted worktree … (inherited from <repo>)"); elsewhere the log says "hook returned a path outside the managed worktree directory" | S§8 A.5; S§9 E.5; `evidence/logs/managed-slot-main.log`, `evidence/logs/sibling-slot-main.log` |
| The overlay copies only files the slot lacks ("Skipped 3 gitignored .claude files already present") and skips links to directories (21 under `.claude/skills`) | S§9 E.5; S§10 |
| The hooks are registered per project, in its `.claude/settings.local.json` (exec form), by `init` (A26). The app runs a project-scope create hook and uses the path it prints, but skips the per-machine config overlay and auto-trust for the worktree: "hook came from a repo-committed settings tier … (provenance not vouched)". A user-scope hook clears that check, but runs in every repository | S§2 TB; S§8 A.2–3, A.5; A26; `evidence/logs/desktop-probe-main.log`; `evidence/logs/desktop-project-scope-main.log` |
| A hook script must live outside `~/Documents`: under it, `getcwd` and `bash` failed with `Operation not permitted`. A binary under it runs as the hook command, so upool registers itself, with no script (A24) | S§2 T7.6; S§7; A24; `evidence/exec-probe/helper.txt`; `evidence/logs/desktop-exec-probe-main.log` |
| Handing out a pre-made slot took `worktree=36ms` to `112ms`, against `4634ms` for a `git worktree add` inside the hook | S§8 A.5; S§9 E.5; `evidence/logs/sibling-slot-main.log`; `evidence/logs/desktop-probe-main.log` |
| A create hook runs for every repository whose settings register it, and every subagent there; there is no matcher. Registered per project, upool's run only in the projects `init` registers (A26) | S§9 "What this changes (updated)", blast radius row; D-route; A26 |
| The desktop app waited the whole 30 s for a create hook that slept that long, and used the path it printed (`worktree=30210ms`): its limit is above 30 s, so the pooled branch's wait, the smaller of 20 s and that limit less 5 s, is 20 s | A11; `hooks/desktop-create-timeout.txt` (desktop app 3.1623.0; #148) |

### WorktreeRemove fields

| Field | Desktop session | CLI `--worktree` session | Subagent | Source |
|---|---|---|---|---|
| `session_id` | same value as the matching create | the CLI session's UUID | never fires | S§8 A; S§9 E.6; `hooks/cli-session-remove.json` |
| `transcript_path` | `""` | set, keyed by the worktree path | never fires | S§8 A; `hooks/cli-session-remove.json` |
| `cwd` | main checkout | the **worktree**, not the main checkout | never fires | S§8 A; `hooks/cli-session-remove.json` |
| `scratchpad_dir`, `prompt_id` | absent | present | never fires | `hooks/desktop-session-remove.json`; `hooks/cli-session-remove.json` |
| `hook_event_name` | `"WorktreeRemove"` | `"WorktreeRemove"` | never fires | S§2 TB; `hooks/cli-session-remove.json` |
| `worktree_path` | the path the create hook printed | the worktree's path | never fires | S§2 TB; S§9 E.6; `hooks/cli-session-remove.json` |
| When it fires | about 1 s after the session is archived | at `/exit` of an interactive `claude --worktree` session, the worktree removed (Claude Code 2.1.304); never for `claude -p --worktree` | never: not when the subagent finishes, not when the parent session is archived | S§2 T7.5; S§8 A.6; S§9 F.3; #148 |
| Fixtures | `hooks/desktop-session-remove.json`, `-reuse`; `hooks/sibling-*-remove*.json`; `hooks/desktop-probe-remove.json` | `hooks/cli-session-remove.json` | none | testdata/README.md |

| Rule | Source |
|---|---|
| Exit 0 with the directory still present is accepted: the app logs "Removed hook-based worktree", deletes its registry entry and can hand the same path out again | S§8 A.6–A.7; S§9 E.6 |
| Archive gives no warning about uncommitted work; the remove hook saw `?? spike-reuse.txt` | S§8 A.8; `git/remove-status-untracked.txt` |
| The app's Archive button runs the remove hook for a dirty slot too. Archiving through the app's session tool does not: for a dirty worktree it logs `Archived session` and nothing more, runs no `WorktreeRemove` and keeps its record of the worktree, which refuses the path to later sessions ("already in use"), even after the session is deleted, until the session is resumed and archived clean (A28) | A28; `evidence/logs/desktop-dirty-archive-main.log` |
| The app may delete the directory itself. The rows above were captured on an earlier app build, which kept it. In the desktop app of late October 2026, running Claude Code 2.1.317 (its log's `[CCD] Initialized with version 2.1.317`, at 11:26 on 2026-11-03, before the archives; 2.1.305 was the machine's `claude` CLI, the version `doctor` checks), archiving each of three sessions through the app's session tool logged `Cleaning up worktree`, `Removing worktree … (leased by …): <slot path>` and `Removed hook-based worktree`, deleted the slot's directory and dropped the app's record of it, and no `WorktreeRemove` reached upool: `state.json` did not change, and the app's log has no hook line. Each slot was left `leased` to a dead holder with its path gone, which (f) transition 24 drops. Whether the Archive button does the same, and whether the hook ran at all, is not captured (#278) | #277; the benchmark record of 2026-11-03 (#276) |
| `git -C <slot> status --porcelain` works from the disclaimed helper; git writes (`checkout`, `clean`) and `unity` calls from it are untested | S§8 A, `~/Documents` row; D-unverified |
| A pass-through worktree, in a repository upool does not manage, is removed with `git -C <cwd> worktree remove <worktree_path>` when clean as (f) defines it, and kept, with a line on stderr, when dirty; the hook exits 0 either way | A22 |

### Archive paths

What each way of archiving a desktop session in a slot does, as far as the captures go. The middle
column is A28's, from the second M2 gate run on desktop app 3.1623.0; "the cleanup" is the app's
`Cleaning up worktree`, `Removing worktree … (leased by …)` and `Removed hook-based worktree`
lines. A later build deleted the slot's directory on a session-tool archive (the rules above),
and nothing on the machine said whether the remove hook ran. upool now logs each hook run in the
pool's hook log ((e), "The hook log"), and [manual-gates/M7.md](manual-gates/M7.md) check 7
archived a clean and a dirty slot each way on desktop app 18.35363.2, with Claude Code 2.1.335, on
2026-12-07: the "Current build" column, with the hook log's outcome, the captures and
`evidence/logs/desktop-archive-paths-main.log` (#278). On that build no archive deleted a slot's
directory: each remove the app ran found the slot on disk.

| Archive | Slot | Desktop app 3.1623.0 | Current build | Source |
|---|---|---|---|---|
| The Archive button (`LocalSessions.archive` in `main.log`) | clean | the cleanup, the remove hook run, the directory kept | the same: the remove hook ran in the second of `Removing worktree`, `needs-reset`, the directory kept (`hooks/desktop-archive-button-clean-remove.json`) | A28; M7 check 7 |
| The Archive button | dirty | the cleanup; the remove hook parked the slot with the file kept, and the app dropped its record | the same, after the app asked to confirm archiving a session with uncommitted changes (`hooks/desktop-archive-button-dirty-remove.json`) | A28; `evidence/logs/desktop-dirty-archive-main.log`; M7 check 7 |
| The app's session tool (`archive_session`) | clean | the cleanup and the remove hook, as the Archive button does | the same: the cleanup, with no `LocalSessions.archive`, and the remove hook's `needs-reset`, the directory kept (`hooks/desktop-session-tool-clean-remove.json`) | A28; `evidence/logs/desktop-dirty-archive-main.log`, the archive after the resume; M7 check 7 |
| The app's session tool | dirty | `Archived session` and nothing more: no remove hook, and the record kept | the same: no hook log line and no capture; `doctor` warned as A50 has it, and the session unarchived and archived with the Archive button then parked the slot | A28; `evidence/logs/desktop-dirty-archive-main.log`; `evidence/logs/desktop-archive-paths-main.log` |

## (b) SessionStart and `CLAUDE_ENV_FILE`

### SessionStart fields

| Field | Desktop, worktree session | Desktop, no worktree | CLI `-p --worktree` | Source |
|---|---|---|---|---|
| `session_id` | CLI session UUID; differs from the create/remove `session_id` | CLI session UUID | same value as the create's | S§8 "A, session ids"; S§5 |
| `transcript_path` | keyed by the slot path (`…/${repo_key}--claude-worktrees-slot-1/…`) | keyed by the repo path | keyed by the worktree path | S§5; S§9 E, added memory row |
| `cwd` | the slot | main checkout | the worktree | S§2 TB; S§5 |
| `scratchpad_dir` | present | present | absent | S§5 (both captures) |
| `hook_event_name` | `"SessionStart"` | `"SessionStart"` | `"SessionStart"` | S§5 |
| `source` | `"startup"`; also `"resume"` and `"compact"`, below | `"startup"` | `"startup"`; interactively, also `"clear"`, below | S§5; [SessionStart sources](#sessionstart-sources) |
| Process | the CLI process; `getcwd` works under `~/Documents` | same | same | S§2 TB |
| Process cwd | the **main checkout**, even when stdin `cwd` is the slot: read stdin `cwd`, never `$PWD` | main checkout | not recorded | S§2 TB; S§7 item 6 |
| Fixtures | `hooks/session-start.json`, `hooks/session-start-reuse.json`, `hooks/sibling-*-start.json`, `hooks/desktop-probe-session-start.json` | `hooks/desktop-no-worktree-session-start.json` | `hooks/cli-session-start.json` | testdata/README.md |

### SessionStart sources

Captured for A14 (#148; desktop app 3.1623.0, Claude Code 2.1.304). The CLI process is told by the
hook's parent PID.

| `source` | When | CLI process | Fixture |
|---|---|---|---|
| `"startup"` | a session starts | a new one | `hooks/session-start.json` and the others above |
| `"resume"` | a desktop worktree session opened again after the app was quit | a **new** one: the parent PID differs from `startup`'s, so the lease needs its holder PID again (A14) | `hooks/session-start-resume.json` |
| `"compact"` | `/compact` in a desktop worktree session | the same one; the stdin also carries `prompt_id`, `model` and `session_title` | `hooks/session-start-compact.json` |
| `"clear"` | `/clear` in an interactive `claude --worktree` session | the same one, with a new `session_id`; the old session's `SessionEnd` says `reason: "clear"` | `hooks/session-start-clear.json` |

In a desktop session without a worktree, `/clear` sent no `"clear"`: it started a new CLI session
whose `SessionStart` said `"startup"` (testdata/README.md, `session-start-clear.json`). A desktop
worktree session's `/clear` does the same: a new session, with a new `session_id`, whose
`SessionStart` says `"startup"` and names the same worktree (desktop app 3.6556.2;
`hooks/desktop-clear-session-start.json`; question 43).

A `claude -p --resume` launched from the main checkout runs `SessionStart` with `source: "resume"`
and `cwd` the main checkout, not the session's worktree, and its `transcript_path` is keyed by the
main checkout (`hooks/cli-resume-checkout-session-start.json`; question 43). It keeps the
`session_id`, and the resumed session works in its worktree again: in a slot, its Bash tool's `pwd`
was the slot, and it still had the `UNITY_PROJECT_PATH` its first start exported
(`hooks/cli-slot-resume-checkout-session-start.json`; A47).

### Context for the session

What upool's session-start and subagent-start hooks print, which Claude Code adds to the session's
context (A43; #229).

| Rule | Source |
|---|---|
| For a session in a slot, `upool hook session-start` prints one line on every `source`: `{"hookSpecificOutput":{"additionalContext":<instructions>,"hookEventName":"SessionStart"}}`, the instructions being the block, the skill's body and the pool's base (`assets.Instructions`, about 4 KB). It prints it even when the startup confirm fails, with that error on stderr, and exits 0 | question 43; `evidence/session-context-probe/probe.txt`; #284 |
| The model sees it, and the transcript records it as a `hook_additional_context` attachment. Plain stdout reached the model too, in the CLI; upool prints JSON | question 43 |
| The instructions say in one line how to open the slot's Editor and close it: `upool open`, headless by default for imports, builds and tests, or `upool open --gui` for play mode and captures, then `upool close`. `upool open --help` says the same of its two flags. The first benchmark's sessions found the default by trial: one closed a headless Editor and reopened it `--gui`, two read `--help` | `assets/claude-md-block.md`; A33 as amended; A36; #279; [the first benchmark record](https://github.com/weslo/upool/pull/276) |
| They say when: open the Editor when the work needs it, close it with `upool close` once the work is done, a pull request open and nothing left to verify, rather than leave it running while the session waits on review, and reopen it for a follow-up. upool closes no Editor while its slot's lease is held, so a done session's Editor is freed when the session closes it; `upool status` says how long each Editor has been open and flags one open past 2 h ((e), the Editor ledger; (h)). On the first benchmark run, whose instructions said none of this, two sessions kept their GUI Editors, about 6 GB and a seat of `max_editors` each, open 2 h 50 min after their pull requests while they waited on review | `assets/claude-md-block.md`; #281; [the first benchmark record](https://github.com/weslo/upool/pull/276) |
| The instructions say in one line, after the block's own, that the main checkout has the pool's base checked out, so `git checkout <base>` must never run there, even where a workflow says to. For a session whose slot is as it was handed out, detached at a commit base holds, the line also says that the slot starts detached at the base; that the session makes its branch before it commits, with `git fetch origin` then `git switch -c <name> origin/<base>`, or `git switch -c <name> <base>` in a repository with no `origin/<base>` (A17); and that a commit left on the detached HEAD parks the slot when the session ends ((f), clean). The hook reads the slot after the startup confirm, whose deferred reset may detach it, and on every later start: a session that has made its branch, or committed on the detached HEAD, would leave its work behind on a branch from base, so a `compact` or `resume` start does not tell it to, nor when another ref holds that commit, as a push of the detached HEAD or a `git branch` that does not switch leaves it. It asks git in the slot (`git symbolic-ref -q HEAD`, then `git for-each-ref --contains HEAD refs/heads/<base> refs/remotes/origin/<base>`, base's two refs alone, the second where `refresh --fetch` moves a ready slot) and in the main checkout, whether `refs/remotes/origin/<base>` exists. When git cannot say, it warns on stderr and says less: nothing of making a branch, or the base alone. The handout stays detached (A18). On the first benchmark run each session made its branch itself, and an issue skill's `git checkout main` could not run in a slot | `assets/assets.go`; A17; A18; S§9 E.5; #284; [the first benchmark record](https://github.com/weslo/upool/pull/276) |
| For any other session the hook prints nothing, a session in the main checkout without a slot among them. A `claude -p --resume` launched from the main checkout reports `cwd` as the main checkout; found by its `session_id`, it gets the context, has its holder recorded and is exported the slot, where it works (A47) | `hooks/cli-resume-checkout-session-start.json`; `hooks/cli-slot-resume-checkout-session-start.json`; question 43; A46; A47 |
| A session is in a slot when the slot's lease records its `session_id`, which the startup confirm sets, or, failing that, when its `cwd` is the slot or a path under it. Claude Code reports `cwd` as where the session or subagent is now: after a `cd` it is under the slot, and a subagent with `isolation: worktree` reports its own worktree inside the slot. Every start of one desktop session carried the same `session_id`, its subagents' too | `hooks/desktop-slot-*.json`; A46 |
| A subagent does not see its session's `SessionStart` context. `SubagentStart`'s stdin carries `agent_id`, `agent_type`, `prompt_id` and `scratchpad_dir`, with the session's `session_id` and `cwd` where the subagent is; for a session in a slot, `upool hook subagent-start` prints the document with `"hookEventName":"SubagentStart"`, and for any other session nothing. `init` registers it beside the other hooks. Its line about the base never says to make a branch from it, only never to check it out: a subagent works in the slot, or in a worktree the create hook made at the slot's HEAD, so it starts wherever its session has taken the slot, and a branch from base would leave the session's work out of its tree (#284) | `hooks/cli-subagent-start.json`; `hooks/desktop-slot-isolated-subagent-start.json`; question 43; #284 |

Claude Code's documentation, not measured here, caps a hook's context at 10,000 characters.

### `CLAUDE_ENV_FILE`

| Rule | Source |
|---|---|
| Set for `SessionStart` hooks to `~/.claude/session-env/<SessionStart session_id>/sessionstart-hook-0.sh` | S§2 T7.5 |
| The hook appends shell lines of the form `export NAME=value`; they reach the session's Bash tool in the desktop app, with and without a worktree, and in a `claude -p` session resumed from the main checkout[^2]. The file is the session's: that resume kept the file its first start wrote, and upool's hook appends its line only to a file that does not already hold it | S§2 T7.5; S§7; S§8 A.5 (`UNITY_PROJECT_PATH=…/ta` seen in the reply); `hooks/cli-slot-resume-checkout-session-start.json`; A47 |
| Unset for `WorktreeCreate` | S§7 (desktop probe log) |
| upool's `SessionStart` hook runs `upool take --confirm "$cwd"`, which confirms the lease by path, runs the deferred reset if the slot is marked `needs-reset`, records its own parent (the session's CLI process) as the lease's holder PID, appends `export UNITY_PROJECT_PATH=<project>`, where `<project>` is the slot's Unity project, the slot itself or `<slot>/<project>` for a pool whose `project` is set (A51), and spawns a detached `upool refresh`. It copies no file into the slot: that refresh, and `upool release`, mirror the gitignored files the project's `.worktreeinclude` names into the free slots, ahead of the next handout (A44). That is for `source: "startup"`; other sources do less (A14) | D-env; D-lifecycle; A6; A14; A44; A51 |
| Project-level hooks for a slot session come from the **main checkout's** `.claude/settings*.json` and run with the main checkout as cwd; the slot's own copies never fired in five sessions | S§8 A.5; S§9 E, added hook source row |
| upool registers no `SessionEnd` hook (A25). At `/exit` of an interactive `claude --worktree` session it says `reason: "prompt_input_exit"`, with `cwd` the **main checkout** though the session ran in the worktree, and carries `prompt_id` and `scratchpad_dir`; `/clear` ends a session with `reason: "clear"`, and quitting the desktop app ended each of its sessions with `reason: "other"`. `CwdChanged` was not exercised | D-env; D-unverified; A15; A25; `hooks/cli-session-end.json`; testdata/README.md (#148) |

## (c) Unity CLI targeting (CLI 1.0.0-beta.13)

| Command | Honours `UNITY_PROJECT_PATH` | Project argument | Source |
|---|---|---|---|
| `command` (list, `eval`, `save_all`, …) | yes; beats cwd; a path with no Editor fails `COMMAND_FAILED: No Pipeline instance found for project: <path>` instead of falling back | `--project-path` also accepted | S§2 T6.4; S§8 B.2–B.3; `unity/command-eval-no-pipeline-instance.json` |
| `status` | yes; the listing is filtered to that project; none running → `STATUS_NO_INSTANCES` | `--project-path` also accepted | S§2 T6.4; S§8 B.4; `evidence/unity-projections/status-env-no-instances.json` |
| `recompile` | yes | — | S§2 T6.4; `unity/recompile-up-to-date.json` |
| `list`, `job`, `mcp` | yes, per the beta.13 release notes; not measured | — | D-intro; D-editors |
| `open` | yes, per the release notes; not measured (the spike always passed the path) | positional `<path>` | D-intro; S§8 C.1; `unity/open-gui.json` |
| `test` | **no**: from `/tmp` with the variable set, `COMMAND_FAILED: Not a Unity project (ProjectVersion.txt not found at /private/tmp).`, exit 6 | positional `[project]`; `unity test <path> --mode EditMode` works. It refuses a project an Editor has open: `COMMAND_FAILED`, "The project at … is already open in a running Editor (PID …). Close it and run the command again.", exit 6, so a session closes its Editor before it tests this way (#307) | S§2 T6.6; `unity/test-not-a-unity-project.json`, `unity/test-positional.json`; `unity/test-editor-open.json` |
| `run` | **no**: same error, exit 6 | positional `[project]`; `unity run <path> --command <name>` reaches a live Editor instead of booting one | S§8 B.3; `unity/run-not-a-unity-project.json` |
| `build` | **no**: same error | positional `[project]`; no `--project-path` | S§8 B.3; `evidence/unity-projections/build-not-a-unity-project.json` |
| `close` | not tested with the variable | positional `<project>`, required; hit the right PID with two GUI and with three headless Editors. Without `--force` it cannot close an Editor in the middle of a cold import, which has no graceful-close channel (exit 6, `PROJECTS_CLOSE_UNREACHABLE`); `--force` closes it (A40). Sent as soon as a headless Editor of a main checkout was ready, it timed out after 30 s and left the Editor running (exit 6, `PROJECTS_CLOSE_TIMEOUT`); sent again later, it closed it (A48) | S§8 B.5, C.6; D-editors; `unity/close-gui.json`; `unity/close-unreachable.json`; `unity/close-force-unreachable.json`; `unity/close-timeout.json` |
| `cache key` | `--project-path` is rejected: `INVALID_COMMAND_ARGS: error: unknown option '--project-path'` | positional `[path]`, defaults to cwd | S§8 D.1; `unity/cache-key-project-path-invalid.json` |
| `projects verify` | not tested with the variable | positional: `unity projects verify --strict <slot>` reported that slot as its `project` | #86; `unity/projects-verify-pass.json`, `unity/projects-verify-fail.json` |
| `vcs doctor` | not tested with the variable | positional `[path]`, defaults to cwd: `unity vcs doctor <repo>` reported that repository; upool passes the main checkout's Unity project, the repository for a project at its root (A51), and never passes `--fix`, which repairs (A35) | #88; A51; `unity/vcs-doctor.json`, `unity/vcs-doctor-fix.json` |
| `license status` | not a project's command: it reports the machine's licence | none; upool runs it in the main checkout | #86; `unity/license-status.json` |

Resolution without the variable:

| Editors running | cwd | Result | Source |
|---|---|---|---|
| exactly 1 | anywhere, including `/tmp` and a slot with no Editor | that one Editor: cwd is ignored and the call silently lands in the wrong slot | S§2 T6.4; `unity/command-eval-misrouted.json` |
| 2 or more | inside a running project, including a subdirectory | that project | S§8 B.2 |
| 2 or more | outside every running project (`/tmp`, a slot with no Editor) | `AMBIGUOUS_EDITOR` | S§8 B.2; `evidence/unity-projections/command-eval-ambiguous-editor.json` |
| any | any, with `UNITY_PROJECT_PATH` set | the variable wins | S§8 B.2 (added row) |

Rule for the tool and the skill: export `UNITY_PROJECT_PATH=<slot>` into every session **and** pass
`"$UNITY_PROJECT_PATH"` positionally to `test`, `run`, `build`, `close` and `cache key` (D-editors).
`<slot>` here, and in every Unity call upool makes, is the slot's Unity project: the slot itself, or
`<slot>/<project>` for a pool whose `project` is set, in which case every call also runs there, as
its working directory (A51).

## (d) Exit codes and error codes

### Unity CLI envelope

`{"success": bool, "command": string, "data": object | array | null, "errors": [{"code": string, "message": string}], "warnings": [string]}`
(every full envelope under `testdata/captures/unity/`). Quirks seen in the captures:

| Quirk | Source |
|---|---|
| `command` is not a stable verb: `"status"`, `"command"`, `"command eval"`, `"unity command eval"` (on the failing eval), `"command save_all"`, `"cache"`, `"vcs git worktree add"` | `testdata/captures/unity/*.json` |
| The `recompile` capture has no top-level `errors` or `warnings` | `unity/recompile-up-to-date.json` |
| `unity open` prints `Warning: "<path>" was not found in the Hub project registry, opening as a file path.` on **stderr**, and repeats it in `warnings`; stdout is the bare envelope. The spike's recording put the line before the JSON because it caught both streams together (A12) | `unity/open-gui-streams.stderr.txt`, `unity/open-headless.stderr.txt`; `unity/open-gui.raw.txt` |
| `vcs git worktree` JSON redacts the home directory to `/Users/<user>`, so its paths cannot be used verbatim (upool never calls it); `projects verify` does the same | S§5; `unity/projects-verify-pass.json` |
| Fixtures write the directory a command ran in as `${cwd}`; the spike ran these from `/tmp`, which the CLI reports as `/private/tmp` | `testdata/README.md` |

**An Editor still settling after ready.** On the first benchmark run, after a merge brought new
assets into a slot, `upool open --gui` reported the Editor ready while the merged assets were still
importing, and the session's next Unity call "was refused as still settling for a few seconds"
([the run's record](https://github.com/weslo/upool/pull/276), Observations). The record says no
more of the refusal; [#282](https://github.com/weslo/upool/issues/282), written after the run with
nothing captured behind it, describes it as a 503, "still settling", that cleared within seconds.
Neither the 503 nor any other part of the refusal is recorded: its envelope, code, message and exit
are not captured, and neither is what `unity status` reports while an import runs. Both captures
are **pending** (`status-settling` and `command-eval-settling`, testdata/README.md). So
`upool open` reads the Editor rather than the refusal. Once
`status --until-ready` has reported it ready, open sends the read-only
`unity command eval "return Application.unityVersion;"`, whose answer on a freshly ready Editor is
`unity/command-eval-first-call.json`, and takes any failure of it for the Editor still settling,
whatever its code, message or exit, the main-thread timeout below included, which is the Editor's
main thread still busy. It sends the eval again a second after each failure, each bounded at 10 s,
until one succeeds or one fails at the open's timeout from the launch (A37), when open reports
`ready; importing, expect a short settle`; an Editor whose process is gone fails the open. The
tests stand the refusal in with `unity/command-eval-main-thread-timeout.json`, its status and
reason replaced by #282's 503 and "still settling", a reply no CLI is recorded printing.

### Codes upool must handle

| Exit | `errors[].code` | Message (captured) | When | Source | Fixture |
|---|---|---|---|---|---|
| 0 | — | — | success | S§2; S§8 | `unity/status-*.json`, `close-*.json`, … |
| 6 | `STATUS_NO_INSTANCES` | No Unity Editor instances found with the Pipeline package installed. Open Unity and install the Pipeline package, or run unity pipeline install. | `status --until-ready --timeout N` after waiting the **whole** timeout (15.1 s for 15) for a non-existent path or a project with no Editor | S§2 T6.5; D-editors | `unity/status-until-ready-no-instances.json`, `evidence/unity-projections/status-until-ready-closed-project.json` |
| 6 | `STATUS_NO_INSTANCES` | same | `status` filtered by the variable or `--project-path` to a project with no Editor | S§2 T6.4 | `unity/status-no-instances.json` (A2); `evidence/unity-projections/status-env-no-instances.json`, `status-project-path-no-instances.json` |
| 6 | `COMMAND_FAILED` | No Pipeline instance found for project: `<path>`. Make sure Unity Editor is running with the Pipeline package installed. | `unity command` with the variable naming a project that has no Editor | S§2 T6.4 (exit code from the spike's `commands.log`) | `unity/command-eval-no-pipeline-instance.json`, `evidence/unity-projections/command-list-no-pipeline-instance.json` |
| 6 | `COMMAND_FAILED` | Not a Unity project (ProjectVersion.txt not found at /private/tmp). | `test` or `run` with no positional path, outside a project | S§2 T6.6; S§8 B.3 | `unity/test-not-a-unity-project.json`, `unity/run-not-a-unity-project.json` |
| 6 | `COMMAND_FAILED` | same | `build` with no positional path | S§8 B.3 | `unity/build-not-a-unity-project.json` (A2); `evidence/unity-projections/build-not-a-unity-project.json` |
| not recorded | `COMMAND_FAILED` | Pipeline server returned 400 Bad Request: Internal Server Error. Main thread operation timed out after 5000ms | first `eval` on a freshly opened GUI Editor; **the code ran anyway**, so re-query side effects instead of retrying | S§8 C.3; D-editors | `unity/command-eval-main-thread-timeout.json`; it did not recur in #86, where the first `eval` answered at once (`unity/command-eval-first-call.json`, exit 0), so its exit stays unrecorded and upool reads its code (A2) |
| 6 | `AMBIGUOUS_EDITOR` | Multiple Unity Editors are running with Pipeline servers: … Pass --project-path \<path\> with one of the project paths listed above to choose one, or run the command from inside one of those project directories. | 2 or more Editors, cwd outside them, variable unset | S§8 B.2 | `evidence/unity-projections/command-eval-ambiguous-editor.json`; `unity/command-eval-ambiguous-editor.json` (A2) |
| 2 | `INVALID_COMMAND_ARGS` | error: unknown option '--project-path' | `cache key --project-path` | S§8 D.1 | `unity/cache-key-project-path-invalid.json`; `unity/cache-key-project-path-rejected.json` (A2) |
| 7 | — | — | **never observed** in any capture | — | none; a failure, upool exits 1 (A1) |

The close and the save before it fail in two more ways, which upool handles by the call rather than
by this table's code mapping (#280):

- **`unity close` leaves the Editor running.** A plain close exits 6 with
  `PROJECTS_CLOSE_UNREACHABLE` ("… has no graceful-close channel. Re-run with --force to terminate
  it.") for an Editor in the middle of a cold import or one sent the close within seconds of ready,
  and with `PROJECTS_CLOSE_TIMEOUT` ("… did not close within 30s. …") for a headless Editor of a
  main checkout closed as it became ready; `unity close --force` closed such an Editor, exit 0,
  `method: forced` ((c), the `close` row; `unity/close-unreachable.json`,
  `unity/close-timeout.json`, `unity/close-force-unreachable.json`). Refresh retries and forces
  such a close (A40; A48). `upool close` passes the failure on, exiting 6, and `upool close
  --force`, which saves nothing, is the way out of it (A48, as amended by #280).
- **`save_all` does not answer.** On the first benchmark run, a GUI Editor's open scene had no
  path, its `save_all` opened a native Save panel, and the CLI gave up after 30 s with the panel
  still up (docs/benchmarks/2026-11-03-three-sessions-shared-prefab.md). That reply is not captured
  (command-save-all-timeout.json, **pending** in testdata/README.md), and upool does not read it: it
  bounds each call that saves or lists scenes at 20 s, and fails one that runs out, or whose
  re-query meets the main-thread timeout again (A29), as timed out, naming a native panel as the
  likely cause unless the ledger records the Editor as headless. `save_all` takes no parameters
  (`unity/command-list-query-save.json`), so it cannot be told to pass a scene over: upool lists
  the open scenes first, with `unity command eval`, and when one has no path it saves the others
  one at a time, also with `eval` (A48, as amended). An eval's reply holds the string its code
  returned in one of two places: `data.result` itself on Pipeline 1.0.1
  (`unity/command-eval-scenes-pipeline-1.0.1.json`, the listing on a headless Editor with an
  Untitled scene alone), and `data.result.result`, beside `data.result.success`, on the earlier
  Pipeline of `unity/command-eval-first-call.json`; upool reads both (#305). On 1.0.1 a code that
  does not compile, or throws, fails the whole reply, `COMMAND_FAILED` with exit 6, naming
  `COMPILATION_ERROR` or `RUNTIME_EXCEPTION`
  (`unity/command-eval-compile-error-pipeline-1.0.1.json`,
  `unity/command-eval-exception-pipeline-1.0.1.json`), which `Reply.Err` reports. Neither
  eval's reply on a GUI Editor with a scene that has a path is captured yet
  (command-eval-scenes-untitled.json and command-eval-save-scene.json, **pending**); the tests
  replay the two recorded replies with the string upool's code returns in place of theirs.

### upool's own exit codes

The design says only that "exit codes and the JSON envelope mirror the Unity CLI's own" and that
`which` exits 1 outside a slot (D-commands). These are the codes it pins down; `internal/output`
defines exactly these:

| Code | Constant | Meaning | Source |
|---|---|---|---|
| 0 | `ExitOK` | success | D-commands |
| 1 | `ExitFailure` | the command did not succeed, for every command; `upool which` returns it when cwd is not inside a slot; a wrapped Unity CLI call's exit maps to it unless it is 6 (A1; A3) | D-commands, command table; A1; A3 |
| 6 | `ExitNoTarget` | mirrors the Unity CLI's exit 6: no Editor instance, or no Unity project, at the resolved target, including a wrapped call that exits 6 (A3) | D-commands; S§2 T6.5, T6.6; A3 |

The hook subcommands follow the app's contract rather than this table: `worktree-remove` always
exits 0, and `worktree-create` exits non-zero only to abort the session (D-route).

### upool's own envelope

upool's `--json` envelope is the Unity CLI's, above, with one field of its own, `timings`, which
only the operations that move a slot or an Editor report: how long each of their steps took
([#266](https://github.com/weslo/upool/issues/266)). `internal/output` defines it. A command that
times nothing has no `timings` field. Without `--json` the same timings print as one line on stderr,
after the warnings and before the error, so that `take`'s stdout stays the path alone (D-commands):

```text
upool: timings: take slot-3: clone slot-3 25912 ms, handout 41 ms; total 25962 ms
```

| Field | Type | Meaning |
|---|---|---|
| `timings.operation` | string | `take`, `take --confirm`, `release`, `refresh`, `open` or `close` |
| `timings.slot` | string, omitted when none | the slot the operation acted on, once it found one; `refresh`, which acts on the pool, names a slot in each of its steps instead |
| `timings.steps` | array of step | the steps the operation completed, in the order they ran; a step that failed is not one, though its time is in the total |
| `timings.steps[].name` | string | the step, from the table below |
| `timings.steps[].slot` | string, omitted when none | the slot the step acted on, when it is not the operation's: the slot a `take` cloned, and each slot of `refresh`'s |
| `timings.steps[].ms` | integer | how long the step took, in milliseconds |
| `timings.total_ms` | integer | the whole operation in milliseconds, its steps and everything between them |

An operation reports its timings once it has found its pool, whether it then succeeds or fails, and
logs them in its pool's timings log ((e)). A command line refused before then, such as one run
outside any pool, reports none. No flag turns them off. `upool run`'s take and release, and the
hooks, which do their own take and confirm in-process, time nothing.

| Operation | Steps, in the order they run |
|---|---|
| `take` | `clone`, for each slot it clones ((f) transition 1), naming it: from choosing the seed, refreshing it if it is stale, to the new slot ((g) steps 0 to 8); then `handout`, the checkout of the branch in the leased slot (A18). Reading the pool, the reclaim and waiting for a ready slot are in the total alone |
| `take --confirm` | `reset`, the deferred reset, only for a lease that owes one (A23); then `confirm`, the write to `state.json`. It mirrors nothing into the slot (A44), so it has no mirror step |
| `release` | `save_all` and `close`, only for an Editor upool opened in the slot, as `close`'s own; `verify` (A34); `status`, define-order noise reverted and the slot judged clean or dirty; `reset`, only for a clean slot; then `mirror` (A44) |
| `refresh` | `reset` for each `needs-reset` slot it resets ((f) transition 20); `close` for each Editor an earlier re-warm left live in a `warming` slot whose owner died, which it closes before the top-up ((f) transition 22; A40 as amended by #273); `mirror` (A44); `clone` for each slot the top-up clones; `move` and `rewarm` for each slot it moves to base, the re-warm from its Editor's open to its close ((f) transitions 3 and 18; A40). Each step but `mirror` names its slot |
| `open` | `admit`, the ledger's admission, waiting for a running cold import to end if it must (A38); then `ready`, from `unity open` until `unity status --until-ready` reports the Editor ready (A37) and on until the Editor has settled, or until the open's timeout, when it has not ("An Editor still settling after ready", above; #282) |
| `close` | `save_all`, the save of the Editor's scenes, which since #280 includes listing them first and, when one has no path, saves the others one at a time instead of with save_all (A48, as amended); then `close`, from `unity close` until the Editor's process is gone and the ledger and the scene list are updated (A8). `close --force` saves nothing, so its one step is `close`, the forced close included |

## (e) State schemas

All three files live under `~/.upool/`, never under a TCC-protected folder, because the create hook
reads them from the disclaimed helper (D-commands). Each is one JSON document rewritten atomically
under one OS file lock, `~/.upool/lock`, shared by all three and held only across the
read-modify-write, never across a 26 s clone or a 235 s import (D-commands).

The keys are the snake_case names below, exactly, and the types are JSON types (A7). Timestamps are
RFC 3339 strings in UTC, as Go encodes `time.Time`; a process start time (`holder_pid_start`,
`owner_pid_start`) is the one `internal/proc` reads (sysctl, microseconds) and is compared at that
precision, never against another source such as `ps -o lstart` (A7). Each file has a top-level
`schema_version`, `1` for the format described here, but `4` for `state.json`, whose leases gained
`session_id` at `2` (A46; a version-1 document reads as one without it), whose slots gained
`unconfirmed_expiries` at `3` (A50; an earlier document reads as 0), and which gained the pool's
`project` at `4` (A51; an earlier document reads as `""`, the root), and `2` for `editors.json`,
whose Editors gained `ready_at` at `2` (#281; a version-1 document reads as null): a binary that
reads a higher version refuses with exit 1 and a message to upgrade upool, rather than rewriting the
file and dropping fields it does not know, and one that reads a lower version migrates it on its
next write (A7).

### `~/.upool/pools/<repo-key>/state.json`

Pool:

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `schema_version` | integer | `4`, since the pool gained `project`; a `3` is read with it `""`, a `2` also with `unconfirmed_expiries` 0, and a `1` also without the lease's `session_id` | every writer | A7; A46; A50; A51 |
| `repo` | string, absolute path | the main checkout | `init` | D-commands |
| `base` | string, git ref | the ref slots are cloned at and reset to | `init`: from flag, `UPOOL_*`, `.upool` or user config; when none sets it, origin's default branch (`git symbolic-ref --short refs/remotes/origin/HEAD` without its `origin/` prefix), else the current branch, which `init` prints and writes into `.upool` | D-commands; D-lifecycle; A17 |
| `project` | string, a slash-separated path relative to `repo`, or `""` | the folder of the repository that holds the Unity project, `""` for the root: in every slot and in the main checkout, the Library, the instance files, the scene list and the path every Unity call and the ledger name are that folder's, while git, the lease and the agent files stay at the root | `init`, from `.upool`'s `project`, once, when it creates the pool; a later change to the key is refused by `init` until `deinit` | A51 |
| `slots` | array of slot | the pool's slots | see below | D-commands |
| `agent_worktrees` | array of agent worktree | subagent worktrees made by the hook | hook (subagent branch), `prune` | D-route |
| `refresh_job` | object or null: `pid` (integer) and `pid_start` (timestamp), both always set | the one detached top-up job, announced in `status`, with `--all` or without, while its process is alive: its PID and that process's start time, so a reused PID is not mistaken for it | `refresh`, which the session-start hook spawns after a confirmed startup: records itself as it starts, unless a live job is recorded, and clears itself as it ends (#79) | D-build; D-env; A7; #283 |

Slot:

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `name` | string | `slot-N` | `init`, `take` (create), `refresh` | D-commands |
| `path` | string, absolute path | `<repo>/.claude/worktrees/slot-N` | same | D-commands |
| `state` | string, one of the states in (f) | lifecycle state; `creating` is the "acquisition incomplete" entry written before `git worktree add`. `status` lists every slot in its state, `creating` and `warming` ones included, with `--all` or without | every transition in (f) | D-leases; D-route; A4; #283 |
| `owner_pid` | integer or null | the process cloning the slot (`creating`) or re-warming it (`warming`); null in every other state. A dead owner starts recovery, (f) transitions 21 and 22 | clone (`init`, `take`, `refresh`), `refresh` | A4 |
| `owner_pid_start` | timestamp or null | that process's start time, so a reused PID is not mistaken for the owner | same | A4 |
| `seed_head` | string, commit SHA | the seed source's `git rev-parse HEAD` at clone time: the commit the cloned Library matches. The slot is then moved to base ((g) step 7), so its own HEAD may differ | clone (`init`, `take`, `refresh`) | D-lifecycle; S§8 "What this changes (updated)", staleness row; A10 |
| `seed_dirty` | bool | whether the seed source had uncommitted changes, which (g) step 7 reverts in the slot | clone | same |
| `reimport_pending` | bool | a checkout upool made in the slot changed `unity cache key`, so the next open is a large reimport | set by every checkout upool makes ((g) step 7, `release`, the deferred reset, `refresh`); cleared by the next `upool open`, which charges that open as a cold import | A20 |
| `last_used` | timestamp | for LRU removal under `max_disk` and for `shrink_after`; a slot with none counts as last used when its directory was made | clone ((g) step 8), `release`, hook (remove) | D-disk; D-commands; A42 |
| `unconfirmed_expiries` | integer | the create hook's leases on the slot that expired unconfirmed in a row (transition 7) while the desktop app's record could not be read. At 2 the slot is quarantined: neither the create hook nor `take` hands it out, the top-up does not count it as ready, and `status` and `doctor` say why | counted by each such expiry; cleared by a confirm (transition 6) and by `doctor --fix` | A50 |
| `lease` | lease or null | current lease | `take`, `take --confirm`, `release`, hooks, reclaim | D-leases |

Lease:

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `lease_id` | string, random | identity for `release --if-lease-id` | `take` | D-commands; D-leases |
| `holder` | string | `--holder ID`; for the desktop hook, the create stdin `session_id`, the app's ID, which is not the session's own (`session_id` below; (a)). `status` shows it, and marks the slot the working directory is in, as `which` finds it: `(here)` after the slot's name, and `"here": true` with `--json`, so that a session can tell its own lease without knowing either ID | `take` | D-route; #283 |
| `worktree_path` | string, absolute path | correlation key for `--confirm`, remove and release | `take` | D-route; D-leases |
| `holder_pid` | integer or null | the process whose life the lease follows, for dead-PID reclaim: `upool run`'s own PID; for a create-hook lease, null until `take --confirm` sets it to the `SessionStart` hook's parent, the session's CLI process (unverified that no shell sits between them, as for `parent_pid` below); null for a bare `take`, which is never reclaimed automatically | `take`, `run`, `take --confirm` | D-leases; A6 |
| `holder_pid_start` | timestamp or null | that process's start time, so a reused PID is not mistaken for the holder | same | D-leases; A6 |
| `acquired_at` | timestamp | when the lease was taken; drives `confirm_timeout`, and for a lease with no holder PID, `doctor`'s warning once it is older than `agent_ttl` | `take` | D-commands; D-leases; A6 |
| `confirmed` | bool | `false` only for a lease the create hook takes, set inside `internal/hooks` and never by a CLI flag; `true` after `take --confirm`, and from the start for every other `take`, including `run`'s | `take`, `take --confirm` | D-route; D-env; A6 |
| `reset_pending` | bool | `true` only for a create-hook lease on a slot handed out from `needs-reset` (transition 10), whose deferred reset has not run: `take --confirm` runs the reset and clears it, and an expiry before then returns the slot to `needs-reset`, not `ready` (transition 7) | hook (create), `take --confirm` | A5; A23 |
| `lane` | string, `script` or `scene` | default `script`; at most one `scene` lease per project | `take --lane` | D-lanes |
| `name_hint` | string | the create stdin `name`; never a key | hook (create) | D-route |
| `session_id` | string or null | the session's own `session_id`, from the stdin of the `SessionStart` startup that confirmed the lease, by which its later starts and its subagents' find the slot (A46); null until such a confirm. The desktop create hook names a different ID, the app's, which `holder` keeps | `take --confirm` (the session-start hook's) | A46 |

A lease is this entry alone: no lease takes a `git worktree lock`, since the desktop app refuses to
archive a locked worktree and runs no `WorktreeRemove` for it (A27). A lease has no name either:
`take <name>` names a branch, and `path`, `release` and `run` find a slot by the branch git reports
checked out in it (A18).

Agent worktree:

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `path` | string, absolute path | `<repo>/.claude/worktrees/agent-<17 hex>` | hook (subagent branch) | D-route |
| `parent_session_id` | string | the create stdin `session_id` | hook | D-route |
| `parent_pid` | integer | the creating process's parent PID (the session's CLI) | hook | D-route; D-unverified |
| `created_at` | timestamp | for `agent_ttl` (24 h) | hook | D-commands |

### `~/.upool/registry.json`

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `schema_version` | integer | `1` | `init` | A7 |
| `repos` | array of repo | every pooled repository on the machine | `init` | D-commands |
| `repos[].path` | string, absolute path | main checkout; the create hook matches stdin `cwd` against it | `init`, run from Terminal | D-commands; D-route |
| `repos[].key` | string | the `<repo-key>` naming `~/.upool/pools/<repo-key>/` | `init` | D-commands; A7 |

`<repo-key>` is the last element of the canonical path (`internal/paths`), a `-`, and the first 8
hex digits of the SHA-256 of the canonical path, for example `down-3f9a1c2e` (A7). This file is the
source of truth: lookups go by path, and the derivation matters only so that `init` finds an
existing pool again after the registry is lost. It is not the `${repo_key}` of
[testdata/README.md](../testdata/README.md), which is Claude Code's project key for the same path.

The hook reads this file instead of `.upool` because `head` on a file under `~/Documents` failed
from the disclaimed helper (D-commands; S§2 TB).

### `~/.upool/editors.json` (the Editor ledger)

| Field | Type | Meaning | Written by | Source |
|---|---|---|---|---|
| `schema_version` | integer | `2`; `1` before `ready_at` | every writer | A7; #281 |
| `editors` | array of editor | every Editor `upool` is charging for | `open`, `close`, `release`, `refresh`, `doctor --fix` | D-commands; D-editors |
| `editors[].project` | string, absolute path | the slot the Editor has open | `open` | D-editors |
| `editors[].pid` | integer | Editor PID; a dead PID is reclaimed | `open`; removed by `close`, `release`, `doctor --fix` | D-editors; D-leases |
| `editors[].mode` | string, `headless` or `gui` | how `open` launched it | `open` | D-commands |
| `editors[].opened_by_upool` | bool | `release` closes only Editors the tool opened | `open` | D-commands |
| `editors[].cold_import` | bool | holds a cold-import slot (`max_cold_imports`) while true | `open`, `refresh` | D-editors |
| `editors[].charge_gb` | number | by mode, as (h) charges it when the Editor is admitted: `editor_ram_gb_gui` or `editor_ram_gb_headless` when long-lived, and while a cold import runs 4.5, or that charge where it is larger | `open`, `refresh` | D-editors; (h); #287 |
| `editors[].ready_at` | timestamp, or null | when `open` saw the Editor ready, as `unity status --until-ready` reported it, before the settle wait; null until then, and for an Editor a seed refresh opens or a version-1 ledger recorded. It is not when the Editor last answered a command: a session drives its Editor with the Unity CLI itself, and upool hears none of those calls | `open`, and `refresh` when it re-warms a slot, as `open` does | #281 |

The helper charge (2 GB once any Editor is up) is computed from the list, not stored (D-editors).
A charge is set when its Editor is admitted, so a charge setting changed later charges only the
Editors opened after it. `upool status` lists each pool's Editors with their charges, under
`editors` in `--json`, a key it leaves out for a pool the ledger charges nothing in (#287).

Each Editor with a `ready_at` is listed as open for the time since, `open for 45m`, and one open
longer than 2 h, counted in the whole minutes the line shows, is flagged: `open for 2h50m, over 2h:
close it with upool close once its session's work is done`. Under `--json` it carries its
`ready_at`, and `open_long: true` when flagged; an Editor with no `ready_at` has neither, and its
line says nothing of how long it has been open. This is time open, not time idle, for the reason
`ready_at` gives, so a session still at work past 2 h is flagged too; nothing closes a flagged
Editor ((h), the open-for flag; #281). Like the charge, it is what the ledger records, read without
checking the Editor's process.

### `~/.upool/pools/<repo-key>/timings.jsonl` (the timings log)

Not a state file: one JSON object per line, appended as each operation that reports timings ends,
whether it succeeded or failed ((d), "upool's own envelope";
[#266](https://github.com/weslo/upool/issues/266)). It sits beside the pool's `state.json`, never in
a slot, which is reset and cloned. Nothing reads it back to rewrite it, so it is appended without
`~/.upool/lock`, each line in one write to the file opened for appending, as `refresh.log` is, and
it has no `schema_version`. The operation creates the file but never the pool's directory: once
`upool deinit` has removed that, with the log in it, an operation still running logs nothing and
says so in a warning, as it does for any failure to log.

| Field | Type | Meaning |
|---|---|---|
| `time` | timestamp | when the operation started |
| `operation` | string | as `timings.operation` |
| `slot` | string, omitted when none | as `timings.slot` |
| `ok` | bool | whether the operation succeeded |
| `steps` | array of step | as `timings.steps`, each with `name`, `slot` when it names one, and `ms` |
| `total_ms` | integer | as `timings.total_ms` |

```json
{"time":"2026-11-02T08:30:00Z","operation":"take","slot":"slot-3","ok":true,"steps":[{"name":"clone","slot":"slot-3","ms":25912},{"name":"handout","ms":41}],"total_ms":25962}
```

### `~/.upool/pools/<repo-key>/hooks.jsonl` (the hook log)

Not a state file: two JSON objects for each run of `upool hook <event>` whose request belongs to a
pool, one appended as the hook starts its work and one as it ends, so that whether a hook ran, and
what it did, has an answer on the machine ([#278](https://github.com/weslo/upool/issues/278)). A
request belongs to the pool of the registered repository whose main checkout holds the path the
request names (`path`, below), a slot or a worktree under it included, the innermost where
repositories nest, or failing that its `cwd`; a request in no registered repository is logged
nowhere. It is a log of its own, not lines in the timings log: that log has one line for each
operation that reports timings, written once the operation has ended, with its steps, and the
hooks time nothing ((d), "upool's own envelope"), whereas a hook's first line must be written
before its work, so that a hook that is killed, or that the app gives up waiting for, still leaves
it. Otherwise it is kept as the timings log is: beside the pool's `state.json`, never in a slot;
appended without `~/.upool/lock`, which a hook may be waiting for, each line in one write to the
file opened for appending; no `schema_version`; and created by the hook, but never the pool's
directory. A failure to log is a warning on stderr, and the hook's work and exit code are as they
would have been; a hook that could not write its start line writes no end line. It grows by two
lines a run, `PreToolUse`'s for each file a slot's session writes among them, and nothing trims
it. `upool hook worktree-create --dry-run`, which `doctor`'s `documents-access` check runs through
the desktop app's helper, logs nothing, so that a check does not read as a session's create
(#286).

The start line proves only that upool's own code ran. A hook held before then writes nothing: macOS
holds a upool started with its working directory under `~/Documents`, and no `$PWD` naming it, in
Go's start-up `Getwd`, before `main`, while it asks whether upool may access that folder (#286),
and a hook the app gives up on in that state leaves no line at all. A start line with no end line
from the same `pid` is a hook that was killed, or is still running.

| Field | Type | Meaning |
|---|---|---|
| `time` | timestamp | when the line was written |
| `pid` | integer | the hook's process, which pairs a run's two lines when hooks run at once |
| `event` | string | the `hook_event_name` of the event the subcommand handles: `WorktreeCreate`, `WorktreeRemove`, `SessionStart`, `SubagentStart` or `PreToolUse` |
| `phase` | string | `start`, written before the hook's work, or `end`, after it |
| `kind` | string, omitted when empty | what the request is, as its stdin tells: for `WorktreeCreate`, `subagent`, `desktop session` or `CLI session` ((a), "Telling the kinds apart"); for `WorktreeRemove`, `desktop session` when its `transcript_path` is empty and `CLI session` otherwise ((a), "WorktreeRemove fields"); for `SessionStart`, its `source` ((b)); for `SubagentStart`, `subagent`; for `PreToolUse`, the tool's name |
| `path` | string, omitted when empty | the path the request names: `WorktreeRemove`'s `worktree_path`; the file a `PreToolUse` tool writes, made absolute against `cwd`; otherwise `cwd` |
| `outcome` | string, end line only | what the hook did, from the table below |
| `slot` | string, end line only, omitted when none | the pool's slot the hook acted on |
| `worktree` | string, end line only, omitted when none | the worktree path `WorktreeCreate` printed |
| `error` | string, end line only, omitted when none | the error the hook ended with, which it also wrote on stderr |

| Event | Outcomes |
|---|---|
| `WorktreeCreate` | `slot`, the pooled branch's handout, naming the slot; `agent-worktree` and `pass-through`, the other two branches' worktree (D-route) |
| `WorktreeRemove` | `needs-reset` or `parked`, a slot judged clean or dirty, naming it ((f) transitions 8 and 9); `removed` or `kept`, a pass-through worktree removed clean or kept dirty (A22); `gone`, one no longer on disk |
| `SessionStart`, `SubagentStart` | `context`, a session in a slot given upool's instructions, naming the slot, even when its confirm failed, with that error (A43); `none`, a session in no slot |
| `PreToolUse` | `deny`, a write the lane guard denies, naming the slot; `none`, one it lets through |
| any | `failed`, a hook that failed before it did anything, with its `error` |

```json
{"time":"2026-11-04T09:30:00.012Z","pid":4242,"event":"WorktreeRemove","phase":"start","kind":"desktop session","path":"${repo}/.claude/worktrees/slot-1"}
{"time":"2026-11-04T09:30:00.051Z","pid":4242,"event":"WorktreeRemove","phase":"end","kind":"desktop session","path":"${repo}/.claude/worktrees/slot-1","outcome":"needs-reset","slot":"slot-1"}
```

`doctor` reads it. For each slot of the pool that the desktop app's record ((a); A50) does not
name, it gives a `hook-log` line: the slot's last `WorktreeRemove` and its outcome, a warning when
it failed or logged no end; or, when the log has a desktop session handed the slot since, that no
`WorktreeRemove` came for that session, a warning while that session's lease is still on the slot.
With `--fix` it reports after the dead-holder reclaim, so that a lease the reclaim has just ended,
or a slot it has just dropped, is reported as reclaimed rather than still held. A slot the log has
neither for gets no line, and while the record is unknown, as without the app, nothing is
reported.

## (f) Slot lifecycle

A slot is **clean** when `git status --porcelain` prints nothing once define-order noise is
reverted, **and** some ref contains its HEAD (`git for-each-ref --contains HEAD` prints at least one
line). Anything else is **dirty**. The second test is there because the app creates no branch for a
hook-made worktree and slots are handed out detached (S§9 E.5): a session's commits pass
`git status`, and a reset to base would orphan them (A5). A hook's slot stays detached once its
lease is confirmed (A18), so the session's context tells it to make its own branch before it
commits, and never to check out base ((b), "Context for the session"; #284).

| State | Meaning | `take` skip reason | Source |
|---|---|---|---|
| `creating` | being cloned: the "acquisition incomplete" entry, written before `git worktree add` with the cloning process in `owner_pid`[^3] | `creating` | D-leases; A4 |
| `warming` | a ready slot out of circulation, with the process holding it in `owner_pid`, while `refresh` moves it to base and re-warms it, or while a clone copies from it as its seed (A19); it is `ready` again afterwards[^3] | `warming` | D-commands; A4; A19 |
| `ready` | detached at base, clean, unleased | — (handed out first) | D-lifecycle |
| `leased-unconfirmed` | leased by the create hook, `confirmed: false` | `unconfirmed` | D-route; D-leases |
| `leased` | leased and confirmed | `leased` | D-env; D-leases |
| `parked` | dirty after a remove or release: unleased, not ready, never reset, surfaced by `prune` | `parked` | D-route |
| `needs-reset` | clean after a remove; the reset is deferred to the confirm step of its next lease, or to `refresh` | — (handed out only when no slot is `ready`) | D-route; D-env; A5 |

`take` also skips slots for `editor-running` and `missing-from-worktree-list`, which are conditions,
not states (D-leases). It hands out a `ready` slot if there is one and a `needs-reset` slot
otherwise, and runs that slot's reset (checkout base detached, `git clean -fd`) in the confirm
step: for a create-hook lease, in `SessionStart`'s `take --confirm`, which has full file access; for
any other `take`, before it prints the path (A5). `refresh` resets `needs-reset` slots before it
clones anything, and counts `creating` and `warming` slots as ready when it tops the pool up to
`ready` (A4; A5).

| # | From | To | Caused by | Source |
|---|---|---|---|---|
| 1 | — | `creating` | `upool init` (first slot, from the main checkout with its Editor closed); `upool take` when no slot is `ready` and none `needs-reset` can be reset ((f) transition 19), and the pool is below `max_slots` (not with `--no-create`); `upool refresh` topping the pool up to `ready`, spawned detached by the `SessionStart` hook. After the first slot, only when a seed qualifies ((g) step 0) | D-commands; D-lifecycle; D-env; A4; A19 |
| 2 | `creating` | `ready` | the clone recipe (g) completes and its step 8 checks pass | D-lifecycle; D-leases; A4 |
| 3 | `ready` | `warming` | `upool refresh [--fetch]` moves an idle ready slot to the current base (`origin/<base>` with `--fetch`), forward only, and re-warms it under the cold-import semaphore | D-commands; D-lifecycle; A4; A41 |
| 4 | `ready` | `leased-unconfirmed` | `WorktreeCreate` hook, pooled branch: `upool take --no-create --holder <session_id> --timeout 20`, passing over a slot that is quarantined or that the app's record names (A50) | D-route; A50 |
| 5 | `ready` | `leased` | `upool take <name>` from Terminal, an explicit `take` by a subagent, `upool run`; `take` checks out the branch `<name>`, creating it from `--base` (default `base`) when it does not exist, and the lease starts confirmed. It skips a slot that is quarantined or that the app's record names (A50) | D-commands; D-route; A6; A18; A50 |
| 6 | `leased-unconfirmed` | `leased` | `SessionStart` hook: `upool take --confirm "$cwd"`, matched by worktree path; it records the holder PID. It checks out no branch: the slot stays detached at base, and the context the hook prints tells the session how to branch ((b), "Context for the session") | D-env; A6; A18; #284 |
| 7 | `leased-unconfirmed` | `ready`, or `needs-reset` when the lease's `reset_pending` is set | the lease is older than `confirm_timeout` (60 s): the app refused the session and no remove will come. `take`, `status` and `doctor` end such a lease whenever they read the pool; the slot goes back to the state it was handed out from, since a slot that came through transition 10 never had its deferred reset. While the app's record cannot be read, each expiry counts in the slot's `unconfirmed_expiries`, which quarantine it at 2 (A50) | D-leases; S§8 A.7; A23; A50 |
| 8 | `leased` | `needs-reset` | `WorktreeRemove` hook, the slot clean | D-route; A5 |
| 9 | `leased` | `parked` | `WorktreeRemove` hook, the slot dirty | D-route; S§8 A.8; A5 |
| 10 | `needs-reset` | `leased-unconfirmed` | `WorktreeCreate` hook, pooled branch, when no slot is `ready`; the deferred reset then runs inside transition 6's `take --confirm` | D-env; D-route; A5 |
| 11 | `leased` | `ready` | `upool release`, clean: `save_all` then `unity close <path>` for an Editor it opened, revert define-order noise, checkout base detached, `git clean -fd` | D-commands; D-lifecycle; A5 |
| 12 | `leased` | `parked` | `upool release`, dirty | D-commands; A5 |
| 13 | `leased` | `ready` | reclaim: the lease has a holder PID **and** it is dead **and** no live Editor in the ledger **and** the app's record does not name the slot (A50) **and** the slot clean. A lease with no holder PID (a bare `take`) is never reclaimed: it ends on `release`, or a person's `release --force`, and `doctor` warns once it is older than `agent_ttl` | D-leases; A6 |
| 14 | `leased` | `parked` | reclaim: the holder PID dead, the app's record not naming the slot (A50), the slot dirty | D-leases; A50 |
| 15 | `ready` | removed | `upool prune --yes`: idle, merged, clean slots beyond `ready`; LRU to `max_disk`; `shrink_after` | D-commands; D-disk |
| 16 | `parked` | — | no automatic transition; `prune` lists it and a person resolves it | D-route |
| 17 | any | missing | the slot left the disk or `git worktree list`; `take` skips it, `doctor` reports it and it is recreated | D-route; S§10 |
| 18 | `warming` | `ready` | `refresh` finishes the move to base and the re-warm, or a re-warm that failed with its Editor gone, or the clone that holds the slot as its seed finishes copying it, and the slot is clean | D-commands; A4; A19; A40 |
| 19 | `needs-reset` | `leased` | `upool take <name>` from Terminal, an explicit `take` by a subagent, `upool run`, when no slot is `ready`; the reset runs, then `take` checks out the branch `<name>` as in transition 5, before the path is printed, and the lease starts confirmed | A5; A6; A18 |
| 20 | `needs-reset` | `ready` | `upool refresh`, before it clones anything: checkout base detached, `git clean -fd` | A5 |
| 21 | `creating` | removed | the owner PID is dead: `doctor --fix`, or the next `take` or `refresh`, removes the slot's worktree registration if `git worktree add` got that far (`git worktree remove --force`), then its directory and its entry | A4 |
| 22 | `warming` | `ready` or `parked` | the owner PID is dead and the ledger shows no live Editor in the slot: the slot is checked again; clean → `ready`, and a later `refresh` moves it to base; dirty → `parked`. A live Editor upool opened headless there, which a re-warm's failed close left, is closed by the next `refresh` first (A40 as amended by #273) | A4 |
| 23 | `ready` | `warming` | a clone chooses the slot as its seed ((g) step 0) and holds it while step 4 copies it | A19 |
| 24 | `leased` | removed | reclaim: the lease has a holder PID **and** it is dead **and** no live Editor in the ledger **and** the app's record does not name the slot (A50) **and** the slot's directory is not on disk, as the desktop app leaves a slot it deleted on an archive that sent no `WorktreeRemove` ((a), WorktreeRemove rules). The next `take`, `refresh` before its top-up, and `doctor --fix` drop the slot's entry, after `git worktree prune` if git still lists it, so that a clone can replace it within `max_slots`, under the lowest free `slot-N` ((g) step 2), which may be the dropped slot's own. Until then `status` shows the slot `missing`, and `doctor` names the fix. A dead holder's slot still on disk is 13's or 14's, which `refresh` leaves | D-leases; A6; A50; #277 |

`upool run <name> -- <cmd>` is transition 5 or 19, then 11 or 12, around the command (D-commands).
`take <name>` fails, naming the worktree, when git already has the branch checked out in another
worktree, the main checkout included (A18).

Every checkout upool makes in a slot ((g) step 7, the resets in transitions 10, 11, 19 and 20, and
`refresh`'s move in transition 3) compares `unity cache key "<slot>"` before and after it. A change
means the next open is a large reimport: upool reports it and sets the slot's `reimport_pending`,
and the next `upool open` charges that open as a cold import and clears it (A20).
`release` refuses a live session's slot without `--force` and honours `--if-lease-id` (D-commands).

Agent worktrees are not slots: the hook creates them, nothing releases them, and `prune` removes one
when it is clean and its parent process is gone or it is older than `agent_ttl` (D-route; D-commands;
S§9 F.3).

## (g) Clone recipe

Run from Terminal or the tool's own detached process, never inside the create hook. Every git call
sets `UNITY_SKIP_HOOKS` (D-lifecycle).

| Step | Shell | Source |
|---|---|---|
| 0 | Choose the seed. `init`'s first slot seeds from the main checkout, with its Editor closed. Any later clone takes the first of these that has no live Editor (by the ledger, an instance file naming a running Editor, or a running Editor that has it as its `-projectpath` or holds its `Temp/UnityLockfile` open; A45; A49) and passes step 1: the freshest ready slot; a `needs-reset` slot, after its reset; the main checkout. A slot chosen as the seed is held as `warming` until step 4 has copied it ((f) transition 23). If none qualifies, nothing is cloned: `take` waits or fails as for a full pool, and the top-up exits, each saying why | D-lifecycle; A19 |
| 1 | Staleness check on the seed's Unity project (A51): newest mtime under `Assets/**/*.cs` against the Editor's last compile, the newer of `Library/ScriptAssemblies` and the newest `.dll` in the build cache's Editor DAG, `Library/Bee/artifacts/<hash>E….dag/` (the Editor copies an assembly into `ScriptAssemblies` only when its content changed; player DAGs such as `<hash>P.dag` do not count); a missing `ScriptAssemblies` is stale. `git -C <seed> rev-parse HEAD` and `git -C <seed> status --porcelain`. If stale, refresh it with a batch open (about 16 s); a seed never has a live Editor (step 0), so the design's `unity recompile` case does not arise. `unity cache key` is compared across checkouts instead (step 7; (f)) | D-lifecycle; S§8 D.1, D.2; A19; A20; #144 |
| 2 | Write the `creating` entry, with this process in `owner_pid`, to `state.json` under the lock, then drop the lock | D-leases; A4 |
| 3 | `git -C <repo> worktree add --no-checkout --detach <repo>/.claude/worktrees/slot-N <seed-head>`, where `<seed-head>` is `git -C <seed> rev-parse HEAD`, as the spike measured | S§2 TA; S§9 E.1; A10 |
| 4 | For each top-level entry `<e>` of `<seed>` not in the exclusion list: `cp -cR <seed>/<e> <slot>/<e>`; `.claude` is copied without its `worktrees` child. For a pool whose `project` is a subfolder, the folders down to it are made in the slot, each with its seed folder's mode and mtime, and their entries copied the same way, so that the project's exclusions apply in the project alone (A51) | S§2 TA; S§9 E.1; D-clone; A51 |
| 5 | `rm -f <slot>/Library/EditorInstance.json <slot>/Library/ProtocolInstance.json` and `rm -rf <slot>/Library/Pipeline`, in the slot's Unity project, `<slot>/<project>` for a pool whose `project` is set (A51) | D-lifecycle; S§2 T1.5–T1.6; A51 |
| 6 | `git -C <slot> reset -q` to rebuild the index (7.3 to 7.7 s) | S§2 TA; S§9 E.1 |
| 7 | Move the slot to base. If the seed was dirty, `git -C <slot> checkout -- .` and `git -C <slot> clean -fd`, which keeps gitignored files; then, if HEAD is not base, `git -C <slot> checkout --detach <base>`. The first open imports only the difference between `<seed-head>` and base; a seed already clean at base, as every ready slot is, makes this step do nothing. Compare `unity cache key "<slot>"`, of the slot's Unity project (A51), before and after the checkout; a change sets `reimport_pending` | A10; A20; A51 |
| 8 | Verify `git -C <slot> status --porcelain` is empty, HEAD is base, the slot's `.git` file points back into `<repo>/.git/worktrees/`, and the slot is in `git worktree list`; mark it `ready`, with `last_used` the time it was marked | D-leases; D-route; A10; A42 |

Exclusion list, exactly: `.git`, `Temp`, `Logs`, `obj`, `Builds`, `.claude/worktrees` (D-clone;
S§2 TA; S§9 E.1). `.git` and `.claude/worktrees` are the checkout's, at its root; `Temp`, `Logs`,
`obj` and `Builds` are what Unity regenerates, in the Unity project, which for a pool whose
`project` is a subfolder is that folder, so a `Builds` of the repository's own at the root is
copied (A51).

Measured: 25.9 s beside the repo (18.2 s copy, 7.7 s index) and 24.6 s in the managed directory
(17.3 s, 7.3 s); 47 MB and about 0 of disk; `git status` clean; mtimes preserved; 0 assemblies
recompiled on first open; the 21 relative symlinks under `.claude/skills` resolve inside the slot
(S§2 TA; S§9 E.1; S§10). `doctor` checks the preconditions: `.claude/worktrees` ignored
(`git check-ignore`), `git ls-files | grep -c '^Library/'` prints 0, APFS clone sharing is physical
(D-commands; D-lifecycle).

## (h) RAM budget

Every setting below is a user setting: `~/.config/upool/config.toml` or a `UPOOL_*` variable sets
it, and the repo file takes none (A30). Each default is a starting point the user overrides after
measuring their own Editors.

| Setting | Default | Source |
|---|---|---|
| `editor_ram_budget_gb` | physical RAM / 3 (21.3 at 64 GB) | #287; the first benchmark run |
| `editor_ram_gb_gui` | 6, per long-lived GUI Editor | #287; the first benchmark run |
| `editor_ram_gb_headless` | 2.5, per long-lived headless Editor | D-editors; #287 |
| `editor_ram_gb` | none: the old name of `editor_ram_gb_gui`, which a layer that sets it and not `editor_ram_gb_gui` sets; a layer that sets both takes `editor_ram_gb_gui` | #287 |
| `helper_ram_gb` | 2, once any Editor is up | D-commands; D-editors |
| cold-import charge | 4.5 GB, instead of the Editor's mode charge unless that is larger, while the Editor's cold import runs; a constant, not a setting (A9, as amended) | D-editors; A9 |
| `max_cold_imports` | 1 | D-commands; D-editors |
| `max_editors` | derived unless set; 6 at 64 GB | D-commands; D-editors; #287 |
| open-for flag | 2 h: `upool status` flags an Editor open longer than this since `open` saw it ready, counted in whole minutes; it charges and closes nothing; a constant, not a setting | #281; the first benchmark run |

Charge against the budget:

```text
mode charge  = editor_ram_gb_gui for a gui Editor, editor_ram_gb_headless for a headless one
Editor's charge = its mode charge, or max(4.5, its mode charge) while its cold import runs
charge = (helper_ram_gb if any Editor is in the ledger, else 0) + Σ Editor's charge
admit an open when the new charge ≤ editor_ram_budget_gb, the Editors ≤ max_editors
  and the cold imports ≤ max_cold_imports

smaller = min(editor_ram_gb_gui, editor_ram_gb_headless)
max_editors (when unset) = floor((editor_ram_budget_gb − helper_ram_gb
                                  − max_cold_imports × max(0, 4.5 − smaller)) / smaller)
                         = floor((21.3 − 2 − 2) / 2.5) = 6 at 64 GB
```

At 64 GB the defaults admit three GUI Editors (2 + 3 × 6 = 20 GB), or six headless ones (17 GB),
or a mix such as two GUI Editors and two headless ones (19 GB). A refusal names the limit and the
charge the Editor would have had, as does the wait behind a cold import (A38; #287).

What each default is for, from the first benchmark run's "Memory per Editor"
([#276](https://github.com/weslo/upool/pull/276); 64 GB M1 Max, three sessions, each Editor's
resident size summed with its children's, one level down):

- **`editor_ram_gb_gui` = 6** is a GUI Editor at work. A fresh one was 2.7 to 2.8 GB; after an hour
  of play mode, builds and shader compilation each was 6.1 to 6.5 GB. Three cost 19.0 GB together
  while the single charge gave them 7.5 GB, so the budget would have admitted Editors that did not
  fit. The 0.1 to 0.5 GB each ran over 6 is inside the helper allowance, since the measure already
  counts the children: three are charged 2 + 18 = 20 GB against 19.0 measured.
- **`editor_ram_gb_headless` = 2.5** is the charge the design gave every Editor (D-editors), kept
  for headless ones: a fresh headless Editor was 2.0 GB with its children, and idle headless
  Editors grew to 1.9 to 2.3 GB over 19.5 hours (S§8 B.5). No headless Editor has been measured
  under hours of work, so this is the default to check first (D-unverified).
- **`editor_ram_budget_gb` = a third of physical RAM** is the share of the machine Editors may be
  charged: at 64 GB, 21.3 GB, room for the three GUI Editors at work the run measured, with
  nothing short of memory, and the helper allowance. The other two thirds are for macOS, the
  desktop app and its sessions, and the players and builds they run beside their Editors. It was a
  quarter while every Editor was charged 2.5 GB; at a quarter, 16 GB, the new charges admit two
  GUI Editors, not three. Below about 20 GB of RAM the default admits no Editor, so a smaller
  machine sets this after measuring.
- **`max_editors`, derived,** is the most Editors the budget can hold: as many as fit at the
  smaller charge beside the helper allowance, with room for each cold import `max_cold_imports`
  allows to cost what it does over that charge. So, unset, it refuses no Editor that the budget,
  which charges by mode, has room for beside the cold imports, and the budget decides between GUI
  and headless. Set, it is a cap on the count whatever the charges.
- **The cold-import charge** stays 4.5 GB, the spike's cold-importing Editor (S§2 T5), for a
  headless Editor. A GUI Editor is charged its larger mode charge while it imports, so that its
  charge never rises when the import ends, after the budget admitted it.

**The open-for flag, 2 h,** is when `upool status` marks an Editor as open long, so that one a done
session left running is visible ((e), the Editor ledger; #281). On the same run, in its step
timings, no session kept an Editor open for its work longer than about an hour: B's and C's GUI
Editors were ready at 19:42 and 19:44Z, and the work ended at 20:38Z. B and C then kept theirs open
2 h 50 min, about 12 GB and two of three seats, while they waited on review. Two hours is twice the
longest working open, so a session at that pace is not flagged at work, and each of those Editors
would have been flagged about an hour into its wait. It measures time open, not time idle, since
upool hears none of a session's own Unity calls, so a session still at work after two hours is
flagged too; the session's instructions, which say to close the Editor once the work is done
((b), "Context for the session"), are what closes it.

The `max_editors` formula is derived, not quoted[^4]. The gate is this ledger count, never
`memory_pressure`, which read 92 to 93 % free under 12.5 GB of Editor RSS (D-editors; S§6).
Measured basis before the benchmark: warm batch Editors 1.43 GB each; idle GUI Editors 1.8 to 1.9
GB after 3 minutes; idle headless Editors 1.9 to 2.3 GB after 19.5 hours; a cold import peaks at
4.2 to 4.5 GB; two concurrent cold imports, 12.5 GB total and 10 % slower, both exited 0 (S§2 T5,
T5.5; S§8 B.5, C.1). The defaults above replace D-commands' and D-editors'
`editor_ram_budget_gb = RAM/4` and single `editor_ram_gb = 2.5`, which the benchmark measured as
too low for GUI Editors at work (#287).

Other defaults from the same paragraph: `ready = 1`, `max_slots = 3`, `shrink_after = 14d`,
`agent_ttl = 24h`; `confirm_timeout = 60s` (D-commands; D-leases).

## Open questions

Each question keeps its number wherever it is cited.

### Decide before Stage 2

These define M0's state types. M0 and M1 run one issue at a time, so a `decision-needed` issue for
any of them would stall the whole chain: each had to be answered here before Stage 2 (design.md,
Appendix A) could start. All five are answered (maintainer decision, 2026-10-18), and (e), (f) and
(g) follow the answers.

- **4. `warming`.** Neither document names it. Is it a persisted state (the "acquisition incomplete"
  entry), and does `refresh`'s re-warm take a ready slot out of circulation while it runs?

  **A4.** Yes to both, as two persisted states. `creating` is the "acquisition incomplete" entry:
  written before `git worktree add` with the cloning process in `owner_pid`, so that while the lock
  is dropped no other process hands the slot out, picks the same `slot-N`, or leaves it out of the
  `max_slots` count. `warming` is a ready slot that `refresh` is moving to base and re-warming. It
  is out of circulation until it is `ready` again, because a session could otherwise land in a slot
  mid-checkout, or in one whose batch Editor holds `Temp/UnityLockfile`. `take` skips both, and the
  top-up counts both as ready. A dead owner is recovered by state: a `creating` slot is removed, and
  a `warming` slot is checked again and goes back to `ready` if clean or to `parked` if not ((f),
  transitions 1–3, 18, 21 and 22).
- **5. `needs-reset`.** `take` lists `needs-reset` as a skip reason (D-leases), yet the
  `SessionStart` hook "runs the deferred reset if the slot is marked `needs-reset`" (D-env), which
  only happens if the create hook handed such a slot out. Does the pooled create branch accept
  `needs-reset` slots? If not, what resets them?

  **A5.** Yes, when no slot is `ready`: every `take` hands out `ready` slots first and `needs-reset`
  ones after, so `needs-reset` is not a skip reason. The reset runs in the confirm step: for a
  create-hook lease, in `SessionStart`'s `take --confirm`; for any other `take`, before the path is
  printed. `refresh` also resets `needs-reset` slots to `ready`, before it clones anything. And a
  clean slot now also needs a HEAD that some ref contains, because hook-made slots run detached
  (S§9 E.5) and a reset would otherwise orphan a session's commits; such a slot is parked ((f),
  the definition of clean and transitions 8–12, 19 and 20).
- **6. Leases outside the hook.** Do leases from a Terminal `take`, `upool run` or a subagent's
  explicit `take` start `confirmed: true`? If not, they would expire after `confirm_timeout` with no
  `SessionStart` to confirm them.

  **A6.** Yes. Only the create hook's lease starts with `confirmed: false`, set inside
  `internal/hooks` and never by a CLI flag. Dead-PID reclaim needs a holder PID that lives as long
  as the lease: `upool run` records its own; a create-hook lease gets the `SessionStart` hook's
  parent, the session's CLI process, at confirm; a bare `take` records none, because its own process
  exits at once and its parent, from a Claude Code Bash tool call, is probably a shell that exits
  after each command (unverified). A lease with no holder PID is never reclaimed automatically: it
  ends on `release`, or a person's `release --force`; `status` shows its age and `doctor` warns once
  it is older than `agent_ttl` ((e) Lease; (f) transitions 5, 6, 13 and 19).
- **7. Schema keys.** The design gives no key names (except `lease_id` and `confirmed`), no timestamp
  format, no schema-version field and no derivation for `<repo-key>`. The placeholders in (e) need a
  decision before M0's state types.

  **A7.** The keys are the snake_case names in (e), exactly. Timestamps are RFC 3339 strings in
  UTC; process start times come from `internal/proc` and are compared at its precision. Each file
  has a top-level `schema_version`, `1` for now: a newer version is refused, an older one migrated
  on the next write. `<repo-key>` is the canonical path's last element, a `-`, and the first 8 hex
  digits of the SHA-256 of the canonical path (`down-3f9a1c2e`); the registry stays the source of
  truth ((e)). The `refresh_job` object, which (e) first gave only as "PID, start time", has the
  keys `pid` and `pid_start`, both always set while the object is present
  ([#38](https://github.com/weslo/upool/issues/38)).
- **10. Clone commit.** The spike cloned at the seed's `HEAD`; the design says "clone at base". If
  base differs from the seed's `HEAD`, step 6 leaves the slot dirty. Must the seed be at base, or
  does the recipe check base out after step 6?

  **A10.** The recipe checks base out. It clones at the seed's HEAD, as the spike measured, then
  reverts anything a dirty seed left in the slot and runs `git checkout --detach <base>` before the
  final checks ((g) step 7). The first open imports only the difference between the seed's HEAD
  and base, the same delta-only cost `refresh --fetch` accepts, and `seed_head` records the commit
  the Library matches. A seed already clean at base, as every ready slot is, costs nothing extra.

### Decided for M1

Stage 2 filed these as `decision-needed` issues because each blocks the M1 chain. All five are
answered (maintainer decision, 2026-10-18), and (e), (f) and (g) follow the answers.

- **17. The default for `base`**
  ([#22](https://github.com/weslo/upool/issues/22)). (e) has `init` take `base` from flag,
  `UPOOL_*`, `.upool.toml` or user config, and design.md gives every other setting a default but
  not this one; `init` has no `--base` flag. What is `base` when nothing sets it?

  **A17.** origin's default branch: `git symbolic-ref --short refs/remotes/origin/HEAD`, without its
  `origin/` prefix. When that ref is missing (a repository created locally and pushed later), the
  current branch. `init` prints which it chose and writes it into `.upool.toml`, so the value is
  visible, editable and shared. A local base branch behind `origin/<base>` makes new slots start
  behind it until `refresh --fetch` ((e) `base`).
- **18. What `take <name>` names**
  ([#23](https://github.com/weslo/upool/issues/23)). design.md gives `take <name>`, `path <name>`,
  `release [path|name]` and `run <name>`, and says take checks out "the requested branch", but (e)
  has no lease name and the create hook's take passes none. What does `<name>` name?

  **A18.** A branch. `take` checks `<name>` out in the slot, creating it from `--base` (default
  `base`) when it does not exist; `path`, `release` and `run` find the slot whose HEAD is that
  branch, from `git worktree list --porcelain`. The lease gains no key. git checks a branch out in
  one worktree at a time, so taking a branch checked out elsewhere, the main checkout included,
  fails with an error naming that worktree. `release` leaves the branch and checks out base
  detached, so committed work stays on the branch and the slot counts as clean (A5). The create
  hook's take has no name, and its slots stay detached ((e) Lease; (f) transitions 5 and 19).
- **19. The seed when no slot is ready**
  ([#24](https://github.com/weslo/upool/issues/24)). (g) step 0 seeds later slots from "the
  freshest ready slot", but `take` clones only when no slot is ready, and with `ready = 1` the
  top-up after a handout usually finds none. What does a new slot seed from?

  **A19.** The first candidate that has no live Editor and passes the staleness check: the freshest
  ready slot; a `needs-reset` slot, after its reset; the main checkout. The chosen slot is held as
  `warming` while the copy reads it, so no session writes to it mid-copy. If none qualifies,
  nothing is cloned, and `take` or the top-up says why. A slot that its reset moved to another
  commit is usually stale, because the checkout gives changed scripts new mtimes, so it falls
  through to the next candidate until the stale-seed refresh exists ((f) transitions 1, 18 and 23;
  (g) steps 0 and 1).
- **20. What `unity cache key` is compared against**
  ([#25](https://github.com/weslo/upool/issues/25)). The key hashes the Editor version,
  `packages-lock.json` and the build target, all read from the checkout, so on its own it says
  nothing about the Library, and (e) stored no key.

  **A20.** The key before and after each checkout upool makes in a slot: (g) step 7, the resets in
  `release`, `take --confirm` and `refresh`, and `refresh`'s move to base. A change means the next
  open is a large reimport: upool says so and sets the slot's `reimport_pending`, and from M3 the
  next `upool open` charges that open as a cold import and clears the flag. `reimport_pending` is
  the one key this adds to (e); nothing implements `schema_version` 1 yet, so the version stays 1
  ((e) Slot; (f); (g) step 7).
- **21. What `init --slots N` does**
  ([#26](https://github.com/weslo/upool/issues/26)). design.md gives `init [--slots N]` but not
  whether N is a one-off count or a setting.

  **A21.** `init` clones N slots now (1 ≤ N ≤ `max_slots`) and writes nothing to config; slots after
  the first seed as A19 says, normally from `slot-1`. Keeping N slots ready is `ready`'s job in
  `.upool.toml`. Slots beyond `ready` become `prune` candidates after `shrink_after` idle, and
  `init`'s help says so (D-commands).

### Decided for M2

Stage 2 filed these as `decision-needed` issues because each blocks part of the M2 chain. All five
are answered (maintainer decision, 2026-10-20), and (a) and (b) follow the answers. Three of them
need captures first, which [#148](https://github.com/weslo/upool/issues/148) records.

- **11. WorktreeCreate wait** ([#16](https://github.com/weslo/upool/issues/16)). The pooled branch
  may wait up to 20 s for a slot. How long the desktop app waits for a create hook before failing
  was never measured.

  **A11.** Measure it before the pooled branch is built. A create hook that logs its start, sleeps
  30 s and then prints a path shows whether the app waits that long and, if not, when it gives up;
  the result is a capture ([#148](https://github.com/weslo/upool/issues/148)). The pooled branch's
  wait is then the smaller of 20 s and the measured limit less 5 s, so that the hook fails with
  upool's own message before the app gives up ((a);
  [#78](https://github.com/weslo/upool/issues/78)).
- **13. Pooled-repo match** ([#18](https://github.com/weslo/upool/issues/18)). Every capture had
  stdin `cwd` at the repository root. Must a pooled request's `cwd` equal the registered main
  checkout, or may it be a subdirectory?

  **A13.** A prefix. A request whose canonical `cwd` is a registered main checkout, or inside one,
  routes to that pool; where registered repositories nest, the innermost wins. A `cwd` inside
  `<repo>/.claude/worktrees/` is a slot or an agent worktree, not the main checkout, so it takes the
  pass-through branch. The match compares `internal/paths` keys with `paths.Within`, so it needs no
  git call from the disclaimed helper ((a); [#72](https://github.com/weslo/upool/issues/72)).
- **14. Other `SessionStart` sources** ([#19](https://github.com/weslo/upool/issues/19)). Only
  `source: "startup"` was captured. Should `take --confirm` behave differently on `resume`, `clear`
  or `compact`?

  **A14.** Yes. On `startup` it does everything (b) lists. On `resume`, `clear` and `compact` it
  appends `export UNITY_PROJECT_PATH=<slot>` to `CLAUDE_ENV_FILE` and, while the slot's lease is
  held, records its parent as the lease's holder PID, since a resumed session may run in a new CLI
  process. It does not re-copy the agent files, which would overwrite edits the session made to
  them, and does not reset or start `refresh`. Each source is captured first, with the hook's parent
  PID ([#148](https://github.com/weslo/upool/issues/148)), and the session-start hook is built
  against those captures ((b); [#77](https://github.com/weslo/upool/issues/77)).
- **15. CLI remove and `SessionEnd`** ([#20](https://github.com/weslo/upool/issues/20)). No
  `WorktreeRemove` or `SessionEnd` stdin exists for a logged-in CLI session, so those code paths
  have no fixture (D-unverified; S§8 A.9).

  **A15.** Capture, then build. Both are captured from a logged-in interactive `claude --worktree`
  session with `scripts/capture-hook.sh` ([#148](https://github.com/weslo/upool/issues/148)), and
  `SessionEnd`'s best-effort release is built and tested against that capture, as rule 1 requires
  ([#80](https://github.com/weslo/upool/issues/80)). If `SessionEnd` never fires there, #80 closes
  without code, and `WorktreeRemove` and `upool run` remain the releases. The `WorktreeRemove`
  capture fills (a)'s CLI column. It fired, and #80 closed without code all the same (A25).
- **22. Removing a pass-through worktree** ([#27](https://github.com/weslo/upool/issues/27)). The
  user-scope `WorktreeRemove` hook runs for every repository, and the app accepts exit 0 with the
  directory still present ((a)). What does it do with a worktree in a repository upool does not
  manage?

  **A22.** Remove it when clean: `git -C <cwd> worktree remove <worktree_path>` when the worktree is
  clean as (f) defines it; when dirty, keep it and say so on stderr; exit 0 either way. Leaving it
  for `prune` would need new state, since nothing records pass-through worktrees. The pass-through
  create branch already runs `git worktree add` from the same disclaimed helper, which the spike
  measured working (4634 ms), so the remove is the same kind of git write, and M2's gate checks it
  ((a); (f); [#74](https://github.com/weslo/upool/issues/74)).

### Decided during M2

Raised while an M2 issue was built, rather than filed by Stage 2.

- **23. Where an unconfirmed lease's origin is kept**
  ([#75](https://github.com/weslo/upool/issues/75)). An unconfirmed lease that expires sends its
  slot back to the state it was handed out from, and `take --confirm` runs the deferred reset only
  for a slot handed out from `needs-reset` (#76). Once the slot is `leased-unconfirmed`, though,
  nothing in (e) said which of `ready` or `needs-reset` it came from.

  **A23.** The lease records it, as `reset_pending`: `true` when the create hook's take hands out a
  `needs-reset` slot (transition 10), `false` for a `ready` one (transition 4). `take --confirm`
  reads it to run the deferred reset and clears it, and an expiry reads it to send the slot back to
  `needs-reset` rather than `ready` (transition 7). It needs no git call, and `schema_version` stays
  1, as it did for `reimport_pending` (A20) (maintainer decision, 2026-10-20; (e) Lease; (f)).

- **24. Whether the hooks need scripts**
  ([#163](https://github.com/weslo/upool/issues/163)). The design put a script in
  `~/.upool/hooks` between each hook and upool, because the spike saw a script under `~/Documents`
  fail from the desktop app's helper (S§2 T7.6). No one had tried a binary there. A desktop worktree
  session ran a user-scope create hook whose script, outside `~/Documents`, ran a upool built in a
  checkout under it: upool exited 0 and the app logged `Created hook-based worktree`. From the
  checkout, through `Claude.app/Contents/Helpers/disclaimer`, the helper the spike found running the
  hooks, `head` on a file and `sh` on a script both failed with `Operation not permitted`, but upool
  ran, directly and from `sh -c` (desktop app 3.1623.0, macOS 15.7.3;
  `evidence/exec-probe/hook.txt`, `evidence/exec-probe/helper.txt`,
  `evidence/logs/desktop-exec-probe-main.log`).

  **A24.** The helper cannot read a file under `~/Documents`, but it can run a binary there, so
  upool is its own hook command. `setup` registers `upool hook <event>` in exec form, by the path
  `PATH` finds upool at, and installs no scripts. A handler that runs `upool hook`, by any path, is
  upool's, so a later `setup` replaces it. What the hooks read still lives outside the protected
  folders, under `~/.upool/` (maintainer decision, 2026-10-20; (a); (e)). A26 moves the
  registration from `setup` to `init`, per project; the exec form and the path stay.

- **25. Whether `SessionEnd` releases a lease**
  ([#80](https://github.com/weslo/upool/issues/80)). A15 said to build `SessionEnd`'s best-effort
  release against its capture, and the capture (#148) shows what it would have to do. Its stdin
  names no slot: `cwd` is the main checkout and `transcript_path` is keyed by the repository, so
  only `session_id` would tie it to a lease, and only a CLI session's. `/clear` ends a session with
  `reason: "clear"` under the lease holder's id while the same CLI process carries on in the
  worktree. And the interactive session's `/exit` that sent it also sent `WorktreeRemove`, which
  ends the lease already. `claude -p --worktree`, the case it was meant for, was not captured.

  **A25.** upool registers no `SessionEnd` hook, and #80 closed without code. `WorktreeRemove`
  releases desktop and interactive CLI sessions. `upool run` is the release for `-p` sessions and
  other agents, and a `-p` session run without it is left to the dead-PID reclaim of `take` and
  `doctor --fix`, since its confirmed lease records the CLI's PID (A6; (f) transitions 13 and 14)
  (maintainer decision, 2026-10-20; (b); `hooks/cli-session-end.json`;
  `hooks/session-start-clear.json`).

- **26. Where upool's hooks are registered** ([#171](https://github.com/weslo/upool/issues/171)).
  The design registered them once per machine, in `~/.claude/settings.json`, because the spike saw a
  project-scope hook get "provenance not vouched" from the desktop app (S§8 A.2–A.5). The spike's
  own log shows the hook **ran**: the app skipped only the per-machine config overlay and auto-trust
  (`evidence/logs/desktop-probe-main.log`). A user-scope hook, with no matcher, runs for every
  repository on the machine. A probe on 2026-10-20 (desktop app 3.1623.0) registered `upool hook
  worktree-create` and `worktree-remove` and a `SessionStart` probe in a scratch repository's own
  `.claude/settings.local.json`, with no user-scope hooks. The create hook ran and upool made the
  worktree, inside `.claude/worktrees`; the app skipped the overlay and auto-trust; the project's
  `SessionStart` ran in the worktree session and its `CLAUDE_ENV_FILE` export reached it; the app
  passed `--project-config-root <main checkout>`; and on archive the remove hook removed the
  worktree (`evidence/logs/desktop-project-scope-main.log`,
  `evidence/project-scope-probe/probe.txt`).

  **A26.** upool's hooks, skill and instruction blocks are per project. `upool init` registers
  `upool hook <event>` for `WorktreeCreate`, `WorktreeRemove` and `SessionStart` in the project's
  `.claude/settings.local.json`, in exec form by the path `PATH` finds upool at, as `setup` did at
  user scope (A24). It installs the skill in the project's `.claude/skills/upool/` and
  `.agents/skills/upool/`, and upserts the block into its `CLAUDE.md` and `AGENTS.md`; A43 retires
  both, so that `init` writes the hooks' settings and no other agent file, and takes an earlier
  upool's skill and blocks out of the files git does not track (#230). `upool setup`
  goes, and upool never writes the user's own Claude Code settings. The skipped overlay costs
  nothing: the session-start confirm re-copies the agent files (until A44, under which the files a
  project's `.worktreeinclude` names are mirrored into free slots instead). The work is #173 (`init` registers
  the hooks), #174 (`setup` removed, the skill and blocks per project) and #175 (`doctor`)
  (maintainer decision, 2026-10-20; (a)).

  **Measured** ([#172](https://github.com/weslo/upool/issues/172), desktop app 3.1623.0, Claude Code
  2.1.304; `evidence/logs/desktop-project-scope-capture-main.log`,
  `evidence/project-scope-capture/capture.txt`). Three desktop worktree sessions under project-scope
  hooks, one started by the user and two by a session, logged `worktree=1940ms`, `129ms` and
  `154ms`, with upool's own create at 50 to 60 ms: the probe's 232804 ms did not recur, and its
  cause stays unknown. Hooks in `settings.local.json` and in a committed `settings.json` behaved
  alike: the app ran them, skipped the overlay and auto-trust both times, and no session it drove
  showed a difference for the skipped auto-trust. Each hook fired once per event: a worktree that
  carried its own copy of `settings.json` from its start, and one given a `settings.local.json`
  mid-session, never ran theirs, since the app runs the session with `--project-config-root` the
  main checkout. The create and remove hooks ran under `Claude.app/Contents/Helpers/disclaimer`, and
  `SessionStart` and `UserPromptSubmit` in the session's CLI process. `claude -p --worktree` ran the
  project's create and `SessionStart` hooks in its own process. So `init` registers in
  `settings.local.json`, which holds this machine's path to upool and stays out of git, and the
  slots' copies need no handling.

- **27. Whether a lease holds a `git worktree lock`**
  ([#181](https://github.com/weslo/upool/issues/181)). The design held each lease as a
  `git worktree lock` on its slot as well, as insurance, since the spike saw the app never lock or
  touch a slot a hook made (D-leases; S§8 A.4). The first M2 gate run (2026-10-21, desktop app
  3.1623.0, Claude Code 2.1.304) archived two desktop sessions in slots, each idle with its lease
  confirmed. Each time, the app checked for a lock before it ran any hook, logged
  ``Refusing to remove worktree … locked with `git worktree lock` (kept with its entry). Unlock it
  to let cleanup proceed.``, and never ran `WorktreeRemove`. Both slots stayed `leased` with their
  holders dead. Nothing in upool runs before that check, so upool cannot drop the lock in time
  (`evidence/logs/desktop-archive-lock-main.log`). The archive of an unlocked worktree a hook made
  ran the remove hook in #171 and #172.

  **A27.** No lease takes a `git worktree lock`: a lease is its `state.json` entry alone, with its
  holder PID, for the create hook's, `take`'s and `run`'s leases alike. Where a lease ends,
  `release`, the dead-PID reclaim and an unconfirmed lease's expiry still unlock a slot git has
  locked, which frees a slot an earlier upool locked. The insurance is not replaced: `git worktree
  remove` without `--force` already refuses a dirty tree, and upool checks a slot's `.git` backlink
  before it trusts the slot. The work is #182 (maintainer decision, 2026-10-21; (a); (e)).

- **28. What a desktop archive does with a dirty slot**
  ([#185](https://github.com/weslo/upool/issues/185)). The remove hook parks a dirty slot
  (transition 9), as the spike saw an archive with an untracked file fire it (S§8 A.8). The second
  M2 gate run (2026-10-21, desktop app 3.1623.0) archived its sessions through the app's session
  tool. For a slot holding an untracked file, the app logged `Archived session` and nothing more:
  no cleanup, no `WorktreeRemove`, and its record of the worktree kept. The slot stayed `leased` to
  a dead holder. Gate run 1 had shown what such a record does: the app refused the path to later
  sessions ("already in use by worktree …"), and deleting the session did not clear the record;
  resuming the session and archiving it with its slot clean did. The same dirty archive from the
  app's Archive button logged `LocalSessions.archive`, `Cleaning up worktree`, `Removing worktree`
  and `Removed hook-based worktree`: the hook parked the slot with the file kept, and the app
  dropped its record (`evidence/logs/desktop-dirty-archive-main.log`). Clean archives ran the hook
  both ways.

  **A28.** No code change. The Archive button runs the remove hook for a dirty slot, so a desktop
  session archived the usual way parks its slot (transition 9). A dirty archive through the app's
  session tool is outside what upool can see: its slot is left to the dead-PID reclaim of `take`
  and `doctor --fix` (transitions 13 and 14), and its path stays blocked in the app until the
  session is resumed and archived clean. The M2 gate archives with the Archive button (maintainer
  decision, 2026-10-21; (a)).

  Amended by A50: the reclaim now leaves such a slot leased while the app's record names it, and
  `doctor` names its worktree and says how to free it.

  Re-captured for #278 (2026-12-07, M7 check 7, desktop app 18.35363.2 with Claude Code 2.1.335):
  the answer holds on the current build. The Archive button runs the remove hook, clean or dirty,
  after asking to confirm a dirty archive; the session tool runs it for a clean slot and not for a
  dirty one, whose record the app keeps; and no archive deleted a slot's directory, though the
  desktop app running Claude Code 2.1.317 had ((a), WorktreeRemove rules). The hook log now says
  which archive ran the hook ((e), "The hook log"; (a), "Archive paths").

### Decided for M3

Answered on 2026-10-21, before M3's build began; questions 2, 12, 34 and 35 once M3's capture
(#86) had recorded what they needed, and 36 to 39 when `upool open`'s build (#89) raised them.

- **1. Unity CLI exit 7** ([#11](https://github.com/weslo/upool/issues/11)). No capture shows it,
  and nothing known produces it. What should upool do when a wrapped call returns it?

  **A1.** Treat it as a failure. Exit 7, like any Unity CLI exit that (d) has no row for, makes
  upool exit 1 (`ExitFailure`) with the CLI's `errors[]` passed through. `internal/output` gains no
  constant for 7 unless a capture shows it means something upool should act on (maintainer
  decision, 2026-10-21; (d)).

- **3. upool's exit 1 and 6** ([#13](https://github.com/weslo/upool/issues/13)). Is 1 the generic
  failure for every command, or only `which`'s "not in a slot"? Does upool pass the Unity CLI's
  exit 6 through from its wrappers?

  **A3.** 1 is every command's failure, as the M1 commands already use it. 6 means upool's resolved
  target is missing: no Unity project, or no Editor, at the slot. A wrapped call that exits 6 makes
  upool exit 6 for that reason, and every other Unity CLI exit maps to 1 (A1) (maintainer decision,
  2026-10-21; (d)).

- **8. Saved scene list** ([#14](https://github.com/weslo/upool/issues/14)). A headless Editor
  closed gracefully empties `Library/LastSceneManagerSetup.txt` (S§9 G.3), so `upool close` saves
  the file before a headless session and restores it after. Where is the copy kept in between?

  **A8.** In upool's state directory: a file under `~/.upool/pools/<repo-key>/` named after the
  slot. It sits outside the slot, so neither a reset nor `git clean` touches it, and the state
  schema does not change (maintainer decision, 2026-10-21; D-lifecycle).

- **9. Cold-import charge** ([#15](https://github.com/weslo/upool/issues/15)). Is a cold-importing
  Editor charged 4.5 GB instead of its 2.5 GB or on top of it, is 4.5 GB a setting, and is the
  `max_editors` formula in (h) the intended one?

  **A9.** Instead of, as a constant. An Editor's charge is 4.5 GB while its cold import runs and
  `editor_ram_gb` (2.5 GB) after. The spike measured the cold-importing Editor's whole process at
  4.2 to 4.5 GB (S§2 T5), so charging both would count it twice. (h)'s formula stands: 3 Editors at
  64 GB (maintainer decision, 2026-10-21; (h)).

  **Amended** ([#287](https://github.com/weslo/upool/issues/287)). An Editor is charged by its mode,
  `editor_ram_gb_gui` or `editor_ram_gb_headless`, and while its cold import runs 4.5 GB instead,
  still not on top of it, unless its mode charge is larger: a GUI Editor at 6 GB is charged 6 GB
  while it imports, so that the end of the import never raises a charge the budget admitted. 4.5
  stays a constant. (h)'s `max_editors` formula is now derived at the smaller of the two charges,
  with room for each cold import's extra over it: 6 Editors at 64 GB, of which the budget admits
  three GUI ones ((h)).

- **29. The re-query after a first-call timeout**
  ([#28](https://github.com/weslo/upool/issues/28)). The first `eval` on a freshly opened GUI
  Editor timed out at 5,000 ms yet ran (S§8 C.3), and the design has the wrapper re-query for side
  effects rather than retry blindly. What is the re-query for `save_all` before `close`, the call
  upool makes most?

  **A29.** `save_all` once more. Saving scenes that are already saved changes nothing, so the second
  call is the re-query, and it needs no new capture (maintainer decision, 2026-10-21; D-editors).

- **30. Lane folder lists** ([#31](https://github.com/weslo/upool/issues/31)). design.md gave
  `.upool.toml` "lane folder lists" but named no keys and gave them no job; the lane hook decides by
  file extension.

  **A30.** Dropped. Lanes go by file extension alone, and `.upool.toml` keeps `ready`, `max_slots`
  and `base` (maintainer decision, 2026-10-21; D-lanes; D-commands).

- **33. How upool opens a headless Editor** ([#86](https://github.com/weslo/upool/issues/86)). The
  design gives `upool open` a `--headless` mode, and M3's capture asked for "the flag the CLI's help
  gives". `unity open --help` (CLI 1.0.0-beta.13) lists no headless flag: its options are the
  Editor's version, path and architecture, a build target, `--args` and `--wait`. Neither the spike
  report nor the design records how the spike launched its headless Editors (S§8 B.1, B.5).

  **A33.** `unity open <slot> --args "-batchmode"`: the Editor in batch mode without `-quit`, which
  keeps running, as the spike's headless Editors did (S§9 G). It stays a `unity open` call, so the
  CLI picks the project's Editor version and the verb table's targeting rules hold (#82).
  `-nographics` is not passed: it would make the Editor behave unlike the GUI one a person
  develops in (maintainer decision, 2026-10-21; D-editors; (c)).

  **Amended** ([#279](https://github.com/weslo/upool/issues/279)). Every Editor upool launches gets
  `-automated` too: `unity open <slot> --args "-batchmode -automated"` headless, and
  `unity open <slot> --args "-automated"` for `--gui`. That is `open`'s two modes and the two
  launches that share its wrapper, refresh's re-warm and the clone recipe's stale-seed refresh. On
  the first benchmark run a GUI Editor opened without `-automated` held `upool close` on a native
  Save panel, and its session had no way to add the argument
  ([the run's record](https://github.com/weslo/upool/pull/276)). What `-automated` suppresses is
  not documented. `unity open --help` (CLI 1.0.0-beta.13) says only that `--args` passes extra
  arguments to Unity, and Unity's
  [Editor command-line arguments](https://docs.unity3d.com/6000.5/Documentation/Manual/EditorCommandLineArguments.html)
  page lists no `-automated`; of the arguments it lists, it is `-batchmode` that "suppresses
  dialog windows that require human interaction (such as the Save Scene window)". So nothing
  documents that `-automated` keeps a native panel, such as the macOS Save panel, from blocking a
  GUI Editor, and upool does not claim it does: the M7 gate records whether it does
  (docs/manual-gates/M7.md, check 2). Two other things are not captured either. How the CLI
  splits the `--args` string into the Editor's arguments: the gate checks that a headless Editor
  gets `-batchmode` and `-automated` as two. And a
  [forum report](https://discussions.unity.com/t/automated-deadlocks-editor-shutdown-when-the-scene-has-unsaved-changes/1732700)
  (Editor 6000.5.0f1) of an `-automated` Editor that would not quit while a scene had unsaved
  changes, where without it `unity close` discards them (S§8 C.4): `upool close` saves first, and
  the gate tries a plain close of a dirty scene (maintainer decision, 2026-11-03; D-editors).

- **2. Unrecorded exit codes** ([#12](https://github.com/weslo/upool/issues/12)). The spike
  recorded no exit for `AMBIGUOUS_EDITOR`, `INVALID_COMMAND_ARGS`, the first-eval `COMMAND_FAILED`
  timeout, `build`'s "Not a Unity project" or `status` filtered to a project with no Editor. M3's
  capture (#86) recorded four of them: `INVALID_COMMAND_ARGS` exits 2, and the other three exit 6.
  The first-call timeout did not recur, so its exit is still unknown.

  **A2.** Key on codes, with the exits as recorded. Every wrapper decides a failure by
  `errors[].code`, never by the exit code, and the tests reply with the exits (d) now lists. The
  first-call timeout, whose exit no capture holds, is read by its code alone (maintainer decision,
  2026-10-21; (d)).

- **12. `unity open`'s warning line** ([#17](https://github.com/weslo/upool/issues/17)). The
  spike's `open` capture had the Hub-registry `Warning: …` line before the JSON, recorded with both
  streams together. M3's capture, streams apart, shows it on stderr, with stdout the bare envelope
  repeating it in `warnings` (`unity/open-gui-streams.stderr.txt`).

  **A12.** The `open` wrapper decodes stdout as the bare envelope, as every other verb's; the
  warning reaches upool through `warnings`. No tolerance for text before the JSON is needed
  (maintainer decision, 2026-10-21; (d)).

- **34. `release` when `projects verify --strict` fails**
  ([#29](https://github.com/weslo/upool/issues/29)). design.md runs `unity projects verify --strict`
  before release but says nothing of a failure. M3's capture shows it exits 0 on a clean slot and 6
  with `PROJECTS_VERIFY_FAILED` and a `META_MISSING` error when a `.meta` file is missing
  (`unity/projects-verify-pass.json`, `unity/projects-verify-fail.json`).

  **A34.** Warn, and release anyway. The problems go to stderr and the envelope's `warnings`, and
  the slot is released and exits 0. A clean slot's committed work lives on its branch, which
  `release` keeps, and a dirty slot is parked whatever verify says; refusing would leave
  `upool run`'s release on exit holding the slot (maintainer decision, 2026-10-21; D-lanes).

- **35. Whether `init` runs Unity's VCS set-up**
  ([#30](https://github.com/weslo/upool/issues/30)). design.md had `init` run
  `unity vcs doctor --fix`, `merge-setup` and `hooks install` on first registration, against its
  own rule of no repo-level executable hooks. On a throwaway clone (#86):
  - `vcs doctor --fix` exited 4, with 3 of 5 findings repaired.
  - It added 27 LFS patterns to `.gitattributes`, after which git showed 717 tracked binaries as
    modified.
  - It added 49 `.gitignore` rules and installed four LFS git hooks.
  - `merge-setup` set the UnityYAMLMerge merge driver in `.git/config`
    (`unity/vcs-doctor-fix.json`, `unity/vcs-merge-setup.json`).

  **A35.** None. `init` runs none of the three, and leaves the repository's VCS set-up to its
  owner. `doctor` reports what `unity vcs doctor` finds, `merge-setup`'s state included, and the
  commands that would fix it (maintainer decision, 2026-10-21; D-lanes; D-commands).

- **36. `upool open`'s mode with neither flag** ([#89](https://github.com/weslo/upool/issues/89)).
  design.md gives `upool open [--headless|--gui]` and names no default.

  **A36.** Headless. It is the agent case, and a GUI Editor that loses focus throttles until
  `set_autotick` is enabled (D-editors); `--gui` is for a person who wants the window
  (maintainer decision, 2026-10-21; D-commands).

- **37. The readiness timeout** ([#89](https://github.com/weslo/upool/issues/89)). `upool open`
  waits with `unity status --until-ready --timeout N`, and nothing gave N. GUI Editors were ready in
  11 to 21 s and headless ones within 57 s, on warm Libraries; a cold import took 235 s alone and
  258 to 259 s beside another (S§8 C.1, B.1; S§2 T5.5).

  **A37.** Fixed, with no flag: 300 s for an open charged as a cold import, 120 s for any other
  (maintainer decision, 2026-10-21; D-editors).

- **38. A refused admission** ([#89](https://github.com/weslo/upool/issues/89)). (h) says when the
  ledger admits an open, not what a refused one does.

  **A38.** It depends on the limit. A refusal by `max_editors` or `editor_ram_budget_gb` fails at
  once, exit 1, naming the limit. A refusal by `max_cold_imports` waits for the running import to
  end, retrying once a second with progress on stderr, for at most A37's cold-import timeout, then
  fails naming the limit: cold imports are serialized, not refused (maintainer decision,
  2026-10-21; D-editors; (h)).

- **39. When a cold import ends** ([#89](https://github.com/weslo/upool/issues/89)). The ledger
  charges 4.5 GB "while the import runs" (A9), and nothing said what ends it.

  **A39.** The Editor reporting ready: an Editor is not ready until its import has finished. `upool
  open` then ends the cold import, so the Editor's charge drops to `editor_ram_gb`, and clears the
  slot's `reimport_pending` (maintainer decision, 2026-10-21; (e); A9; A20).

### Decided for M4

- **16. GoReleaser `brews`** ([#21](https://github.com/weslo/upool/issues/21)). The design asks
  for a `brews` section that writes `Formula/upool.rb`, and GoReleaser 2.10 and later deprecate it
  in favour of `homebrew_casks`. A cask installs the binary quarantined, and the binary is not
  signed, so a cask would likely fail every worktree session's create hook.

  **A16.** Keep the formula. `brews` stays, and release.yml pins GoReleaser to a version that still
  supports it; #104 makes the pin. Signing and notarizing, which a cask would need, wait until a
  reason to move appears (maintainer decision, 2026-10-21; design.md, "Repository, CI and Homebrew
  distribution").

- **31. `prune --include-*` overrides** ([#32](https://github.com/weslo/upool/issues/32)). design.md
  gives `prune` "narrow `--include-*` overrides instead of a single `--force`" but names none.

  **A31.** None in v0.4.0. `prune` removes only idle, merged, clean slots and collectable agent
  worktrees; parked and unmerged slots are left to a person. #103 closes unbuilt (maintainer
  decision, 2026-10-21; D-disk).

- **32. How `status --du` measures a slot** ([#33](https://github.com/weslo/upool/issues/33)). On
  APFS, `du` counts a cloned file's allocated blocks in full even where they are shared with the
  source, so it overstates a slot's cost; the spike measured cost by free-space deltas (S§4).

  **A32.** By private size: the sum over the slot's files of `getattrlist`'s
  `ATTR_CMNEXT_PRIVATESIZE`, the bytes no other clone shares, which is what deleting the slot
  frees. `max_disk` compares the same sum. A probe on 2026-10-21 (macOS 15.7.3, APFS): a 20 MB file
  and its `cp -c` clone each reported 0 private bytes against `du`'s 20 MB each; after 2 MB of the
  clone was rewritten, each reported 2 MB (`evidence/apfs-private-size/probe.txt`). It needs one
  call per file and no new dependency, so #99 times it on a real slot's `Library` (maintainer
  decision, 2026-10-21; D-disk).

- **40. A re-warm whose Editor is not ready** ([#97](https://github.com/weslo/upool/issues/97)).
  `refresh` re-warms a slot it moved to base with `upool open`'s steps. An open that is not ready
  in time leaves its Editor out of the ledger, still running, which is harmless for a leased slot
  but would hand out an idle one with a batch Editor holding `Temp/UnityLockfile` that nothing
  closes. And the cache key misses asset changes, so a move that brings many assets in gets the
  warm wait.

  **A40.** A re-warm always waits A37's cold-import timeout, 300 s, whatever its charge. If its
  Editor is still running when the wait runs out, refresh closes it with `unity close <slot>`,
  without `save_all`, since an Editor that never became ready holds no work, and waits for it to
  exit. A re-warm that fails for any reason leaves the slot at base with `reimport_pending` set, so
  that its next `upool open` is charged as a cold import and waits 300 s, and the slot goes back to
  `ready` ((f) transition 18), with a warning. If the close fails, the Editor stays in the ledger
  and the slot stays `warming`, until refresh has exited and the Editor is gone ((f) transition
  22) (maintainer decision, 2026-10-22; A20; A37; A39).

  **Amended** ([#273](https://github.com/weslo/upool/issues/273)). A ready re-warm Editor is
  closed as A48 has it: the plain close is sent again while it leaves the Editor running, and the
  Editor is closed with `--force` two minutes from the first close. An Editor a re-warm still left
  live in a `warming` slot, as one did on the first benchmark run when the close went within
  seconds of ready and found no graceful-close channel, is closed the same way by the next
  `refresh`, which then checks the slot again as transition 22 has it (maintainer decision,
  2026-11-03).

  **Amended** ([#224](https://github.com/weslo/upool/issues/224)). The M4 gate's check 2
  (2026-10-23, CLI 1.0.0-beta.13, Editor 6000.4.11f1) closed a headless Editor 30 s into a cold
  import. Plain `unity close <slot>` cannot reach such an Editor: it exits 6 with
  `PROJECTS_CLOSE_UNREACHABLE`, `closed: false`, `method: none`, and leaves it running
  (`unity/close-unreachable.json`). `unity close <slot> --force` closed the same Editor in 1 s,
  `method: forced` (`unity/close-force-unreachable.json`); the CLI's `--force` asks the Editor to
  quit first and terminates it only when it cannot. So refresh's close of an Editor that is not
  ready, the re-warm's and the seed refresh's, runs `unity close <slot> --force`. `upool close` and
  `release`, which run `save_all` first, keep the graceful close (maintainer decision, 2026-10-23).
  A45 adds what upool does about the instance files a forced close leaves.

- **41. Which way a refresh moves a slot** ([#97](https://github.com/weslo/upool/issues/97)). Every
  `refresh` moves ready slots to the current base, the pool's base or `origin/<base>` with
  `--fetch` ((f) transition 3), and the session-start hook spawns a plain `refresh` after every
  handout. With the main checkout's base behind `origin/<base>`, each handout would move the slots
  `refresh --fetch` had moved back to the older commit, and re-warm them.

  **A41.** Forward only. A refresh moves a slot only when its HEAD is an ancestor of the target
  commit (`git merge-base --is-ancestor`); a slot ahead of the target, or on another line of
  history, is left where it is (maintainer decision, 2026-10-22; (f) transition 3).

- **42. When a never-used slot has been idle since** ([#100](https://github.com/weslo/upool/issues/100)).
  `prune` removes ready slots beyond `ready` once their `last_used` is older than `shrink_after`,
  but only `release` and the remove hook set `last_used`, so a slot no one has used yet, as
  `init --slots N` and the top-up clone them, has none, and would be removed at once, against A21.

  **A42.** Both. The clone recipe records `last_used` when it marks the slot ready ((g) step 8),
  so a slot's idle time starts at its clone. A slot with no `last_used`, cloned before that, counts
  as idle since its directory was made, its birth time on APFS (maintainer decision, 2026-10-22;
  (e); A21).

- **43. Where a session gets upool's instructions** ([#228](https://github.com/weslo/upool/issues/228)).
  `init` upserted a marked block into a project's `CLAUDE.md` and `AGENTS.md` and installed a skill
  under `.claude/skills/` and `.agents/skills/` (A26). Those files are the project authors', and upool
  cannot know what is safe to add to them. The M4 gate's first run (2026-10-23) also showed the cost:
  in a project where git sees them, `init` created them, the session-start confirm copied them into
  the slot, and the remove hook parked the slot for upool's own copies. The maintainer asked for the
  instructions to come from upool's own hook output instead (2026-10-23).

  **Measured** (2026-10-23 and 2026-10-24; Claude Code 2.1.305 for the `claude -p` runs and 2.1.308,
  the desktop app's bundled CLI, for the desktop session; desktop app 3.6556.2;
  `evidence/session-context-probe/probe.txt` and `imports.txt`). A probe registered as a scratch
  repository's project-scope `SessionStart` hook printed a context naming a marker:
  - `hookSpecificOutput.additionalContext` JSON reached the model in `claude -p --worktree` and in
    a desktop worktree session. Plain stdout reached it in `claude -p --worktree`; it was not run in
    the desktop app. A 3.5 KB context arrived whole in `claude -p`.
  - The context came again on the starts that were seen: `resume` in `claude -p`; `compact`, whose
    context reached the model in the desktop app; and a desktop `/clear`, which started a new
    session with a new session id and `source: startup`. No `clear` or `fork` start, and no
    interactive CLI session, was run. The transcript records the context as a
    `hook_additional_context` attachment.
  - A `claude -p --resume` launched from the main checkout ran the hook with `cwd` the main
    checkout, not the session's worktree. A hook that decides by `cwd`, as #229's does, cannot tell
    that session is in a slot. The resumed session still had the context its first start gave.
    It worked in its worktree again (A47).
  - A subagent did not see `SessionStart` context. A `SubagentStart` hook's `additionalContext` did
    reach a subagent in `claude -p`.
  - Claude Code reads `CLAUDE.md`, and the files it imports, before `SessionStart` runs. A
    `CLAUDE.md` the hook copied into the worktree was not read in that session, in `claude -p` or
    the desktop app; the next session to start there read it. In `claude -p`, a file `CLAUDE.md`
    imports with `@`, written by the hook, was likewise not read in that session, and was read when
    it was there at the start.

  Claude Code's documentation, not measured here, caps a hook's context at 10,000 characters.
  Every hook-run record of the probe ran in a hook-made worktree under `.claude/worktrees/`, but for
  the three resumes.

  **A43.** upool writes nothing into a project's instruction files or skill directories. Its
  instructions come as context:
  - `upool hook session-start` gives them to a session in a slot as `additionalContext` on every
    `SessionStart` (#229);
  - a new `upool hook subagent-start` gives them to that session's subagents on `SubagentStart`
    (#229).

  `init` writes neither the block nor the skill, and removes what an older upool wrote, but never
  from a file git tracks: there it warns instead (#230). `.claude/settings.local.json` stays the one
  agent file `init` writes, because per-project hooks live there (A26); `init` also still writes
  `.upool.toml` and the `.gitignore` line, as before. Files a slot should keep current,
  such as gitignored local notes, are mirrored into free slots before a handout, not at session
  start, because `CLAUDE.md` and its imports load first (#231; #233) (maintainer decisions,
  2026-10-23 and 2026-10-24).

- **44. Which gitignored files a slot keeps current** ([#231](https://github.com/weslo/upool/issues/231)).
  The confirm at each session start replaced the slot's `CLAUDE.md`, `AGENTS.md`, `.agents/` and
  `.claude/` (but `worktrees/`) with the main checkout's, whether git tracked, ignored or merely
  saw them. Where git sees them, the copy made the slot dirty, and the remove hook parked it, as in
  the M4 gate's first run. upool itself needs none of them kept current once A43 holds: hooks are
  read from the main checkout (A26), its instructions come as context, and `Library/` is kept
  current by refresh. Which files a slot keeps current is the project owner's choice.

  **Measured** (2026-10-24, Claude Code 2.1.305, `claude -p --worktree` in a scratch repository
  with one directory git ignores as a whole per pattern). Claude Code copied a file out of such a
  directory only when a pattern reached it: `cache/` and `**/gen` matched the directory,
  `tools/**/x.cfg` named it, and `**/out/build/k.txt` has `out`, the directory's name, after its
  `**/`. Once `tools/` was reached, `**/config.json` copied `tools/config.json` from it too. It
  copied nothing for `**/config.json` from `v1/`, for `**/skills/**` from `.claude/`, nor for the
  slashless `.env` and `notes.local.md` from `v2/` and `v3/a/`: a pattern with no slash but a
  last one goes by the documented `**/` rule. Outside such directories every ignored file a
  pattern named was copied, `deep/notes.local.md` in an untracked directory among them.

  **A44.** upool honours the project's `.worktreeinclude`, Claude Code's own list, with Claude
  Code's semantics as measured above: only files that match it and that git ignores, so a tracked
  or merely untracked file is never copied, overwritten or deleted, and no slot is made dirty.
  Claude Code does not process the file for a worktree a hook makes, so upool copies
  (internal/mirror). Before a handout, the background top-up that every session start launches,
  and `upool release`, mirror the set into each free slot (ready or needs-reset, unleased, with no
  Editor): a file missing or different there is copied from the main checkout as an APFS clone,
  and one the main checkout no longer has is deleted. A subagent's worktree the create hook makes
  gets the set once, when it is made. The confirm copies nothing: a file mirrored at session start
  would reach only the next session, since Claude Code reads `CLAUDE.md` and its imports first,
  and the desktop create hook's helper cannot read the project (A26). With no `.worktreeinclude`,
  a slot keeps what its clone carried (maintainer decisions, 2026-10-23 and 2026-10-24; #233).

- **45. The instance files a closed Editor leaves**
  ([#243](https://github.com/weslo/upool/issues/243)). Since A40's amendment, the seed refresh
  closed its Editor with `unity close --force` whether it was ready or not. In the M4 gate's rerun
  (2026-10-25, CLI 1.0.0-beta.13, Editor 6000.4.11f1), every seed refresh left
  `Library/EditorInstance.json`, naming the Editor's dead PID, and `Temp/UnityLockfile` behind. Its
  Editor's log ended mid-shutdown. upool then took the checkout for one with an Editor open: no
  clone could seed from it, and `init` refused it. A headless Editor closed with `save_all` and a
  plain `unity close` left neither. A file an Editor that crashed outside upool left had refused
  `init` the same way. The files the rerun found held `process_id`, `version`, `app_path` and
  `app_contents_path`.

  **A45.** All three of these:
  - **A ready Editor closes plainly.** The seed refresh closes an Editor that reached ready with
    `unity close`, as a re-warm's close already does; `--force` is for one that is not ready,
    A40's case.
  - **upool clears what its forced close left.** Once an Editor upool launched has been closed with
    `--force`, its processes are gone, and `unity status` lists no Editor for the checkout, upool
    removes `Library/EditorInstance.json` if it names one of that Editor's processes, with
    `Library/ProtocolInstance.json` and `Temp/UnityLockfile` beside it. That is the rule
    `doctor --fix` keeps for a slot's `Temp/`. A failure is a warning.
  - **An instance file counts only for a running Editor.** Seeds, prune and `init` take a checkout
    for open only when the process its `EditorInstance.json` names is alive and is a Unity Editor.
    A `ProtocolInstance.json` with no live `EditorInstance.json` beside it is a leftover too.
    Nothing of the project's is deleted for this.

  (maintainer decision, 2026-10-25.) What follows is the implementation's:
  - **A Unity Editor is a process the kernel names `Unity`,** from `Unity.app/Contents/MacOS/Unity`,
    which upool reads from `kinfo_proc`'s `p_comm`. Measured on 2026-10-25, Editor 6000.4.11f1,
    during #243's work: a headless Editor `upool open` started in a slot of the maintainer's project
    wrote `EditorInstance.json` naming its PID, and that process's `p_comm` was `Unity`. A plain
    `upool close` then removed the file.
  - **A file that names no process** names no live Editor, so it does not count.
  - **Off macOS,** where upool reads no process, the file counts as it always did.

  **Amended** ([#252](https://github.com/weslo/upool/issues/252)): a plain close that leaves a
  ready Editor running is sent again, and the Editor is closed with `--force` once two minutes
  have passed (A48).

  **Amended** ([#255](https://github.com/weslo/upool/issues/255)): an Editor counts too before it
  has written `EditorInstance.json`, by its arguments or its `Temp/UnityLockfile` (A49).

- **46. Which slot a start belongs to** ([#244](https://github.com/weslo/upool/issues/244)).
  upool's session-start and subagent-start hooks found the slot only when stdin's `cwd` was the
  slot's path. The M4 gate's rerun (2026-10-25, desktop app 3.6556.2, Claude Code 2.1.308; #232,
  check 8 step 6) recorded three starts whose `cwd` was under the slot, and none got upool's
  instructions: a subagent with `isolation: worktree`, in the worktree the create hook made for it
  inside the slot; a subagent started after the session's `cd Assets`; and the compaction after
  that `cd`. Every start of that session, its subagents' included, carried one `session_id`, as a
  `claude -p --resume` did in #228's spike.

  **A46.** A start finds its slot by the session's own ID first: the startup confirm records stdin's
  `session_id` on the lease (`session_id` in (e), `state.json` at version 2), a later `startup`,
  such as a desktop `/clear`'s, records its new one, and every later start, and every subagent's,
  finds the lease by it. A start whose `session_id` names no lease falls back to the slot whose path
  contains its `cwd`, a worktree inside the slot included. A start found either way gets the
  instructions, and a `startup` confirms that slot (maintainer decision, 2026-10-25, on #232). A
  `resume` found by its `session_id` with `cwd` outside the slot, as one launched from the main
  checkout is, has its holder recorded (#238); what it is exported is A47's.

- **47. Where a session resumed from the main checkout works**
  ([#245](https://github.com/weslo/upool/issues/245)). A `claude -p --resume` launched from the main
  checkout reports that checkout as its `cwd` (question 43), so whether its session works in its
  slot or in the main checkout was not known. The maintainer decided on #238 (2026-10-25) that such
  a resume keeps its slot's lease, found by its `session_id` (A46), and that a capture decides the
  export: the slot's path if Claude Code takes the session back into the slot, as A14 exports it,
  and nothing if the session stays in the main checkout.

  **Measured** (2026-10-25, Claude Code 2.1.305; `hooks/cli-slot-resume-checkout-session-start.json`
  and its testdata/README.md row). In a scratch pool, a `claude -p --worktree` session was handed
  slot-1 by upool's create hook, and its startup confirm recorded its `session_id`. A `claude -p
  --resume` of it, launched from the main checkout, ran `SessionStart` with the same `session_id`,
  `source: "resume"` and `cwd` the main checkout, and upool recorded the new CLI process as the
  lease's holder. Asked to run `pwd` with the Bash tool, the resumed session printed slot-1's path.
  Its `UNITY_PROJECT_PATH` was slot-1's, from the first start's `CLAUDE_ENV_FILE`
  (`~/.claude/session-env/<session_id>/sessionstart-hook-0.sh`), which upool did not write on the
  resume and Claude Code kept for the session.

  **A47.** The session works in its slot, so upool's session-start hook exports the slot's path on a
  `resume` found by its `session_id`, whatever its `cwd`, as A14 exports it on any other start. A
  file that already holds the line, as that resume's did, is left as it is ((b), `CLAUDE_ENV_FILE`).
  Work in the main checkout without a slot is left as it is: a session in no slot, whose
  `session_id` names no lease and whose `cwd` is in no slot, gets nothing (A46). (Maintainer
  decision, 2026-10-25, on #238; this capture decided the export.)

- **48. A ready Editor that a plain close cannot close yet**
  ([#252](https://github.com/weslo/upool/issues/252)). A45 has the seed refresh close an Editor
  that reached ready with a plain `unity close`. It does not say what happens when that close
  fails. In the M4 gate's third run (2026-10-26, CLI 1.0.0-beta.13, Editor 6000.4.11f1; #232,
  check 3 step 4), the seed refresh's headless Editor in the spike's project's main checkout
  reached ready, and the plain close sent at once failed. It exited 6 after 30 s with
  `PROJECTS_CLOSE_TIMEOUT` and left the Editor running (`unity/close-timeout.json`). The refresh
  failed, and the Editor stayed in the ledger with its instance files. A second stale-seed `take`
  failed the same way, as did two runs by hand outside upool. With `unity command save_all` sent
  first, the close came back `PROJECTS_CLOSE_UNREACHABLE` in 5 s. A plain close sent 44 to 91 s
  after the launch closed each of these Editors gracefully in under 2 s. Slots' Editors, closed
  straight after ready in the same run with `save_all` first, did not show it, and why is not
  known.

  **A48.** The seed refresh retries the plain close of a ready Editor, up to a bound, and then
  closes it with `--force` (maintainer decision, 2026-10-26). What follows is the
  implementation's:
  - **Retried:** a plain close that fails with `PROJECTS_CLOSE_TIMEOUT` or
    `PROJECTS_CLOSE_UNREACHABLE` is sent again 2 s after each failure, while the Editor's process
    lives. A timed-out close takes 30 s, so that is a close about every half minute.
  - **Bounded:** two minutes from the first close, the bound one close already has.
  - **Forced:** once the bound has passed, or when the plain close failed any other way, the Editor
    is closed with `--force`, and what that leaves is cleared as A45 has it. The refresh succeeds:
    the Editor was ready, so the Library is current. The scene list is put back (A8).
  - **Gone meanwhile:** an Editor whose process has gone by the time a plain close fails needs no
    other close, whatever the failure.
  - **Not ready:** an Editor that never became ready keeps A40's `--force` at once.
  - **Re-warm:** a slot's re-warm closes the same way, retried and then forced
    ([#273](https://github.com/weslo/upool/issues/273); A40 as amended). Before #273 it was left
    as it was, and a close the Editor could not yet be reached for left the slot `warming` with
    the Editor live, which blocked every take.

  **Amended** ([#280](https://github.com/weslo/upool/issues/280)). On the first benchmark run
  (2026-11-03, CLI 1.0.0-beta.13, Editor 6000.4.11f1;
  docs/benchmarks/2026-11-03-three-sessions-shared-prefab.md), a session's `upool close` hung its
  slot's GUI Editor. After a development build, the Editor's restore left its open scene with no
  path. The scene had no unsaved changes, yet `save_all` opened a native Save panel for it. The
  CLI gave up after 30 s, `close` refused to close after the failed save, and every later Unity
  call timed out until a person dismissed the panel. Nor did `upool close` have a `--force`. The
  maintainer decided (2026-11-03, in #280) that `upool close` saves only the scenes that have a
  path and says which it skipped, names the panel when a save times out, and has `--force`. What
  follows is the implementation's, for the close of an Editor a session works in, `upool close`'s
  and `upool release`'s, which share it:
  - **Listed first:** before it saves, close lists the Editor's open scenes, with each one's path
    and whether it has unsaved changes, by `unity command eval`. A listing that fails any other
    way than a timeout is a warning, and `save_all` saves every scene, as before.
  - **Only scenes that have a path:** when every scene has a path, `save_all` saves them, as
    before. Otherwise it cannot be used, since it takes no parameters to pass a scene over
    (`unity/command-list-query-save.json`). Each scene that has a path and unsaved changes is
    then saved on its own, with `EditorSceneManager.SaveScene` through `eval`. A scene with no
    path is not saved, and a warning on stderr says so for each, with whether the close discards
    unsaved changes in it.
  - **Bounded:** each call that lists or saves is bounded at 20 s, under the CLI's 30 s, and a
    main-thread timeout is re-queried once, as A29 has it for `save_all`. A call that runs out, or
    whose re-query times out again, fails the close as timed out. For an Editor the ledger
    records as GUI, or does not record, the message names a native panel as the likely cause,
    and says to press Cancel in the slot's Editor and run the command again, or to run
    `upool close --force` if nothing is unsaved. A headless Editor, opened in batch mode (A33) as
    `upool open` opens by default (A36), has no window to press Cancel in, so its timed-out save
    is the plain failure, with no advice to force a close that would discard the work.
  - **`upool close --force`:** saves nothing and closes with `unity close <slot> --force`. Once
    the Editor is gone, it clears what that leaves, as A45 has it, and puts back the scene list
    (A8). It is a session's way out of an Editor that will not close, and it discards unsaved work.
    `upool close` itself neither retries nor forces a close, since a forced close would discard
    the session's work.
  - **The re-warm** is unchanged: its Editor, one upool opened headless at base, holds no work,
    and is saved with `save_all` alone, now bounded, then closed retrying and then forcing, as
    above (#273).
  - **Unverified,** and checked by `manual-gates/M7.md`, checks 5 and 6: what a real Editor does
    with these calls, that the listing reports a scene with no path as one, and that a close with
    one open raises no panel. The replies of the listing, of the one-scene save and of a
    `save_all` held by a panel are captures check 6 adds.

- **49. An Editor that has not yet written its instance file**
  ([#255](https://github.com/weslo/upool/issues/255)). upool knew an Editor it had not opened only
  by `Library/EditorInstance.json` (A45), which an Editor writes seconds after it starts. In the M4
  gate's fourth run (2026-10-26, CLI 1.0.0-beta.13, Editor 6000.4.11f1; #232, check 3 step 2), a
  GUI Editor opened on the spike's project's main checkout was reported ready by
  `unity status --until-ready` before that file existed. A `take` then cloned slot-2 from the
  checkout while the Editor was loading it. The file came 10 s after the launch. Sampled on a
  headless Editor of the same checkout, the signals came in this order:
  - a process named `Unity` whose arguments hold `-projectpath <checkout>`: 0.4 s;
  - `Temp/UnityLockfile`, held open by that process: 1.1 s;
  - `unity status` listing the Editor: 6.6 s;
  - `EditorInstance.json`: 8.4 s.

  **A49.** A checkout is open in an Editor also when a running process the kernel names `Unity`
  has it as its `-projectpath`, or holds its `Temp/UnityLockfile` open. `unity status` is not
  asked: it saw the Editor later than both, for a CLI call (maintainer decision, 2026-10-26). What
  follows is the implementation's:
  - **Where:** `proc.EditorsAt`, behind `clone.EditorOpen`, which seeds, prune and `init` ask. The
    instance file is asked first, and the reason names the process: "process N, a Unity Editor,
    has it as its project".
  - **Arguments** come from sysctl `kern.procargs2`. The flag matches whatever its case, and the
    path after it compares as `paths.Key` makes paths. A relative path is the Editor's own, read
    from its working directory through `proc_info`, never upool's: a batch run started in its
    project with `-projectPath .` names that project.
  - **The lockfile** is found among the vnodes the process holds open, through the `proc_info`
    system call. upool never takes the file's lock, which could make a starting Editor refuse the
    project.
  - **Measured** through `proc.EditorsAt` on 2026-10-26, against a headless Editor opened on the
    same checkout: it found the Editor at the first sample after the launch, 0.7 s, by both, and
    `EditorInstance.json` came at 7.7 s.
  - **Off macOS,** where upool reads no process, the check is the instance file's alone, as before.

### Decided for M5

- **50. Desktop sessions that end without `WorktreeRemove`**
  ([#192](https://github.com/weslo/upool/issues/192)). A28 left a slot whose session was archived
  through the app's session tool to the dead-PID reclaim of `take` and `doctor --fix`, and its path
  blocked in the app. #192's step 1 (2026-10-27; desktop app 3.6556.2, Claude Code 2.1.308;
  `evidence/session-end-probe/` and `evidence/logs/desktop-session-end-main.log`) ended desktop
  sessions in slots the other ways a session ends:
  - **Deleting a live session** ran the remove hook, as the Archive button does: a clean slot
    became `needs-reset`, a dirty one `parked`, and the app dropped its record.
  - **Quitting the app** and **a crash** (`kill -9` of its main process) ran none. Each holder
    died, and each lease and each of the app's records, `leasedBy` the session, were kept. A
    resumed session recorded its new process as its lease's holder, found by `session_id` (A46).
  - **A dead-PID reclaim** of those sessions' slots, by a Terminal `take`, reset the clean ones and
    handed them out. The app refused one of them to new sessions, again and again
    (`already in use by worktree …`), its unconfirmed lease expiring and the slot handed out
    again, while another slot was `ready`. A session resumed into another of them took up the
    Terminal take's lease, found by `cwd`, so that two agents worked in one slot.

  So a dead holder does not mean the desktop session is over: the app's record is what tells a
  session it can resume from one that is gone.

  **A50.** The maintainer decided (2026-10-27, on #192):
  - **The app's record:** a slot whose path the app's `git-worktrees.json` names is not handed out,
    and a dead holder's lease on it is not reclaimed.
  - **Quarantine,** as the fallback when that file is missing or cannot be read: a slot handed out
    and left unconfirmed a few times in a row is not handed out.
  - **No adoption:** the session-start hook never takes up another holder's lease.
  - **The pool short a slot:** a slot the app still records for a session stays leased, out of
    rotation. `doctor` names the slot and the session, and says to unarchive the session and
    archive it with the Archive button. The top-up clones around it within `max_slots`. upool
    reads no other private file of the app, such as its session store's archived flag.
  - **Upstream:** the session tool's dirty archive is the maintainer's to report to the app's
    makers, outside this repository.
  - **The manual gate** is `manual-gates/M5.md`.

  What follows is the implementation's:
  - **The record** is `internal/desktop`. Every entry under `worktrees` counts, whatever its
    `leasedBy`, by its `path` compared as `paths.Key` makes paths. upool's messages name the
    session by `leasedBy`, `local_<id>`, and the worktree by its `name`. A file that is missing,
    cannot be read or has no `worktrees` object reads as unknown, and passes over nothing. `doctor`
    warns of one that exists but cannot be read (`desktop-record`).
  - **Handed out:** the pooled branch passes over a recorded slot, saying so on stderr once per
    run, and `take` skips one as `recorded-by-desktop-app`.
  - **Reclaimed:** the reclaim leaves a dead holder's lease on a recorded slot. `take` says so once
    and `doctor` warns, each naming the session and its worktree; `doctor --fix` leaves it too. A
    free slot the record names is a `doctor` warning as well.
  - **Topped up:** the top-up counts no `ready` slot that is recorded or quarantined as ready, so
    it clones around one within `max_slots`, as the pooled branch's error, which names `upool
    refresh`, asks.
  - **Quarantine:** while the record cannot be read, each expiry of an unconfirmed lease counts in
    the slot's `unconfirmed_expiries` ((e); `state.json` at `schema_version` 3); with it readable,
    an expiry counts for nothing, since it may have another cause, such as a session aborted
    before its startup. A confirm clears the count. At 2 the slot is quarantined: neither the
    pooled branch nor `take` hands it out, the expiry's line says so, `status` and `doctor` say why
    and how to clear it, and `doctor --fix` clears the count.
  - **No adoption:** a start found by `cwd` alone takes up a lease only if it is the create hook's
    unconfirmed one, which a startup confirms; one its own process holds, as after a `/clear` in
    the same CLI process; or a session's lease, with a `session_id`, whose holder has ended, as
    after a desktop `/clear` that starts a new process. Any other lease, a Terminal take's or
    `upool run`'s with no `session_id`, or a live process's, is left as it is, and the hook says so
    on stderr. The start still gets the instructions and the export.
  - **Unverified,** and checked by `manual-gates/M5.md`:
    - that the pooled branch can read the app's record from the app's helper, which under
      `~/Documents` could not open a repository's files ((a)); the record is the app's own file,
      outside `~/Documents` (check 3);
    - whether a desktop `/clear` runs in the same CLI process, which (b)'s sources table does not
      record for the desktop app; either way its startup takes the lease up (check 4).

### Decided for M7

- **51. A Unity project in a subfolder of its repository**
  ([#302](https://github.com/weslo/upool/issues/302)). The design took the Unity project's folder
  and the repository's root to be one folder: `init` refused a project below the root, naming it,
  and every path that reaches Unity was the slot's root. A real case keeps a game's Unity project
  in a subfolder, a web app beside it, and shared tools and docs at the root, where moving the
  project would break its CI, tools and docs.

  **A51.** The maintainer decided (2026-12-07, for #302): the repository's `.upool` names the
  project's folder in an optional `project` key, relative to the repository's root, such as
  `project = "Game"`; with no key the project is at the root, as before. One project per pool;
  `init` does not find the folder on its own, though its refusal of a project below the root names
  the line to add; Windows is out of scope.

  What follows is the implementation's:
  - **The key** is read from the repository's `.upool` alone, since it describes the repository,
    not a preference: the user file refuses it, and no `UPOOL_*` variable or flag sets it. It must
    be a path inside the repository, relative to its root; `.` and `""` are the root. A value that
    is absolute or leaves the repository is refused, naming `.upool`. `init` never writes it: a
    `.upool` it writes holds `ready`, `max_slots` and `base`, as before.
  - **State:** `init` copies the key into `state.json`'s `project` as it creates the pool, as it
    copies `base` ((e); `schema_version` 4), since the hooks read `state.json`, never `.upool`. Run
    again on a registered pool whose key has changed since, it warns and keeps the recorded folder;
    on a pool whose registry was lost, it refuses. `deinit`, then `init`, pools the new folder.
  - **`init`'s checks:** a `project` whose folder has no `ProjectSettings/ProjectVersion.txt` is
    refused, naming the folder and the key. The tracked-Library check, the open-Editor check and the
    stale-Library refresh judge the project's folder in the main checkout.
  - **Unity's paths** are `<checkout>/<project>` in every slot and in the main checkout: the
    `UNITY_PROJECT_PATH` the session-start hook exports and `upool run` sets; every Unity CLI call
    upool makes, as its positional path, its variable and its working directory; the Editor's
    `project` in the ledger, by which `open`, `close`, `status`, `doctor`, `prune`, the reclaim and
    the seed choice find a slot's Editor; the staleness check; the instance and leftover files and
    `Library/Pipeline`; the scene list `open` keeps and `close` restores; `unity cache key`; and the
    define-order noise in `ProjectSettings/ProjectSettings.asset`, at its path from the root, as
    git reports it.
  - **The checkout's paths** stay at the slot's root: the worktree, its lease, the path `take` and
    `which` print, the branch, `git status`, the reset and its `git clean -fd`, `.claude/`,
    `.worktreeinclude`, the agent files and the hooks.
  - **The clone** skips what Unity regenerates in the project alone ((g), the exclusion list).
  - **Unverified,** and checked by `manual-gates/M7.md` check 13: that a real Editor opens a slot's
    project in a subfolder warm from its cloned Library, first and again, and that a desktop
    session compiles and runs tests through the exported variable. No capture records `unity` run
    against `<slot>/<project>`, nor `unity vcs doctor`, which `doctor` now runs on the project's
    folder rather than the repository's root, on a project in a subfolder.

- **52. A new project's first Editor open parks every slot**
  ([#311](https://github.com/weslo/upool/issues/311)). Unity's first open of a project, such as one
  just made from a template, rewrites tracked files (on the M7 gate's run,
  `Assets/Settings/PC_RPAsset.asset`, `Packages/packages-lock.json` and
  `ProjectSettings/URPProjectSettings.asset`) and adds untracked ones. A pool made from such a
  project hands each slot those files as committed; each slot's first Editor open rewrites them,
  and `release` and the remove hook park the slot, as any tracked change but define-order noise
  parks one ((f), the definition of clean).

  **A52.** The maintainer decided (2026-12-07, for #311): `init` settles the project before it
  writes anything. It opens the main checkout's project once in a headless Editor, as it already
  did for a stale Library (#98), whatever the Library's state, and compares `git status` from
  before the open with after it. What the open changed, tracked or untracked, it refuses, naming
  it, for the user to commit before running `init` again. So `init` always needs the Unity CLI and
  an Editor. Documenting the step, or reverting such rewrites as noise, were the alternatives.

  What follows is the implementation's:
  - **One open:** the settle is the stale-Library refresh, `SeedRefresher.Refresh` of the main
    checkout's Unity project, opened headless, waited for until ready, and closed, charged to the
    ledger as any Editor upool opens. A Library still stale after it is refused as before.
  - **What it compares:** entries of `git status --porcelain` in the repository, path and status
    together. A change the checkout had before the open is not named, nor a file the open changed
    again. A refusal leaves `.gitignore`, `.upool`, the registry and the pool untouched.
  - **What it says:** on stderr, as the open starts, `opening <project> in a headless Editor first,
    to check that Unity's first open of it changes nothing git tracks`, or the stale Library's
    line; the CLI's Hub-registry warning, which an open by path gives, is dropped (#285).
  - **Checked on a real Editor** (2026-12-09, Editor 6000.4.11f1, Pipeline 1.0.1): on a project
    made from `com.unity.template.urp-blank` and committed at once, `init` refused, naming
    `Assets/Settings/PC_RPAsset.asset`, `Packages/packages-lock.json` and
    `ProjectSettings/URPProjectSettings.asset`, the three files the M7 gate's slots had been
    parked over. Committed, `init` passed; slot-1, opened headless and then with its window,
    stayed clean, and `release` returned it to `ready`. The same day, `take` at `max_slots` 1
    reset and handed out a `needs-reset` slot that upool's own hooks, fed the desktop app's
    captured create, start and remove, had left (#310).

### Other open questions

None: every question raised so far is answered above.

[^1]: The design (D-route) calls the desktop `session_id` "the app's own id" and the spike (S§2 TB)
    writes it as `local_<id>`. The captured stdin carries the bare UUID (`e8c6f3e6-…`); only
    `main.log` adds the `local_` prefix (compare `hooks/sibling-session1-create.json` with
    `evidence/logs/sibling-slot-main.log`). Per the spike's own captures, strip `local_` before comparing.
[^2]: The design (D-env) says the export "reached the Bash tool in both the CLI and the desktop app on
    2.1.295". The spike confirmed delivery only through the desktop app (S§2 T7.5; S§7); the
    standalone CLI run stopped at "Not logged in" before any Bash call (S§2 T7.4; S§8 A.9). The spike
    wins for a session's first start, which no capture has asked. #245's capture (2026-10-25, Claude
    Code 2.1.305) saw the export of a `claude -p --worktree` session's first start in its Bash tool
    once the session was resumed with `claude -p --resume` (A47).
[^3]: Neither document names these states. `creating` is the design's "acquisition incomplete"
    entry (D-leases) and `warming` is `refresh`'s re-warm (D-commands); A4 settles both.
[^4]: The design gives the defaults and the result ("at 64 GB that admits three Editors with headroom
    for one cold import", D-editors) but not a formula; this is the closed form that reproduces it.
    The spike's figure is "3 at 64 GB is comfortable, 4 is plausible" (S§8 "What this changes
    (updated)"), which the formula respects. A9 keeps it. #287 replaced that closed form,
    floor((budget − helper − 4.5 × max_cold_imports) / editor_ram_gb), 3 at 64 GB, which reserved
    a whole cold import's 4.5 GB beside the Editors though a cold import is one of them, and so
    admitted no Editor at all below 36 GB of RAM. The new one reserves only a cold import's extra
    over the smaller charge, and leaves the choice between modes to the budget; at 64 GB the
    budget admits three GUI Editors, the design's three, and up to six headless ones.
