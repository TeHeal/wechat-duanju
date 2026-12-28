//go:build integration

// 集成测试：把 app 包里所有接口流程测试换到真实的 Dgraph + Redis 上再跑一遍。
// 用法（在 server/ 下，先 docker compose -f ../deploy/docker-compose.yml up -d）：
//
//	APP_DGRAPH_ADDR=127.0.0.1:9080 APP_REDIS_ADDR=127.0.0.1:6379 go test -tags=integration ./internal/app/
//
// 连接参数和平时一样从 config.yaml / APP_ 环境变量读取。登录、支付固定用开发桩；每个测试登录成全新的用户，
// 所以可以在已有数据的开发库上反复运行（会覆盖示例剧目 d01–d16）。不要指向线上库。
package app

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"duanju/server/internal/config"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/platform/dgraph"
	"duanju/server/internal/seed"
)

func init() { newDeps = integrationDeps }

var integ struct {
	once sync.Once
	deps Deps
	err  error
}

func integrationDeps(t *testing.T) Deps {
	integ.once.Do(func() { integ.deps, integ.err = buildIntegration() })
	if integ.err != nil {
		t.Fatalf("连接真实 Dgraph/Redis 失败：%v", integ.err)
	}
	return integ.deps
}

func buildIntegration() (Deps, error) {
	cfg, err := config.Load()
	if err != nil {
		return Deps{}, err
	}
	if cfg.IsRelease() {
		return Deps{}, os.ErrPermission // 绝不在发布配置上跑
	}
	dir, err := os.MkdirTemp("", "duanju-it")
	if err != nil {
		return Deps{}, err
	}
	cfg.App.Store = "dgraph"
	cfg.App.PublicURL = "http://127.0.0.1:8088"
	cfg.App.SeedFile = "../../seed/dramas.json"
	cfg.Storage.Dir = dir
	cfg.Wechat.AppSecret = "" // 登录桩
	cfg.Wechat.AppID = "wx_test"
	cfg.Wechat.MediaSyncMinutes = 0
	cfg.Pay.AppKey = "" // 支付桩

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := dgraph.Open(dgraph.Config{Addr: cfg.Dgraph.Addr, Namespace: cfg.Dgraph.Namespace, User: cfg.Dgraph.User, Password: cfg.Dgraph.Password})
	if err != nil {
		return Deps{}, err
	}
	defer db.Close()
	if _, err := db.ApplySteps(ctx, drama.Schema); err != nil {
		return Deps{}, err
	}
	if _, err := seed.Load(ctx, drama.NewDgraphRepo(db), cfg.App.SeedFile, cfg.Storage.Dir, time.Now()); err != nil {
		return Deps{}, err
	}
	deps, _, err := Build(ctx, cfg, zap.NewNop()) // 连接随测试进程结束关闭
	return deps, err
}
