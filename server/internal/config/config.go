// Package config 加载配置：config.yaml + APP_ 前缀的环境变量覆盖（点号换成下划线，如 APP_REDIS_DB）。
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// DefaultJWTSecret 占位的 JWT 密钥，发布模式下禁止使用。
const DefaultJWTSecret = "change-me-in-production"

// Config 全部配置。新增字段时必须在 setDefaults 里登记默认值，否则环境变量覆盖不进来。
type Config struct {
	App     AppConfig     `mapstructure:"app"`
	Log     LogConfig     `mapstructure:"log"`
	JWT     JWTConfig     `mapstructure:"jwt"`
	Wechat  WechatConfig  `mapstructure:"wechat"`
	Dgraph  DgraphConfig  `mapstructure:"dgraph"`
	Redis   RedisConfig   `mapstructure:"redis"`
	Storage StorageConfig `mapstructure:"storage"`
	Pay     PayConfig     `mapstructure:"pay"`
}

// PayConfig 微信虚拟支付（代币模式）。AppKey 是密钥，只放本地配置或环境变量 APP_PAY_APP_KEY。
type PayConfig struct {
	OfferID string `mapstructure:"offer_id"`
	AppKey  string `mapstructure:"app_key"` // 与 Env 对应：沙箱 AppKey 或现网 AppKey
	Env     int    `mapstructure:"env"`     // 0 现网，1 沙箱；发布模式必须是 0
	// CoinRatio 1 元 = 多少泡泡，必须与公众平台代币配置一致（发布后不能改）
	CoinRatio int64 `mapstructure:"coin_ratio"`
}

// AppConfig 服务本身。
type AppConfig struct {
	Mode string `mapstructure:"mode"` // debug 或 release
	Addr string `mapstructure:"addr"` // HTTP 监听地址，如 :8088
	// Store 数据存储：dgraph（默认）或 memory（进程内存，只允许 debug，用于没有数据库时本地调试）
	Store string `mapstructure:"store"`
	// PublicURL 对外访问本服务的地址（不带 /api/v1），用于生成头像等文件的完整地址
	PublicURL string `mapstructure:"public_url"`
	// SeedFile 示例剧目文件。内存模式启动时自动导入；Dgraph 模式用 go run ./cmd/seed 导入
	SeedFile string `mapstructure:"seed_file"`
	// TrustedProxies 信任的反向代理网段（如 Caddy 所在网段），只有来自这些地址的 X-Forwarded-For 才被采用；空表示不信任任何代理
	TrustedProxies []string `mapstructure:"trusted_proxies"`
}

// StorageConfig 上传文件的本地存储。
type StorageConfig struct {
	Dir string `mapstructure:"dir"`
}

// LogConfig 日志。
type LogConfig struct {
	Level string `mapstructure:"level"` // debug / info / warn / error
}

// JWTConfig 登录令牌。
type JWTConfig struct {
	Secret   string `mapstructure:"secret"`
	TTLHours int    `mapstructure:"ttl_hours"`
}

// WechatConfig 小程序账号。
type WechatConfig struct {
	AppID     string `mapstructure:"app_id"`
	AppSecret string `mapstructure:"app_secret"`
	// LockKey 播放器解锁数据的密钥取法：string（session_key 字符串前 16 字节，默认）或 decoded（base64 解码后）
	LockKey string `mapstructure:"lock_key"`
	// MediaSyncMinutes 从媒资管理同步剧目的间隔（分钟），0 关闭；登录桩模式不同步
	MediaSyncMinutes int `mapstructure:"media_sync_minutes"`
	// MediaDefaultCategory 媒资新剧的默认分类（之后由运营调整）
	MediaDefaultCategory string `mapstructure:"media_default_category"`
}

// DgraphConfig 图数据库。多项目共用时请使用本项目独立的 namespace 和账号（见 ADR 0003）。
type DgraphConfig struct {
	Addr      string `mapstructure:"addr"` // gRPC 地址，如 127.0.0.1:9080
	Namespace uint64 `mapstructure:"namespace"`
	User      string `mapstructure:"user"`
	Password  string `mapstructure:"password"`
}

// RedisConfig 缓存。开发环境共用时必须用独立的 DB 编号（ADR 0003）。
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// MemoryStore 是否使用进程内存存储。
func (c *Config) MemoryStore() bool { return c.App.Store == "memory" }

