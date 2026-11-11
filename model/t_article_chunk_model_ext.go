package model

import (
	"context"

	"gorm.io/gorm"
)

// ArticleChunkHit 是检索命中的分块及其所属文章元信息。
type ArticleChunkHit struct {
	ArticleId    int64   `gorm:"column:article_id" json:"article_id"`
	ArticleTitle string  `gorm:"column:article_title" json:"article_title"`
	Heading      string  `gorm:"column:heading" json:"heading"`
	Content      string  `gorm:"column:content" json:"content"`
	Summary      string  `gorm:"column:summary" json:"summary"`
	Score        float64 `gorm:"column:score" json:"score"`
}

// TArticleChunkModelExt 在生成的 TArticleChunkModel 之上补充全文检索。
//
// 放在 _ext.go 而不是 _model.go：生成器按文件整体覆盖，扩展文件不在它的输出
// 命名范围内，重新生成数据库模型不会丢这项查询。
type TArticleChunkModelExt interface {
	TArticleChunkModel
	// Search 按关键词检索指定状态文章的分块；关联文章状态与删除标记在 SQL 内过滤
	Search(ctx context.Context, keyword string, status int64, limit int) (list []*ArticleChunkHit, err error)
}

// articleChunkModelExt 复用生成的实现，只改变 WithTx 的返回类型。
type articleChunkModelExt struct {
	*defaultTArticleChunkModel
}

// NewTArticleChunkModelExt 创建带检索扩展方法的模型。
func NewTArticleChunkModelExt(db *gorm.DB) TArticleChunkModelExt {
	return &articleChunkModelExt{&defaultTArticleChunkModel{newBaseModel[TArticleChunk](db, "`t_article_chunk`")}}
}

// Search 用中文全文索引检索分块。
//
// 文章可见性在 SQL 里再过滤一次：分块表理论上只存公开文章，但状态变更与重建
// 之间有窗口，不能把权限完全交给上一步的清理。
func (m *articleChunkModelExt) Search(ctx context.Context, keyword string, status int64, limit int) (list []*ArticleChunkHit, err error) {
	const query = `
SELECT c.article_id,
       a.article_title,
       c.heading,
       c.content,
       c.summary,
       MATCH(c.article_title, c.heading, c.content) AGAINST(? IN NATURAL LANGUAGE MODE) AS score
FROM t_article_chunk c
JOIN t_article a ON a.id = c.article_id
WHERE a.status = ?
  AND a.is_delete = 0
  AND MATCH(c.article_title, c.heading, c.content) AGAINST(? IN NATURAL LANGUAGE MODE)
ORDER BY score DESC, c.id ASC
LIMIT ?`

	if err = m.db.WithContext(ctx).Raw(query, keyword, status, keyword, limit).Scan(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
