package wechat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MediaDrama 媒资管理里的一部剧（getdrama / listdramas 的 drama_info，只取我们用到的字段）。
// cover_url 是临时链接，不要存库。文档见 docs/wechat/media-assets.md。
type MediaDrama struct {
	DramaID     int64  `json:"drama_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CoverURL    string `json:"cover_url"`
	MediaCount  int    `json:"media_count"`
	Status      int    `json:"status"` // 0 正常可播、1 审核中、2 审核失败、3 平台下架
	CreateTime  int64  `json:"create_time"`
}

// MediaDramaPlayable 剧目状态：正常可播。
const MediaDramaPlayable = 0

const (
	mediaPageSize = 100
	mediaMaxPages = 50 // 最多 5000 部，防止接口异常时死循环
)

// vod 调用 /wxa/sec/vod/<api>；access_token 失效时重新获取并重试一次。
func (c *Client) vod(ctx context.Context, api string, req any, out interface{ err(string) error }) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		tok, err := c.AccessToken(ctx)
		if err != nil {
			return err
		}
		if err := c.doJSON(ctx, c.BaseURL+"/wxa/sec/vod/"+api+"?access_token="+tok, body, out); err != nil {
			return err
		}
		err = out.err(api)
		if tokenInvalid(err) && attempt == 0 {
			c.dropToken()
			continue
		}
		return err
	}
}

type listDramasResp struct {
	apiError
	List []MediaDrama `json:"drama_info_list"`
}

// AllMediaDramas 拉取全部剧目（listdramas 分页，返回条数小于页大小时结束）。
func (c *Client) AllMediaDramas(ctx context.Context) ([]MediaDrama, error) {
	var all []MediaDrama
	for page := 0; page < mediaMaxPages; page++ {
		var r listDramasResp
		if err := c.vod(ctx, "listdramas", map[string]int{"offset": page * mediaPageSize, "limit": mediaPageSize}, &r); err != nil {
			return nil, err
		}
		all = append(all, r.List...)
		if len(r.List) < mediaPageSize {
			return all, nil
		}
	}
	return all, nil
}

// maxDownload 下载封面的大小上限。
const maxDownload = 5 << 20

// Download 下载临时链接（封面等）。
func (c *Client) Download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: 下载 HTTP %d", ErrUnavailable, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxDownload {
		return nil, fmt.Errorf("wechat: 文件超过 %d 字节", maxDownload)
	}
	return data, nil
}
