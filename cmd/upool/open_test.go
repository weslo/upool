package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/weslo/upool/internal/config"
	"github.com/weslo/upool/internal/ledger"
	"github.com/weslo/upool/internal/output"
	"github.com/weslo/upool/internal/pathvars"
	"github.com/weslo/upool/internal/pool"
	"github.com/weslo/upool/internal/proc"
	"github.com/weslo/upool/internal/testenv"
	"github.com/weslo/upool/internal/unity"
	"github.com/weslo/upool/internal/unity/fake"
)

// The tests of `upool open`, on the harness pool (harness_test.go), with the fake unity replaying
// the captures of `unity open` and `unity status --until-ready`, and an editorProcs standing in
// for the process table, since the Editor's PID is the capture's and no process of this machine.

// capturedPID is launchedPid in testdata/captures/unity/open-headless.json and
// open-gui-streams.json, which the fake replays for `unity open`.
const (
	capturedPID    = 25147
	capturedGUIPID = 25428
)

// editorProcs is a proc.Checker over a fixed set of processes: each PID in checks has a process
// that passes as many Alive checks as its count, all of them when it is negative, and then is
// gone; any other PID is no process.
type editorProcs struct {
	mu     sync.Mutex
	checks map[int]int
	gone   map[int]bool
}

// procsAlive is an editorProcs in which pids live throughout.
func procsAlive(pids ...int) *editorProcs {
	p := &editorProcs{checks: map[int]int{}, gone: map[int]bool{}}
	for _, pid := range pids {
		p.checks[pid] = -1
	}
	return p
}

func (p *editorProcs) Start(pid int) (time.Time, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.checks[pid]; ok && !p.gone[pid] {
		return time.Unix(1, 0), nil
	}
	return time.Time{}, proc.ErrNoProcess
}

// Name names every process it reports running a Unity Editor.
func (p *editorProcs) Name(pid int) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.checks[pid]; ok && !p.gone[pid] {
		return "Unity", nil
	}
	return "", proc.ErrNoProcess
}

// EditorsAt finds no Editor by its arguments or its lockfile: the tests here have none.
func (*editorProcs) EditorsAt(string) ([]int, error) { return nil, nil }

func (p *editorProcs) Alive(pid int, _ time.Time) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n, ok := p.checks[pid]
	switch {
	case !ok || p.gone[pid]:
		return false, nil
	case n == 0:
		p.gone[pid] = true
		return false, nil
	case n > 0:
		p.checks[pid] = n - 1
	}
	return true, nil
}

// runOpen runs `upool open args...` in slot-1 of p, as runAt does, with procs as the process
// table and now as the clock.
func runOpen(t *testing.T, p harnessPool, procs proc.Checker, now func() time.Time,
	args ...string) result {
	t.Helper()
	return runInSlot1(t, p, procs, now, append([]string{"open"}, args...)...)
}

// runInSlot1 runs upool with args in slot-1 of p, as runAt does, with procs as the process table
// and now as the clock.
func runInSlot1(t *testing.T, p harnessPool, procs proc.Checker, now func() time.Time,
	args ...string) result {
	t.Helper()
	return runProcs(t, p.Env, p.slot("slot-1"), procs, now, args...)
}

// runProcs runs upool with args in e, with dir as the working directory, as runAt does, with
// procs as the process table and now as the clock.
func runProcs(t *testing.T, e *testenv.Env, dir string, procs proc.Checker, now func() time.Time,
	args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	d := dispatcher{
		commands:   commandTable,
		hooks:      hookTable,
		stdin:      strings.NewReader(""),
		stdout:     &out,
		stderr:     &errOut,
		getenv:     e.Getenv,
		environ:    e.Environ,
		getwd:      func() (string, error) { return dir, nil },
		now:        now,
		pid:        os.Getpid(),
		ppid:       os.Getppid(),
		executable: os.Executable,
		procs:      procs,
	}
	code := d.run(args)
	return newResult(code, out.String(), errOut.String())
}

