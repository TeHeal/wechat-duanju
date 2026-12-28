package drama

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeMedia struct {
	list []MediaDrama
	img  []byte
}

func (f fakeMedia) MediaDramas(context.Context) ([]MediaDrama, error) { return f.list, nil }
func (f fakeMedia) Download(_ context.Context, url string) ([]byte, error) {
	if url == "bad" {
		return nil, errors.New("timeout")
	}
	return f.img, nil
}

type fakeCovers map[string][]byte

func (f fakeCovers) Put(_ context.Context, kind, name string, data []byte) (string, error) {
	f[kind+"/"+name] = data
	return kind + "/" + name, nil
}

var png = []byte("\x89PNG\r\n\x1a\n0000000000")

func TestSync(t *testing.T) {
	repo := NewMemoryRepo()
	ctx := context.Background()
	_ = repo.Upsert(ctx, Drama{ID: "d01", Title: "旧名", Category: "costume", Tags: []string{"宫廷"}, FreeEpisodes: 10, Price: 40, Heat: 99,
		MediaDramaID: "100001", TotalEpisodes: 2, Episodes: []Episode{{1, 60}, {2, 70}}, Cover: "covers/d01.svg"})
	cat := NewCatalog(repo, time.Hour)
	covers := fakeCovers{}
	src := fakeMedia{img: png, list: []MediaDrama{
		{ID: "100001", Name: "改命代码", Description: "新简介", CoverURL: "u1", MediaCount: 3, Playable: true},
		{ID: "200", Name: "新剧", MediaCount: 5, Playable: false, CoverURL: "bad"},
	}}
	s := NewSyncer(repo, cat, src, covers, SyncDefaults{Category: "urban", FreeEpisodes: 10, Price: 30})
	res, err := s.Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res != (SyncResult{Created: 1, Updated: 1, Hidden: 1, CoverFailed: 1}) {
		t.Fatalf("统计 %+v", res)
	}
	all, _ := repo.All(ctx)
	got := map[string]Drama{}
	for _, d := range all {
		got[d.ID] = d
	}
	d := got["d01"]
	if d.Title != "改命代码" || d.Description != "新简介" || d.TotalEpisodes != 3 || !strings.HasPrefix(d.Cover, "covers/m100001-") || !strings.HasSuffix(d.Cover, ".png") {
		t.Errorf("已有剧应更新媒资字段：%+v", d)
	}
	if d.Category != "costume" || d.Price != 40 || d.Heat != 99 || d.FreeEpisodes != 3 || len(d.Tags) != 1 {
		t.Errorf("运营字段不应被覆盖（免费集数不超过总集数）：%+v", d)
	}
	if d.Episodes[0].DurationSec != 60 || d.Episodes[2].No != 3 {
		t.Errorf("选集 %+v", d.Episodes)
	}
	n := got["m200"]
	if !n.Hidden || n.Category != "urban" || n.FreeEpisodes != 5 || n.Price != 30 || n.Cover != "" {
		t.Errorf("新剧应按默认值建为隐藏：%+v", n)
	}
	if _, ok := covers[d.Cover]; !ok {
		t.Error("封面应转存")
	}
	list, _, _ := cat.snapshot(ctx)
	if len(list) != 1 {
		t.Errorf("隐藏的剧不应出现在目录，得到 %d 部", len(list))
	}

	// 再同步一次，媒资没变：不写库、不重写封面
	delete(covers, d.Cover)
	res, err = s.Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res != (SyncResult{Unchanged: 2, Hidden: 1, CoverFailed: 1}) {
		t.Fatalf("媒资没变时应全部跳过，统计 %+v", res)
	}
	if len(covers) != 0 {
		t.Errorf("封面内容没变不应重写：%v", covers)
	}
}
