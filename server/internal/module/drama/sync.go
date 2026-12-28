package drama

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// MediaDrama 媒资管理里的一部剧（由 app 层从微信接口结果转换而来）。
type MediaDrama struct {
	ID          string // 媒资剧目 ID
	Name        string
	Description string
	CoverURL    string // 临时链接
	MediaCount  int
	Playable    bool // 剧目状态正常可播
	CreatedAt   time.Time
}

// MediaSource 读取媒资剧目、下载临时链接。
type MediaSource interface {
	MediaDramas(ctx context.Context) ([]MediaDrama, error)
	Download(ctx context.Context, url string) ([]byte, error)
}

// CoverStore 按文件名保存封面，返回相对路径。
type CoverStore interface {
	Put(ctx context.Context, kind, name string, data []byte) (string, error)
}

// SyncDefaults 媒资里没有、由运营维护的字段，新剧先用默认值。
type SyncDefaults struct {
	Category     string
	FreeEpisodes int
	Price        int64
}

// SyncResult 一次同步的统计。Updated 只算内容真的变了的剧，没变的计入 Unchanged（不写库）。
type SyncResult struct {
	Created, Updated, Unchanged, Hidden, CoverFailed int
}

// Syncer 从媒资管理同步剧目。规格见 docs/specs/0004-playback-and-unlock.md「媒资同步」。
type Syncer struct {
	repo   Repo
	cat    *Catalog
	src    MediaSource
	covers CoverStore
	def    SyncDefaults
}

// NewSyncer 创建同步器。
func NewSyncer(repo Repo, cat *Catalog, src MediaSource, covers CoverStore, def SyncDefaults) *Syncer {
	return &Syncer{repo: repo, cat: cat, src: src, covers: covers, def: def}
}

// Sync 同步一次：按媒资 ID 对应本地剧目，只更新剧名、简介、集数、上下架和封面；分类、标签、免费集数、价格、热度不覆盖。
func (s *Syncer) Sync(ctx context.Context) (SyncResult, error) {
	var res SyncResult
	media, err := s.src.MediaDramas(ctx)
	if err != nil {
		return res, err
	}
	local, err := s.repo.All(ctx)
	if err != nil {
		return res, err
	}
	byMedia := map[string]Drama{}
	for _, d := range local {
		if d.MediaDramaID != "" {
			byMedia[d.MediaDramaID] = d
		}
	}
	for _, m := range media {
		old, exists := byMedia[m.ID]
		d := old
		if !exists {
			d = s.newDrama(m)
		}
		d.Title, d.Description, d.Hidden = m.Name, m.Description, !m.Playable
		if d.Hidden {
			res.Hidden++
		}
		if m.MediaCount > 0 && m.MediaCount != d.TotalEpisodes {
			d.TotalEpisodes, d.Episodes = m.MediaCount, resizeEpisodes(d.Episodes, m.MediaCount)
		}
		if d.FreeEpisodes > d.TotalEpisodes {
			d.FreeEpisodes = d.TotalEpisodes
		}
		if m.CoverURL != "" {
			if p, err := s.saveCover(ctx, m, d.Cover); err == nil {
				d.Cover = p
			} else {
				res.CoverFailed++ // 封面失败不影响其他字段，保留旧封面
			}
		}
		// 没变就不写库：Upsert 会整体覆盖并重建选集节点，每轮全量重写会给 Dgraph 带来无谓的写入和整理开销
		switch {
		case !exists:
			res.Created++
		case reflect.DeepEqual(old, d):
			res.Unchanged++
			continue
		default:
			res.Updated++
		}
		if err := s.repo.Upsert(ctx, d); err != nil {
			return res, fmt.Errorf("同步 %s: %w", m.ID, err)
		}
	}
	if res.Created+res.Updated > 0 {
		s.cat.Invalidate()
	}
	return res, nil
}

func (s *Syncer) newDrama(m MediaDrama) Drama {
	return Drama{
		ID: "m" + m.ID, Category: s.def.Category, Status: StatusFinished, FreeEpisodes: s.def.FreeEpisodes,
		Price: s.def.Price, PublishedAt: m.CreatedAt, MediaDramaID: m.ID, Tags: []string{},
	}
}

// saveCover 下载并保存封面。文件名带内容哈希：内容没变就沿用 current、不重写文件；
// 内容变了换新文件名，客户端不会被长缓存挡住看不到新封面。
func (s *Syncer) saveCover(ctx context.Context, m MediaDrama, current string) (string, error) {
	data, err := s.src.Download(ctx, m.CoverURL)
	if err != nil {
		return "", err
	}
	ext := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}[http.DetectContentType(data)]
	if ext == "" {
		return "", fmt.Errorf("封面不是图片")
	}
	sum := sha256.Sum256(data)
	name := "m" + m.ID + "-" + hex.EncodeToString(sum[:4]) + "." + ext
	if strings.HasSuffix(current, "/"+name) {
		return current, nil
	}
	return s.covers.Put(ctx, "covers", name, data)
}

// resizeEpisodes 集数变化时保留已有的时长，新增的集时长为 0（媒资时长以后按需同步）。
func resizeEpisodes(old []Episode, n int) []Episode {
	out := make([]Episode, n)
	for i := range out {
		out[i] = Episode{No: i + 1}
		if i < len(old) {
			out[i].DurationSec = old[i].DurationSec
		}
	}
	return out
}

// MediaID 媒资剧目 ID（number）转成字符串。
func MediaID(id int64) string { return strconv.FormatInt(id, 10) }
