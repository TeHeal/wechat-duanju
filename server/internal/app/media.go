package app

import (
	"context"
	"time"

	"go.uber.org/zap"

	"duanju/server/internal/module/drama"
	"duanju/server/internal/platform/wechat"
)

// 媒资新剧的默认运营字段（之后由运营调整）。
const (
	mediaDefaultFree  = 10
	mediaDefaultPrice = 5
)

// mediaSource 把微信媒资接口适配成 drama.MediaSource。
type mediaSource struct{ c *wechat.Client }

func (m mediaSource) MediaDramas(ctx context.Context) ([]drama.MediaDrama, error) {
	list, err := m.c.AllMediaDramas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]drama.MediaDrama, len(list))
	for i, d := range list {
		out[i] = drama.MediaDrama{
			ID: drama.MediaID(d.DramaID), Name: d.Name, Description: d.Description, CoverURL: d.CoverURL,
			MediaCount: d.MediaCount, Playable: d.Status == wechat.MediaDramaPlayable, CreatedAt: time.Unix(d.CreateTime, 0),
		}
	}
	return out, nil
}

func (m mediaSource) Download(ctx context.Context, url string) ([]byte, error) {
	return m.c.Download(ctx, url)
}

// mediaSyncJob 启动后立即同步一次，之后按间隔同步；失败只记日志。
func mediaSyncJob(s *drama.Syncer, every time.Duration, log *zap.Logger) func(context.Context) {
	return func(ctx context.Context) {
		run := func() {
			c, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			res, err := s.Sync(c)
			if err != nil {
				log.Warn("媒资同步失败", zap.Error(err))
				return
			}
			log.Info("媒资同步完成", zap.Int("created", res.Created), zap.Int("updated", res.Updated), zap.Int("unchanged", res.Unchanged), zap.Int("hidden", res.Hidden), zap.Int("coverFailed", res.CoverFailed))
		}
		run()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}
}
