package notification

import (
	"context"
	"fmt"
	"slices"

	"gorm.io/gorm/clause"

	"github.com/ve-weiyi/blog-cloud/infra/domain/notify"
	"github.com/ve-weiyi/blog-cloud/model"
)

// Preference 是偏好矩阵里的一格：某个分组下的某个渠道。
type Preference struct {
	Group     notify.Group
	Channel   notify.Channel
	Enabled   bool
	Mandatory bool
}

// ListPreferences 返回完整的偏好矩阵：没有显式记录的格子按场景默认回退，
// 强制分组恒为开启，客户端据此渲染开关而不是自己推断默认值。
func (s *Service) ListPreferences(ctx context.Context, userID string) ([]Preference, error) {
	rows, err := s.prefs.FindAll(ctx, "user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("notification: load preferences: %w", err)
	}

	saved := make(map[cell]bool, len(rows))
	for _, row := range rows {
		saved[cell{row.PrefGroup, row.Channel}] = row.Enabled == 1
	}

	out := make([]Preference, 0, 8)
	for _, g := range notify.Groups() {
		info, _ := notify.GroupInfoOf(g)
		for _, ch := range info.Channels {
			enabled := true
			if !info.Mandatory {
				if v, ok := saved[cell{string(g), string(ch)}]; ok {
					enabled = v
				}
			}
			out = append(out, Preference{Group: g, Channel: ch, Enabled: enabled, Mandatory: info.Mandatory})
		}
	}
	return out, nil
}

// UpdatePreferences 写入偏好并返回更新后的矩阵。
//
// 强制分组与未知分组一律忽略：mandatory 由场景目录决定，不能由客户端传参覆盖，
// 否则「安全通知不可退订」可以被绕过。
//
// 整批一次 UPSERT：客户端提交的是一张矩阵，逐格写入在中途失败会留下半套偏好。
func (s *Service) UpdatePreferences(ctx context.Context, userID string, in []Preference) ([]Preference, error) {
	rows := make([]map[string]interface{}, 0, len(in))
	for _, p := range in {
		info, ok := notify.GroupInfoOf(p.Group)
		if !ok || info.Mandatory || !slices.Contains(info.Channels, p.Channel) {
			continue
		}
		flag := int64(0)
		if p.Enabled {
			flag = 1
		}
		rows = append(rows, map[string]interface{}{
			"user_id":    userID,
			"pref_group": string(p.Group),
			"channel":    string(p.Channel),
			"enabled":    flag,
		})
	}

	if len(rows) > 0 {
		// enabled 的列默认值是 1：用结构体写入时 GORM 会把零值换成默认值，
		// 关闭偏好就永远写不进去。用 map 写入才能保留显式的 0。
		if err := s.db.WithContext(ctx).
			Model(&model.TNotificationPreference{}).
			Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "pref_group"}, {Name: "channel"}},
				DoUpdates: clause.AssignmentColumns([]string{"enabled"}),
			}).
			Create(&rows).Error; err != nil {
			return nil, fmt.Errorf("notification: save preferences: %w", err)
		}
	}
	return s.ListPreferences(ctx, userID)
}

// cell 是偏好矩阵的一格，用作已存记录的索引键。
type cell struct {
	group   string
	channel string
}
