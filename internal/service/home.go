package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"goProject/internal/repository"
)

// 首页装修的业务错误，handler 据此映射 HTTP 状态码。
var (
	ErrHomeInvalid = errors.New("首页装修配置不合法")
	ErrHomeVersion = errors.New("version 只能是 draft 或 published")
)

// 首页允许的 6 个模块，顺序即小程序默认展示顺序。
var homeModuleKeys = map[string]bool{
	"film": true, "philo": true, "story": true,
	"rail": true, "teaser": true, "priv": true,
}

// 小程序内可跳转的页面，与原型里的 PGJ 一致。
var homePageKeys = map[string]bool{
	"p-home": true, "p-collection": true, "p-boutique": true,
	"p-member": true, "p-appoint": true, "p-coupon": true,
	"p-advisor": true, "p-story": true, "p-service": true,
}

// HomeHot 是门店/私享区块上的点击热区，坐标单位为百分比。
type HomeHot struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// HomeFilm 是首屏品牌影片模块。
type HomeFilm struct {
	Cover string `json:"cover"`
	Video string `json:"video"`
	Vname string `json:"vname"`
}

// HomeImage 是只有一个封面图的模块（品牌理念、品牌故事）。
type HomeImage struct {
	Cover string `json:"cover"`
}

// HomeRail 是臻选系列模块，items 存项目 ID，顺序即小程序展示顺序。
type HomeRail struct {
	Eb    string   `json:"eb"`
	Title string   `json:"title"`
	More  string   `json:"more"`
	Price bool     `json:"price"`
	Items []string `json:"items"`
}

// HomeHotBlock 是带背景图和点击热区的模块（门店、私享会员）。
type HomeHotBlock struct {
	Cover string  `json:"cover"`
	Link  string  `json:"link"`
	Hot   HomeHot `json:"hot"`
}

// HomeConfig 是首页装修的完整配置，整体存取。
type HomeConfig struct {
	Order  []string     `json:"order"`
	Film   HomeFilm     `json:"film"`
	Philo  HomeImage    `json:"philo"`
	Story  HomeImage    `json:"story"`
	Rail   HomeRail     `json:"rail"`
	Teaser HomeHotBlock `json:"teaser"`
	Priv   HomeHotBlock `json:"priv"`
}

// HomeView 是返回给后台装修页的数据：当前配置 + 版本 + 时间。
type HomeView struct {
	Config      HomeConfig `json:"config"`
	Version     string     `json:"version"`
	UpdatedAt   string     `json:"updated_at"`
	PublishedAt string     `json:"published_at,omitempty"`
}

// homeStore 是 Home 需要的数据访问能力，由 repository.HomeRepository 实现。
type homeStore interface {
	Get(ctx context.Context) (*repository.HomeDecoration, error)
	SaveDraft(ctx context.Context, raw string) error
	Publish(ctx context.Context, raw string) error
}

// Home 处理首页装修的读取、保存草稿与发布。
type Home struct {
	store homeStore
}

// NewHome 创建首页装修服务。
func NewHome(store homeStore) *Home {
	return &Home{store: store}
}

// Get 读取草稿或已发布版本，version 为空时默认草稿。
func (h *Home) Get(ctx context.Context, version string) (*HomeView, error) {
	if version == "" {
		version = "draft"
	}
	if version != "draft" && version != "published" {
		return nil, ErrHomeVersion
	}

	row, err := h.store.Get(ctx)
	if err != nil {
		return nil, err
	}

	raw := row.DraftJSON
	if version == "published" {
		raw = row.PublishedJSON
	}
	cfg, err := decodeHomeConfig(raw)
	if err != nil {
		return nil, err
	}

	view := &HomeView{
		Config:    cfg,
		Version:   version,
		UpdatedAt: formatHomeTime(row.UpdatedAt),
	}
	if row.PublishedAt.Valid {
		view.PublishedAt = formatHomeTime(row.PublishedAt.Time)
	}
	return view, nil
}

// Save 校验并保存草稿，返回保存后的最新草稿。
func (h *Home) Save(ctx context.Context, cfg *HomeConfig) (*HomeView, error) {
	if err := validateHomeConfig(cfg); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	if err := h.store.SaveDraft(ctx, string(raw)); err != nil {
		return nil, err
	}
	return h.Get(ctx, "draft")
}

// Publish 把当前草稿校验后发布，返回已发布版本。
func (h *Home) Publish(ctx context.Context) (*HomeView, error) {
	draft, err := h.Get(ctx, "draft")
	if err != nil {
		return nil, err
	}
	if err := validateHomeConfig(&draft.Config); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(draft.Config)
	if err != nil {
		return nil, err
	}
	if err := h.store.Publish(ctx, string(raw)); err != nil {
		return nil, err
	}
	return h.Get(ctx, "published")
}

