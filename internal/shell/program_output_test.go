package shell

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/check"
)

// runProgramText runs main's body as a program, as /run does, and returns
// what /run would show.
func runProgramText(t *testing.T, src string, race bool, timeout time.Duration) string {
	t.Helper()
	var b strings.Builder
	err := check.RunProgram(context.Background(), check.Files{"main.go": []byte("package main\n\n" + src)}, race, timeout, &b)
	return programText(b.String(), err)
}

func TestProgramTextDeadlock(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "import \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"start\")\n\tc := make(chan int)\n\tc <- 1\n}\n", false, 10*time.Second)
	has(t, got, "start\n✗ deadlock: all goroutines are asleep\n\n  Goroutines still blocked\n    goroutine 1 · chan send\n      main.go:8  main.main")
	lacks(t, got, "fatal error", "exit status", "/tmp/", "+0x", "0x")
}

func TestProgramTextStillRunningShowsWhereGoroutinesWere(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "func main() {\n\tc := make(chan int)\n\tgo func() { <-c }()\n\tselect {}\n}\n", true, 2*time.Second)
	has(t, got, "✗ still running after 2s: blocked, or too slow\n\n  Goroutines still blocked\n", "· chan receive\n      main.go:5", "· select (no cases)\n      main.go:6")
	lacks(t, got, "SIGQUIT", "PC=", "rax", "rip", "fp=", "+0x", "/tmp/", "GC sweep wait", "exit status")
}

func TestProgramTextPanic(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "func main() {\n\tvar m map[string]int\n\tm[\"a\"] = 1\n}\n", false, 10*time.Second)
	has(t, got, "✗ panic: assignment to entry in nil map\n\n  Panic\n", "main.go:5  main.main")
	if strings.Count(got, "assignment to entry in nil map") != 1 {
		t.Errorf("the panic is repeated:\n%s", got)
	}
	lacks(t, got, "exit status", "/tmp/", "+0x")
}

func TestProgramTextRace(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "import \"sync\"\n\nfunc main() {\n\tn := 0\n\tvar wg sync.WaitGroup\n\tfor range 2 {\n\t\twg.Go(func() { n++ })\n\t}\n\twg.Wait()\n}\n", true, 10*time.Second)
	has(t, got, "✗ 1 data race\n\n  Data race\n    Read by goroutine ", "main.go:9  main.main.func1")
	lacks(t, got, "exit status", "/tmp/", "Found 1 data race")
}

func TestProgramTextRanToTheEnd(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "import \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"one\")\n\tfmt.Println()\n\tfmt.Println(\"two\")\n}\n", false, 10*time.Second)
	if got != "one\n\ntwo\n✓ ran to the end" {
		t.Errorf("got %q", got)
	}
}

func TestProgramTextBuildFailed(t *testing.T) {
	t.Parallel()
	got := runProgramText(t, "func main() {\n\tx := 1\n}\n", false, 10*time.Second)
	has(t, got, "✗ build failed\n", "main.go:4", "declared and not used")
	lacks(t, got, "/tmp/", "exit status")
}

// A timed-out check's dump leaves out the goroutine in conq's own TestMain.
func TestCheckTextDropsTheLeakHarness(t *testing.T) {
	out := "panic: test timed out after 5s\n\trunning tests:\n\t\tTestD (5s)\n\n" +
		"goroutine 1 [chan receive]:\ntesting.(*T).Run(0xc000003)\n\t$GOROOT/src/testing/testing.go:2000 +0x1\nexercise.TestMain(0xc0000)\n\t$TMP/" + check.LeakFile + ":10 +0x2a\nmain.main()\n\t_testmain.go:47 +0x9b\n\n" +
		"goroutine 7 [chan send]:\nexercise.TestD(0xc000)\n\t$TMP/p_test.go:3 +0x2f\n"
	got := checkText(failed(out), shownLines, "", nil)
	has(t, got, "goroutine 7 · chan send\n      p_test.go:3  TestD")
	lacks(t, got, "goroutine 1 ", check.LeakFile, "TestMain")
}
