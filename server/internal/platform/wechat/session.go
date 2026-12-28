// Package wechat 封装微信服务端接口：登录凭证校验、稳定版 access_token、媒资管理、播放器解锁数据加密。
package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Session code2Session 的结果。
type Session struct {
	OpenID     string
	UnionID    string
	SessionKey string
}

// 登录失败的分类：code 无效（用户需重新登录）/ 微信接口暂时不可用。
var (
	ErrInvalidCode = errors.New("wechat: code 无效或已使用")
	ErrUnavailable = errors.New("wechat: 接口暂时不可用")
)

// Authenticator 用 wx.login 的 code 换取用户身份。
type Authenticator interface {
	Code2Session(ctx context.Context, code string) (Session, error)
}

// Client 调用微信服务端接口。
type Client struct {
	AppID     string
	AppSecret string
	BaseURL   string // 默认 https://api.weixin.qq.com，测试时可替换
	HTTP      *http.Client
	tokens    tokenCache
}

// NewClient 创建客户端。
func NewClient(appID, appSecret string) *Client {
	return &Client{AppID: appID, AppSecret: appSecret, BaseURL: "https://api.weixin.qq.com", HTTP: &http.Client{Timeout: 5 * time.Second, Transport: newTransport()}}
}

// newTransport 默认 Transport 对每个域名只保留 2 条空闲连接，并发调微信接口时多出的请求要重新握手 TLS。
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 64
	t.MaxIdleConnsPerHost = 32
	t.IdleConnTimeout = 90 * time.Second
	return t
}

type code2SessionResp struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// Code2Session 文档：https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html
func (c *Client) Code2Session(ctx context.Context, code string) (Session, error) {
	q := url.Values{}
	q.Set("appid", c.AppID)
	q.Set("secret", c.AppSecret)
	q.Set("js_code", code)
	q.Set("grant_type", "authorization_code")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/sns/jscode2session?"+q.Encode(), nil)
	if err != nil {
		return Session{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Session{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	var r code2SessionResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Session{}, fmt.Errorf("%w: 解析响应: %v", ErrUnavailable, err)
	}
	switch r.ErrCode {
	case 0:
		if r.OpenID == "" || r.SessionKey == "" {
			return Session{}, fmt.Errorf("%w: 响应缺少 openid", ErrUnavailable)
		}
		return Session{OpenID: r.OpenID, UnionID: r.UnionID, SessionKey: r.SessionKey}, nil
	case 40029, 40163, 40226: // code 无效 / 已使用 / 高风险用户被拦截
		return Session{}, fmt.Errorf("%w (errcode %d)", ErrInvalidCode, r.ErrCode)
	default: // -1 系统繁忙、45011 频率限制等
		return Session{}, fmt.Errorf("%w (errcode %d: %s)", ErrUnavailable, r.ErrCode, r.ErrMsg)
	}
}

// DevStub 开发用登录桩：不调用微信，所有 code 都登录成同一个开发用户。只在 debug 且未配置 AppSecret 时使用。
// 例外：code 形如 "dev:xxx" 时登录成独立的用户 dev_xxx（自动化测试用，每个测试一个干净的用户）。
type DevStub struct{}

// Code2Session 返回固定的开发用户。
func (DevStub) Code2Session(_ context.Context, code string) (Session, error) {
	if code == "" {
		return Session{}, ErrInvalidCode
	}
	openID := "dev_openid"
	if rest, ok := strings.CutPrefix(code, "dev:"); ok && rest != "" {
		openID = "dev_" + rest
	}
	return Session{OpenID: openID, SessionKey: "ZGV2X3Nlc3Npb25fa2V5MTI="}, nil
}
