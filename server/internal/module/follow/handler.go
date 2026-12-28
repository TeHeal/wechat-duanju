package follow

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
	"duanju/server/internal/module/drama"
)

// Handler 追剧与观看历史接口。cards 把剧卡片转成接口结构（drama.Handler.APICard），保证封面地址与剧场一致。
type Handler struct {
	svc   *Service
	cards func(drama.Card) openapi.DramaCard
}

// NewHandler 创建处理器。
func NewHandler(svc *Service, cards func(drama.Card) openapi.DramaCard) *Handler {
	return &Handler{svc: svc, cards: cards}
}

func relationAPI(r Relation) openapi.DramaRelation {
	return openapi.DramaRelation{Following: r.Following, LastSerialNo: r.LastSerialNo}
}

func (h *Handler) relation(c *gin.Context, r Relation, err error) {
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, relationAPI(r))
}

// GetDramaRelation GET /dramas/{id}/me
func (h *Handler) GetDramaRelation(c *gin.Context, id string) {
	r, err := h.svc.Relation(c.Request.Context(), httpx.UserID(c), id)
	h.relation(c, r, err)
}

// FollowDrama PUT /dramas/{id}/follow
func (h *Handler) FollowDrama(c *gin.Context, id string) {
	r, err := h.svc.SetFollow(c.Request.Context(), httpx.UserID(c), id, true)
	h.relation(c, r, err)
}

// UnfollowDrama DELETE /dramas/{id}/follow
func (h *Handler) UnfollowDrama(c *gin.Context, id string) {
	r, err := h.svc.SetFollow(c.Request.Context(), httpx.UserID(c), id, false)
	h.relation(c, r, err)
}

func (h *Handler) page(c *gin.Context, items []Item, next string, err error) {
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	out := make([]openapi.WatchItem, len(items))
	for i, it := range items {
		out[i] = openapi.WatchItem{Drama: h.cards(it.Card), LastSerialNo: it.LastSerialNo, HasUpdate: it.HasUpdate, At: int(it.At.Unix())}
	}
	httpx.OK(c, openapi.WatchPage{Items: out, NextCursor: next})
}

func paging(cursor *openapi.Cursor, limit *openapi.Limit) (string, int) {
	cur, n := "", 0
	if cursor != nil {
		cur = *cursor
	}
	if limit != nil {
		n = *limit
	}
	return cur, n
}

// ListFollows GET /me/follows
func (h *Handler) ListFollows(c *gin.Context, params openapi.ListFollowsParams) {
	cur, n := paging(params.Cursor, params.Limit)
	items, next, err := h.svc.Follows(c.Request.Context(), httpx.UserID(c), cur, n)
	h.page(c, items, next, err)
}

// ListHistory GET /me/history
func (h *Handler) ListHistory(c *gin.Context, params openapi.ListHistoryParams) {
	cur, n := paging(params.Cursor, params.Limit)
	items, next, err := h.svc.History(c.Request.Context(), httpx.UserID(c), cur, n)
	h.page(c, items, next, err)
}

// ReportWatch POST /me/history
func (h *Handler) ReportWatch(c *gin.Context) {
	var req openapi.ReportWatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, fmt.Errorf("%w: 参数不对", httpx.ErrBadRequest))
		return
	}
	if err := h.svc.Report(c.Request.Context(), httpx.UserID(c), req.DramaId, req.SerialNo); err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, nil)
}

// ClearHistory DELETE /me/history
func (h *Handler) ClearHistory(c *gin.Context) {
	if err := h.svc.ClearHistory(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, nil)
}
