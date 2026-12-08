package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/weslo/upool/internal/clone"
	"github.com/weslo/upool/internal/config"
	"github.com/weslo/upool/internal/desktop"
	"github.com/weslo/upool/internal/git"
	"github.com/weslo/upool/internal/ledger"
	"github.com/weslo/upool/internal/output"
	"github.com/weslo/upool/internal/paths"
	"github.com/weslo/upool/internal/pool"
	"github.com/weslo/upool/internal/proc"
	"github.com/weslo/upool/internal/registry"
	"github.com/weslo/upool/internal/timing"
	"github.com/weslo/upool/internal/unity"
)

// takeUsage is take's usage line, which its handler also names when it refuses its arguments.
const takeUsage = "take <name> [--base REF] [--lane script|scene] [--holder ID] [--timeout S] " +
	"[--no-create] [--json] | take --confirm <path> [--json]"

// takeCommand is `upool take <name>`: it leases a ready slot of the pool containing the working
// directory, or with none ready clones one up to max_slots unless --no-create, checks the branch
// <name> out in it, and prints only the slot's path (docs/design.md, "One binary, a dozen
// commands, one JSON file per pool", the `take` row; docs/contracts.md (f) transitions 1 and 5;
// A18; A19). `take --confirm <path>` instead confirms the create hook's lease on the slot at path
// (confirm.go). Each times its steps (#266).
var takeCommand = command{
	usage: takeUsage,
	setup: func(fs *flag.FlagSet) handler {
		base := fs.String("base", "", "the ref to create the branch from, if it does not exist; "+
			"default the pool's base")
		lane := fs.String("lane", pool.LaneScript, "the lease's lane: script, or scene, which "+
			"one lease of the project holds at a time")
		holder := fs.String("holder", "", "who holds the lease, recorded with it")
		timeout := fs.Int("timeout", 0, "seconds to wait for a ready slot, retrying once a second")
		noCreate := fs.Bool("no-create", false, "never clone a slot; only wait for a ready one")
		confirmPath := fs.String("confirm", "", "confirm the create hook's lease on the slot at "+
			"this path and run its deferred reset; with no branch name")
		return func(inv *invocation) (any, []string, error) {
			if *confirmPath != "" {
				inv.timer = timing.Start(inv.now, "take --confirm")
				return confirm(inv, *confirmPath, *base != "" || *holder != "" ||
					*timeout != 0 || *noCreate || *lane != pool.LaneScript)
			}
			if len(inv.args) != 1 || inv.args[0] == "" {
				return nil, nil, fmt.Errorf("take needs one branch name; usage: upool %s",
					takeUsage)
			}
			inv.timer = timing.Start(inv.now, "take")
			r, err := takeSlot(inv, inv.args[0], takeOptions{base: *base, lane: *lane,
				holder: *holder, timeout: *timeout, noCreate: *noCreate})
			if err != nil {
				return nil, nil, err
			}
			return r, nil, nil
		}
	},
}

// takeOptions are take's flags, and the holder process `upool run` records.
type takeOptions struct {
	base, holder string
	// lane is the lease's: pool.LaneScript, also when empty, or pool.LaneScene.
	lane string
	// timeout is how many seconds take waits for a ready slot.
	timeout int
	// noCreate keeps take from cloning a slot when none is ready.
	noCreate bool
	// holderPID and holderStart are the process whose life the lease follows, for dead-PID
	// reclaim, and its start time: `upool run`'s own (A6). Both are nil for a bare take, which
	// records none.
	holderPID   *int
	holderStart *time.Time
}

// takeReport is what take leased: the data of its --json envelope, whose human form is the path
// alone, so that `cd "$(upool take x)"` works (docs/design.md, "One binary, a dozen commands, one
// JSON file per pool": the acquire verb prints only the absolute path on stdout).
type takeReport struct {
	Path    string `json:"path"`
	Slot    string `json:"slot"`
	Branch  string `json:"branch"`
	LeaseID string `json:"lease_id"`
	Repo    string `json:"repo"`

	// project is the slot's Unity project, Path unless the pool's project is in a subfolder
	// (pool.ProjectIn; A51), which `upool run` sets UNITY_PROJECT_PATH to.
	project string
}

