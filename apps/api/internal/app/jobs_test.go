package app

import (
	"testing"

	"kun-galgame-api/internal/infrastructure/schedule"
)

func TestEveryRecurringJobIsScheduled(t *testing.T) {
	names := map[string]bool{}
	for _, job := range recurringJobs(jobDeps{}) {
		if err := job.Valid(); err != nil {
			t.Errorf("%s: %q never fires: %v", job.Name, job.Spec, err)
		}
		if job.Run == nil || names[job.Name] {
			t.Errorf("%s has no work, or its name is taken", job.Name)
		}
		names[job.Name] = true
	}
	if (schedule.Job{Spec: "61 * * * *"}).Valid() == nil {
		t.Error("a minute that does not exist passed as a schedule")
	}
}
