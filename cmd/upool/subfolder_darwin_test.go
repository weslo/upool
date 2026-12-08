//go:build darwin

package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/weslo/upool/internal/output"
	"github.com/weslo/upool/internal/pool"
	"github.com/weslo/upool/internal/testenv"
	"github.com/weslo/upool/internal/unity/fake"
)

// The tests of an init that pools a Unity project in a subfolder of its repository, Game, as
// .upool's project names it, and so clones with `cp -cR`: macOS only, as the clone recipe is
// (A51; #302). The refusals are in init_test.go.

// The acceptance test of #302 for init: init registers the pool rather than refusing it, says
// where the project is, records the folder in state.json, and clones slot-1 with the project's
// warm Library in slot-1/Game. Unity's exclusions apply in the project alone, so Game/Temp stays
// behind while the repository's own Builds/ at the root is copied, and the slot is clean.
func TestInitPoolsAProjectInASubfolder(t *testing.T) {
	e := newInitEnv(t, testenv.InSubfolder())
	e.WriteFile("Game/Temp/scratch.txt", "Unity's\n")
	upool := readFile(t, e, ".upool")
	r := mustInit(t, e)

	want := "added .claude/worktrees/ to .gitignore\n" +
		"base is main, the current branch: origin has no default branch\n" +
		"the Unity project is " + e.Path("Game") + ", from .upool\n" +
		"kept the existing .upool\n" +
		"cloned slot-1 into " + slotPath(e) + "\n" +
		"registered " + e.Repo + " as pool " + repoKey(t, e) + "\n" +
		"the hooks run " + pathUpool(e) + "\n" +
		"updated " + e.Path(projectSettings) + "\n"
	if r.stdout != want || r.stderr != settleLine(e.Path("Game")) {
		t.Errorf("stdout =\n%s\nstderr %q; want\n%s\nand only the settle's line on stderr",
			r.stdout, r.stderr, want)
	}
	if got := readFile(t, e, ".upool"); got != upool {
		t.Errorf(".upool = %q, want it as it was, %q: init writes only a new one", got, upool)
	}
	checkPool(t, e, "main")
	p, err := pool.Load(e.Home, repoKey(t, e))
	if err != nil {
		t.Fatal(err)
	}
	if p.Project != testenv.Subfolder {
		t.Errorf("state.json project = %q, want %q", p.Project, testenv.Subfolder)
	}

	slot := slotPath(e)
	for _, name := range []string{"Game/Library/ScriptAssemblies/Assembly-CSharp.dll",
		"Game/Library/ArtifactDB", "Game/ProjectSettings/ProjectVersion.txt", testenv.RootBuilds,
		"CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(slot, filepath.FromSlash(name))); err != nil {
			t.Errorf("slot-1/%s: %v, want it copied", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(slot, "Game", "Temp")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("slot-1/Game/Temp: stat error = %v, want it left behind", err)
	}
	if _, err := os.Stat(filepath.Join(slot, "Library")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("slot-1/Library: stat error = %v, want none at the slot's root", err)
	}
}

// init --json reports the project's folder, and leaves the key out for a project at the root,
// as TestInitJSONGivesTheEnvelope checks (#302).
func TestInitJSONReportsTheProjectInASubfolder(t *testing.T) {
	e := newInitEnv(t, testenv.InSubfolder())
	r := mustInit(t, e, "--json")
	env := decode(t, r.stdout)
	data, _ := env.Data.(map[string]any)
	if !env.Success || data["project"] != testenv.Subfolder ||
		data["repo_file_written"] != false {
		t.Errorf("envelope = %+v, want success, project %q and no .upool written", env,
			testenv.Subfolder)
	}
}

// init --slots 2 seeds slot-2 from slot-1, which it judges by slot-1/Game: its Library is current
// there, and slot-2 gets it in its own Game (A19; #302).
func TestInitSlotsSeedsFromTheProjectInASubfolder(t *testing.T) {
	e := newInitEnv(t, testenv.InSubfolder())
	r := mustInit(t, e, "--slots", "2", "--json")
	data, _ := json.Marshal(decode(t, r.stdout).Data) // it was decoded from JSON, so it encodes
	var got initReport
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	slot2 := e.Path(".claude/worktrees/slot-2")
	if len(got.Slots) != 2 || got.Slots[1].Seed != slotPath(e) {
		t.Errorf("slots = %+v, want slot-2 seeded from slot-1", got.Slots)
	}
	if _, err := os.Stat(filepath.Join(slot2, "Game", "Library", "ScriptAssemblies")); err != nil {
		t.Errorf("slot-2 has no warm Library in Game: %v", err)
	}
	if status := gitIn(t, e, slot2, "status", "--porcelain"); status != "" {
		t.Errorf("slot-2 status = %q, want clean", status)
	}
}

// The acceptance test of #302 for the staleness check: a stale Library in Game is refreshed by an
// Editor opened on Game, and the clone compares slot-1's cache key in slot-1/Game ((g) steps 1
// and 7).
func TestInitRefreshesAStaleLibraryInASubfolder(t *testing.T) {
	e := newInitEnv(t, testenv.StaleLibrary(), testenv.InSubfolder())
	u := fake.Install(t, openReply(t, e, "open-headless.json"), statusReady, closeHeadlessReply,
		fake.Reply{Capture: "cache-key.json"}, fake.Reply{Capture: "cache-key.json"})
	e.Setenv("PATH", u.Dir()+string(os.PathListSeparator)+e.Getenv("PATH"))
	built := testenv.StaleTime.Add(time.Hour)
	procs := newRewarmProcs(1, func() {
		e.SetMtime("Game/Library/ScriptAssemblies/Assembly-CSharp.dll", built)
		e.SetMtime("Game/Library/ScriptAssemblies", built)
	})
	r := runProcs(t, e, e.Repo, procs, func() time.Time { return clock }, "init")
	if r.code != output.ExitOK {
		t.Fatalf("exit %d, stdout %q, stderr %q; want 0", r.code, r.stdout, r.stderr)
	}
	game := e.Path("Game")
	if want := "upool: the Library in " + game + " is stale; refreshing it with a headless " +
		"Editor first\n"; !strings.Contains(r.stderr, want) {
		t.Errorf("stderr = %q, want it to contain %q", r.stderr, want)
	}
	slotGame := filepath.Join(slotPath(e), "Game")
	want := []fake.Call{
		{Args: []string{"open", game, "--args", "-batchmode -automated", "--format", "json"},
			ProjectPath: game, Dir: game},
		{Args: []string{"status", "--until-ready", "--timeout", "120", "--format", "json"},
			ProjectPath: game, Dir: game},
		{Args: []string{"close", game, "--format", "json"}, ProjectPath: game, Dir: game},
	}
	calls := u.Calls()
	if len(calls) != 5 || !slices.EqualFunc(calls[:3], want, sameCall) {
		t.Errorf("unity calls = %+v, want open, status and close of %s, then two cache keys",
			calls, game)
	}
	for _, c := range calls[min(3, len(calls)):] {
		if c.ProjectPath != slotGame {
			t.Errorf("unity %v with UNITY_PROJECT_PATH %q, want slot-1's Game, %s", c.Args,
				c.ProjectPath, slotGame)
		}
	}
}

// sameCall reports whether a and b are the same call to unity, by its arguments, the
// UNITY_PROJECT_PATH it had and the directory it ran in.
func sameCall(a, b fake.Call) bool {
	return slices.Equal(a.Args, b.Args) && a.ProjectPath == b.ProjectPath && a.Dir == b.Dir
}