// Human returns the slot's path.
func (r takeReport) Human() string { return r.Path }

// retryInterval is how often take looks again for a ready slot while it waits (docs/design.md,
// "Leases that survive crashes and never reclaim a live tree": pool-full is a wait, not a failure).
const retryInterval = time.Second

// takeSlot leases a slot of the pool containing the working directory with the branch name
// checked out, for take and `upool run`. It checks the branch before it leases anything, leases a
// ready slot under ~/.upool/lock, waiting for one up to the timeout, and then, with the lock
// dropped, checks the branch out. If that fails, the lease is undone. Its steps are each clone it
// makes and the handout, the checkout of the branch (#266).
func takeSlot(inv *invocation, name string, opts takeOptions) (takeReport, error) {
	if opts.timeout < 0 {
		return takeReport{}, fmt.Errorf("--timeout %d is negative; usage: upool %s",
			opts.timeout, takeUsage)
	}
	switch opts.lane {
	case "":
		opts.lane = pool.LaneScript
	case pool.LaneScript, pool.LaneScene:
	default:
		return takeReport{}, fmt.Errorf("--lane %q is neither script nor scene; usage: upool %s",
			opts.lane, takeUsage)
	}
	ctx := context.Background()
	wd, err := inv.getwd()
	if err != nil {
		return takeReport{}, fmt.Errorf("reading the working directory: %w", err)
	}
	cwd, err := paths.Key(wd)
	if err != nil {
		return takeReport{}, err
	}
	pools, err := readPools(ctx, inv.home,
		func(repo registry.Repo) bool { return paths.Within(cwd, repo.Path) })
	if err != nil {
		return takeReport{}, err
	}
	if len(pools) == 0 {
		return takeReport{}, output.Fail(output.CodeCommandFailed,
			"%s is not inside a registered pool; run upool take in a pool's checkout", wd)
	}
	rp := innermost(pools)
	repo, key := rp.pool.Repo, rp.repo.Key
	if repo == "" {
		repo = rp.repo.Path
	}
	inv.timer.Pool(inv.home, key)
	g := git.Client{Runner: git.Exec{}, Env: inv.environ()}

	if err := checkBranchFree(ctx, g, repo, name); err != nil {
		return takeReport{}, err
	}
	cfg, err := config.Load(config.Inputs{Getenv: inv.getenv, Repo: repo, Home: inv.home})
	if err != nil {
		return takeReport{}, err
	}
	l := leaser{g: g, home: inv.home, key: key, repo: repo, base: rp.pool.Base,
		lane: opts.lane, holder: opts.holder, holderPID: opts.holderPID,
		holderStart: opts.holderStart, confirmTimeout: cfg.ConfirmTimeout.Value, now: inv.now,
		reclaimer: pool.Reclaimer{Git: g, Proc: inv.checker(), Home: inv.home, Key: key,
			Now: inv.now, Held: appHolds(inv.home)},
		recoverer: pool.Recoverer{Git: g, Proc: inv.checker(), Home: inv.home, Key: key}}
	if !opts.noCreate {
		warn := func(line string) {
			_, _ = fmt.Fprintln(inv.stderr, "upool: warning: "+line) // progress only
		}
		refresher := seedRefresher(inv, cfg)
		l.cloner = &cloner{
			recipe: clone.Recipe{Git: g, Copier: clone.CP{}, Proc: proc.System{},
				OwnerPID: inv.pid, MaxSlots: cfg.MaxSlots.Value,
				Keys: clone.KeyCheck{Env: inv.environ()}, Warn: warn, Refresher: refresher,
				Now: inv.now},
			seeder: clone.Seeder{Git: g, Proc: proc.System{}, OwnerPID: inv.pid, Home: inv.home,
				Key: key, Keys: clone.KeyCheck{Env: inv.environ()}, Warn: warn,
				Refresher: refresher},
			maxSlots: cfg.MaxSlots.Value,
		}
	}
	s, leaseID, err := l.waitForSlot(ctx, inv, time.Duration(opts.timeout)*time.Second)
	if err != nil {
		return takeReport{}, err
	}
	inv.timer.Slot(s.Name)
	err = inv.timer.Step("handout", "", func() error {
		return l.prepare(ctx, s, name, opts.base)
	})
	if err != nil {
		return takeReport{}, errors.Join(err, l.undo(ctx, s, leaseID))
	}
	return takeReport{Path: s.Path, Slot: s.Name, Branch: name, LeaseID: leaseID, Repo: repo,
		project: rp.pool.ProjectDir(s.Path)}, nil
}

