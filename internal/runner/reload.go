package runner

import (
	"fmt"
	"os"
	"time"

	"github.com/mytec33/gosched/internal/logging"
	"github.com/mytec33/gosched/internal/schedule"
)

func watchReloadFile(filepath string, manifest string, reloadChan chan<- schedule.Schedule, duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for range ticker.C {
		_, err := os.Stat(filepath)
		if err == nil {
			logging.StdOut.Info("reload", "reload", "reload config", "manifest file", manifest)

			err := os.Remove(filepath)
			if err != nil {
				logging.StdOut.Error("reload", "reason", "unable to delete reload file", "error", err)
			}

			sched, errs := schedule.New(manifest)
			if len(errs) > 0 {
				logging.StdOut.Error("reload", "reason", "reload config - ignoring reload attempt", "error", errs)
				continue
			}

			logging.StdOut.Info("reload", "reason", "schedule loaded")
			schedule.DisplayScheduleStats(sched)

			reloadChan <- sched
			fmt.Println("sent channel message")
		}
	}
}
