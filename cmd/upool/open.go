package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/weslo/upool/internal/config"
	"github.com/weslo/upool/internal/ledger"
	"github.com/weslo/upool/internal/output"
	"github.com/weslo/upool/internal/paths"
	"github.com/weslo/upool/internal/pool"
	"github.com/weslo/upool/internal/proc"
	"github.com/weslo/upool/internal/registry"
	"github.com/weslo/upool/internal/timing"
	"github.com/weslo/upool/internal/unity"
)

// openUsage is open's usage line, which its handler also names when it refuses its arguments.
const openUsage = "open [--headless|--gui] [--json]"

// The modes an Editor is opened in, as editors.json records them (docs/contracts.md (e),
// editors[].mode).
const (
	modeHeadless = "headless"
	modeGUI      = "gui"
)

// openCommand is `upool open [--headless|--gui]`: from inside a slot, it charges the Editor
// ledger, opens the slot's Editor and waits until the Editor is ready or has exited
// (docs/design.md, "One binary, a dozen commands, one JSON file per pool", the `open` row;
// "Editors: budget by RAM, serialize cold imports as a courtesy, target by variable and by
// path"). The Editor is headless unless --gui (A36), and in automation mode either way (A33, as
// amended by #279); its help says what each mode is for, since the first benchmark's sessions
// found the default by trial (#279). It times its steps (#266).
var openCommand = command{
	usage: openUsage,
	setup: func(fs *flag.FlagSet) handler {
		headless := fs.Bool("headless", false, "open the Editor in batch mode, with no window, "+
			"for imports, builds and tests (the default)")
		gui := fs.Bool("gui", false, "open the Editor with its window, for play mode and "+
			"captures")
		return func(inv *invocation) (any, []string, error) {
			if len(inv.args) > 0 || *headless && *gui {
				return nil, nil, fmt.Errorf("open takes no arguments and at most one of "+
					"--headless and --gui; usage: upool %s", openUsage)
			}
			mode := modeHeadless
			if *gui {
				mode = modeGUI
			}
			return openEditor(inv, mode)
		}
	},
}

// openReport is what open did: the data of its --json envelope.
type openReport struct {
	Slot string `json:"slot"`
	Path string `json:"path"`
	// PID is the Editor's process, as `unity open` reported it.
	PID  int    `json:"pid"`
	Mode string `json:"mode"`
	// ColdImport is whether the open was charged as a cold import, which has ended now that the
	// Editor is ready (A39).
	ColdImport bool `json:"cold_import"`
	// ChargeGB is the Editor's charge in the ledger now.
	ChargeGB float64 `json:"charge_gb"`
	// Settled is false when the Editor, though ready, still refused the settle probe as open's
	// timeout ran out: an import or refresh is in flight, and its next Unity call may be refused
	// for a moment (#282).
	Settled bool `json:"settled"`
}

// Human returns one line saying which Editor is ready, and whether it is still importing (#282).
func (r openReport) Human() string {
	if !r.Settled {
		return fmt.Sprintf("opened %s's Editor %s, process %d: ready; importing, expect a short "+
			"settle; charged %.1f GB", r.Slot, r.Mode, r.PID, r.ChargeGB)
	}
	return fmt.Sprintf("opened %s's Editor %s, process %d: ready, charged %.1f GB", r.Slot,
		r.Mode, r.PID, r.ChargeGB)
}

// openEditor is open's handler: it opens the Editor of the slot containing the working directory.
func openEditor(inv *invocation, mode string) (any, []string, error) {
	inv.timer = timing.Start(inv.now, "open")
	ctx := context.Background()
	rp, s, err := slotHere(ctx, inv, "open")
	if err != nil {
		return nil, nil, err
	}
	inv.timer.Pool(inv.home, rp.repo.Key)
	inv.timer.Slot(s.Name)
	r, warnings, err := openSlotEditor(ctx, inv, rp, s, mode, false)
	if err != nil {
		return nil, warnings, err
	}
	return r, warnings, nil
}

