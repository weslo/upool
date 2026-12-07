package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/weslo/upool/internal/ledger"
	"github.com/weslo/upool/internal/output"
	"github.com/weslo/upool/internal/pool"
	"github.com/weslo/upool/internal/testenv"
)

// The tests of a pool whose Unity project is in a subfolder of its repository, Game, as .upool's
// project names it (A51; #302): the commands that reach the Editor target <slot>/Game, while the
// slot, its lease and its git work stay at the slot's root. init's are in init_test.go and
// init_darwin_test.go, the hooks' in internal/hooks, and the clone's in internal/clone.

// subfolderPool is a harness pool, as newHarnessPool makes, of a repository whose Unity project is
// in testenv.Subfolder.
func subfolderPool(t *testing.T) harnessPool {
	t.Helper()
	return harnessPoolIn(t, newInitEnv(t, testenv.InSubfolder()))
}

// The acceptance test of #302 for open: `upool open` in a slot launches the Editor on the slot's
// Game folder, with UNITY_PROJECT_PATH naming it, waits for it there, and records it in the ledger
// under that folder; the Library that makes the open warm is the one in Game.
func TestOpenOpensTheProjectInASubfolder(t *testing.T) {
	p := subfolderPool(t)
	project := p.slotProject("slot-1")
	if project != filepath.Join(p.slot("slot-1"), testenv.Subfolder) {
		t.Fatalf("slot-1's project = %s, want its %s folder", project, testenv.Subfolder)
	}
	if err := os.MkdirAll(filepath.Join(project, "Library"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusReady,
		settledReply)
	r := runOpen(t, p, procsAlive(os.Getpid(), capturedPID), func() time.Time { return clock },
		"--json")
	if env := decode(t, r.stdout); r.code != output.ExitOK || !env.Success {
		t.Fatalf("exit %d, envelope %+v, stderr %q; want 0 and success", r.code, env, r.stderr)
	}
	checkOpenCalls(t, p, u, true, true, "120", 1)
	checkEditors(t, p, ledger.Editor{Project: project, PID: capturedPID, Mode: modeHeadless,
		OpenedByUpool: true, ChargeGB: 2.5, ReadyAt: readyAt(clock)})
}

// The acceptance test of #302 for close: `upool close` in a slot finds the slot's Editor in the
// ledger under the slot's Game folder, and lists, saves and closes it there.
func TestCloseClosesTheProjectInASubfolder(t *testing.T) {
	p := subfolderPool(t)
	u := p.installUnity(t, titledScenes, saveAllReply, closeReply)
	writeLedger(t, p, ledger.Editor{Project: p.slotProject("slot-1"), PID: closedPID,
		Mode: modeGUI, OpenedByUpool: true, ChargeGB: 2.5})
	procs := &dyingStart{editorProcs: procsAlive(), pid: closedPID, starts: 2}
	synctest.Test(t, func(t *testing.T) {
		r := runInSlot1(t, p, procs, time.Now, "close")
		want := "saved and closed slot-1's Editor, process 10648\n"
		if r.code != output.ExitOK || r.stdout != want || r.stderr != "" {
			t.Errorf("exit %d, stdout %q, stderr %q; want 0, %q and nothing on stderr", r.code,
				r.stdout, r.stderr, want)
		}
	})
	checkCloseCalls(t, p, u, listingArgs, saveAllArgs,
		[]string{"close", p.slotProject("slot-1"), "--format", "json"})
	checkEditors(t, p)
}

// The acceptance test of #302 for run: the command runs at the slot's root, where its git work
// is, with UNITY_PROJECT_PATH naming the slot's Game folder, and a clean exit returns the slot to
// ready.
func TestRunExportsTheProjectInASubfolder(t *testing.T) {
	p := subfolderPool(t)
	out := tempDir(t)
	p.Setenv("OUT", out)
	r := runSh(t, p, "feature", `pwd -P > "$OUT/cwd"
printf %s "$UNITY_PROJECT_PATH" > "$OUT/variable"
printf %s "$PWD" > "$OUT/pwd"`)
	if r.code != output.ExitOK {
		t.Fatalf("exit = %d, want %d; stderr %q", r.code, output.ExitOK, r.stderr)
	}
	slot := p.slot("slot-1")
	for file, want := range map[string]string{"cwd": slot + "\n",
		"variable": filepath.Join(slot, testenv.Subfolder), "pwd": slot} {
		if b, err := os.ReadFile(filepath.Join(out, file)); err != nil || string(b) != want {
			t.Errorf("the command's %s = %q, %v; want %q", file, b, err, want)
		}
	}
	checkReleased(t, p, "slot-1", pool.StateReady)
}

// The acceptance test of #302 for status: an Editor the ledger records in a slot's Game folder is
// that slot's, and one in the main checkout's Game folder, a seed refresh's, is the main
// checkout's; one at a slot's root, which is no Unity project, is not the pool's.
func TestStatusMatchesAnEditorInASubfolder(t *testing.T) {
	p := subfolderPool(t)
	main := p.ProjectDir()
	writeLedger(t, p,
		ledger.Editor{Project: p.slotProject("slot-1"), PID: 51207, Mode: modeGUI,
			OpenedByUpool: true, ChargeGB: 6},
		ledger.Editor{Project: main, PID: 51400, Mode: modeHeadless, OpenedByUpool: true,
			ChargeGB: 2.5},
		ledger.Editor{Project: p.slot("slot-2"), PID: 51511, Mode: modeGUI, ChargeGB: 6})
	r := runStatus(t, p.Home, p.Repo)
	checkSucceeded(t, r)
	for _, line := range []string{"slot-1's Editor: gui, process 51207, charged 6.0 GB",
		main + "'s Editor: headless, process 51400, charged 2.5 GB"} {
		if !strings.Contains(r.stdout, line+"\n") {
			t.Errorf("stdout = %q, want the line %q", r.stdout, line)
		}
	}
	if strings.Contains(r.stdout, "51511") {
		t.Errorf("stdout = %q, want no Editor at slot-2's root", r.stdout)
	}
}

// `upool take` skips a slot whose Game folder the ledger records a live Editor in, as it skips any
// slot with a live Editor, and hands out the next, its path the slot's root, where the session
// works (docs/contracts.md (f), transition 5's guard).
func TestTakeSkipsASlotWithAnEditorInItsSubfolder(t *testing.T) {
	p := subfolderPool(t)
	writeLedger(t, p, ledger.Editor{Project: p.slotProject("slot-1"), PID: 51207,
		Mode: modeGUI, ChargeGB: 6})
	procs := procsAlive(os.Getpid(), os.Getppid(), 51207)
	r := runProcs(t, p.Env, p.Repo, procs, func() time.Time { return clock }, "take", "feature")
	if r.code != output.ExitOK || r.stdout != p.slot("slot-2")+"\n" {
		t.Errorf("exit %d, stdout %q, stderr %q; want 0 and slot-2's path", r.code, r.stdout,
			r.stderr)
	}
}
