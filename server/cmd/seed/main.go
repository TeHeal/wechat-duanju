// 示例剧目导入：读取 app.seed_file，生成示例封面，写入 Dgraph（同 ID 覆盖）。
// 用法（在 server/ 下）：go run ./cmd/seed
// 内存模式不需要这一步，启动时会自动导入。
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"duanju/server/internal/config"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/platform/dgraph"
	"duanju/server/internal/seed"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "导入失败:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.MemoryStore() {
		return fmt.Errorf("内存模式启动时会自动导入，不需要运行 seed")
	}
	if cfg.IsRelease() {
		return fmt.Errorf("发布模式禁止导入示例剧目")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := dgraph.Open(dgraph.Config{Addr: cfg.Dgraph.Addr, Namespace: cfg.Dgraph.Namespace, User: cfg.Dgraph.User, Password: cfg.Dgraph.Password})
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.ApplySteps(ctx, drama.Schema); err != nil {
		return err
	}
	n, err := seed.Load(ctx, drama.NewDgraphRepo(db), cfg.App.SeedFile, cfg.Storage.Dir, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("已导入 %d 部示例剧目\n", n)
	return nil
}
