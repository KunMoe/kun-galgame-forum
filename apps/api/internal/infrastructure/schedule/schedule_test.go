package schedule

import (
	"context"
	"testing"
	"time"
)

func TestOnceSkipsABeatWhileTheLastRunIsGoing(t *testing.T) {
	started, release := make(chan struct{}, 2), make(chan struct{})
	run := once(t.Context(), Job{Name: "slow", Run: func(context.Context) {
		started <- struct{}{}
		<-release
	}})
	done := make(chan struct{})
	go func() { run(); close(done) }()
	<-started
	run()
	if len(started) != 0 {
		t.Error("a second run started beside the first")
	}
	close(release)
	<-done
	run()
	if len(started) != 1 {
		t.Error("the job did not run again after the slow run ended")
	}
}

func TestOnceSurvivesAPanic(t *testing.T) {
	runs := 0
	run := once(t.Context(), Job{Name: "broken", Run: func(context.Context) {
		runs++
		panic("boom")
	}})
	run()
	run()
	if runs != 2 {
		t.Errorf("ran %d times, want 2: a panic must not end the process or the schedule", runs)
	}
}

func TestStopEndsAJobThatOutlivesTheGracePeriod(t *testing.T) {
	entered, ended := make(chan struct{}), make(chan struct{})
	stop := Start([]Job{{Name: "endless", Spec: "@every 10ms", Run: func(ctx context.Context) {
		select {
		case <-entered:
		default:
			close(entered)
			<-ctx.Done()
			close(ended)
		}
	}}})
	<-entered
	grace, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	stop(grace)
	select {
	case <-ended:
	default:
		t.Error("stop returned while the job was still running")
	}
}
