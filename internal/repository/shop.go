package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// Shop 对应 shops 表的一行。
// 时间字段允许为空：service 层传来的零值 time.Time 在这里转成 NULL。
type Shop struct {
	ID          string
	Name        string
	Enname      string
	City        int64
	Phone       string
	Stime       time.Time
	Etime       time.Time
	Distance    string
	Status      int64
	Saleproject string
	Address     string
	Tostore     string
	Jianjian    string
	CreatedAt   time.Time
}

// ShopRepository 提供 shops 表的数据访问。
type ShopRepository struct {
	store *Store
}

// NewShopRepository 创建 ShopRepository。
func NewShopRepository(store *Store) *ShopRepository {
	return &ShopRepository{store: store}
}

// nullableTime 把零值 time.Time 转成 nil，避免写入 DATETIME 时报错。
func nullableTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// Create 新增一条门店记录，返回自增 ID。
func (r *ShopRepository) Create(ctx context.Context, shop *Shop) (int64, error) {
	res, err := r.store.DB().ExecContext(ctx,
		`INSERT INTO shops
			(name, enname, city, phone, stime, etime, distance, status, saleproject, address, tostore, jianjian)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		shop.Name, shop.Enname, shop.City, shop.Phone,
		nullableTime(shop.Stime), nullableTime(shop.Etime),
		shop.Distance, shop.Status, shop.Saleproject, shop.Address, shop.Tostore, shop.Jianjian)
	if err != nil {
		return 0, fmt.Errorf("新增门店失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("读取新增门店 ID 失败: %w", err)
	}
	return id, nil
}

// UpdateShop 更新一条门店记录，返回门店 ID。
func (r *ShopRepository) UpdateShop(ctx context.Context, shop *Shop) (int64, error) {
	_, err := r.store.DB().ExecContext(ctx,
		`UPDATE shops SET name=?, enname=?, city=?, phone=?, stime=?, etime=?,
		 distance=?, status=?, saleproject=?, address=?, tostore=?, jianjian=?
		 WHERE id=?`,
		shop.Name, shop.Enname, shop.City, shop.Phone,
		nullableTime(shop.Stime), nullableTime(shop.Etime),
		shop.Distance, shop.Status, shop.Saleproject, shop.Address,
		shop.Tostore, shop.Jianjian, shop.ID)
	if err != nil {
		return 0, fmt.Errorf("修改门店失败: %w", err)
	}
	id, _ := strconv.ParseInt(shop.ID, 10, 64)
	return id, nil
}

// DeleteShop 删除一条门店记录。
func (r *ShopRepository) DeleteShop(ctx context.Context, shop *Shop) (int64, error) {
	res, err := r.store.DB().ExecContext(ctx,
		`DELETE FROM shops WHERE id = ?`, shop.ID)
	if err != nil {
		return 0, fmt.Errorf("删除门店失败: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("读取删除结果失败: %w", err)
	}
	if affected == 0 {
		return 0, fmt.Errorf("删除门店失败: 记录不存在")
	}
	return 0, nil
}
