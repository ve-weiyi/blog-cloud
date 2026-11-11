package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/config"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/mq"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/mq/outbox"
	"github.com/ve-weiyi/blog-cloud/cmd/rpc/blog/internal/notification"
	"github.com/ve-weiyi/blog-cloud/infra/messaging/dbnotify"
	"github.com/ve-weiyi/blog-cloud/infra/store/otpx"
	"github.com/ve-weiyi/blog-cloud/infra/store/storex"
	"github.com/ve-weiyi/blog-cloud/model"
	"github.com/ve-weiyi/vkit/adapter/emailx"
	"github.com/ve-weiyi/vkit/adapter/oauthx"
	"github.com/ve-weiyi/vkit/adapter/smsx"
)

type ServiceContext struct {
	Config config.Config

	GormDB *gorm.DB
	Redis  *redis.Client
	MQ     *mq.Client
	Outbox *outbox.GORMStore

	EmailDeliver emailx.IEmailDeliver
	SmsProvider  smsx.SmsProvider

	// OAuth 服务提供商 map[platform]OAuthProvider
	OAuthProviders map[string]oauthx.OAuthProvider

	OTPStore *otpx.Store

	// Notify 通知域服务：生产事件、扇出、读写收件箱
	Notify *notification.Service

	// account models
	TUserModel      model.TUserModel
	TUserOauthModel model.TUserOauthModel
	TRoleModel      model.TRoleModel
	TApiModel       model.TApiModel
	TMenuModel      model.TMenuModel
	TUserRoleModel  model.TUserRoleModel
	TRoleApiModel   model.TRoleApiModel
	TRoleMenuModel  model.TRoleMenuModel

	// blog models
	TArticleModel      model.TArticleModel
	TCategoryModel     model.TCategoryModel
	TTagModel          model.TTagModel
	TArticleTagModel   model.TArticleTagModel
	TArticleChunkModel model.TArticleChunkModelExt
	TLikeModel         model.TLikeModelExt

	// message models
	TChatModel    model.TChatModel
	TCommentModel model.TCommentModel
	TMessageModel model.TMessageModel

	// ai models
	TAiSessionModel model.TAiSessionModel
	TAiMessageModel model.TAiMessageModel

	// website models
	TConfigModel model.TConfigModel
	TAlbumModel  model.TAlbumModel
	TPhotoModel  model.TPhotoModel
	TFriendModel model.TFriendModel
	TTalkModel   model.TTalkModel
	TPageModel   model.TPageModel
	TGuestModel  model.TGuestModel

	// notice models
	// notification models
	TNotificationEventModel      model.TNotificationEventModel
	TNotificationModel           model.TNotificationModel
	TNotificationDeliveryModel   model.TNotificationDeliveryModel
	TNotificationPreferenceModel model.TNotificationPreferenceModel
	TAnnouncementModel           model.TAnnouncementModel

	// stats/log models
	TDailyStatsModel   model.TDailyStatsModel
	TVisitLogModel     model.TVisitLogModel
	TLoginLogModel     model.TLoginLogModel
	TOperationLogModel model.TOperationLogModel
	TUploadLogModel    model.TUploadLogModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := ConnectGorm(c.MysqlConf, c.Log)
	if err != nil {
		panic(err)
	}

	// 注意：生产环境不建议使用 AutoMigrate，可能会导致数据丢失。建议使用专门的数据库迁移工具（如 golang-migrate）来管理数据库 schema 变更。
	//if err := AutoMigrate(db); err != nil {
	//	panic(fmt.Errorf("AutoMigrate 失败: %v", err))
	//}

	rds, err := ConnectRedis(c.RedisConf)
	if err != nil {
		panic(err)
	}

	dbnotify.Register(db, rds)

	emailDeliver, err := NewEmailDeliver(c.EmailConf)
	if err != nil {
		panic(err)
	}

	smsProvider, err := NewSmsProvider(c.SmsConf)
	if err != nil {
		panic(err)
	}

	oAuthProviders, err := NewOAuthProviders(c.AppOAuthConf)
	if err != nil {
		panic(err)
	}

	mqClient, err := mq.NewClient(c.RabbitMQConf)
	if err != nil {
		panic(err)
	}

	svc := &ServiceContext{
		Config:         c,
		GormDB:         db,
		Redis:          rds,
		MQ:             mqClient,
		Outbox:         outbox.NewGORMStore(db),
		EmailDeliver:   emailDeliver,
		SmsProvider:    smsProvider,
		OAuthProviders: oAuthProviders,
		OTPStore:       otpx.New(storex.NewRedisStore(rds)),
		// account models
		TUserModel:      model.NewTUserModel(db),
		TUserOauthModel: model.NewTUserOauthModel(db),
		TRoleModel:      model.NewTRoleModel(db),
		TApiModel:       model.NewTApiModel(db),
		TMenuModel:      model.NewTMenuModel(db),
		TUserRoleModel:  model.NewTUserRoleModel(db),
		TRoleApiModel:   model.NewTRoleApiModel(db),
		TRoleMenuModel:  model.NewTRoleMenuModel(db),
		// blog models
		TArticleModel:      model.NewTArticleModel(db),
		TCategoryModel:     model.NewTCategoryModel(db),
		TTagModel:          model.NewTTagModel(db),
		TArticleTagModel:   model.NewTArticleTagModel(db),
		TArticleChunkModel: model.NewTArticleChunkModelExt(db),
		TLikeModel:         model.NewTLikeModelExt(db),
		// message models
		TChatModel:    model.NewTChatModel(db),
		TCommentModel: model.NewTCommentModel(db),
		TMessageModel: model.NewTMessageModel(db),
		// ai models
		TAiSessionModel: model.NewTAiSessionModel(db),
		TAiMessageModel: model.NewTAiMessageModel(db),
		// website models
		TConfigModel: model.NewTConfigModel(db),
		TAlbumModel:  model.NewTAlbumModel(db),
		TPhotoModel:  model.NewTPhotoModel(db),
		TFriendModel: model.NewTFriendModel(db),
		TTalkModel:   model.NewTTalkModel(db),
		TPageModel:   model.NewTPageModel(db),
		TGuestModel:  model.NewTGuestModel(db),
		// notice models
		// notification models
		TNotificationEventModel:      model.NewTNotificationEventModel(db),
		TNotificationModel:           model.NewTNotificationModel(db),
		TNotificationDeliveryModel:   model.NewTNotificationDeliveryModel(db),
		TNotificationPreferenceModel: model.NewTNotificationPreferenceModel(db),
		TAnnouncementModel:           model.NewTAnnouncementModel(db),
		// stats/log models
		TDailyStatsModel:   model.NewTDailyStatsModel(db),
		TVisitLogModel:     model.NewTVisitLogModel(db),
		TLoginLogModel:     model.NewTLoginLogModel(db),
		TOperationLogModel: model.NewTOperationLogModel(db),
		TUploadLogModel:    model.NewTUploadLogModel(db),
	}

	svc.Notify = notification.NewService(notification.Deps{
		DB:                   db,
		Events:               svc.TNotificationEventModel,
		Notifications:        svc.TNotificationModel,
		Deliveries:           svc.TNotificationDeliveryModel,
		Preferences:          svc.TNotificationPreferenceModel,
		Announcements:        svc.TAnnouncementModel,
		Users:                svc.TUserModel,
		Comments:             svc.TCommentModel,
		Outbox:               fanoutEnqueuer{outbox: svc.Outbox},
		EmailSender:          notifyEmailSender{deliver: svc.EmailDeliver},
		Notifier:             notifySignaler{rdb: rds},
		AnnouncementNotifier: notifySignaler{rdb: rds},
		UnsubscribeSecret:    c.NotifyConf.UnsubscribeSecret,
		SiteURL:              c.NotifyConf.SiteURL,
	})
	return svc
}

// Close 按依赖顺序释放资源：先停 MQ（等待在途消费完成），再关 Redis 与数据库。
// 幂等：重复调用安全。
func (s *ServiceContext) Close() {
	if s == nil {
		return
	}
	if s.MQ != nil {
		s.MQ.Close()
	}
	if s.Redis != nil {
		_ = s.Redis.Close()
	}
	if s.GormDB != nil {
		if db, err := s.GormDB.DB(); err == nil {
			_ = db.Close()
		}
	}
}
