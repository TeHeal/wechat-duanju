package unlock

import (
	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// Handler 播放相关接口。
type Handler struct{ svc *Service }

// NewHandler 创建处理器。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// GetPlayTicket GET /dramas/{id}/play
func (h *Handler) GetPlayTicket(c *gin.Context, id string, params openapi.GetPlayTicketParams) {
	no := 0
	if params.SerialNo != nil {
		no = *params.SerialNo
	}
	t, err := h.svc.Ticket(c.Request.Context(), httpx.UserID(c), id, no)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	out := openapi.PlayTicket{
		DramaId: t.MediaDramaID, SrcAppid: t.SrcAppID, LockData: t.LockData, FreeEpisodes: t.FreeEpisodes,
		TotalEpisodes: t.TotalEpisodes, Price: int(t.Price), ExpireAt: int(t.ExpireAt.Unix()),
	}
	if t.SerialNo > 0 {
		out.SerialNo = &t.SerialNo
	}
	httpx.OK(c, out)
}

// GetEpisodeAccess GET /dramas/{id}/episodes/{no}/access
func (h *Handler) GetEpisodeAccess(c *gin.Context, id string, no int) {
	a, err := h.svc.Check(c.Request.Context(), httpx.UserID(c), id, no)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAccess(a))
}

// UnlockEpisode POST /dramas/{id}/episodes/{no}/unlock
func (h *Handler) UnlockEpisode(c *gin.Context, id string, no int) {
	a, err := h.svc.Buy(c.Request.Context(), httpx.UserID(c), c.ClientIP(), id, no)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAccess(a))
}

func toAccess(a Access) openapi.EpisodeAccess {
	out := openapi.EpisodeAccess{SerialNo: a.SerialNo, CanPlay: a.CanPlay, LockData: a.LockData, Price: int(a.Price)}
	if a.Balance != nil {
		b := int(*a.Balance)
		out.Balance = &b
	}
	return out
}
