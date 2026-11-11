package model

import (
	"context"

	"gorm.io/gorm"
)

// TLikeModelExt 在生成的 TLikeModel 之上补充点赞专用的读写。
//
// 放在 _ext.go 而不是 _model.go：生成器按文件整体覆盖，扩展文件不在它的输出
// 命名范围内，重新生成数据库模型不会丢这些方法。
type TLikeModelExt interface {
	TLikeModel
	// WithTxExt 在事务中操作，返回带点赞扩展方法的句柄。
	// 生成接口的 WithTx 只返回基础方法集，扩展方法无法在其上调用。
	WithTxExt(tx *gorm.DB) TLikeModelExt
	// Like 点赞，返回本次调用是否改变了状态；重复点赞返回 false
	Like(ctx context.Context, targetType int64, targetId int64, userId string) (changed bool, err error)
	// Unlike 取消点赞，返回本次调用是否改变了状态；未点赞返回 false
	Unlike(ctx context.Context, targetType int64, targetId int64, userId string) (changed bool, err error)
	// Liked 返回目标 ID 到「当前用户是否已赞」的映射；未登录时全部为未赞
	Liked(ctx context.Context, targetType int64, userId string, ids []int64) (map[int64]bool, error)
	// Counts 返回目标 ID 到点赞数的映射；无人点赞的目标不出现在结果里
	Counts(ctx context.Context, targetType int64, ids []int64) (map[int64]int64, error)
}

// likeModelExt 复用生成的实现，只改变 WithTx 的返回类型。
type likeModelExt struct {
	*defaultTLikeModel
}

// NewTLikeModelExt 创建带点赞扩展方法的模型。
func NewTLikeModelExt(db *gorm.DB) TLikeModelExt {
	return &likeModelExt{&defaultTLikeModel{newBaseModel[TLike](db, "`t_like`")}}
}

// 在事务中操作
func (m *likeModelExt) WithTxExt(tx *gorm.DB) TLikeModelExt {
	return &likeModelExt{&defaultTLikeModel{newBaseModel[TLike](tx, m.table)}}
}

// 点赞以 t_like 明细为唯一状态：是否已赞与点赞数都在读取时派生，不维护计数列。

// Like 点赞，返回本次调用是否改变了状态；重复点赞返回 false。
//
// 去重由唯一键承担：冲突时插入不修改任何列，受影响行数为 0。
func (m *likeModelExt) Like(ctx context.Context, targetType int64, targetId int64, userId string) (bool, error) {
	rows, err := m.InsertIgnore(ctx, &TLike{
		TargetType: targetType,
		TargetId:   targetId,
		UserId:     userId,
	})
	return rows == 1, err
}

// Unlike 取消点赞，返回本次调用是否改变了状态；未点赞返回 false。
func (m *likeModelExt) Unlike(ctx context.Context, targetType int64, targetId int64, userId string) (bool, error) {
	rows, err := m.DeleteBatch(ctx, "target_type = ? AND target_id = ? AND user_id = ?", targetType, targetId, userId)
	return rows == 1, err
}

// Liked 返回目标 ID 到「当前用户是否已赞」的映射；未登录时全部为未赞。
func (m *likeModelExt) Liked(ctx context.Context, targetType int64, userId string, ids []int64) (map[int64]bool, error) {
	liked := make(map[int64]bool, len(ids))
	if userId == "" || len(ids) == 0 {
		return liked, nil
	}

	list, err := m.FindAll(ctx, "user_id = ? AND target_type = ? AND target_id IN ?", userId, targetType, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range list {
		liked[row.TargetId] = true
	}
	return liked, nil
}

// Counts 返回目标 ID 到点赞数的映射；无人点赞的目标不出现在结果里。
// 分组计数不属于通用 CRUD 契约，直接按本表下发。
func (m *likeModelExt) Counts(ctx context.Context, targetType int64, ids []int64) (map[int64]int64, error) {
	counts := make(map[int64]int64, len(ids))
	if len(ids) == 0 {
		return counts, nil
	}

	var rows []struct {
		TargetId int64
		Total    int64
	}
	if err := m.scope(ctx).
		Select("target_id, COUNT(*) AS total").
		Where("target_type = ? AND target_id IN ?", targetType, ids).
		Group("target_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.TargetId] = row.Total
	}
	return counts, nil
}