// WechatStub 是否使用微信登录桩：debug 模式且没配置 AppSecret。
func (c *Config) WechatStub() bool { return !c.IsRelease() && c.Wechat.AppSecret == "" }

// PayStub debug 模式且没有配置支付密钥时，泡泡用进程内存的开发桩（充值直接到账）。
func (c *Config) PayStub() bool { return !c.IsRelease() && c.Pay.AppKey == "" }

// IsRelease 是否发布模式。
func (c *Config) IsRelease() bool { return c.App.Mode == "release" }

func setDefaults(v *viper.Viper) {
	defaults := map[string]any{
		"app.mode":                      "debug",
		"app.addr":                      ":8088",
		"app.store":                     "dgraph",
		"app.public_url":                "http://127.0.0.1:8088",
		"app.seed_file":                 "seed/dramas.json",
		"app.trusted_proxies":           []string{},
		"storage.dir":                   "./data/files",
		"log.level":                     "info",
		"jwt.secret":                    DefaultJWTSecret,
		"jwt.ttl_hours":                 72,
		"wechat.app_id":                 "",
		"wechat.app_secret":             "",
		"wechat.lock_key":               "string",
		"wechat.media_sync_minutes":     30,
		"wechat.media_default_category": "urban",
		"dgraph.addr":                   "127.0.0.1:9080",
		"dgraph.namespace":              0,
		"dgraph.user":                   "",
		"dgraph.password":               "",
		"redis.addr":                    "127.0.0.1:6379",
		"redis.password":                "",
		"redis.db":                      0,
		"pay.offer_id":                  "",
		"pay.app_key":                   "",
		"pay.env":                       1,
		"pay.coin_ratio":                100,
	}
	for k, val := range defaults {
		v.SetDefault(k, val)
	}
}

// Load 读取配置。查找顺序：环境变量 APP_CONFIG_FILE 指定的文件，否则当前目录的 config.yaml。
// 文件不存在时只用默认值和环境变量；文件存在但读不了或格式错误时报错，避免带着错误配置静默启动。
func Load() (*Config, error) {
	v := viper.New()
	if f := os.Getenv("APP_CONFIG_FILE"); f != "" {
		v.SetConfigFile(f)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("读取配置文件 %s: %w", v.ConfigFileUsed(), err)
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate 检查配置。发布模式下密钥不能是默认值或空值。
func (c *Config) Validate() error {
	if c.App.Mode != "debug" && c.App.Mode != "release" {
		return fmt.Errorf("app.mode 只能是 debug 或 release，当前是 %q", c.App.Mode)
	}
	if c.Wechat.LockKey != "" && c.Wechat.LockKey != "string" && c.Wechat.LockKey != "decoded" {
		return fmt.Errorf("wechat.lock_key 只能是 string 或 decoded，当前是 %q", c.Wechat.LockKey)
	}
	if c.Pay.Env != 0 && c.Pay.Env != 1 {
		return fmt.Errorf("pay.env 只能是 0（现网）或 1（沙箱），当前是 %d", c.Pay.Env)
	}
	if c.Pay.CoinRatio <= 0 {
		return errors.New("pay.coin_ratio 必须大于 0")
	}
	if c.App.Store != "dgraph" && c.App.Store != "memory" {
		return fmt.Errorf("app.store 只能是 dgraph 或 memory，当前是 %q", c.App.Store)
	}
	if !c.IsRelease() {
		return nil
	}
	if c.MemoryStore() {
		return errors.New("发布模式不能使用内存存储（app.store=memory）")
	}
	if !strings.HasPrefix(c.App.PublicURL, "https://") || strings.Contains(c.App.PublicURL, "127.0.0.1") || strings.Contains(c.App.PublicURL, "localhost") {
		return fmt.Errorf("发布模式的 app.public_url 必须是对外的 https 域名，当前是 %q", c.App.PublicURL)
	}
	if c.JWT.Secret == DefaultJWTSecret || len(c.JWT.Secret) < 32 {
		return errors.New("发布模式必须设置至少 32 位的 jwt.secret（或环境变量 APP_JWT_SECRET）")
	}
	if c.Wechat.AppID == "" || c.Wechat.AppSecret == "" {
		return errors.New("发布模式必须设置 wechat.app_id 和 wechat.app_secret")
	}
	if c.Pay.AppKey == "" || c.Pay.OfferID == "" || c.Pay.Env != 0 {
		return errors.New("发布模式必须设置 pay.offer_id、现网 pay.app_key，且 pay.env=0")
	}
	return nil
}