// warmPool is a harness pool whose slot-1 has a Library, so that an open of it is warm.
func warmPool(t *testing.T) harnessPool {
	t.Helper()
	p := newHarnessPool(t)
	if err := os.MkdirAll(filepath.Join(p.slot("slot-1"), "Library"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// openReply is the fake's reply to `unity open`: capture, with its stderr from the .stderr.txt
// beside it, the Hub-registry warning, which the CLI writes there and repeats in the envelope
// (A12).
func openReply(t *testing.T, e *testenv.Env, capture string) fake.Reply {
	t.Helper()
	vars := []pathvars.Var{{Name: "repo", Path: e.Repo}}
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "captures", "unity",
		strings.TrimSuffix(capture, ".json")+".stderr.txt"))
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := pathvars.Fill(string(raw), vars...)
	if err != nil {
		t.Fatal(err)
	}
	return fake.Reply{Capture: capture, Vars: vars, Stderr: stderr}
}

// statusReady and statusNoInstances are the fake's replies to `unity status --until-ready`.
var (
	statusReady = fake.Reply{Capture: "status-until-ready-ready.json",
		Vars: []pathvars.Var{{Name: "spike", Path: "/spike"}}}
	statusNoInstances = fake.Reply{Capture: "status-until-ready-no-instances.json", Exit: 6}
)

// The fake's replies to the settle probe, `unity command eval` of unity.SettleProbe (#282).
// settledReply is the capture of that very call answering on a freshly ready Editor. No capture
// records the refusal of an Editor still settling: the first benchmark record says only that the
// call "was refused as still settling", and #282 describes it as a 503 "still settling", which
// nothing records (docs/contracts.md (d), "An Editor still settling after ready"). So
// stillSettling stands in for it, until the pending command-eval-settling capture can
// (testdata/README.md): the Pipeline server's recorded refusal of the same eval,
// command-eval-main-thread-timeout.json, with its HTTP status and reason replaced by #282's 503
// and "still settling", a reply no CLI is recorded printing. Its exit is not recorded either.
var (
	settledReply = fake.Reply{Capture: "command-eval-first-call.json",
		Vars: []pathvars.Var{{Name: "repo", Path: "/repo"}}}
	stillSettling = fake.Reply{Capture: "command-eval-main-thread-timeout.json",
		Replace: []string{"400 Bad Request: Internal Server Error. Main thread operation timed " +
			"out after 5000ms", "503 Service Unavailable: still settling"}}
)

// probeArgs are the settle probe's arguments after `unity` (#282).
var probeArgs = []string{"command", "eval", unity.SettleProbe, "--format", "json"}

// checkOpenCalls fails the test unless u's calls are `unity open` on slot-1's Unity project, with
// `--args "-automated"`, or `--args "-batchmode -automated"` when headless (A33, as amended by
// #279), then, when status, `unity status --until-ready` with timeout, each targeting slot-1.
// Then come probes settle probes, `unity command eval` of unity.SettleProbe, targeting slot-1 too
// (#282).
func checkOpenCalls(t *testing.T, p harnessPool, u *fake.Unity, headless, status bool,
	timeout string, probes int) {
	t.Helper()
	slot := p.slotProject("slot-1")
	editorArgs := "-automated"
	if headless {
		editorArgs = "-batchmode -automated"
	}
	want := [][]string{{"open", slot, "--args", editorArgs, "--format", "json"}}
	if status {
		want = append(want, []string{"status", "--until-ready", "--timeout", timeout, "--format",
			"json"})
	}
	for range probes {
		want = append(want, probeArgs)
	}
	calls := u.Calls()
	if !slices.EqualFunc(calls, want, func(c fake.Call, args []string) bool {
		return slices.Equal(c.Args, args) && c.ProjectPath == slot && c.Dir == slot
	}) {
		t.Errorf("unity calls = %+v, want %q, each targeting slot-1", calls, want)
	}
}

// ledgerOf returns the Editor ledger under p's home.
func ledgerOf(t *testing.T, p harnessPool) ledger.Ledger {
	t.Helper()
	l, err := ledger.Load(p.Home)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// checkEditors fails the test unless the ledger holds exactly want, ready times compared as
// instants.
func checkEditors(t *testing.T, p harnessPool, want ...ledger.Editor) {
	t.Helper()
	if got := ledgerOf(t, p).Editors; !slices.EqualFunc(got, want, sameEditor) {
		t.Errorf("editors = %s, want %s", editorsString(got), editorsString(want))
	}
}

// sameEditor reports whether a and b record the same Editor, their ready times as instants.
func sameEditor(a, b ledger.Editor) bool {
	ra, rb := a.ReadyAt, b.ReadyAt
	a.ReadyAt, b.ReadyAt = nil, nil
	if a != b || (ra == nil) != (rb == nil) {
		return false
	}
	return ra == nil || ra.Equal(*rb)
}

// editorsString is editors with each ready time spelled out, rather than as a pointer.
func editorsString(editors []ledger.Editor) string {
	var b strings.Builder
	for _, e := range editors {
		ready := "nil"
		if e.ReadyAt != nil {
			ready = e.ReadyAt.Format(time.RFC3339Nano)
		}
		at := e
		at.ReadyAt = nil
		fmt.Fprintf(&b, "%+v ready_at %s; ", at, ready)
	}
	return "[" + strings.TrimSuffix(b.String(), "; ") + "]"
}

// readyAt is t as an Editor's ready_at.
func readyAt(t time.Time) *time.Time { return &t }

// The acceptance test of #89, a ready reply: `upool open` in a slot with a Library opens a
// headless Editor (A36; A33), waits with `unity status --until-ready --timeout 120` (A37), and
// records one ledger entry, under the captured launchedPid, charged editor_ram_gb_headless, 2.5 by
// default (#287), with the time it saw the Editor ready as its ready_at (#281). The CLI's
// Hub-registry warning, on stderr and in the envelope, is dropped for the slot (#285).
func TestOpenRecordsTheReadyEditor(t *testing.T) {
	p := warmPool(t)
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusReady,
		settledReply)
	r := runOpen(t, p, procsAlive(os.Getpid(), capturedPID), func() time.Time { return clock },
		"--json")
	env := decode(t, r.stdout)
	if r.code != output.ExitOK || !env.Success || len(env.Warnings) != 0 {
		t.Errorf("exit %d, envelope %+v, stderr %q; want 0, success and no warning", r.code,
			env, r.stderr)
	}
	if data, _ := env.Data.(map[string]any); data["settled"] != true {
		t.Errorf("data %+v, want settled true: the Editor answered the settle probe (#282)",
			env.Data)
	}
	checkOpenCalls(t, p, u, true, true, "120", 1)
	checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedPID,
		Mode: modeHeadless, OpenedByUpool: true, ChargeGB: 2.5, ReadyAt: readyAt(clock)})
}