// openSlotEditor is open's work on slot s of the pool rp, which refresh also does to re-warm a
// slot it moved to base (#97): it returns what it did and the CLI's warnings. With rewarm, for
// refresh, it waits unity.ColdReadyTimeout whatever the charge, and an Editor still running when
// the wait runs out stays in the ledger, with the scene list kept, for refresh to close: the error
// is then a *unity.NotReadyError, and the report names the Editor's PID (A40).
//
//  1. It admits the Editor to the ledger under upool's own PID, as a cold import when the slot has
//     no Library/ or its reimport_pending is set (A20). A refusal by max_cold_imports waits; any
//     other fails before anything is launched (A38).
//  2. It runs `unity open <slot>` with `--args "-automated"`, `"-batchmode -automated"` for
//     headless (A33, as amended by #279), reads launchedPid from stdout's envelope (A12), and
//     records it in place of its own. Of the CLI's warnings it drops the one that the slot is not
//     in the Hub project registry, which every open of a slot gives, since upool opens a slot by
//     its path and never registers it with the Hub (#285).
//  3. It waits with `unity status --until-ready` while checking that the Editor is still running
//     (docs/design.md, the lifecycle paragraph): a dead Editor fails before the timeout. It
//     records when it saw the Editor ready as the Editor's ready_at, from which status reckons how
//     long the Editor has been open (#281). Without rewarm, it then waits for the ready Editor to
//     settle, unity.WaitSettled, until the same timeout from the launch, and reports it unsettled
//     when that runs out (#282).
//  4. Once the Editor is ready, it ends a cold import and clears reimport_pending (A39).
//
// Before a headless launch it keeps the slot's Library/LastSceneManagerSetup.txt in upool's state
// directory, since a headless Editor closed gracefully empties it, for `upool close` to restore
// (docs/design.md, "Slot lifecycle: seed only from a Library current at HEAD, refresh on handout,
// reset without `-x`"; A8). A failure after admission withdraws the entry, so that the ledger
// charges nothing for an Editor that never became ready, and drops the kept scene list.
//
// Its steps are the admission, step 1, and ready, from `unity open` to `unity status
// --until-ready` reporting the Editor ready and, for open, on to the Editor settled or the
// timeout run out, steps 2 and 3 (#266; #282).
func openSlotEditor(ctx context.Context, inv *invocation, rp registeredPool, s pool.Slot,
	mode string, rewarm bool) (openReport, []string, error) {
	repo := rp.pool.Repo
	if repo == "" {
		repo = rp.repo.Path
	}
	cfg, err := config.Load(config.Inputs{Getenv: inv.getenv, Repo: repo, Home: inv.home})
	if err != nil {
		return openReport{}, nil, err
	}
	budget := ledger.NewBudget(cfg)
	procs := inv.checker()
	// The Editor opens on the slot's Unity project, which the ledger and every Unity CLI call
	// name, and whose Library holds the import (pool.ProjectIn; A51).
	project := rp.pool.ProjectDir(s.Path)

	cold := s.ReimportPending
	if _, err := os.Stat(filepath.Join(project, "Library")); errors.Is(err, os.ErrNotExist) {
		cold = true
	}
	timeout := unity.ReadyTimeout
	if cold || rewarm {
		timeout = unity.ColdReadyTimeout
	}
	var e ledger.Editor
	err = inv.timer.Step("admit", "", func() error {
		var err error
		e, err = admitEditor(ctx, inv, procs, budget, ledger.Editor{Project: project,
			PID: inv.pid, Mode: mode, OpenedByUpool: true, ColdImport: cold})
		return err
	})
	if err != nil {
		return openReport{}, nil, err
	}
	var warnings []string
	// fail undoes the admission of the Editor recorded under pid, and the kept scene list.
	fail := func(pid int, err error) (openReport, []string, error) {
		err = withdrawEditor(ctx, inv, project, pid, err)
		if mode == modeHeadless {
			if dropErr := pool.DropSceneList(ctx, inv.home, rp.repo.Key, s.Name); dropErr != nil {
				err = errors.Join(err, dropErr)
			}
		}
		return openReport{}, warnings, err
	}
	if mode == modeHeadless {
		if err := keepSceneList(ctx, inv.home, rp.repo.Key, s.Name, project); err != nil {
			return fail(inv.pid, err)
		}
	}

	client := unity.Client{Runner: unity.Exec{}, Env: inv.environ()}
	launched := inv.now()
	pid, warnings, err := client.Launch(ctx, project, mode == modeHeadless)
	warnings = slices.DeleteFunc(warnings, unity.NotInHubRegistry)
	if err == nil {
		err = ledger.Launched(ctx, inv.home, project, inv.pid, pid)
	}
	if err != nil {
		return fail(inv.pid, err)
	}
	if err := client.WaitReady(ctx, procs, project, pid, timeout); err != nil {
		var notReady *unity.NotReadyError
		if rewarm && errors.As(err, &notReady) {
			return openReport{Slot: s.Name, Path: s.Path, PID: pid, Mode: mode,
				ColdImport: cold, ChargeGB: e.ChargeGB}, warnings, err
		}
		return fail(pid, err)
	}
	if err := ledger.Ready(ctx, inv.home, project, pid, inv.now()); err != nil {
		return fail(pid, err)
	}
	settled := true
	if !rewarm {
		settled, err = client.WaitSettled(ctx, procs, project, pid, launched.Add(timeout), inv.now)
		if err != nil {
			return fail(pid, err)
		}
	}
	inv.timer.Since("ready", "", launched)

	r := openReport{Slot: s.Name, Path: s.Path, PID: pid, Mode: mode, ColdImport: cold,
		ChargeGB: e.ChargeGB, Settled: settled}
	if cold {
		if err := ledger.EndColdImport(ctx, inv.home, procs, budget, project); err != nil {
			return openReport{}, warnings, err
		}
		r.ChargeGB = budget.EditorCharge(mode, false)
	}
	if s.ReimportPending {
		if err := clearReimportPending(ctx, inv.home, rp.repo.Key, s.Name); err != nil {
			return openReport{}, warnings, err
		}
	}
	return r, warnings, nil
}

