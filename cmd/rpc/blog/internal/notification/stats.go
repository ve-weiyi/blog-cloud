package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Stats 是通知链路的积压概览，供运维判断是否有东西卡住。
type Stats struct {
	// PendingEvents 停在待扇出或扇出中的事件数。
	PendingEvents int64
	// OldestEventAt 最早一个未完成事件的创建时间。
	OldestEventAt *time.Time
	// PendingDeliveries 还没发出去的外部投递数。
	PendingDeliveries int64
	// OldestDeliveryAt 最早一条待发送投递的创建时间。
	OldestDeliveryAt *time.Time
}

// Stats 汇总积压。已发送、已取消、已终止的行不计入 —— 它们不会再推进，也不该被当成待办。
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	var out Stats

	var events struct {
		Cnt    int64
		Oldest *time.Time
	}
	if err := s.db.WithContext(ctx).Table(s.events.TableName()).
		Select("COUNT(*) AS cnt, MIN(created_at) AS oldest").
		Where("status IN ?", []string{StatusPending, StatusFanning}).
		Scan(&events).Error; err != nil {
		return Stats{}, fmt.Errorf("notification: count pending events: %w", err)
	}
	out.PendingEvents = events.Cnt
	out.OldestEventAt = events.Oldest

	var deliveries struct {
		Cnt    int64
		Oldest *time.Time
	}
	if err := s.db.WithContext(ctx).Table(s.deliveries.TableName()).
		Select("COUNT(*) AS cnt, MIN(created_at) AS oldest").
		Where("status = ?", DeliveryPending).
		Scan(&deliveries).Error; err != nil {
		return Stats{}, fmt.Errorf("notification: count pending deliveries: %w", err)
	}
	out.PendingDeliveries = deliveries.Cnt
	out.OldestDeliveryAt = deliveries.Oldest

	return out, nil
}

// ReportBacklog 在有待发送投递且最老一条等待超过阈值时记一条错误日志。
//
// 扇出停滞由对账兜住，投递积压没有别的自愈路径，只能靠这条日志暴露。
func (s *Service) ReportBacklog(ctx context.Context, now time.Time) {
	stats, err := s.Stats(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("通知积压统计失败: %v", err)
		return
	}
	if stats.PendingDeliveries == 0 || stats.OldestDeliveryAt == nil {
		return
	}
	if waited := now.Sub(*stats.OldestDeliveryAt); waited > deliveryStuckAfter {
		logx.WithContext(ctx).Errorf("通知投递积压：待发送 %d 条，最老一条已等待 %s",
			stats.PendingDeliveries, waited.Truncate(time.Second))
	}
}
