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
	// reconcileTaskName 任务名，周期日志与 Runner 共用。
	reconcileTaskName = "notify:reconcile"
	// reconcileStaleAfter 超过该时长仍停在待扇出/扇出中的事件视为停滞。
	// 必须大于一批扇出的正常耗时，避免与正常唤醒抢同一批。
	reconcileStaleAfter = 5 * time.Minute
	// reconcileInterval 对账周期。
	reconcileInterval = time.Minute
)

// ReconcileWorker 周期性补发丢失的扇出唤醒消息。
//
// 事件表兼作工作单元：正常路径靠 outbox 里的唤醒消息推进。消息丢失或进程在
// 批次之间退出时，事件会停在 pending/fanning，没有别的任务会推进它。
type ReconcileWorker struct {
	svc  *notification.Service
	db   *gorm.DB
	loop *job.Periodic
}

// NewReconcileWorker 创建扇出对账任务。
func NewReconcileWorker(svc *notification.Service, db *gorm.DB, interval time.Duration) *ReconcileWorker {
	if interval <= 0 {
		interval = reconcileInterval
	}
	w := &ReconcileWorker{svc: svc, db: db}
	w.loop = job.NewPeriodic(reconcileTaskName, interval, 0, func(ctx context.Context) {
		// 多副本时只让一个实例补发；锁拿不到说明别的实例正在做
		release, ok, err := job.AcquireLock(ctx, w.db, "blog:notify:reconcile")
		if err != nil {
			logx.WithContext(ctx).Errorf("通知扇出对账：获取任务锁失败: %v", err)
			return
		}
		if !ok {
			return
		}
		defer release()

		now := time.Now()
		n, err := w.svc.ReconcileStalled(ctx, now, reconcileStaleAfter, 0)
		if err != nil {
			logx.WithContext(ctx).Errorf("通知扇出对账失败: %v", err)
			return
		}
		if n > 0 {
			logx.WithContext(ctx).Infof("通知扇出对账：补发 %d 条唤醒", n)
		}
		w.svc.ReportBacklog(ctx, now)
	})
	return w
}

// Task 返回可注册到 Runner 的后台任务。
func (w *ReconcileWorker) Task() job.Task {
	return job.Task{Name: reconcileTaskName, Start: w.Start, Stop: w.Stop}
}

// Start 启动后台循环；重复调用无副作用。
func (w *ReconcileWorker) Start() {
	w.loop.Start()
}

// Stop 停止循环并等待在途批次结束；nil 安全。
func (w *ReconcileWorker) Stop(ctx context.Context) {
	if w == nil || w.loop == nil {
		return
	}
	w.loop.Stop(ctx)
}