// --gui opens the Editor with -automated and without -batchmode (A33, as amended by #279), and
// records it as gui, charged editor_ram_gb_gui, 6 by default (#287). stdout is the bare envelope
// and the warning is on stderr, as testdata/captures/unity/open-gui-streams.* recorded them
// (A12).
func TestOpenGUI(t *testing.T) {
	p := warmPool(t)
	u := p.installUnity(t, openReply(t, p.Env, "open-gui-streams.json"), statusReady,
		settledReply)
	r := runOpen(t, p, procsAlive(os.Getpid(), capturedGUIPID),
		func() time.Time { return clock }, "--gui")
	want := "opened slot-1's Editor gui, process 25428: ready, charged 6.0 GB\n"
	if r.code != output.ExitOK || r.stdout != want {
		t.Errorf("exit %d, stdout %q, stderr %q; want 0 and %q", r.code, r.stdout, r.stderr,
			want)
	}
	checkOpenCalls(t, p, u, false, true, "120", 1)
	checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedGUIPID,
		Mode: modeGUI, OpenedByUpool: true, ChargeGB: 6, ReadyAt: readyAt(clock)})
}

// writeUserSettings writes doc as the user config, ~/.config/upool/config.toml, under p's home, as
// init_darwin_test.go's writeUserConfig does on macOS alone.
func writeUserSettings(t *testing.T, p harnessPool, doc string) {
	t.Helper()
	path := config.UserPath(p.Home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The acceptance test of #287, the user's settings: a GUI open is charged the user config's
// editor_ram_gb_gui, or its old name editor_ram_gb in a config written before the split, with the
// new name winning where the file has both, and a headless open is charged the user's
// editor_ram_gb_headless, which editor_ram_gb does not set.
func TestOpenChargesTheUsersSettingForItsMode(t *testing.T) {
	for _, tt := range []struct {
		name, user, mode string
		want             float64
	}{
		{"legacy editor_ram_gb, gui", "editor_ram_gb = 3\n", modeGUI, 3},
		{"legacy editor_ram_gb, headless", "editor_ram_gb = 3\n", modeHeadless, 2.5},
		{"editor_ram_gb_gui over editor_ram_gb", "editor_ram_gb = 3\neditor_ram_gb_gui = 4\n",
			modeGUI, 4},
		{"editor_ram_gb_headless", "editor_ram_gb_headless = 1.5\n", modeHeadless, 1.5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := warmPool(t)
			writeUserSettings(t, p, tt.user)
			capture, pid, args := "open-headless.json", capturedPID, []string{}
			if tt.mode == modeGUI {
				capture, pid, args = "open-gui-streams.json", capturedGUIPID, []string{"--gui"}
			}
			p.installUnity(t, openReply(t, p.Env, capture), statusReady, settledReply)
			r := runOpen(t, p, procsAlive(os.Getpid(), pid), func() time.Time { return clock },
				args...)
			want := fmt.Sprintf("opened slot-1's Editor %s, process %d: ready, charged %.1f GB\n",
				tt.mode, pid, tt.want)
			if r.code != output.ExitOK || r.stdout != want {
				t.Errorf("exit %d, stdout %q, stderr %q; want 0 and %q", r.code, r.stdout,
					r.stderr, want)
			}
			checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: pid, Mode: tt.mode,
				OpenedByUpool: true, ChargeGB: tt.want, ReadyAt: readyAt(clock)})
		})
	}
}

// refusedWith is refusal replayed with exit.
func refusedWith(refusal fake.Reply, exit int) fake.Reply {
	refusal.Exit = exit
	return refusal
}

