package drama

import (
	"context"
	"errors"
	"testing"
	"time"

	"duanju/server/internal/httpx"
)

var now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func newTestService(t *testing.T, ds ...Drama) *Service {
	t.Helper()
	repo := NewMemoryRepo()
	for _, d := range ds {
		if err := repo.Upsert(context.Background(), d); err != nil {
			t.Fatal(err)
		}
	}
	s := NewService(NewCatalog(repo, time.Minute))
	s.now = func() time.Time { return now }
	return s
}

func dr(id, cat, status string, heat int64, daysAgo int, tags ...string) Drama {
	return Drama{ID: id, Title: "剧" + id, Category: cat, Status: status, Heat: heat, PublishedAt: now.AddDate(0, 0, -daysAgo), Tags: tags}
}

func ids(p Page) []string {
	out := make([]string, len(p.Items))
	for i, c := range p.Items {
		out[i] = c.Drama.ID
	}
	return out
}

func eq(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: 得到 %v，期望 %v", name, got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("%s: 得到 %v，期望 %v", name, got, want)
		}
	}
}

func sample(t *testing.T) *Service {
	return newTestService(t,
		dr("a", "sweet", StatusFinished, 1000, 100),
		dr("b", "sweet", StatusOngoing, 900, 2, "重生"),
		dr("c", "urban", StatusFinished, 800, 60),
		dr("d", "suspense", StatusOngoing, 100, 40),
		dr("e", "urban", StatusFinished, 50, 200),
	)
}

func TestListTabs(t *testing.T) {
	s := sample(t)
	ctx := context.Background()
	p, _ := s.List(ctx, TabRanking, "", "", 0)
	eq(t, "排行", ids(p), []string{"a", "b", "c", "d", "e"})
	p, _ = s.List(ctx, TabFeatured, "", "", 0)
	eq(t, "精选（新剧加权）", ids(p), []string{"b", "a", "c", "d", "e"})
	p, _ = s.List(ctx, TabNew, "", "", 0)
	eq(t, "新剧", ids(p), []string{"b", "d", "c", "a", "e"})
	p, _ = s.List(ctx, TabFinished, "", "", 0)
	eq(t, "完结", ids(p), []string{"a", "c", "e"})
	p, _ = s.List(ctx, TabRanking, "urban", "", 0)
	eq(t, "分类", ids(p), []string{"c", "e"})
	if _, err := s.List(ctx, "bad", "", "", 0); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("未知页签应报参数错误，得到 %v", err)
	}
}

func TestBadges(t *testing.T) {
	s := sample(t)
	p, _ := s.List(context.Background(), TabRanking, "", "", 0)
	got := map[string]string{}
	for _, c := range p.Items {
		got[c.Drama.ID] = c.Badge
	}
	want := map[string]string{"a": BadgeHot, "b": BadgeNew, "c": BadgeHot, "d": BadgeNone, "e": BadgeFinished}
	for id, b := range want {
		if got[id] != b {
			t.Errorf("%s 的角标 %q，期望 %q", id, got[id], b)
		}
	}
}

func TestPagination(t *testing.T) {
	s := sample(t)
	ctx := context.Background()
	p1, _ := s.List(ctx, TabRanking, "", "", 2)
	eq(t, "第一页", ids(p1), []string{"a", "b"})
	p2, _ := s.List(ctx, TabRanking, "", p1.NextCursor, 2)
	eq(t, "第二页", ids(p2), []string{"c", "d"})
	p3, _ := s.List(ctx, TabRanking, "", p2.NextCursor, 2)
	eq(t, "第三页", ids(p3), []string{"e"})
	if p3.NextCursor != "" {
		t.Errorf("最后一页游标应为空，得到 %q", p3.NextCursor)
	}
	if _, err := s.List(ctx, TabRanking, "", "x", 2); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("坏游标应报参数错误，得到 %v", err)
	}
}

func TestSearch(t *testing.T) {
	s := newTestService(t,
		dr("x", "urban", StatusFinished, 1000, 100, "重生"),
		Drama{ID: "y", Title: "重生之路", Category: "sweet", Heat: 10, PublishedAt: now.AddDate(0, 0, -100)},
		dr("z", "sweet", StatusFinished, 500, 100),
	)
	ctx := context.Background()
	p, _ := s.Search(ctx, "重生", "", 0)
	eq(t, "剧名命中优先", ids(p), []string{"y", "x"})
	p, _ = s.Search(ctx, "甜宠", "", 0)
	eq(t, "按分类名", ids(p), []string{"z", "y"})
	p, _ = s.Search(ctx, "  ", "", 0)
	if len(p.Items) != 0 {
		t.Error("空关键词应返回空")
	}
}

func TestGetAndTheater(t *testing.T) {
	s := sample(t)
	ctx := context.Background()
	if _, err := s.Get(ctx, "nope"); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("应 404，得到 %v", err)
	}
	banners, cats, err := s.Theater(ctx)
	if err != nil || len(banners) != 5 || banners[0].Drama.ID != "b" {
		t.Fatalf("横幅 %v %v", banners, err)
	}
	var keys []string
	for _, c := range cats {
		keys = append(keys, c.Key)
	}
	eq(t, "只列出有剧的分类，按固定顺序", keys, []string{"sweet", "urban", "suspense"})
}