// checkBranchFree refuses a branch name git would refuse, and a branch git already has checked
// out in a worktree, the main checkout included, naming the worktree (A18): a branch is checked
// out in one worktree at a time.
func checkBranchFree(ctx context.Context, g git.Client, repo, name string) error {
	ok, err := g.CheckBranchName(ctx, repo, name)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%q is not a valid branch name", name)
	}
	wts, err := g.WorktreeList(ctx, repo)
	if err != nil {
		return err
	}
	for _, wt := range wts {
		if wt.Branch == "refs/heads/"+name {
			return output.Fail(output.CodeCommandFailed, "branch %s is checked out in %s; a "+
				"branch can be checked out in one worktree at a time", name, wt.Path)
		}
	}
	return nil
}

// leaser leases the slots of one pool.
type leaser struct {
	g         git.Client
	home, key string
	// repo is the main checkout, and base the pool's base, which a new branch starts from unless
	// --base names another ref.
	repo, base string
	// lane is the lane the lease is taken in.
	lane   string
	holder string
	// holderPID and holderStart go into the lease, as takeOptions has them.
	holderPID   *int
	holderStart *time.Time
	// confirmTimeout is how long an unconfirmed lease lives: each try at leasing first ends the
	// pool's unconfirmed leases older than that (#75).
	confirmTimeout time.Duration
	now            func() time.Time
	// reclaimer reclaims the leases whose holder died before each try at choosing a slot (#61),
	// dropping those whose slot's directory is gone, so that a clone can replace them ((f)
	// transition 24; #277), and recoverer checks again the warming slots whose owner died ((f)
	// transition 22; #97).
	reclaimer pool.Reclaimer
	recoverer pool.Recoverer
	// cloner clones a slot when none can be handed out; nil with --no-create.
	cloner *cloner
}

// cloner is how take clones a slot when none is ready (#62): the clone recipe, with max_slots,
// and the seed choice (docs/contracts.md (g) steps 0 to 8; A19).
type cloner struct {
	recipe   clone.Recipe
	seeder   clone.Seeder
	maxSlots int
}

// seedRefresher is the refresh of a stale seed before a clone, for the clones take, refresh and
// init make ((g) step 1; #98): its Editor is charged against cfg's budget, and stderr is told when
// one starts, since it takes a while.
func seedRefresher(inv *invocation, cfg config.Config) *clone.SeedRefresher {
	return &clone.SeedRefresher{Unity: unity.Client{Runner: unity.Exec{}, Env: inv.environ()},
		Proc: inv.checker(), Budget: ledger.NewBudget(cfg), Home: inv.home, OwnerPID: inv.pid,
		Now: inv.now, Say: func(line string) {
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
		}}
}