// The acceptance test of #282: a fake Editor that `unity status --until-ready` reports ready, then
// that refuses the settle probe for two polls, then answers it. open prints a bare ready only after
// the refusals stop, one poll interval after each, and its ready step includes the wait. The
// refusal is stillSettling, the stand-in for the refusal no capture records, replayed with several
// exits since its exit is not recorded either, and the recorded main-thread timeout, which open
// takes for the same thing: neither the refusal's text nor its exit may change the result. The
// waits pass on testing/synctest's clock. The Editor's ready_at is when `unity status
// --until-ready` reported it ready, before the settle waits (#281).
func TestOpenReportsReadyOnlyOnceTheRefusalsStop(t *testing.T) {
	for _, tt := range []struct {
		name    string
		refusal fake.Reply
	}{
		{"503, exit 0", refusedWith(stillSettling, 0)},
		{"503, exit 1", refusedWith(stillSettling, 1)},
		{"503, exit 6", refusedWith(stillSettling, 6)},
		{"main-thread timeout", fake.Reply{Capture: "command-eval-main-thread-timeout.json",
			Exit: 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := warmPool(t)
			u := p.installUnity(t, openReply(t, p.Env, "open-gui-streams.json"), statusReady,
				tt.refusal, tt.refusal, settledReply)
			var ready time.Time
			synctest.Test(t, func(t *testing.T) {
				begin := time.Now()
				ready = begin
				r := runOpen(t, p, procsAlive(os.Getpid(), capturedGUIPID), time.Now, "--gui")
				if waited := time.Since(begin); waited != 2*unity.SettlePollInterval {
					t.Errorf("open waited %s, want %s: a poll interval after each refusal",
						waited, 2*unity.SettlePollInterval)
				}
				want := "opened slot-1's Editor gui, process 25428: ready, charged 6.0 GB\n"
				line := timingsPrefix + "open slot-1: admit 0 ms, ready 2000 ms; total 2000 ms"
				if r.code != output.ExitOK || r.stdout != want || r.timings != line {
					t.Errorf("exit %d, stdout %q, timings %q, stderr %q; want 0, %q and %q",
						r.code, r.stdout, r.timings, r.stderr, want, line)
				}
			})
			checkOpenCalls(t, p, u, false, true, "120", 3)
			checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedGUIPID,
				Mode: modeGUI, OpenedByUpool: true, ChargeGB: 6, ReadyAt: readyAt(ready)})
		})
	}
}

// An Editor that still refuses the settle probe as open's timeout runs out is reported ready but
// importing, with settled false under --json, and open succeeds with the Editor in the ledger
// (#282). Each reading of the clock is a whole timeout past the last, so the first refusal comes
// at the deadline and is the last probe.
func TestOpenSaysWhenTheEditorIsStillImporting(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want func(t *testing.T, r result)
	}{
		{[]string{"--gui"}, func(t *testing.T, r result) {
			want := "opened slot-1's Editor gui, process 25428: ready; importing, expect a " +
				"short settle; charged 6.0 GB\n"
			if r.stdout != want {
				t.Errorf("stdout %q, want %q", r.stdout, want)
			}
		}},
		{[]string{"--gui", "--json"}, func(t *testing.T, r result) {
			env := decode(t, r.stdout)
			if data, _ := env.Data.(map[string]any); !env.Success || data["settled"] != false {
				t.Errorf("envelope %+v, want success and settled false", env)
			}
		}},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			p := warmPool(t)
			u := p.installUnity(t, openReply(t, p.Env, "open-gui-streams.json"), statusReady,
				refusedWith(stillSettling, 1))
			var ticks atomic.Int64
			now := func() time.Time {
				return clock.Add(time.Duration(ticks.Add(1)) * unity.ReadyTimeout)
			}
			r := runOpen(t, p, procsAlive(os.Getpid(), capturedGUIPID), now, tt.args...)
			if r.code != output.ExitOK {
				t.Errorf("exit %d, stderr %q; want 0", r.code, r.stderr)
			}
			tt.want(t, r)
			checkOpenCalls(t, p, u, false, true, "120", 1)
			// The clock moves at every reading, so the ready time is whichever reading open took
			// once the Editor was ready; that it took one is what this checks.
			l := ledgerOf(t, p)
			if len(l.Editors) != 1 || l.Editors[0].ReadyAt == nil {
				t.Fatalf("editors = %s, want one with a ready_at", editorsString(l.Editors))
			}
			checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedGUIPID,
				Mode: modeGUI, OpenedByUpool: true, ChargeGB: 6, ReadyAt: l.Editors[0].ReadyAt})
		})
	}
}

