package drama

import (
	"strings"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// Handler 剧目相关接口。
type Handler struct {
	svc *Service
	// filesBase 文件服务前缀（如 http://host/files/），用于把相对路径的封面、片段转成完整地址
	filesBase string
}

// NewHandler 创建接口处理器。
func NewHandler(svc *Service, filesBase string) *Handler {
	return &Handler{svc: svc, filesBase: strings.TrimRight(filesBase, "/") + "/"}
}

func (h *Handler) url(p string) string {
	if p == "" || strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return p
	}
	return h.filesBase + strings.TrimLeft(p, "/")
}

// APICard 剧卡片转成接口结构（追剧、历史等其他模块的列表也用它，保证封面地址一致）。
func (h *Handler) APICard(c Card) openapi.DramaCard {
	d := c.Drama
	tags := d.Tags
	if tags == nil {
		tags = []string{}
	}
	return openapi.DramaCard{
		Id: d.ID, Title: d.Title, CoverUrl: h.url(d.Cover), Tags: tags,
		Status: openapi.DramaCardStatus(d.Status), TotalEpisodes: d.TotalEpisodes, Heat: int(d.Heat),
		Badge: openapi.DramaCardBadge(c.Badge),
	}
}

func (h *Handler) page(p Page) openapi.DramaPage {
	items := make([]openapi.DramaCard, len(p.Items))
	for i, c := range p.Items {
		items[i] = h.APICard(c)
	}
	return openapi.DramaPage{Items: items, NextCursor: p.NextCursor}
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// GetTheater GET /theater
func (h *Handler) GetTheater(c *gin.Context) {
	banners, cats, err := h.svc.Theater(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	out := openapi.Theater{Banners: make([]openapi.DramaCard, len(banners)), Categories: make([]openapi.Category, len(cats))}
	for i, b := range banners {
		out.Banners[i] = h.APICard(b)
	}
	for i, cat := range cats {
		out.Categories[i] = openapi.Category{Key: cat.Key, Name: cat.Name}
	}
	httpx.OK(c, out)
}

// ListDramas GET /dramas
func (h *Handler) ListDramas(c *gin.Context, params openapi.ListDramasParams) {
	p, err := h.svc.List(c.Request.Context(), string(deref(params.Tab)), deref(params.Category), deref(params.Cursor), deref(params.Limit))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, h.page(p))
}

// SearchDramas GET /dramas/search
func (h *Handler) SearchDramas(c *gin.Context, params openapi.SearchDramasParams) {
	p, err := h.svc.Search(c.Request.Context(), params.Q, deref(params.Cursor), deref(params.Limit))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, h.page(p))
}

// GetDrama GET /dramas/{id}
func (h *Handler) GetDrama(c *gin.Context, id string) {
	card, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	d := card.Drama
	base := h.APICard(card)
	eps := make([]openapi.Episode, len(d.Episodes))
	for i, e := range d.Episodes {
		eps[i] = openapi.Episode{No: e.No, Free: e.No <= d.FreeEpisodes, DurationSec: e.DurationSec}
	}
	httpx.OK(c, openapi.DramaDetail{
		Id: base.Id, Title: base.Title, CoverUrl: base.CoverUrl, Tags: base.Tags, TotalEpisodes: base.TotalEpisodes, Heat: base.Heat,
		Status: openapi.DramaDetailStatus(base.Status), Badge: openapi.DramaDetailBadge(base.Badge),
		Description: d.Description, Category: d.Category, FreeEpisodes: d.FreeEpisodes, Price: int(d.Price),
		MediaDramaId: d.MediaDramaID, SrcAppid: d.SrcAppID, Episodes: eps,
	})
}

// GetFeed GET /feed
func (h *Handler) GetFeed(c *gin.Context, params openapi.GetFeedParams) {
	p, err := h.svc.Feed(c.Request.Context(), deref(params.Cursor), deref(params.Limit))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	items := make([]openapi.FeedClip, len(p.Items))
	for i, card := range p.Items {
		d := card.Drama
		items[i] = openapi.FeedClip{
			Id: d.ID + "-1", Drama: h.APICard(card), EpisodeNo: 1,
			VideoUrl: h.url(d.Preview), PosterUrl: h.url(d.Cover), Description: d.Description,
		}
	}
	httpx.OK(c, openapi.FeedPage{Items: items, NextCursor: p.NextCursor})
}