// waitForSlot leases a ready slot, trying once and then once a second until timeout has passed.
// Each try first reclaims the leases whose holder died ((f) transitions 13, 14 and 24) and checks
// again the warming slots whose owner died ((f) transition 22), saying so on stderr. While no
// slot is ready it prints each slot's skip reason to stderr, again whenever they change. A scene
// take while another lease holds the scene lane waits the same way, cloning nothing, since a new
// slot would not free the lane (docs/design.md, "Lanes: scripts in parallel, scenes one at a time,
// `.meta` never regenerated").
func (l leaser) waitForSlot(ctx context.Context, inv *invocation,
	timeout time.Duration) (pool.Slot, string, error) {
	deadline := l.now().Add(timeout)
	var said string
	failed := map[string]bool{}
	told := map[string]bool{}
	// unchecked are the warming slots that could not be checked again, told once.
	unchecked := map[string]bool{}
	var scene *pool.Slot // the slot whose lease holds the scene lane, at the last try
	if err := sayKept(inv, l.reclaimer); err != nil {
		return pool.Slot{}, "", err
	}
	for {
		done, err := l.reclaimer.Reclaim(ctx)
		if err != nil {
			return pool.Slot{}, "", err
		}
		for _, rc := range done {
			sayReclaimed(inv, rc, failed)
		}
		recovered, err := l.recoverer.Recover(ctx)
		if err != nil {
			return pool.Slot{}, "", err
		}
		for _, rc := range recovered {
			if rc.Err != nil {
				if unchecked[rc.Slot] {
					continue
				}
				unchecked[rc.Slot] = true
			}
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+recoveredLine(rc)) // progress only
		}
		var s pool.Slot
		var leaseID string
		var skipped, resettable []string
		var expired []pool.Slot
		s, leaseID, skipped, resettable, expired, scene, err = l.lease(ctx)
		for _, line := range pool.EndExpired(ctx, l.g, l.repo, expired, l.confirmTimeout) {
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
		}
		if err != nil || leaseID != "" {
			return s, leaseID, err
		}
		if reasons := strings.Join(skipped, "\n"); reasons != said {
			said = reasons
			for _, line := range skipped {
				_, _ = fmt.Fprintf(inv.stderr, "upool: skipping %s\n", line) // progress only
			}
			if len(skipped) == 0 {
				_, _ = fmt.Fprintln(inv.stderr, "upool: the pool has no slots") // progress only
			}
		}
		if scene == nil {
			reset, err := l.resetSlot(ctx, inv, resettable, told)
			if err != nil {
				return pool.Slot{}, "", err
			}
			if reset {
				continue // lease the slot it reset at once ((f) transition 19; A5)
			}
			cloned, err := l.cloneSlot(ctx, inv, skipped, told)
			if err != nil {
				return pool.Slot{}, "", err
			}
			if cloned {
				continue // lease the new slot at once
			}
		}
		if !l.now().Before(deadline) {
			break
		}
		time.Sleep(retryInterval)
	}
	switch {
	case scene != nil && timeout == 0:
		return pool.Slot{}, "", output.Fail(output.CodeCommandFailed,
			"the scene lane of %s is taken: %s", l.repo, sceneHeld(*scene))
	case scene != nil:
		return pool.Slot{}, "", output.Fail(output.CodeCommandFailed,
			"the scene lane of %s was still taken after %s: %s", l.repo, timeout,
			sceneHeld(*scene))
	case timeout == 0:
		return pool.Slot{}, "", output.Fail(output.CodeCommandFailed, "no slot of %s is ready",
			l.repo)
	}
	return pool.Slot{}, "", output.Fail(output.CodeCommandFailed,
		"no slot of %s became ready within %s", l.repo, timeout)
}

// resetSlot resets the first of resettable, the needs-reset slots that nothing else keeps from a
// handout, to the pool's base, as refresh resets one, and reports whether it did, so that take can
// lease it at once: take hands a needs-reset slot out when none is ready, its reset run before the
// path is printed ((f) transitions 20 and 19; A5; #310). A slot that is dirty now, or was taken
// meanwhile, is not reset, which stderr is told once, in told; take then clones as for a full pool.
// The reset is one of take's steps (#266).
func (l leaser) resetSlot(ctx context.Context, inv *invocation, resettable []string,
	told map[string]bool) (bool, error) {
	keys := clone.KeyCheck{Env: l.g.Env}
	for _, name := range resettable {
		begin := inv.now()
		reset, why, notes, err := clone.ResetNeedsReset(ctx, l.g, keys, l.home, l.key, name)
		if err != nil {
			return false, err
		}
		for _, note := range notes {
			_, _ = fmt.Fprintln(inv.stderr, "upool: warning: "+note) // progress only
		}
		if reset {
			inv.timer.Since("reset", name, begin)
			_, _ = fmt.Fprintf(inv.stderr, "upool: no slot is ready; reset %s, which needed a "+
				"reset, to hand it out\n", name) // progress only
			return true, nil
		}
		if line := "did not reset " + name + ": " + why; !told[line] {
			told[line] = true
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
		}
	}
	return false, nil
}