// The acceptance test of #279: every mode puts the Editor in automation mode, `unity open <slot>
// --args <string>` with -automated as one of the string's words, and headless, the default, also
// with -batchmode (A33, as amended; A36). The fake replays the captures of `unity open` without
// -automated, open-headless and open-gui-streams, since no capture with it is recorded yet
// (testdata/README.md, the pending open-automated-* rows).
func TestOpenPassesAutomatedInEveryMode(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		capture string
		pid     int
		want    string
	}{
		{"default", nil, "open-headless.json", capturedPID, "-batchmode -automated"},
		{"--headless", []string{"--headless"}, "open-headless.json", capturedPID,
			"-batchmode -automated"},
		{"--gui", []string{"--gui"}, "open-gui-streams.json", capturedGUIPID, "-automated"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := warmPool(t)
			u := p.installUnity(t, openReply(t, p.Env, tt.capture), statusReady, settledReply)
			r := runOpen(t, p, procsAlive(os.Getpid(), tt.pid), func() time.Time { return clock },
				tt.args...)
			if r.code != output.ExitOK {
				t.Fatalf("exit %d, stderr %q; want 0", r.code, r.stderr)
			}
			calls := u.Calls()
			if len(calls) == 0 {
				t.Fatal("unity was not called")
			}
			got := calls[0].Args
			i := slices.Index(got, "--args")
			if got[0] != "open" || i < 0 || i+1 >= len(got) || got[i+1] != tt.want ||
				!slices.Contains(strings.Fields(got[i+1]), "-automated") {
				t.Errorf("unity open's arguments = %q, want --args %q, with -automated", got,
					tt.want)
			}
		})
	}
}

// An Editor whose process is gone while it settles fails open, as one that exits before it is
// ready does, and leaves no ledger entry (#282): here the process is gone at the first check after
// a refused probe. On testing/synctest's clock, WaitReady's own check cannot come first.
func TestOpenFailsWhenTheEditorExitsWhileItSettles(t *testing.T) {
	p := warmPool(t)
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusReady,
		refusedWith(stillSettling, 1))
	procs := procsAlive(os.Getpid())
	procs.checks[capturedPID] = 0 // running, then gone at its first check
	synctest.Test(t, func(t *testing.T) {
		r := runOpen(t, p, procs, time.Now)
		want := "upool: the Editor of " + p.slot("slot-1") + ", process 25147, exited after it " +
			"was ready, before it settled\n"
		if r.code != output.ExitFailure || !strings.HasSuffix(r.stderr, want) {
			t.Errorf("exit %d, stderr %q; want 1 and %q", r.code, r.stderr, want)
		}
	})
	checkOpenCalls(t, p, u, true, true, "120", 1)
	checkEditors(t, p)
}

// The acceptance test of #285: on every `unity open` of a slot, the CLI warns that the slot was
// not found in the Hub project registry, on stderr and in the envelope (docs/contracts.md (d);
// testdata/captures/unity/open-headless.*, open-gui-streams.*). No slot ever is there, since upool
// opens a slot by its path and never registers it with the Hub (docs/design.md, "Why not `unity
// vcs git worktree add --seed`, symlinks, or the Accelerator"), so `upool open` drops the warning:
// it prints none, headless or --gui, under --json or without it.
func TestOpenDropsTheHubRegistryWarningForASlot(t *testing.T) {
	for _, tt := range []struct {
		capture string
		pid     int
		args    []string
	}{
		{"open-headless.json", capturedPID, nil},
		{"open-headless.json", capturedPID, []string{"--json"}},
		{"open-gui-streams.json", capturedGUIPID, []string{"--gui"}},
		{"open-gui-streams.json", capturedGUIPID, []string{"--gui", "--json"}},
	} {
		t.Run(strings.Join(append([]string{tt.capture}, tt.args...), " "), func(t *testing.T) {
			p := warmPool(t)
			p.installUnity(t, openReply(t, p.Env, tt.capture), statusReady, settledReply)
			r := runOpen(t, p, procsAlive(os.Getpid(), tt.pid),
				func() time.Time { return clock }, tt.args...)
			if r.code != output.ExitOK || strings.Contains(r.stderr, "warning") {
				t.Errorf("exit %d, stderr %q; want 0 and no warning", r.code, r.stderr)
			}
			if slices.Contains(tt.args, "--json") {
				if env := decode(t, r.stdout); len(env.Warnings) != 0 {
					t.Errorf("warnings = %q, want none", env.Warnings)
				}
			}
		})
	}
}

