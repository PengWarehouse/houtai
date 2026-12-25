package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"goProject/internal/service"
	"goProject/pkg/httpx"
)

// HomeService 声明 handler 需要的首页装修能力，由 service.Home 实现。
type HomeService interface {
	Get(ctx context.Context, version string) (*service.HomeView, error)
	Save(ctx context.Context, cfg *service.HomeConfig) (*service.HomeView, error)
	Publish(ctx context.Context) (*service.HomeView, error)
}

// getHome 处理 GET /api/home/decoration?version=draft|published。
func (s *Server) getHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "首页装修服务未配置")
		return
	}
	view, err := s.home.Get(r.Context(), r.URL.Query().Get("version"))
	if err != nil {
		s.writeHomeError(w, "get_home", err)
		return
	}
	httpx.OK(w, view)
}

// saveHome 处理 PUT /api/home/decoration，整体保存草稿配置。
func (s *Server) saveHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "首页装修服务未配置")
		return
	}
	var cfg service.HomeConfig
	if !decodeJSON(w, r, &cfg) {
		return
	}
	view, err := s.home.Save(r.Context(), &cfg)
	if err != nil {
		s.writeHomeError(w, "save_home", err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "草稿已保存",
		Data:    view,
	})
}

// publishHome 处理 POST /api/home/decoration/publish，把草稿发布为线上版本。
func (s *Server) publishHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "首页装修服务未配置")
		return
	}
	view, err := s.home.Publish(r.Context())
	if err != nil {
		s.writeHomeError(w, "publish_home", err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "发布成功",
		Data:    view,
	})
}

// writeHomeError 把业务错误统一翻译成 HTTP 状态码与提示。
func (s *Server) writeHomeError(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, service.ErrHomeInvalid), errors.Is(err, service.ErrHomeVersion):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("home handler failed", "action", action, "err", err)
		httpx.Error(w, http.StatusInternalServerError, "服务器内部错误")
	}
}
