package notification

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/ve-weiyi/blog-cloud/model"
)

// reconcileBatch 单轮最多补发的唤醒消息数。
const reconcileBatch = 100

// ReconcileStalled 为停滞事件补发扇出唤醒，返回补发条数。
//
// 只补发唤醒、不复位游标：Fanout 每批独立事务并持久化进度，继续处理即可。
// 重放会从头扫描受众，让扇出期间新注册的用户收到旧通知。
func (s *Service) ReconcileStalled(ctx context.Context, now time.Time, staleAfter time.Duration, limit int) (int, error) {
	if s.outbox == nil {
		return 0, errors.New("notification: outbox is not configured")
	}
	if limit <= 0 {
		limit = reconcileBatch
	}

	rows := make([]*model.TNotificationEvent, 0, limit)
	if err := s.db.WithContext(ctx).Table(s.events.TableName()).
		Where("status IN ? AND updated_at < ?", []string{StatusPending, StatusFanning}, now.Add(-staleAfter)).
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return 0, fmt.Errorf("notification: query stalled events: %w", err)
	}

	nudged := 0
	for _, ev := range rows {
		// 对账没有业务写入，直接以 db 作为执行句柄；outbox 的单条 INSERT 本身是原子的
		if err := s.outbox.EnqueueFanout(ctx, s.db, ev.Id); err != nil {
			logx.WithContext(ctx).Errorf("通知扇出对账：事件 %d 入队失败: %v", ev.Id, err)
			continue
		}

		// 刷新 updated_at：同一事件在下一轮之前不再重复补发，避免 MQ 长期不可用时
		// outbox 堆积重复唤醒。扇出进度仍由 Fanout 自己维护。
		if _, err := s.events.UpdateFields(ctx,
			map[string]interface{}{"updated_at": now}, "id = ?", ev.Id); err != nil {
			logx.WithContext(ctx).Errorf("通知扇出对账：刷新事件 %d 时间失败: %v", ev.Id, err)
		}
		nudged++
	}

	// 全部入队失败说明 outbox 或序列化出了系统性问题；回传错误，
	// 否则调用方会把「一条都没补上」当成「没有停滞事件」。
	if len(rows) > 0 && nudged == 0 {
		return 0, fmt.Errorf("notification: none of %d stalled events could be enqueued", len(rows))
	}
	return nudged, nil
}