// open's help names the default mode and says what each mode is for, which the first benchmark's
// sessions had to find by trial (#279).
func TestOpenHelpNamesTheDefaultModeAndWhatEachIsFor(t *testing.T) {
	p := warmPool(t)
	r := runOpen(t, p, procsAlive(os.Getpid()), func() time.Time { return clock }, "--help")
	for _, want := range []string{
		"usage: upool open [--headless|--gui] [--json]",
		"-headless\n    \topen the Editor in batch mode, with no window, for imports, builds " +
			"and tests (the default)",
		"-gui\n    \topen the Editor with its window, for play mode and captures",
	} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("open --help printed %q, want it to say %q", r.stdout, want)
		}
	}
	if r.code != output.ExitOK {
		t.Errorf("exit %d, want 0", r.code)
	}
}

// A slot with no Library, or with reimport_pending set, is opened as a cold import (A20), with
// the cold-import timeout (A37). Once the Editor is ready the cold import ends: the entry is
// charged editor_ram_gb_headless, and reimport_pending is cleared (A39).
func TestOpenChargesAColdImportUntilReady(t *testing.T) {
	for _, tt := range []struct {
		name    string
		prepare func(t *testing.T, p harnessPool)
	}{
		{"no Library", func(*testing.T, harnessPool) {}},
		{"reimport_pending", func(t *testing.T, p harnessPool) {
			if err := os.MkdirAll(filepath.Join(p.slot("slot-1"), "Library"), 0o755); err != nil {
				t.Fatal(err)
			}
			p.update(t, func(pl *pool.Pool) { pl.Slots[0].ReimportPending = true })
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := newHarnessPool(t)
			tt.prepare(t, p)
			u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusReady,
				settledReply)
			r := runOpen(t, p, procsAlive(os.Getpid(), capturedPID),
				func() time.Time { return clock }, "--json")
			env := decode(t, r.stdout)
			data, _ := env.Data.(map[string]any)
			if r.code != output.ExitOK || data["cold_import"] != true || data["charge_gb"] != 2.5 {
				t.Errorf("exit %d, data %+v, stderr %q; want 0, cold_import true and a "+
					"charge of 2.5", r.code, env.Data, r.stderr)
			}
			checkOpenCalls(t, p, u, true, true, "300", 1)
			checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedPID,
				Mode: modeHeadless, OpenedByUpool: true, ChargeGB: 2.5, ReadyAt: readyAt(clock)})
			if s := p.loadPool(t).Slots[0]; s.ReimportPending {
				t.Error("reimport_pending is still set")
			}
		})
	}
}

// The acceptance test of #89, an Editor that exits during the wait: the status call is still
// waiting, held by the fake, when the Editor's process is gone at the third check, so open ends
// the call and fails long before the timeout, with no ledger entry left.
func TestOpenFailsWhenTheEditorExits(t *testing.T) {
	p := warmPool(t)
	held := statusNoInstances
	held.Hold = time.Hour
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), held)
	procs := procsAlive(os.Getpid())
	procs.checks[capturedPID] = 2 // running for two checks, a second apart, then gone
	begin := time.Now()
	r := runOpen(t, p, procs, func() time.Time { return clock })
	want := "upool: the Editor of " + p.slot("slot-1") + ", process 25147, exited before it " +
		"was ready\n"
	if r.code != output.ExitFailure || !strings.HasSuffix(r.stderr, want) {
		t.Errorf("exit %d, stderr %q; want 1 and %q", r.code, r.stderr, want)
	}
	if took := time.Since(begin); took > 30*time.Second {
		t.Errorf("open took %s, want it to fail well before the 120 s timeout", took)
	}
	checkOpenCalls(t, p, u, true, true, "120", 0)
	checkEditors(t, p)
}

// An Editor that is not ready when `unity status --until-ready` gives up fails as the status call
// does, exiting 6 with STATUS_NO_INSTANCES (A3), and leaves no ledger entry.
func TestOpenFailsWhenTheEditorIsNotReadyInTime(t *testing.T) {
	p := warmPool(t)
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusNoInstances)
	r := runOpen(t, p, procsAlive(os.Getpid(), capturedPID), func() time.Time { return clock },
		"--json")
	env := decode(t, r.stdout)
	if r.code != output.ExitNoTarget || len(env.Errors) != 1 ||
		env.Errors[0].Code != "STATUS_NO_INSTANCES" ||
		!strings.HasPrefix(env.Errors[0].Message, "the Editor of "+p.slot("slot-1")+
			" was not ready after 2m0s: ") {
		t.Errorf("exit %d, envelope %+v; want 6 and STATUS_NO_INSTANCES", r.code, env)
	}
	checkOpenCalls(t, p, u, true, true, "120", 0)
	checkEditors(t, p)
}

// A `unity open` that fails leaves no ledger entry and waits for nothing.
func TestOpenFailsWhenTheLaunchFails(t *testing.T) {
	p := warmPool(t)
	u := p.installUnity(t, fake.Reply{Capture: "version.raw.txt", Exit: 1})
	r := runOpen(t, p, procsAlive(os.Getpid()), func() time.Time { return clock })
	if r.code != output.ExitFailure ||
		!strings.Contains(r.stderr, "with a reply that is not JSON") {
		t.Errorf("exit %d, stderr %q; want 1 and the failed launch", r.code, r.stderr)
	}
	checkOpenCalls(t, p, u, true, false, "", 0)
	checkEditors(t, p)
}