// decodeHomeConfig 把数据库里的 JSON 还原成配置结构。
// 空 JSON（迁移前）补一份默认值，保证前端拿到可用结构。
func decodeHomeConfig(raw string) (HomeConfig, error) {
	var cfg HomeConfig
	if strings.TrimSpace(raw) == "" || raw == "{}" {
		return defaultHomeConfig(), nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, fmt.Errorf("%w: 配置 JSON 解析失败: %v", ErrHomeInvalid, err)
	}
	return cfg, nil
}

// defaultHomeConfig 是没有任何配置时的兜底内容。
func defaultHomeConfig() HomeConfig {
	return HomeConfig{
		Order: []string{"film", "philo", "story", "rail", "teaser", "priv"},
		Rail: HomeRail{
			Eb: "The collection", Title: "臻选系列", More: "全部", Price: true,
			Items: []string{},
		},
		Teaser: HomeHotBlock{Link: "p-boutique", Hot: HomeHot{X: 12, Y: 60, W: 76, H: 30}},
		Priv:   HomeHotBlock{Link: "p-member", Hot: HomeHot{X: 10, Y: 62, W: 80, H: 26}},
	}
}

// validateHomeConfig 在保存和发布前统一校验，避免脏数据写进配置。
func validateHomeConfig(cfg *HomeConfig) error {
	if cfg == nil {
		return fmt.Errorf("%w: 配置不能为空", ErrHomeInvalid)
	}

	// film 固定在首位且不可移除；其余模块可排序、可移除
	seen := map[string]bool{}
	for i, key := range cfg.Order {
		if !homeModuleKeys[key] || seen[key] {
			return fmt.Errorf("%w: order 含未知或重复模块 %q", ErrHomeInvalid, key)
		}
		if i == 0 && key != "film" {
			return fmt.Errorf("%w: 品牌影片必须排在第一位", ErrHomeInvalid)
		}
		seen[key] = true
	}
	if len(cfg.Order) == 0 || cfg.Order[0] != "film" {
		return fmt.Errorf("%w: 必须保留品牌影片模块", ErrHomeInvalid)
	}

	// 图片与视频只允许站内相对路径或 http(s)，防止写入 javascript: 之类的地址
	if !safeHomeURL(cfg.Film.Cover) || !safeHomeURL(cfg.Film.Video) {
		return fmt.Errorf("%w: 品牌影片的图片或视频地址不合法", ErrHomeInvalid)
	}
	if !safeHomeURL(cfg.Philo.Cover) || !safeHomeURL(cfg.Story.Cover) {
		return fmt.Errorf("%w: 品牌理念/故事的图片地址不合法", ErrHomeInvalid)
	}
	if !safeHomeURL(cfg.Teaser.Cover) || !safeHomeURL(cfg.Priv.Cover) {
		return fmt.Errorf("%w: 门店/私享会员的背景图地址不合法", ErrHomeInvalid)
	}

	if !safePageLink(cfg.Teaser.Link) || !safePageLink(cfg.Priv.Link) {
		return fmt.Errorf("%w: 跳转页面不合法", ErrHomeInvalid)
	}
	if !safeHot(cfg.Teaser.Hot) || !safeHot(cfg.Priv.Hot) {
		return fmt.Errorf("%w: 点击热区坐标必须在 0~100 之间", ErrHomeInvalid)
	}

	if len(cfg.Rail.Items) > 50 {
		return fmt.Errorf("%w: 臻选系列最多选择 50 个项目", ErrHomeInvalid)
	}
	for _, id := range cfg.Rail.Items {
		if strings.TrimSpace(id) == "" || len(id) > 64 {
			return fmt.Errorf("%w: 项目 ID 不合法", ErrHomeInvalid)
		}
	}
	return nil
}

// safeHomeURL 允许相对路径和 http(s)，拒绝脚本协议。
func safeHomeURL(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return true // 未上传是合法状态
	}
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(v, "/") {
		return true
	}
	// 相对路径里不能带协议头
	return !strings.Contains(v, ":")
}

// safePageLink 校验跳转目标是不是约定的小程序页面。
func safePageLink(v string) bool {
	return v == "" || homePageKeys[v]
}

// safeHot 校验热区在图片内的百分比坐标。
func safeHot(h HomeHot) bool {
	return h.X >= 0 && h.X <= 100 && h.Y >= 0 && h.Y <= 100 &&
		h.W >= 0 && h.W <= 100 && h.H >= 0 && h.H <= 100 &&
		h.X+h.W <= 100 && h.Y+h.H <= 100
}

// formatHomeTime 统一时间格式，空时间返回空字符串。
func formatHomeTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
