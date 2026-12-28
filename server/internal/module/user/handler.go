package user

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// FileSaver 保存上传文件，返回对外地址。
type FileSaver interface {
	Save(ctx context.Context, kind, namePrefix, ext string, data []byte) (string, error)
}

// Handler 用户相关接口。
type Handler struct {
	svc   *Service
	files FileSaver
}

// NewHandler 创建接口处理器。
func NewHandler(svc *Service, files FileSaver) *Handler { return &Handler{svc: svc, files: files} }

// ToAPI 转成接口返回的结构（不含 openid）。
func ToAPI(u User) openapi.User {
	return openapi.User{Id: u.ID, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, CreatedAt: u.CreatedAt}
}

// GetMe GET /me
func (h *Handler) GetMe(c *gin.Context) {
	u, err := h.svc.Get(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, ToAPI(u))
}

// UpdateMyProfile PUT /me/profile
func (h *Handler) UpdateMyProfile(c *gin.Context) {
	var req openapi.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, fmt.Errorf("%w: 请求格式不对", httpx.ErrBadRequest))
		return
	}
	u, err := h.svc.UpdateProfile(c.Request.Context(), httpx.UserID(c), ProfilePatch{Nickname: req.Nickname, AvatarURL: req.AvatarUrl})
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, ToAPI(u))
}

// MaxAvatarBytes 头像文件大小上限。
const MaxAvatarBytes = 2 << 20

var avatarTypes = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

// UploadAvatar POST /me/avatar（multipart，字段 file）
func (h *Handler) UploadAvatar(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.HandleError(c, fmt.Errorf("%w: 没有收到图片", httpx.ErrBadRequest))
		return
	}
	if fh.Size > MaxAvatarBytes {
		httpx.HandleError(c, fmt.Errorf("%w: 图片不能超过 2MB", httpx.ErrBadRequest))
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxAvatarBytes+1))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	if len(data) > MaxAvatarBytes {
		httpx.HandleError(c, fmt.Errorf("%w: 图片不能超过 2MB", httpx.ErrBadRequest))
		return
	}
	// 按文件内容判断类型，不信扩展名和请求头
	ext, ok := avatarTypes[http.DetectContentType(data)]
	if !ok {
		httpx.HandleError(c, fmt.Errorf("%w: 只支持 JPG、PNG、WebP 图片", httpx.ErrBadRequest))
		return
	}
	url, err := h.files.Save(c.Request.Context(), "avatars", httpx.UserID(c), ext, data)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, openapi.Avatar{Url: url})
}