// cloneSlot clones a slot when take may: no slot could be handed out or reset to be (resetSlot;
// A5), the pool is below max_slots, and --no-create was not given. It chooses the seed (A19),
// clones with the lock released during the copy, saying so on stderr, and reports whether it
// cloned. With no seed qualifying, or the pool at max_slots, it says why on stderr once, in told,
// and take waits or fails as for a full pool. A clone is one of take's steps, from the seed's
// choice to the new slot, which it names (#266).
func (l leaser) cloneSlot(ctx context.Context, inv *invocation, skipped []string,
	told map[string]bool) (bool, error) {
	say := func(line string) {
		if !told[line] {
			told[line] = true
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
		}
	}
	if l.cloner == nil {
		return false, nil
	}
	if len(skipped) >= l.cloner.maxSlots {
		say(fmt.Sprintf("not cloning a slot: the pool has %d, its max_slots", l.cloner.maxSlots))
		return false, nil
	}
	begin := inv.now()
	seed, why, err := l.cloner.seeder.Choose(ctx)
	if errors.Is(err, clone.ErrNoSeed) {
		say("not cloning a slot: no seed qualifies: " + strings.Join(why, "; "))
		return false, nil
	}
	if err != nil {
		return false, err
	}
	say(fmt.Sprintf("no slot is ready; cloning one from %s, which takes about half a minute",
		seed.Path))
	s, err := l.cloner.recipe.Clone(ctx, l.home, l.key, seed.Path)
	err = errors.Join(err, l.cloner.seeder.Done(ctx, seed))
	if errors.Is(err, clone.ErrPoolFull) {
		say(fmt.Sprintf("not cloning a slot: the pool has %d, its max_slots", l.cloner.maxSlots))
		return false, nil
	}
	if err != nil {
		return false, err
	}
	inv.timer.Since("clone", s.Name, begin)
	say("cloned " + s.Name)
	return true, nil
}

// appHolds is a Reclaimer's Held for the desktop app's record under home, read again each time it
// is asked, since a session archived meanwhile drops its entry (A50).
func appHolds(home string) func(pool.Slot) (string, bool) {
	return func(s pool.Slot) (string, bool) {
		w, held := desktop.Load(home).Holds(s.Path)
		return w.String(), held
	}
}

// sayKept tells stderr, once per take, of each lease whose holder is gone that the reclaim leaves,
// since the desktop app still records its slot for a session it can resume (A50).
func sayKept(inv *invocation, r pool.Reclaimer) error {
	p, err := pool.Load(r.Home, r.Key)
	if err != nil {
		return err
	}
	kept, err := r.Kept(p)
	if err != nil {
		return err
	}
	for _, k := range kept {
		_, _ = fmt.Fprintln(inv.stderr, "upool: "+keptLine(k)) // progress only
	}
	return nil
}

// keptLine says why the reclaim leaves k, and how to free its slot (A50).
func keptLine(k pool.Kept) string {
	return fmt.Sprintf("not reclaiming %s, though its holder, process %d, is gone: the desktop "+
		"app still records it for %s, and can resume that session into it. Open that session, "+
		"unarchiving it if it is archived, and archive it with the app's Archive button to give "+
		"%s back to the pool", k.Slot, k.HolderPID, k.App, k.Slot)
}