// The acceptance test of #89, a refused admission, with #287's charges: at the harness's budget of
// 16 GB, two GUI Editors at 6 GB leave no room for a third, and four headless Editors at 2.5 GB
// are the max_editors it derives, floor((16 − 2 − 2) / 2.5) = 4. Either way open fails at once
// naming the limit and the charge the Editor would have had, makes no unity call (the fake
// answers none), and leaves the ledger as it was (A38).
func TestOpenRefusedByTheBudgetCallsNoUnity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		mode   string
		charge float64
		open   []string
		args   []string
		want   string
	}{
		{"editor_ram_budget_gb", modeGUI, 6, []string{"slot-2", "slot-3"}, []string{"--gui"},
			"editor_ram_budget_gb refuses another Editor, a gui one charged 6.0 GB: the Editors " +
				"would be charged 20.0 GB, over its 16.0 GB"},
		{"max_editors", modeHeadless, 2.5, []string{"slot-2", "slot-3", "slot-4", "slot-5"}, nil,
			"max_editors refuses another Editor, a headless one charged 2.5 GB: 4 Editors are " +
				"open, and it allows 4"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := warmPool(t)
			u := p.installUnity(t)
			var open []ledger.Editor
			pids := []int{os.Getpid()}
			for i, n := range tt.open {
				open = append(open, ledger.Editor{Project: p.Path(".claude/worktrees/" + n),
					PID: 1001 + i, Mode: tt.mode, OpenedByUpool: true, ChargeGB: tt.charge})
				pids = append(pids, 1001+i)
			}
			writeLedger(t, p, open...)
			r := runOpen(t, p, procsAlive(pids...), func() time.Time { return clock }, tt.args...)
			want := "upool: opening the Editor of " + p.slot("slot-1") + ": " + tt.want + "\n"
			if r.code != output.ExitFailure || r.stderr != want {
				t.Errorf("exit %d, stderr %q; want 1 and %q", r.code, r.stderr, want)
			}
			if calls := u.Calls(); len(calls) != 0 {
				t.Errorf("unity calls = %+v, want none", calls)
			}
			checkEditors(t, p, open...)
		})
	}
}

// The manual gate's check of #287 (docs/manual-gates/M7.md, check 10) against the fake: with
// editor_ram_budget_gb 10 and the default charges, a GUI Editor at 6 GB leaves no room for a
// second, 2 + 6 + 6 = 14 GB, which the budget refuses naming itself and the charge; with
// editor_ram_gb_gui 2.5, and the first Editor opened again under it, the second is admitted,
// 2 + 2.5 + 2.5 = 7 GB.
func TestOpenRefusesASecondGUIEditorAtABudgetOf10(t *testing.T) {
	p := warmPool(t)
	p.Setenv(config.EnvName("editor_ram_budget_gb"), "10")
	refused := p.installUnity(t)
	first := ledger.Editor{Project: p.slot("slot-2"), PID: 1001, Mode: modeGUI,
		OpenedByUpool: true, ChargeGB: 6}
	writeLedger(t, p, first)
	procs := procsAlive(os.Getpid(), 1001, capturedGUIPID)
	r := runOpen(t, p, procs, func() time.Time { return clock }, "--gui")
	want := "upool: opening the Editor of " + p.slot("slot-1") + ": editor_ram_budget_gb " +
		"refuses another Editor, a gui one charged 6.0 GB: the Editors would be charged 14.0 GB, " +
		"over its 10.0 GB\n"
	if r.code != output.ExitFailure || r.stderr != want || len(refused.Calls()) != 0 {
		t.Errorf("exit %d, stderr %q, unity calls %+v; want 1, %q and none", r.code, r.stderr,
			refused.Calls(), want)
	}

	p.Setenv(config.EnvName("editor_ram_gb_gui"), "2.5")
	first.ChargeGB = 2.5
	writeLedger(t, p, first)
	p.installUnity(t, openReply(t, p.Env, "open-gui-streams.json"), statusReady, settledReply)
	r = runOpen(t, p, procs, func() time.Time { return clock }, "--gui")
	if r.code != output.ExitOK {
		t.Errorf("with editor_ram_gb_gui 2.5: exit %d, stderr %q; want 0", r.code, r.stderr)
	}
	checkEditors(t, p, first, ledger.Editor{Project: p.slot("slot-1"), PID: capturedGUIPID,
		Mode: modeGUI, OpenedByUpool: true, ChargeGB: 2.5, ReadyAt: readyAt(clock)})
}

