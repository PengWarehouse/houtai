package handler

import (
	"context"
	"net/http"

	"goProject/internal/service"
	"goProject/pkg/httpx"
)

// ShopService 声明 handler 需要的门店能力，由 service.Shop 实现。
type ShopService interface {
	CreateShop(ctx context.Context, in service.ShopDetail) (int64, error)
	UpdateShop(ctx context.Context, in service.ShopDetail) (int64, error)
	DeleteShop(ctx context.Context, in service.ShopDetail) (int64, error)
}

// createShop 处理 POST /api/shops，需登录。
func (s *Server) createShop(w http.ResponseWriter, r *http.Request) {
	if s.shop == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "门店服务未配置")
		return
	}

	var req service.ShopDetail
	if !decodeJSON(w, r, &req) {
		return
	}

	id, err := s.shop.CreateShop(r.Context(), req)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	httpx.JSON(w, http.StatusCreated, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "新增成功",
		Data:    map[string]int64{"id": id},
	})
}

// updateShop 处理 POST /api/updateShop，需登录。
func (s *Server) updateShop(w http.ResponseWriter, r *http.Request) {
	if s.shop == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "门店服务未配置")
		return
	}

	var req service.ShopDetail
	if !decodeJSON(w, r, &req) {
		return
	}

	id, err := s.shop.UpdateShop(r.Context(), req)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "修改成功",
		Data:    map[string]int64{"id": id},
	})
}

// deleteShop 处理 POST /api/deleteShop，需登录。
func (s *Server) deleteShop(w http.ResponseWriter, r *http.Request) {
	if s.shop == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "门店服务未配置")
		return
	}

	var req service.ShopDetail
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.ID == "" {
		httpx.Error(w, http.StatusBadRequest, "ID 不能为空")
		return
	}

	id, err := s.shop.DeleteShop(r.Context(), req)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "删除成功",
		Data:    map[string]int64{"id": id},
	})
}