// sayReclaimed tells stderr what the reclaim did with one slot; a slot it could not reclaim is
// told once, though every try reclaims again, in failed.
func sayReclaimed(inv *invocation, rc pool.Reclaimed, failed map[string]bool) {
	gone := fmt.Sprintf("its holder, process %d, is gone", rc.HolderPID)
	var line string
	switch {
	case rc.Err != nil && failed[rc.Slot]:
		return
	case rc.Err != nil:
		failed[rc.Slot] = true
		line = fmt.Sprintf("could not reclaim %s, though %s: %v", rc.Slot, gone, rc.Err)
	case rc.State == pool.StateParked:
		line = fmt.Sprintf("parked %s, since %s and it is dirty: %s", rc.Slot, gone,
			strings.Join(rc.Dirty, "; "))
	case rc.State == pool.StateRemoved:
		line = droppedLine(rc.Slot, rc.HolderPID)
	default:
		line = fmt.Sprintf("reclaimed %s, since %s", rc.Slot, gone)
	}
	_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
}

// droppedLine says that the reclaim dropped slot from the pool, its holder, process pid, being dead
// and its directory gone ((f) transition 24; #277).
func droppedLine(slot string, pid int) string {
	return fmt.Sprintf("dropped %s from the pool, since its holder, process %d, is gone and its "+
		"directory is not on disk", slot, pid)
}

// lease leases the first ready slot of the pool under the lock, and returns it with the new
// lease's ID; with none ready, it returns an empty ID and a "<slot>: <reason>" line per slot
// (docs/design.md, "Leases that survive crashes and never reclaim a live tree": take prints why
// each slot was skipped). A ready slot qualifies only while its directory exists, git lists it
// and its backlink checks out; otherwise it is skipped as missing-from-worktree-list
// ((f) transition 17). One whose Editor the ledger records with a running process is skipped as
// editor-running (docs/contracts.md (f), the conditions take skips for), and one the desktop app
// still records for a session, which the app would resume into it, as recorded-by-desktop-app
// (A50). First it ends the
// unconfirmed leases older than confirm_timeout, and returns the slots they were on, whose leases
// the caller finishes (#75). A scene lease is taken only while no other lease holds the scene
// lane: otherwise every slot that could be handed out is skipped, naming the lease that holds it,
// and that lease's slot is returned as scene. A needs-reset slot is skipped as needs-reset, and
// named in resettable too when it passes every check a ready slot must, so that the caller can
// reset it and hand it out when none is ready (A5; #310).
func (l leaser) lease(ctx context.Context) (taken pool.Slot, leaseID string, skipped,
	resettable []string, expired []pool.Slot, scene *pool.Slot, err error) {
	id, err := pool.NewLeaseID()
	if err != nil {
		return pool.Slot{}, "", nil, nil, nil, nil, err
	}
	err = pool.Update(ctx, l.home, l.key, func(p *pool.Pool) error {
		skipped, resettable, scene = nil, nil, nil
		rec := desktop.Load(l.home)
		var err error
		// An expiry counts towards quarantine only while the app's record cannot be read (A50).
		if expired, err = p.ExpireUnconfirmed(l.now(), l.confirmTimeout, !rec.Known); err != nil {
			return err
		}
		if l.lane == pool.LaneScene {
			scene = sceneLease(*p)
		}
		listed, err := worktreeKeys(ctx, l.g, l.repo)
		if err != nil {
			return err
		}
		editors, err := ledger.Load(l.home)
		if err != nil {
			return err
		}
		for i := range p.Slots {
			s := &p.Slots[i]
			reason := skipReason(*s, listed, l.repo)
			// A needs-reset slot is judged as a ready one is, then reset if no slot is ready (A5).
			needsReset := reason == string(pool.StateNeedsReset)
			if needsReset {
				as := *s
				as.State = pool.StateReady
				reason = skipReason(as, listed, l.repo)
			}
			if _, held := rec.Holds(s.Path); reason == "" && held {
				// The app would resume the session it records there into the slot (A50).
				reason = "recorded-by-desktop-app"
			}
			if reason == "" {
				live, err := editors.LiveIn(l.reclaimer.Proc, p.ProjectDir(s.Path))
				if err != nil {
					return err
				}
				if live {
					reason = "editor-running"
				}
			}
			if reason == "" && scene != nil {
				reason = sceneHeld(*scene)
			}
			if needsReset && reason == "" {
				reason = string(pool.StateNeedsReset)
				resettable = append(resettable, s.Name)
			}
			if reason != "" {
				skipped = append(skipped, s.Name+": "+reason)
				continue
			}
			state, err := pool.Next(*s, pool.Take{ReadyAvailable: true})
			if err != nil {
				return err
			}
			s.State = state
			s.Lease = &pool.Lease{LeaseID: id, Holder: l.holder, WorktreePath: s.Path,
				HolderPID: l.holderPID, HolderPIDStart: l.holderStart,
				AcquiredAt: l.now().UTC(), Confirmed: true, Lane: l.lane}
			taken, leaseID = *s, id
			return nil
		}
		return nil
	})
	if err != nil {
		return pool.Slot{}, "", nil, nil, nil, nil, err
	}
	return taken, leaseID, skipped, resettable, expired, scene, nil
}

