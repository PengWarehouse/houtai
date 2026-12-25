package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// HomeDecoration 是首页装修配置在数据库里的原始形态。
// 两个 JSON 字段原样存取，业务含义由 service 层解释。
type HomeDecoration struct {
	DraftJSON     string
	PublishedJSON string
	UpdatedAt     time.Time
	PublishedAt   sql.NullTime
}

// HomeRepository 负责首页装修配置的读写，不理解 JSON 里有什么。
type HomeRepository struct {
	store *Store
}

// NewHomeRepository 创建首页装修仓储。
func NewHomeRepository(store *Store) *HomeRepository {
	return &HomeRepository{store: store}
}

// Get 读取唯一的装修配置行。
// 全新库还没执行迁移时，返回空白配置而不是报错，方便本地调试。
func (r *HomeRepository) Get(ctx context.Context) (*HomeDecoration, error) {
	var row HomeDecoration
	err := r.store.DB().QueryRowContext(ctx,
		`SELECT draft_json, published_json, updated_at, published_at
		   FROM home_decoration WHERE id = 1`,
	).Scan(&row.DraftJSON, &row.PublishedJSON, &row.UpdatedAt, &row.PublishedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return &HomeDecoration{DraftJSON: "{}", PublishedJSON: "{}"}, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// SaveDraft 只更新草稿 JSON，不影响已发布版本。
// 用 UPSERT 保证配置行不存在时自动创建。
func (r *HomeRepository) SaveDraft(ctx context.Context, raw string) error {
	_, err := r.store.DB().ExecContext(ctx,
		`INSERT INTO home_decoration (id, draft_json, published_json)
		 VALUES (1, ?, ?)
		 ON DUPLICATE KEY UPDATE draft_json = VALUES(draft_json)`,
		raw, raw,
	)
	return err
}

// Publish 把草稿内容写成已发布版本，并记录发布时间。
func (r *HomeRepository) Publish(ctx context.Context, raw string) error {
	_, err := r.store.DB().ExecContext(ctx,
		`INSERT INTO home_decoration (id, draft_json, published_json, published_at)
		 VALUES (1, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE published_json = VALUES(published_json), published_at = NOW()`,
		raw, raw,
	)
	return err
}
