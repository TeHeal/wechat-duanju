package app

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"go.uber.org/zap"

	"duanju/server/internal/config"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/module/follow"
	"duanju/server/internal/module/health"
	"duanju/server/internal/module/member"
	"duanju/server/internal/module/unlock"
	"duanju/server/internal/module/user"
	"duanju/server/internal/module/wallet"
	"duanju/server/internal/platform/dgraph"
	"duanju/server/internal/platform/files"
	"duanju/server/internal/platform/redisx"
	"duanju/server/internal/platform/wechat"
	"duanju/server/internal/seed"
)

// Deps 路由需要的全部处理器。
type Deps struct {
	// TrustedProxies 见 config.AppConfig.TrustedProxies
	TrustedProxies []string
	Signer         *auth.Signer
	FilesDir       string
	Health         *health.Handler
	Auth           *auth.Handler
	User           *user.Handler
	Drama          *drama.Handler
	Unlock         *unlock.Handler
	Wallet         *wallet.Handler
	Follow         *follow.Handler
	Member         *member.Handler
	// Jobs 后台任务（媒资同步等），服务启动时各开一个 goroutine，ctx 取消时退出
	Jobs []func(context.Context)
}

// stores 各模块的数据实现：Dgraph/Redis 或进程内存。
type stores struct {
	users       user.Repo
	sessionKeys auth.SessionKeyStore
	dramas      drama.Repo
	unlocks     unlock.Repo
	txns        wallet.Repo
	follows     follow.Repo
	members     member.Repo
}

func memoryStores() stores {
	return stores{users: user.NewMemoryRepo(), sessionKeys: auth.NewMemorySessionKeys(), dramas: drama.NewMemoryRepo(), unlocks: unlock.NewMemoryRepo(), txns: wallet.NewMemoryRepo(), follows: follow.NewMemoryRepo(), members: member.NewMemoryRepo()}
}

func openStores(ctx context.Context, cfg *config.Config) (stores, []func(), error) {
	db, err := dgraph.Open(dgraph.Config{Addr: cfg.Dgraph.Addr, Namespace: cfg.Dgraph.Namespace, User: cfg.Dgraph.User, Password: cfg.Dgraph.Password})
	if err != nil {
		return stores{}, nil, err
	}
	if _, err := db.ApplySteps(ctx, user.Schema, drama.Schema, unlock.Schema, wallet.Schema, follow.Schema, member.Schema); err != nil {
		db.Close()
		return stores{}, nil, err
	}
	rdb, err := redisx.Open(ctx, redisx.Config{Addr: cfg.Redis.Addr, Password: cfg.Redis.Password, DB: cfg.Redis.DB})
	if err != nil {
		db.Close()
		return stores{}, nil, err
	}
	closers := []func(){db.Close, func() { _ = rdb.Close() }}
	return stores{users: user.NewDgraphRepo(db), sessionKeys: auth.NewRedisSessionKeys(rdb), dramas: drama.NewDgraphRepo(db), unlocks: unlock.NewDgraphRepo(db), txns: wallet.NewDgraphRepo(db), follows: follow.NewDgraphRepo(db), members: member.NewDgraphRepo(db)}, closers, nil
}