// sceneLease returns a copy of the slot of p whose lease holds the scene lane, or nil when no
// lease does.
func sceneLease(p pool.Pool) *pool.Slot {
	for _, s := range p.Slots {
		if s.Lease != nil && s.Lease.Lane == pool.LaneScene {
			return &s
		}
	}
	return nil
}

// sceneHeld says which lease holds the scene lane, s being its slot: the reason a scene take skips
// a slot it could otherwise have, and what it fails with.
func sceneHeld(s pool.Slot) string {
	who := "lease " + s.Lease.LeaseID
	if s.Lease.Holder != "" {
		who = s.Lease.Holder + "'s lease " + s.Lease.LeaseID
	}
	return fmt.Sprintf("the scene lane is held by %s in %s", who, s.Name)
}

// skipReason is why take does not hand s out, or "" when it may: the reasons are the design's
// (docs/design.md, "Leases that survive crashes and never reclaim a live tree"), with each state
// that is not ready named as it is, and a ready slot handed out too often unconfirmed as
// quarantined (A50).
func skipReason(s pool.Slot, listed map[string]bool, repo string) string {
	switch s.State {
	case pool.StateReady:
	case pool.StateLeasedUnconfirmed:
		return "unconfirmed"
	default:
		return string(s.State)
	}
	if s.Lease != nil {
		return "leased"
	}
	if s.Quarantined() {
		return "quarantined"
	}
	info, err := os.Stat(s.Path)
	if err != nil || !info.IsDir() {
		return "missing-from-worktree-list"
	}
	key, err := paths.Key(s.Path)
	if err != nil || !listed[key] || clone.CheckBacklink(repo, s.Path) != nil {
		return "missing-from-worktree-list"
	}
	return ""
}

// prepare finishes the lease of s with the lock dropped: it checks the branch name out, creating
// it from base, or the pool's base, when it does not exist (A18). It takes no git worktree lock
// (A27).
func (l leaser) prepare(ctx context.Context, s pool.Slot, name, base string) error {
	exists, err := l.g.BranchExists(ctx, l.repo, name)
	if err != nil {
		return err
	}
	if exists {
		return l.g.CheckoutBranch(ctx, s.Path, name)
	}
	if base == "" {
		base = l.base
	}
	return l.g.CheckoutNewBranch(ctx, s.Path, name, base)
}

// undo gives up the lease leaseID on s after prepare failed: it makes the slot ready again if the
// lease is still the one take wrote. The slot was ready, so clean and detached at base, and prepare
// changed nothing in it unless the checkout succeeded.
func (l leaser) undo(ctx context.Context, s pool.Slot, leaseID string) error {
	err := pool.Update(ctx, l.home, l.key, func(p *pool.Pool) error {
		for i := range p.Slots {
			cur := &p.Slots[i]
			if cur.Name != s.Name || cur.Lease == nil || cur.Lease.LeaseID != leaseID {
				continue
			}
			state, err := pool.Next(*cur, pool.Release{Clean: true})
			if err != nil {
				return err
			}
			cur.State, cur.Lease = state, nil
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("undoing the lease on %s: %w", s.Name, err)
	}
	return nil
}