// keepSceneList keeps the Library/LastSceneManagerSetup.txt of the slot named slot, in its Unity
// project at project, for the slot's `upool close` to restore, or with no such file drops any copy
// an earlier session left (A8).
func keepSceneList(ctx context.Context, home, repoKey, slot, project string) error {
	data, err := os.ReadFile(filepath.Join(project, "Library", pool.SceneListFile))
	if errors.Is(err, os.ErrNotExist) {
		return pool.DropSceneList(ctx, home, repoKey, slot)
	}
	if err != nil {
		return err
	}
	return pool.SaveSceneList(ctx, home, repoKey, slot, data)
}

// slotHere finds the slot containing the working directory, which open and close act on, and its
// pool. command names the command for the error when there is none.
func slotHere(ctx context.Context, inv *invocation, command string) (registeredPool, pool.Slot,
	error) {
	wd, err := inv.getwd()
	if err != nil {
		return registeredPool{}, pool.Slot{}, fmt.Errorf("reading the working directory: %w", err)
	}
	key, err := paths.Key(wd)
	if err != nil {
		return registeredPool{}, pool.Slot{}, err
	}
	pools, err := readPools(ctx, inv.home,
		func(repo registry.Repo) bool { return paths.Within(key, repo.Path) })
	if err != nil {
		return registeredPool{}, pool.Slot{}, err
	}
	if len(pools) > 0 {
		rp := innermost(pools)
		for _, s := range rp.pool.Slots {
			sk, err := paths.Key(s.Path)
			if err != nil {
				return registeredPool{}, pool.Slot{}, err
			}
			if paths.Within(key, sk) {
				return rp, s, nil
			}
		}
	}
	return registeredPool{}, pool.Slot{}, output.Fail(output.CodeNotInSlot,
		"%s is not inside a slot; run upool %s in the slot whose Editor it is for", wd, command)
}

// admitEditor admits e to the ledger. A refusal by max_cold_imports waits for the running cold
// import to end, retrying once a second and saying why on stderr, for at most
// unity.ColdReadyTimeout;
// any other refusal fails at once, naming its limit (A38).
func admitEditor(ctx context.Context, inv *invocation, procs proc.Checker, b ledger.Budget,
	e ledger.Editor) (ledger.Editor, error) {
	deadline := inv.now().Add(unity.ColdReadyTimeout)
	said := ""
	for {
		admitted, err := ledger.Admit(ctx, inv.home, procs, b, e)
		var refusal *ledger.Refusal
		switch {
		case !errors.As(err, &refusal):
			return admitted, err
		case refusal.Limit != "max_cold_imports":
			return ledger.Editor{}, output.Fail(output.CodeCommandFailed,
				"opening the Editor of %s: %v", e.Project, refusal)
		case !inv.now().Before(deadline):
			return ledger.Editor{}, output.Fail(output.CodeCommandFailed,
				"opening the Editor of %s: still refused after %s: %v", e.Project,
				unity.ColdReadyTimeout, refusal)
		}
		line := "waiting to open the Editor of " + e.Project + ": " + refusal.Error()
		if line != said {
			_, _ = fmt.Fprintln(inv.stderr, "upool: "+line) // progress only
			said = line
		}
		time.Sleep(retryInterval)
	}
}

// withdrawEditor takes the Editor of the Unity project at project, recorded under pid, out of the
// ledger after err, and returns err, with the withdrawal's own error if it failed.
func withdrawEditor(ctx context.Context, inv *invocation, project string, pid int,
	err error) error {
	if _, werr := ledger.Withdraw(ctx, inv.home, project, pid); werr != nil {
		return errors.Join(err, fmt.Errorf("taking the Editor of %s out of %s: %w", project,
			"~/.upool/editors.json", werr))
	}
	return err
}

// clearReimportPending clears the reimport_pending of the slot name in the pool under repoKey,
// once its Editor has done the import the flag announced (A39).
func clearReimportPending(ctx context.Context, home, repoKey, name string) error {
	return pool.Update(ctx, home, repoKey, func(p *pool.Pool) error {
		for i := range p.Slots {
			if p.Slots[i].Name == name {
				p.Slots[i].ReimportPending = false
			}
		}
		return nil
	})
}
