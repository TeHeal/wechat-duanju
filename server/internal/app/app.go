// Package app 是组装根：创建依赖、注册路由、启动和优雅关闭 HTTP 服务。
package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"duanju/server/internal/config"
)

// App 一个运行中的服务实例。
type App struct {
	cfg     *config.Config
	log     *zap.Logger
	srv     *http.Server
	closers []func()
	jobs    []func(context.Context)
}

// New 根据配置创建依赖（数据库、缓存、微信客户端）并组装服务。
func New(ctx context.Context, cfg *config.Config, log *zap.Logger) (*App, error) {
	if cfg.IsRelease() {
		gin.SetMode(gin.ReleaseMode)
	}
	deps, closers, err := Build(ctx, cfg, log)
	if err != nil {
		return nil, err
	}
	router, err := NewRouter(log, deps)
	if err != nil {
		for _, c := range closers {
			c()
		}
		return nil, err
	}
	return &App{
		cfg:     cfg,
		log:     log,
		closers: closers,
		jobs:    deps.Jobs,
		// 不设 WriteTimeout：/files 下有推荐页的视频片段，大文件写出可能较久
		srv: &http.Server{Addr: cfg.App.Addr, Handler: router, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second},
	}, nil
}

// Run 启动 HTTP 服务，ctx 取消后在 10 秒内优雅关闭，再释放数据库等连接。
func (a *App) Run(ctx context.Context) error {
	defer func() {
		for _, c := range a.closers {
			c()
		}
	}()
	for _, job := range a.jobs {
		go job(ctx)
	}
	errCh := make(chan error, 1)
	go func() {
		a.log.Info("HTTP 服务启动", zap.String("addr", a.srv.Addr), zap.String("mode", a.cfg.App.Mode), zap.String("store", a.cfg.App.Store))
		if err := a.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	a.log.Info("正在关闭 HTTP 服务")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.srv.Shutdown(shutdownCtx)
}
