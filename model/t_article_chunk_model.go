package model

import (
	"time"

	"gorm.io/gorm"
)

var _ TArticleChunkModel = (*defaultTArticleChunkModel)(nil)

type (
	// 接口定义
	TArticleChunkModel interface {
		Table[TArticleChunk]
		// 在事务中操作
		WithTx(tx *gorm.DB) (out TArticleChunkModel)
	}

	// 表字段定义
	TArticleChunk struct {
		Id           int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement:true;comment:主键" json:"id"`                            // 主键
		ArticleId    int64     `gorm:"column:article_id;type:bigint;not null;index:idx_article;default:0;comment:所属文章id" json:"article_id"` // 所属文章id
		ArticleTitle string    `gorm:"column:article_title;type:varchar(64);not null;default:'';comment:文章标题" json:"article_title"`         // 文章标题
		Ordinal      int64     `gorm:"column:ordinal;type:int;not null;default:0;comment:分块序号" json:"ordinal"`                              // 分块序号
		Heading      string    `gorm:"column:heading;type:varchar(255);not null;default:'';comment:标题路径" json:"heading"`                    // 标题路径
		Content      string    `gorm:"column:content;type:text;not null;comment:片段正文" json:"content"`                                       // 片段正文
		Summary      string    `gorm:"column:summary;type:varchar(512);not null;default:'';comment:截断摘要" json:"summary"`                    // 截断摘要
		ContentHash  string    `gorm:"column:content_hash;type:char(64);not null;default:'';comment:内容摘要，用于判断是否变化" json:"content_hash"`     // 内容摘要，用于判断是否变化
		UpdatedAt    time.Time `gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:更新时间" json:"updated_at"`   // 更新时间
	}

	// 接口实现
	defaultTArticleChunkModel struct {
		baseModel[TArticleChunk]
	}
)

func NewTArticleChunkModel(db *gorm.DB) TArticleChunkModel {
	return &defaultTArticleChunkModel{newBaseModel[TArticleChunk](db, "`t_article_chunk`")}
}

// 在事务中操作
func (m *defaultTArticleChunkModel) WithTx(tx *gorm.DB) (out TArticleChunkModel) {
	return &defaultTArticleChunkModel{newBaseModel[TArticleChunk](tx, m.table)}
}
