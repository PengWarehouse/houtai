package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 上传相关的业务错误。
var (
	ErrUploadType = errors.New("不支持的文件类型")
	ErrUploadSize = errors.New("文件超过大小限制")
)

// 允许的文件扩展名。SVG 未列入：作为 <img> 引用虽可用，但内联打开有脚本风险。
var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
var videoExts = map[string]bool{".mp4": true, ".mov": true, ".m4v": true, ".webm": true}

// UploadedFile 是素材库列表里的一条记录。
type UploadedFile struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Kind      string `json:"kind"`
	CreatedAt string `json:"created_at"`
}

// Upload 负责把上传的文件写到本地目录，并列出历史素材。
type Upload struct {
	dir       string
	maxImage  int64
	maxVideo  int64
	publicURL string
}

// NewUpload 创建上传服务。dir 是磁盘目录，publicURL 是对外访问前缀。
func NewUpload(dir, publicURL string, maxImageMB, maxVideoMB int) *Upload {
	if maxImageMB <= 0 {
		maxImageMB = 10
	}
	if maxVideoMB <= 0 {
		maxVideoMB = 100
	}
	return &Upload{
		dir:       dir,
		publicURL: strings.TrimRight(publicURL, "/"),
		maxImage:  int64(maxImageMB) * 1024 * 1024,
		maxVideo:  int64(maxVideoMB) * 1024 * 1024,
	}
}

// Dir 返回文件保存目录，供 handler 挂载静态文件服务。
func (u *Upload) Dir() string {
	return u.dir
}

// PublicPrefix 返回对外访问前缀，供 handler 注册静态文件路由。
func (u *Upload) PublicPrefix() string {
	return u.publicURL
}

// MaxBodyBytes 返回允许的请求体上限，handler 用它限制 multipart 大小。
func (u *Upload) MaxBodyBytes() int64 {
	max := u.maxVideo
	if u.maxImage > max {
		max = u.maxImage
	}
	return max + 1024*1024 // 给表单字段留 1MB 余量
}

// SaveImage 保存图片，返回可访问的 URL。
func (u *Upload) SaveImage(filename string, data []byte) (string, error) {
	return u.save(filename, data, imageExts, u.maxImage, "image")
}

// SaveVideo 保存视频，返回可访问的 URL。
func (u *Upload) SaveVideo(filename string, data []byte) (string, error) {
	return u.save(filename, data, videoExts, u.maxVideo, "video")
}

// save 按「年月/随机文件名」落盘，避免同名覆盖和目录遍历。
func (u *Upload) save(filename string, data []byte, allowed map[string]bool, max int64, kind string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filepath.Base(filename)))
	if !allowed[ext] {
		return "", ErrUploadType
	}
	if int64(len(data)) > max {
		return "", ErrUploadSize
	}

	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	name := hex.EncodeToString(buf) + ext

	sub := time.Now().Format("200601")
	dir := filepath.Join(u.dir, sub)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return "", err
	}
	return u.publicURL + "/" + sub + "/" + name, nil
}

// List 列出最近上传的图片和视频，按时间倒序，最多 200 个，供装修页素材库选用。
func (u *Upload) List() ([]UploadedFile, error) {
	items := make([]UploadedFile, 0)
	entries, err := os.ReadDir(u.dir)
	if errors.Is(err, os.ErrNotExist) {
		return items, nil // 还没上传过任何文件
	}
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			u.appendFile(&items, filepath.Join(u.dir, entry.Name()), entry.Name())
			continue
		}
		subEntries, err := os.ReadDir(filepath.Join(u.dir, entry.Name()))
		if err != nil {
			continue
		}
		for _, sub := range subEntries {
			if sub.IsDir() {
				continue
			}
			u.appendFile(&items, filepath.Join(u.dir, entry.Name(), sub.Name()), entry.Name()+"/"+sub.Name())
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	if len(items) > 200 {
		items = items[:200]
	}
	return items, nil
}

// appendFile 把单个磁盘文件转成素材库记录，非图片/视频直接忽略。
func (u *Upload) appendFile(items *[]UploadedFile, fullPath, relPath string) {
	ext := strings.ToLower(filepath.Ext(fullPath))
	kind := ""
	switch {
	case imageExts[ext]:
		kind = "image"
	case videoExts[ext]:
		kind = "video"
	default:
		return
	}
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return
	}
	*items = append(*items, UploadedFile{
		Name:      filepath.Base(fullPath),
		URL:       u.publicURL + "/" + filepath.ToSlash(relPath),
		Size:      info.Size(),
		Kind:      kind,
		CreatedAt: info.ModTime().Format(time.RFC3339),
	})
}

// uploadErrorStatus 把上传错误翻译成 HTTP 状态码，供 handler 使用。
func uploadErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrUploadType):
		return 400
	case errors.Is(err, ErrUploadSize), errors.Is(err, fs.ErrInvalid):
		return 400
	default:
		return 500
	}
}

// uploadErrorMessage 给上传错误补上人类可读的说明。
func uploadErrorMessage(err error) string {
	if errors.Is(err, ErrUploadType) {
		return fmt.Sprintf("%s（仅支持 jpg/png/gif/webp/mp4/mov/webm）", err)
	}
	return err.Error()
}
