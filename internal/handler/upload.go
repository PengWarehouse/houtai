package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"goProject/internal/service"
	"goProject/pkg/httpx"
)

// UploadService 声明 handler 需要的文件上传能力，由 service.Upload 实现。
type UploadService interface {
	SaveImage(filename string, data []byte) (string, error)
	SaveVideo(filename string, data []byte) (string, error)
	List() ([]service.UploadedFile, error)
	MaxBodyBytes() int64
	Dir() string
	PublicPrefix() string
}

// uploadImage 处理 POST /api/upload/image，表单字段名为 file。
func (s *Server) uploadImage(w http.ResponseWriter, r *http.Request) {
	s.receiveUpload(w, r, "image")
}

// uploadVideo 处理 POST /api/upload/video，表单字段名为 file。
func (s *Server) uploadVideo(w http.ResponseWriter, r *http.Request) {
	s.receiveUpload(w, r, "video")
}

// receiveUpload 读取单个上传文件，交给 service 保存后返回可访问 URL。
func (s *Server) receiveUpload(w http.ResponseWriter, r *http.Request, kind string) {
	if s.upload == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "上传服务未配置")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.upload.MaxBodyBytes())
	file, header, err := r.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Error(w, http.StatusBadRequest, "文件超过大小限制")
		} else {
			httpx.Error(w, http.StatusBadRequest, "请选择要上传的文件")
		}
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		slog.Error("read upload failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "读取文件失败")
		return
	}

	var url string
	if kind == "video" {
		url, err = s.upload.SaveVideo(header.Filename, data)
	} else {
		url, err = s.upload.SaveImage(header.Filename, data)
	}
	if err != nil {
		s.writeUploadError(w, "upload_"+kind, err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Envelope{
		Code:    httpx.CodeSuccess,
		Message: "上传成功",
		Data:    map[string]string{"url": url, "name": header.Filename},
	})
}

// listUploads 处理 GET /api/upload/files，返回历史素材，供装修页素材库选用。
func (s *Server) listUploads(w http.ResponseWriter, r *http.Request) {
	if s.upload == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "上传服务未配置")
		return
	}
	items, err := s.upload.List()
	if err != nil {
		slog.Error("list uploads failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "读取素材库失败")
		return
	}
	httpx.OK(w, map[string]any{"items": items})
}

// writeUploadError 把上传错误翻译成 HTTP 状态码。
func (s *Server) writeUploadError(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, service.ErrUploadType), errors.Is(err, service.ErrUploadSize):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("upload handler failed", "action", action, "err", err)
		httpx.Error(w, http.StatusInternalServerError, "上传失败")
	}
}
