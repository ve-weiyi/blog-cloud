package notification_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/notification"
	"github.com/ve-weiyi/blog-cloud/model"
)

// 积压统计：只数未完成的扇出事件与待发送投递，最老时间原样带出。
func TestStats_CountsBacklog(t *testing.T) {
	gdb, mock := newMockDB(t)

	oldestEvent := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	oldestDelivery := time.Date(2026, 11, 2, 9, 30, 0, 0, time.UTC)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) AS cnt, MIN(created_at) AS oldest FROM `t_notification_event` WHERE status IN (?,?)")).
		WithArgs(notification.StatusPending, notification.StatusFanning).
		WillReturnRows(sqlmock.NewRows([]string{"cnt", "oldest"}).AddRow(3, oldestEvent))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) AS cnt, MIN(created_at) AS oldest FROM `t_notification_delivery` WHERE status = ?")).
		WithArgs(notification.DeliveryPending).
		WillReturnRows(sqlmock.NewRows([]string{"cnt", "oldest"}).AddRow(2, oldestDelivery))

	svc := notification.NewService(notification.Deps{
		DB:         gdb,
		Events:     model.NewTNotificationEventModel(gdb),
		Deliveries: model.NewTNotificationDeliveryModel(gdb),
	})
	got, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}

	if got.PendingEvents != 3 {
		t.Errorf("待扇出事件 = %d，期望 3", got.PendingEvents)
	}
	if got.OldestEventAt == nil || !got.OldestEventAt.Equal(oldestEvent) {
		t.Errorf("最老事件时间 = %v，期望 %v", got.OldestEventAt, oldestEvent)
	}
	if got.PendingDeliveries != 2 {
		t.Errorf("待发送投递 = %d，期望 2", got.PendingDeliveries)
	}
	if got.OldestDeliveryAt == nil || !got.OldestDeliveryAt.Equal(oldestDelivery) {
		t.Errorf("最老投递时间 = %v，期望 %v", got.OldestDeliveryAt, oldestDelivery)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("SQL 未按预期执行：%v", err)
	}
}

// 空队列：MIN 返回 NULL，统计结果应为零值而不是报错。
func TestStats_EmptyBacklog(t *testing.T) {
	gdb, mock := newMockDB(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) AS cnt, MIN(created_at) AS oldest FROM `t_notification_event` WHERE status IN (?,?)")).
		WithArgs(notification.StatusPending, notification.StatusFanning).
		WillReturnRows(sqlmock.NewRows([]string{"cnt", "oldest"}).AddRow(0, nil))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) AS cnt, MIN(created_at) AS oldest FROM `t_notification_delivery` WHERE status = ?")).
		WithArgs(notification.DeliveryPending).
		WillReturnRows(sqlmock.NewRows([]string{"cnt", "oldest"}).AddRow(0, nil))

	svc := notification.NewService(notification.Deps{
		DB:         gdb,
		Events:     model.NewTNotificationEventModel(gdb),
		Deliveries: model.NewTNotificationDeliveryModel(gdb),
	})
	got, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if got.PendingEvents != 0 || got.OldestEventAt != nil {
		t.Errorf("事件积压应为空，实际 %+v", got)
	}
	if got.PendingDeliveries != 0 || got.OldestDeliveryAt != nil {
		t.Errorf("投递积压应为空，实际 %+v", got)
	}
}
