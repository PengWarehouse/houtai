package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"goProject/internal/repository"
)

// ShopDetail 是门店信息，作为对外视图与新增入参。
type ShopDetail struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Enname      string    `json:"enname"`
	City        int64     `json:"city"`
	Phone       string    `json:"phone"`
	Stime       time.Time `json:"stime"`
	Etime       time.Time `json:"etime"`
	Distance    string    `json:"distance"`
	Status      int64     `json:"status"`
	Saleproject string    `json:"saleproject"`
	Address     string    `json:"address"`
	Tostore     string    `json:"tostore"`
	Jianjian    string    `json:"jianjian"`
}

// ShopListResult 是分页结果（预留，后续加列表接口时使用）。
type ShopListResult struct {
	List  []ShopDetail `json:"list"`
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
}

// shopStore 是 Shop 需要的数据访问能力，由 repository.ShopRepository 实现。
// 这里用 repository 包的类型而非 ShopDetail，避免 repository 反向 import service 形成循环依赖。
type shopStore interface {
	Create(ctx context.Context, shop *repository.Shop) (int64, error)
	UpdateShop(ctx context.Context, shop *repository.Shop) (int64, error)
	DeleteShop(ctx context.Context, shop *repository.Shop) (int64, error)
}

// Shop 处理门店信息的业务校验。
type Shop struct {
	shops shopStore
}

// NewShop 创建 Shop。
func NewShop(shops shopStore) *Shop {
	return &Shop{shops: shops}
}

// CreateShop 校验参数后新增门店，返回新记录 ID。
func (s *Shop) CreateShop(ctx context.Context, in ShopDetail) (int64, error) {
	if name := strings.TrimSpace(in.Name); name == "" {
		return 0, errors.New("名字不能为空")
	}

	// 把 service 层的视图对象转换成 repository 层的数据结构
	return s.shops.Create(ctx, toShop(in))
}

// toShop 把 ShopDetail 转成 repository.Shop，并去除字符串两端空白。
func toShop(in ShopDetail) *repository.Shop {
	return &repository.Shop{
		Name:        strings.TrimSpace(in.Name),
		Enname:      strings.TrimSpace(in.Enname),
		City:        in.City,
		Phone:       strings.TrimSpace(in.Phone),
		Stime:       in.Stime,
		Etime:       in.Etime,
		Distance:    strings.TrimSpace(in.Distance),
		Status:      in.Status,
		Saleproject: strings.TrimSpace(in.Saleproject),
		Address:     strings.TrimSpace(in.Address),
		Tostore:     strings.TrimSpace(in.Tostore),
		Jianjian:    strings.TrimSpace(in.Jianjian),
	}
}

// UpdateShop 校验参数后更新门店，返回门店 ID。
func (s *Shop) UpdateShop(ctx context.Context, in ShopDetail) (int64, error) {
	if strings.TrimSpace(in.ID) == "" {
		return 0, errors.New("ID 不能为空")
	}
	if strings.TrimSpace(in.Name) == "" {
		return 0, errors.New("名字不能为空")
	}
	shop := toShop(in)
	shop.ID = strings.TrimSpace(in.ID)
	return s.shops.UpdateShop(ctx, shop)
}

// DeleteShop 校验 ID 后删除门店，返回被删除的门店 ID。
func (s *Shop) DeleteShop(ctx context.Context, in ShopDetail) (int64, error) {
	id := strings.TrimSpace(in.ID)
	if id == "" {
		return 0, errors.New("ID 不能为空")
	}
	if _, err := s.shops.DeleteShop(ctx, &repository.Shop{ID: id}); err != nil {
		return 0, err
	}
	n, _ := strconv.ParseInt(id, 10, 64)
	return n, nil
}
