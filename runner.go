package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

const doneMarker = "I AM NOT DONE"

type runResult int

const (
	resultDone runResult = iota
	resultBlockedFail
	resultBlockedPending
)

func exerciseDir(ex Exercise) string {
	return filepath.Join("exercises", ex.Dir)
}

func studentFile(ex Exercise) string {
	return filepath.Join(exerciseDir(ex), ex.File)
}

// isPending reports whether the exercise's student file still contains
// the "I AM NOT DONE" marker.
func isPending(ex Exercise) (bool, error) {
	data, err := os.ReadFile(studentFile(ex))
	if err != nil {
		return false, err
	}
	return strings.Contains(string(data), doneMarker), nil
}

// runTest runs `go test` for a single exercise's package and returns
// whether it passed along with its combined output.
func runTest(ex Exercise) (bool, string) {
	pkg := "./" + filepath.ToSlash(exerciseDir(ex))
	cmd := exec.Command("go", "test", pkg)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func printProgress(completed, total int) {
	fmt.Printf("\n%sProgress: %d/%d exercises complete%s\n", colorCyan, completed, total, colorReset)
}

// runAll walks the exercises in order, stopping at the first one that
// fails its tests or still carries the "I AM NOT DONE" marker.
func runAll() runResult {
	for i, ex := range exercises {
		ok, out := runTest(ex)
		if !ok {
			fmt.Printf("\n%s%s✗ %s%s\n\n", colorBold, colorRed, ex.Name, colorReset)
			fmt.Println(strings.TrimRight(out, "\n"))
			fmt.Printf("\n%sThis exercise's tests aren't passing yet.%s\n", colorYellow, colorReset)
			fmt.Printf("Edit %s and try again.\n", studentFile(ex))
			fmt.Printf("Need a nudge? Run: go run . hint %s\n", ex.Name)
			fmt.Printf("Stuck? Run:       go run . solution %s\n", ex.Name)
			printProgress(i, len(exercises))
			return resultBlockedFail
		}

		pending, err := isPending(ex)
		if err != nil {
			fmt.Printf("%serror reading %s: %v%s\n", colorRed, studentFile(ex), err, colorReset)
			return resultBlockedFail
		}
		if pending {
			fmt.Printf("\n%s%s✓ tests pass, but you're not done yet%s\n\n", colorBold, colorYellow, colorReset)
			fmt.Printf("Exercise %q compiles and its tests pass.\n", ex.Name)
			fmt.Printf("Open %s and delete the \"// %s\" comment at the\ntop of the file to mark it complete and move on to the next exercise.\n", studentFile(ex), doneMarker)
			printProgress(i, len(exercises))
			return resultBlockedPending
		}

		fmt.Printf("%s✓ %s%s\n", colorGreen, ex.Name, colorReset)
	}

	fmt.Printf("\n%s%sAll %d exercises complete! Nice work.%s\n", colorBold, colorGreen, len(exercises), colorReset)
	return resultDone
}

func list() {
	fmt.Println("Exercises:")
	for _, ex := range exercises {
		status := colorGreen + "done   " + colorReset
		ok, _ := runTest(ex)
		pending, err := isPending(ex)
		if err != nil {
			status = colorRed + "missing" + colorReset
		} else if !ok {
			status = colorRed + "failing" + colorReset
		} else if pending {
			status = colorYellow + "pending" + colorReset
		}
		fmt.Printf("  [%s] %-14s %s\n", status, ex.Name, exerciseDir(ex))
	}
}

func findExercise(name string) (Exercise, bool) {
	for _, ex := range exercises {
		if ex.Name == name {
			return ex, true
		}
	}
	return Exercise{}, false
}

func hint(name string) {
	ex, ok := findExercise(name)
	if !ok {
		fmt.Printf("%sunknown exercise %q%s\n", colorRed, name, colorReset)
		os.Exit(1)
	}
	fmt.Printf("%sHint for %s:%s\n%s\n", colorCyan, ex.Name, colorReset, ex.Hint)
}

func solution(name string) {
	ex, ok := findExercise(name)
	if !ok {
		fmt.Printf("%sunknown exercise %q%s\n", colorRed, name, colorReset)
		os.Exit(1)
	}
	fmt.Printf("%sReference solution for %s:%s\n\n%s\n", colorCyan, ex.Name, colorReset, ex.Solution)
}

// watch re-runs the exercise list, clearing the screen between attempts,
// and pauses until a file under exercises/ changes before trying again.
// It exits once every exercise is complete.
func watch() {
	for {
		fmt.Print("\033[H\033[2J") // clear screen
		if runAll() == resultDone {
			return
		}
		fmt.Printf("\n%sWatching for changes under exercises/ ... (Ctrl-C to stop)%s\n", colorCyan, colorReset)
		waitForChange()
	}
}

func snapshotMtimes() map[string]time.Time {
	snap := make(map[string]time.Time)
	filepath.Walk("exercises", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		snap[path] = info.ModTime()
		return nil
	})
	return snap
}

func waitForChange() {
	before := snapshotMtimes()
	for {
		time.Sleep(500 * time.Millisecond)
		after := snapshotMtimes()
		if len(after) != len(before) {
			return
		}
		for path, mtime := range after {
			if b, ok := before[path]; !ok || !mtime.Equal(b) {
				return
			}
		}
	}
}
