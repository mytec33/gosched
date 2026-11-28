package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mytec33/gosched/internal/helpers"
)

func TestIntegrationReloadKeepsOldScheduleUntilValidReplacement(t *testing.T) {
	if os.Getenv("GOSCHED_INTEGRATION") != "1" {
		t.Skip("set GOSCHED_INTEGRATION=1 to run the reload scenario")
	}

	scheduler := helpers.BuildBinary(t, "gosched", "cmd/gosched")
	testprog := helpers.BuildBinary(t, "testprog", "cmd/testprog")
	const config = `[{
		"name": "Reload workflow",
		"enabled": true,
		"trigger": {"beginAt": "00:00", "every": "1m"},
		"onFailure": %q,
		"steps": [{"name": "testprog", "program": %q, "args": ["--role", %q]}]
	}]`

	manifest := writeRunOnceManifest(t, fmt.Sprintf(config, "abort", testprog, "original"))
	scheduleFile := filepath.Join(filepath.Dir(manifest), "schedule.json")
	reloadFile := filepath.Join(filepath.Dir(scheduler), "reload.txt")
	requestReload := func(mode, role string) {
		t.Helper()
		if err := os.WriteFile(scheduleFile, fmt.Appendf(nil, config, mode, testprog, role), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(reloadFile, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	logFile, err := os.Create(filepath.Join(t.TempDir(), "scheduler.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closeErr := logFile.Close()
		if closeErr != nil {
			t.Fatalf("log file close error: %s", closeErr)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, scheduler, "-manifest", manifest)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var runErr error
	go func() {
		runErr = cmd.Wait()
		close(done)
	}()
	defer func() {
		cancel()
		<-done
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	var offset int
	waitFor := func(want string) {
		t.Helper()
		for {
			out, err := os.ReadFile(logFile.Name())
			if err != nil {
				t.Fatal(err)
			}
			if i := strings.Index(string(out[offset:]), want); i >= 0 {
				offset += i + len(want)
				return
			}
			select {
			case <-done:
				t.Fatalf("scheduler stopped before %q: %v\n%s", want, runErr, out)
			case <-ctx.Done():
				t.Fatalf("timed out waiting for %q\n%s", want, out)
			case <-ticker.C:
			}
		}
	}

	// Match child output rather than the scheduler's log of the step arguments.
	waitFor("DONE  | role=original |")
	requestReload("retry", "invalid")
	waitFor("retry config required when onFailure is set to retry")
	waitFor("DONE  | role=original |")

	requestReload("abort", "replacement")
	waitFor("DONE  | role=replacement |")

	out, err := os.ReadFile(logFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "role=invalid |") {
		t.Fatalf("invalid replacement ran\n%s", out)
	}
}