// Build 按配置创建依赖。返回的 closers 在服务退出时调用。
func Build(ctx context.Context, cfg *config.Config, log *zap.Logger) (Deps, []func(), error) {
	var st stores
	var closers []func()
	if cfg.MemoryStore() {
		log.Warn("使用内存存储：数据只在进程内，重启即丢失（仅限本地调试）")
		st = memoryStores()
		if err := loadSeed(ctx, cfg, st.dramas, log); err != nil {
			return Deps{}, nil, err
		}
	} else {
		var err error
		st, closers, err = openStores(ctx, cfg)
		if err != nil {
			return Deps{}, nil, err
		}
	}

	wxClient := wechat.NewClient(cfg.Wechat.AppID, cfg.Wechat.AppSecret)
	var wx wechat.Authenticator = wxClient
	if cfg.WechatStub() {
		log.Warn("未配置 wechat.app_secret：使用登录桩，所有人都会登录成同一个开发用户")
		wx = wechat.DevStub{}
	}

	store := files.NewLocal(cfg.Storage.Dir, cfg.App.PublicURL)
	signer := auth.NewSigner(cfg.JWT.Secret, time.Duration(cfg.JWT.TTLHours)*time.Hour)
	users := user.NewService(st.users, store.URLPrefix("avatars"))
	catalog := drama.NewCatalog(st.dramas, 5*time.Minute) // 媒资同步后会主动失效，定期刷新只是兜底
	dramas := drama.NewService(catalog)
	xpay := &wechat.XPay{C: wxClient, AppKey: cfg.Pay.AppKey, Env: cfg.Pay.Env, OfferID: cfg.Pay.OfferID}
	var coins wallet.Coins = xpayCoins{xpay}
	var cashier member.Cashier = xpayCashier{xpay}
	if cfg.PayStub() {
		log.Warn("未配置 pay.app_key：泡泡与会员使用开发桩，充值、开通直接到账（仅限本地调试）")
		coins = wallet.NewDevCoins()
		cashier = member.DevCashier{}
	}
	wallets := wallet.NewService(st.txns, coins, users, st.sessionKeys, cfg.Pay.CoinRatio)
	follows := follow.NewService(st.follows, dramas)
	unlocks := unlock.NewService(st.unlocks, wallets, dramas, users, st.sessionKeys, cfg.Wechat.LockKey, cfg.Wechat.AppID)
	unlocks.UseHistory(follows)
	members := member.NewService(st.members, cashier, users, st.sessionKeys)
	unlocks.UseMembers(members)
	dramaAPI := drama.NewHandler(dramas, cfg.App.PublicURL+"/files/")
	var jobs []func(context.Context)
	if !cfg.WechatStub() && cfg.Wechat.MediaSyncMinutes > 0 {
		syncer := drama.NewSyncer(st.dramas, catalog, mediaSource{wxClient}, store, drama.SyncDefaults{
			Category: cfg.Wechat.MediaDefaultCategory, FreeEpisodes: mediaDefaultFree, Price: mediaDefaultPrice,
		})
		jobs = append(jobs, mediaSyncJob(syncer, time.Duration(cfg.Wechat.MediaSyncMinutes)*time.Minute, log))
	}

	return Deps{
		TrustedProxies: cfg.App.TrustedProxies,
		Signer:         signer,
		FilesDir:       store.Dir(),
		Health:         health.New(log),
		Auth:           auth.NewHandler(auth.NewService(wx, users, st.sessionKeys, signer)),
		User:           user.NewHandler(users, store),
		Drama:          dramaAPI,
		Jobs:           jobs,
		Unlock:         unlock.NewHandler(unlocks),
		Wallet:         wallet.NewHandler(wallets),
		Follow:         follow.NewHandler(follows, dramaAPI.APICard),
		Member:         member.NewHandler(members),
	}, closers, nil
}

// NewMemoryDeps 全内存依赖（测试用）。seedFile 为空时不导入示例剧目。
func NewMemoryDeps(filesDir, seedFile string) Deps {
	cfg := &config.Config{
		App:     config.AppConfig{Mode: "debug", Store: "memory", PublicURL: "http://127.0.0.1:8088", SeedFile: seedFile},
		JWT:     config.JWTConfig{Secret: "test-secret-test-secret-test-secret", TTLHours: 1},
		Wechat:  config.WechatConfig{AppID: "wx_test", LockKey: "string"},
		Pay:     config.PayConfig{Env: 1, CoinRatio: 100},
		Storage: config.StorageConfig{Dir: filesDir},
	}
	d, _, err := Build(context.Background(), cfg, zap.NewNop())
	if err != nil {
		panic(err) // 内存模式不会失败
	}
	return d
}

// loadSeed 内存模式启动时导入示例剧目；文件不存在只告警。
func loadSeed(ctx context.Context, cfg *config.Config, repo drama.Repo, log *zap.Logger) error {
	if cfg.App.SeedFile == "" {
		return nil
	}
	n, err := seed.Load(ctx, repo, cfg.App.SeedFile, cfg.Storage.Dir, time.Now())
	switch {
	case errors.Is(err, fs.ErrNotExist):
		log.Warn("没有找到示例剧目文件，剧场为空", zap.String("file", cfg.App.SeedFile))
		return nil
	case err != nil:
		return err
	}
	log.Info("已导入示例剧目", zap.Int("count", n))
	return nil
}
