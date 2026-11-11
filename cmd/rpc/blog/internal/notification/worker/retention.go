package worker

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/job"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/notification"
)

const (
	// retentionTaskName 任务名，周期日志与 Runner 共用。
	retentionTaskName = "notify:retention"
	// retentionInterval 清理周期。
	retentionInterval = 24 * time.Hour
	// retentionFirstDelay 启动后的首轮延迟：既不与启动流量抢资源，也保证
	// 频繁重启的进程仍能执行清理。
	retentionFirstDelay = 5 * time.Minute
)

// RetentionWorker 按场景保留期清理收件箱条目与终态事件。
type RetentionWorker struct {
	svc  *notification.Service
	db   *gorm.DB
	loop *job.Periodic
}

// NewRetentionWorker 创建保留期清理任务。
func NewRetentionWorker(svc *notification.Service, db *gorm.DB, interval time.Duration) *RetentionWorker {
	if interval <= 0 {
		interval = retentionInterval
	}
	w := &RetentionWorker{svc: svc, db: db}
	w.loop = job.NewPeriodic(retentionTaskName, interval, retentionFirstDelay, func(ctx context.Context) {
		// 清理必须单活：多副本并发删同一批只会互相等锁
		release, ok, err := job.AcquireLock(ctx, w.db, "blog:notify:retention")
		if err != nil {
			logx.WithContext(ctx).Errorf("通知保留清理：获取任务锁失败: %v", err)
			return
		}
		if !ok {
			return
		}
		defer release()

		entries, events, err := w.svc.RunRetention(ctx, time.Now(), 0)
		if err != nil {
			logx.WithContext(ctx).Errorf("通知保留清理失败: %v", err)
			return
		}
		if entries > 0 || events > 0 {
			logx.WithContext(ctx).Infof("通知保留清理：条目 %d 条、事件 %d 条", entries, events)
		}
	})
	return w
}

// Task 返回可注册到 Runner 的后台任务。
func (w *RetentionWorker) Task() job.Task {
	return job.Task{Name: retentionTaskName, Start: w.Start, Stop: w.Stop}
}

// Start 启动后台循环；重复调用无副作用。首轮在启动 5 分钟后执行，
// 之后按 interval 重复；清理按批推进且幂等，重启触发的额外一轮不会放大副作用。
func (w *RetentionWorker) Start() {
	w.loop.Start()
}

// Stop 停止循环并等待在途批次结束；nil 安全。
func (w *RetentionWorker) Stop(ctx context.Context) {
	if w == nil || w.loop == nil {
		return
	}
	w.loop.Stop(ctx)
}