// A refusal by max_cold_imports waits for the running cold import, saying so once on stderr, and
// fails after the cold-import timeout, naming the limit and the charge the open would have had,
// with no unity call (A38; #287). The wait passes on testing/synctest's clock.
func TestOpenWaitsForTheRunningColdImport(t *testing.T) {
	p := newHarnessPool(t) // slot-1 has no Library, so this open is a cold import
	p.installUnity(t)
	importing := ledger.Editor{Project: p.slot("slot-2"), PID: 1001, Mode: modeHeadless,
		OpenedByUpool: true, ColdImport: true, ChargeGB: 4.5}
	writeLedger(t, p, importing)
	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		r := runOpen(t, p, procsAlive(os.Getpid(), 1001), time.Now)
		if waited := time.Since(begin); waited != unity.ColdReadyTimeout {
			t.Errorf("open waited %s, want %s", waited, unity.ColdReadyTimeout)
		}
		refusal := "max_cold_imports refuses another Editor, a headless one charged 4.5 GB as a " +
			"cold import: 1 cold imports are running, and it allows 1 at once\n"
		waiting := "upool: waiting to open the Editor of " + p.slot("slot-1") + ": " + refusal
		failed := "upool: opening the Editor of " + p.slot("slot-1") + ": still refused after " +
			"5m0s: " + refusal
		if r.code != output.ExitFailure || r.stderr != waiting+failed {
			t.Errorf("exit %d, stderr %q; want 1 and\n%s%s", r.code, r.stderr, waiting, failed)
		}
	})
	checkEditors(t, p, importing)
}

// A cold-import open admitted once the running cold import has ended goes ahead: here the
// importing Editor's process is gone at the third admission, two seconds in, so the ledger drops
// it.
func TestOpenGoesAheadWhenTheColdImportEnds(t *testing.T) {
	p := newHarnessPool(t)
	u := p.installUnity(t, openReply(t, p.Env, "open-headless.json"), statusReady,
		settledReply)
	writeLedger(t, p, ledger.Editor{Project: p.slot("slot-2"), PID: 1001, Mode: modeHeadless,
		OpenedByUpool: true, ColdImport: true, ChargeGB: 4.5})
	procs := &dyingStart{editorProcs: procsAlive(os.Getpid(), capturedPID), pid: 1001, starts: 2}
	var ready time.Time
	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		r := runOpen(t, p, procs, time.Now)
		if r.code != output.ExitOK {
			t.Errorf("exit %d, stderr %q; want 0", r.code, r.stderr)
		}
		if waited := time.Since(begin); waited != 2*retryInterval {
			t.Errorf("open waited %s, want %s", waited, 2*retryInterval)
		}
		ready = begin.Add(2 * retryInterval)
	})
	checkOpenCalls(t, p, u, true, true, "300", 1)
	checkEditors(t, p, ledger.Editor{Project: p.slot("slot-1"), PID: capturedPID,
		Mode: modeHeadless, OpenedByUpool: true, ChargeGB: 2.5, ReadyAt: readyAt(ready)})
}

// dyingStart is an editorProcs in which pid has a process for its first starts Start calls only,
// as a cold-importing Editor that exits while another open waits for it.
type dyingStart struct {
	*editorProcs
	pid, starts int
}

func (d *dyingStart) Start(pid int) (time.Time, error) {
	if pid == d.pid {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.starts == 0 {
			return time.Time{}, proc.ErrNoProcess
		}
		d.starts--
		return time.Unix(1, 0), nil
	}
	return d.editorProcs.Start(pid)
}

// writeLedger writes editors as the ledger under p's home.
func writeLedger(t *testing.T, p harnessPool, editors ...ledger.Editor) {
	t.Helper()
	if err := ledger.Update(t.Context(), p.Home, func(l *ledger.Ledger) error {
		l.Editors = editors
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// open works only inside a slot, and takes at most one mode.
func TestOpenRefusesWhatItCannotOpen(t *testing.T) {
	p := warmPool(t)
	p.installUnity(t)
	r := runIn(t, p.Env, p.Repo, "open", "--json")
	env := decode(t, r.stdout)
	if r.code != output.ExitFailure || len(env.Errors) != 1 ||
		env.Errors[0].Code != string(output.CodeNotInSlot) {
		t.Errorf("open in the main checkout: exit %d, envelope %+v; want 1 and NOT_IN_SLOT",
			r.code, env)
	}
	r = runOpen(t, p, procsAlive(os.Getpid()), func() time.Time { return clock }, "--gui",
		"--headless")
	if r.code != output.ExitFailure || !strings.Contains(r.stderr, "at most one of --headless "+
		"and --gui") {
		t.Errorf("open --gui --headless: exit %d, stderr %q; want it refused", r.code, r.stderr)
	}
	checkEditors(t, p)
}
