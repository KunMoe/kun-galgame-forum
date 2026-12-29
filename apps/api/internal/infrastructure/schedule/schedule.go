// Package schedule runs the recurring jobs on site time.
package schedule

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync/atomic"

	"kun-galgame-api/internal/infrastructure/sitetime"

	"github.com/robfig/cron/v3"
)

type Job struct {
	Name string
	Spec string
	Run  func(context.Context)
}

// Valid reports a spec that would never fire. A job that never registers looks
// exactly like one that registers and does nothing.
func (j Job) Valid() error {
	_, err := cron.ParseStandard(j.Spec)
	return err
}

// Start runs the jobs until stop is called. stop waits for the running ones
// until its context ends, and cancels them then.
func Start(jobs []Job) (stop func(context.Context)) {
	ctx, cancel := context.WithCancel(context.Background())
	c := cron.New(cron.WithLocation(sitetime.Location()))
	for _, job := range jobs {
		if _, err := c.AddFunc(job.Spec, once(ctx, job)); err != nil {
			slog.Error("定时任务注册失败, 该任务不会运行", "task", job.Name, "spec", job.Spec, "error", err)
		}
	}
	c.Start()
	slog.Info("定时任务已启动", "jobs", len(jobs))
	return func(grace context.Context) {
		idle := c.Stop()
		select {
		case <-idle.Done():
		case <-grace.Done():
			cancel()
			<-idle.Done()
		}
		cancel()
		slog.Info("定时任务已停止")
	}
}

// once skips a beat while the last run is still going, and keeps a panic from
// taking the server with it.
func once(ctx context.Context, job Job) func() {
	var running atomic.Bool
	return func() {
		if !running.CompareAndSwap(false, true) {
			slog.Info("上一轮仍在进行, 跳过本轮", "task", job.Name)
			return
		}
		defer running.Store(false)
		defer func() {
			if r := recover(); r != nil {
				slog.Error("定时任务崩溃", "task", job.Name, "panic", r, "stack", string(debug.Stack()))
			}
		}()
		job.Run(ctx)
	}
}
