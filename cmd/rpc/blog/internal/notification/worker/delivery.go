package worker

import (
	"context"
	"time"

	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/job"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/notification"
)

const (
	// deliveryTaskName 任务名，周期日志与 Runner 共用。
	deliveryTaskName = "notify:delivery"
	// deliveryInterval 投递循环周期。
	deliveryInterval = 30 * time.Second
)

// DeliveryWorker 驱动投递循环：投递表本身就是队列，重试也由这个循环驱动。
type DeliveryWorker struct {
	loop *job.Periodic
}

// NewDeliveryWorker 创建投递任务。
func NewDeliveryWorker(svc *notification.Service, interval time.Duration) *DeliveryWorker {
	if interval <= 0 {
		interval = deliveryInterval
	}
	return &DeliveryWorker{loop: job.NewPeriodic(deliveryTaskName, interval, 0, svc.DrainDeliveries)}
}

// Task 返回可注册到 Runner 的后台任务。
func (w *DeliveryWorker) Task() job.Task {
	return job.Task{Name: deliveryTaskName, Start: w.Start, Stop: w.Stop}
}

// Start 启动后台循环；重复调用无副作用。
func (w *DeliveryWorker) Start() {
	w.loop.Start()
}

// Stop 停止循环并等待在途批次结束；nil 安全。
func (w *DeliveryWorker) Stop(ctx context.Context) {
	if w == nil || w.loop == nil {
		return
	}
	w.loop.Stop(ctx)
}
