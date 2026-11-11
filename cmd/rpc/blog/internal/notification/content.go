package notification

import (
	"encoding/json"

	"github.com/ve-weiyi/blog-cloud/infra/domain/notify"
	"github.com/ve-weiyi/blog-cloud/model"
)

// content 是一条通知渲染后的展示文本。
type content struct {
	Title string
	Body  string
	Link  string
	Level string
}

// renderContent 渲染一条通知：公告取内容表，其余按场景与载荷渲染。
//
// ann 是条目引用的公告，非公告条目传 nil。公告取不到时返回 ok=false，
// 由调用方决定是展示「已下线」还是取消投递 —— 两种处置的语义不同。
func renderContent(entry *model.TNotification, ev *model.TNotificationEvent, ann *model.TAnnouncement, count int64, lang string) (out content, ok bool) {
	if entry.Scene == notify.SceneAnnouncement {
		if ann == nil {
			return content{}, false
		}
		return content{Title: ann.Title, Body: deref(ann.Content), Level: ann.Level}, true
	}

	rendered, _ := notify.Render(entry.Scene, decodePayload(ev.Payload), count, lang)
	level := ""
	if sc, found := notify.Lookup(entry.Scene); found {
		level = string(sc.Level)
	}
	return content{Title: rendered.Title, Body: rendered.Body, Link: rendered.Link, Level: level}, true
}

// announcementOffline 是公告内容已不存在时的展示文本。
func announcementOffline() content {
	return content{Title: "公告已下线", Level: string(notify.LevelInfo)}
}

func decodePayload(raw *string) notify.Payload {
	var p notify.Payload
	if raw == nil || *raw == "" {
		return p
	}
	_ = json.Unmarshal([]byte(*raw), &p)
	return p
}

func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
