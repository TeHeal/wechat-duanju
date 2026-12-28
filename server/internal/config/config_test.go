package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaultsAndEnvOverride(t *testing.T) {
	t.Setenv("APP_CONFIG_FILE", filepath.Join(t.TempDir(), "config.yaml"))
	if err := os.WriteFile(os.Getenv("APP_CONFIG_FILE"), []byte("redis:\n  db: 5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_APP_ADDR", ":9999")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Redis.DB != 5 {
		t.Errorf("redis.db = %d, 想要 5（来自文件）", cfg.Redis.DB)
	}
	if cfg.App.Addr != ":9999" {
		t.Errorf("app.addr = %q, 想要 :9999（来自环境变量）", cfg.App.Addr)
	}
	if cfg.App.Mode != "debug" {
		t.Errorf("app.mode = %q, 想要默认值 debug", cfg.App.Mode)
	}
}

func TestLoadBrokenFileFails(t *testing.T) {
	f := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(f, []byte("redis: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG_FILE", f)
	if _, err := Load(); err == nil {
		t.Fatal("配置文件格式错误时应该报错")
	}
}

func TestValidateRelease(t *testing.T) {
	good := Config{
		App:    AppConfig{Mode: "release", Store: "dgraph", PublicURL: "https://api.example.com"},
		JWT:    JWTConfig{Secret: strings.Repeat("x", 32)},
		Wechat: WechatConfig{AppID: "wx0", AppSecret: "s"},
		Pay:    PayConfig{OfferID: "o", AppKey: "k", Env: 0, CoinRatio: 100},
	}
	if err := good.Validate(); err != nil {
		t.Fatalf("合法配置被拒绝: %v", err)
	}

	cases := map[string]func(c *Config){
		"默认 JWT 密钥":    func(c *Config) { c.JWT.Secret = DefaultJWTSecret },
		"JWT 密钥太短":     func(c *Config) { c.JWT.Secret = "short" },
		"缺少 AppSecret": func(c *Config) { c.Wechat.AppSecret = "" },
		"未知模式":         func(c *Config) { c.App.Mode = "prod" },
		"支付沙箱":         func(c *Config) { c.Pay.Env = 1 },
		"缺少支付密钥":       func(c *Config) { c.Pay.AppKey = "" },
		"兑换比例为 0":      func(c *Config) { c.Pay.CoinRatio = 0 },
		"对外地址是本机":      func(c *Config) { c.App.PublicURL = "http://127.0.0.1:8088" },
		"对外地址不是 https": func(c *Config) { c.App.PublicURL = "http://api.example.com" },
	}
	for name, mutate := range cases {
		c := good
		mutate(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: 应该报错", name)
		}
	}
}

func TestTrustedProxiesFromEnv(t *testing.T) {
	f := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(f, []byte("app:\n  mode: debug\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG_FILE", f)
	t.Setenv("APP_APP_TRUSTED_PROXIES", "172.30.0.0/16,10.0.0.1")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.App.TrustedProxies) != 2 || cfg.App.TrustedProxies[0] != "172.30.0.0/16" {
		t.Fatalf("trusted_proxies = %v", cfg.App.TrustedProxies)
	}
}
