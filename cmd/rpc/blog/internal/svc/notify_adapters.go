package svc

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/mq"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/mq/outbox"
	"github.com/ve-weiyi/blog-cloud/infra/messaging/notifyx"
	"github.com/ve-weiyi/vkit/adapter/emailx"
)

// fanoutEnqueuer 把「事件待扇出」翻译成 outbox 里的一条唤醒消息。
//
// 消息拓扑由 mq 的事件定义维护，通知域只声明要唤醒哪个事件 —— 传输格式不进入领域包。
type fanoutEnqueuer struct {
	outbox *outbox.GORMStore
}

func (e fanoutEnqueuer) EnqueueFanout(ctx context.Context, tx *gorm.DB, eventID int64) error {
	msg, err := mq.FanoutMessage.Message(&mq.NotificationFanoutEvent{EventID: eventID})
	if err != nil {
		return err
	}
	return e.outbox.Enqueue(ctx, tx, msg)
}

// notifySignaler 把扇出写入的收件人变成实时信号。
//
// 按收件人逐条发布：信号只到达持有该用户的实例，不向全站在线连接广播。
// 发布失败只记日志——推送是加速器，丢了由客户端定时对账兜底。
type notifySignaler struct {
	rdb *redis.Client
}

func (n notifySignaler) NotifyChanged(ctx context.Context, recipients []string) {
	for _, uid := range recipients {
		if err := notifyx.PublishToUser(ctx, n.rdb, uid); err != nil {
			logx.Errorf("通知信号发送失败: user=%s err=%v", uid, err)
		}
	}
}

// NotifyAnnouncement 广播公告状态变化，管理端各实例订阅后刷新列表。
func (n notifySignaler) NotifyAnnouncement(ctx context.Context, published bool, id int64, title, category, level string, at time.Time) {
	eventType := notifyx.EventAnnouncementPublished
	if !published {
		eventType = notifyx.EventAnnouncementRevoked
	}

	if err := notifyx.Publish(ctx, n.rdb, notifyx.Event{
		Type:           eventType,
		AnnouncementId: id,
		Title:          title,
		Category:       category,
		Level:          level,
		PublishedAt:    at.Unix(),
	}); err != nil {
		logx.Errorf("公告状态广播失败: id=%d published=%v err=%v", id, published, err)
	}
}

// notifyEmailSender 把邮件通道适配到通知投递。
type notifyEmailSender struct {
	deliver emailx.IEmailDeliver
}

func (n notifyEmailSender) SendEmail(_ context.Context, to, subject, content string) error {
	if n.deliver == nil {
		return fmt.Errorf("notification: email channel is not configured")
	}
	return n.deliver.DeliveryEmail(&emailx.EmailMessage{
		To:      []string{to},
		CC:      []string{},
		Subject: subject,
		Content: content,
	})
}
