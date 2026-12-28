// Package seed 导入示例剧目：读取 seed/dramas.json，生成示例封面，写入剧目库。
// 示例剧名除团队自有剧目外均为虚构。
package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"duanju/server/internal/module/drama"
)

// Item seed/dramas.json 里的一条。
type Item struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Category         string   `json:"category"`
	Tags             []string `json:"tags"`
	Status           string   `json:"status"`
	TotalEpisodes    int      `json:"totalEpisodes"`
	FreeEpisodes     int      `json:"freeEpisodes"`
	Price            int64    `json:"price"`
	Heat             int64    `json:"heat"`
	PublishedDaysAgo int      `json:"publishedDaysAgo"`
	Description      string   `json:"description"`
	MediaDramaID     string   `json:"mediaDramaId"`
	SrcAppID         string   `json:"srcAppid"`
}

// Load 读取示例文件，生成封面到 filesDir/covers，并写入 repo。返回导入条数。
// 如果 filesDir/samples/<id>.mp4 存在（scripts/gen-sample-media.sh 生成），作为推荐页片段。
func Load(ctx context.Context, repo drama.Repo, file, filesDir string, now time.Time) (int, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return 0, fmt.Errorf("seed: 读取 %s: %w", file, err)
	}
	var items []Item
	if err := json.Unmarshal(raw, &items); err != nil {
		return 0, fmt.Errorf("seed: 解析 %s: %w", file, err)
	}
	if err := os.MkdirAll(filepath.Join(filesDir, "covers"), 0o755); err != nil {
		return 0, err
	}
	valid := map[string]bool{}
	for _, c := range drama.Categories {
		valid[c.Key] = true
	}
	for _, it := range items {
		if !valid[it.Category] {
			return 0, fmt.Errorf("seed: %s 的分类 %q 不存在", it.ID, it.Category)
		}
		cover := "covers/" + it.ID + ".svg"
		if err := os.WriteFile(filepath.Join(filesDir, cover), []byte(CoverSVG(it.ID, it.Title, it.Category, it.TotalEpisodes)), 0o644); err != nil {
			return 0, err
		}
		preview := ""
		if _, err := os.Stat(filepath.Join(filesDir, "samples", it.ID+".mp4")); err == nil {
			preview = "samples/" + it.ID + ".mp4"
		}
		eps := make([]drama.Episode, it.TotalEpisodes)
		for i := range eps {
			eps[i] = drama.Episode{No: i + 1, DurationSec: 70 + (i*37)%80}
		}
		d := drama.Drama{
			ID: it.ID, Title: it.Title, Cover: cover, Description: it.Description, Category: it.Category, Tags: it.Tags,
			Status: it.Status, TotalEpisodes: it.TotalEpisodes, FreeEpisodes: it.FreeEpisodes, Price: it.Price, Heat: it.Heat,
			PublishedAt: now.AddDate(0, 0, -it.PublishedDaysAgo), MediaDramaID: it.MediaDramaID, SrcAppID: it.SrcAppID,
			Preview: preview, Episodes: eps,
		}
		if err := repo.Upsert(ctx, d); err != nil {
			return 0, fmt.Errorf("seed: 写入 %s: %w", it.ID, err)
		}
	}
	return len(items), nil
}
