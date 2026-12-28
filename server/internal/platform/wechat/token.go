package wechat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// tokenCache 进程内缓存的 access_token（稳定版）。单实例部署够用；多实例时改放 Redis。
type tokenCache struct {
	mu  sync.Mutex
	val string
	exp time.Time
}

// tokenEarly 提前多久重新获取（平台在过期前 5 分钟换新 token）。
const tokenEarly = 5 * time.Minute

// AccessToken 获取稳定版 access_token，带缓存。文档见 docs/wechat/media-assets.md「access_token（稳定版）」。
func (c *Client) AccessToken(ctx context.Context) (string, error) {
	c.tokens.mu.Lock()
	defer c.tokens.mu.Unlock()
	if c.tokens.val != "" && time.Now().Before(c.tokens.exp) {
		return c.tokens.val, nil
	}
	body, _ := json.Marshal(map[string]any{"grant_type": "client_credential", "appid": c.AppID, "secret": c.AppSecret})
	var r struct {
		apiError
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := c.doJSON(ctx, c.BaseURL+"/cgi-bin/stable_token", body, &r); err != nil {
		return "", err
	}
	if err := r.err("stable_token"); err != nil {
		return "", err
	}
	if r.AccessToken == "" {
		return "", fmt.Errorf("%w: stable_token 没有返回 access_token", ErrUnavailable)
	}
	ttl := time.Duration(r.ExpiresIn)*time.Second - tokenEarly
	if ttl < time.Minute {
		ttl = time.Minute
	}
	c.tokens.val, c.tokens.exp = r.AccessToken, time.Now().Add(ttl)
	return c.tokens.val, nil
}

func (c *Client) dropToken() {
	c.tokens.mu.Lock()
	c.tokens.val = ""
	c.tokens.mu.Unlock()
}

// apiError 微信接口通用的错误字段。
type apiError struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func (e apiError) err(api string) error {
	if e.ErrCode == 0 {
		return nil
	}
	return &APIError{API: api, Code: e.ErrCode, Msg: e.ErrMsg}
}

// APIError 微信接口返回的业务错误。
type APIError struct {
	API  string
	Code int
	Msg  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wechat: %s errcode %d: %s", e.API, e.Code, e.Msg)
}

// tokenInvalid access_token 无效或过期，需要重新获取。
func tokenInvalid(err error) bool {
	e, ok := err.(*APIError)
	return ok && (e.Code == 40001 || e.Code == 42001 || e.Code == 40014)
}

func (c *Client) doJSON(ctx context.Context, url string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: HTTP %d", ErrUnavailable, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: 解析响应: %v", ErrUnavailable, err)
	}
	return nil
}
