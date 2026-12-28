package follow

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/drama"
)

// fakeDramas 可改总集数、可下架的剧目表。
type fakeDramas map[string]*drama.Drama

func (f fakeDramas) Get(_ context.Context, id string) (drama.Card, error) {
	d, ok := f[id]
	if !ok {
		return drama.Card{}, fmt.Errorf("%w: 不存在", httpx.ErrNotFound)
	}
	return drama.Card{Drama: d}, nil
}

func (f fakeDramas) GetMany(ctx context.Context, ids []string) (map[string]drama.Card, error) {
	out := map[string]drama.Card{}
	for _, id := range ids {
		if c, err := f.Get(ctx, id); err == nil {
			out[id] = c
		}
	}
	return out, nil
}

func newSvc(ds fakeDramas) *Service {
	s := NewService(NewMemoryRepo(), ds)
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	n := 0
	s.now = func() time.Time { n++; return base.Add(time.Duration(n) * time.Minute) }
	return s
}

func dramas(ids ...string) fakeDramas {
	ds := fakeDramas{}
	for _, id := range ids {
		ds[id] = &drama.Drama{ID: id, TotalEpisodes: 20}
	}
	return ds
}

func ids(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Card.Drama.ID
	}
	return out
}

func TestFollowIdempotentAndUpdateFirst(t *testing.T) {
	ctx := context.Background()
	ds := dramas("a", "b", "c")
	s := newSvc(ds)
	for _, id := range []string{"a", "b", "c", "a"} {
		if r, err := s.SetFollow(ctx, "u", id, true); err != nil || !r.Following {
			t.Fatalf("追剧 %s: %+v %v", id, r, err)
		}
	}
	list, _, _ := s.Follows(ctx, "u", "", 0)
	if got := fmt.Sprint(ids(list)); got != "[c b a]" {
		t.Fatalf("按追剧时间倒序，重复追剧不改变时间：%s", got)
	}
	ds["a"].TotalEpisodes = 25 // a 更新了
	list, _, _ = s.Follows(ctx, "u", "", 0)
	if got := fmt.Sprint(ids(list)); got != "[a c b]" || !list[0].HasUpdate || list[1].HasUpdate {
		t.Fatalf("有更新的排前面：%s %+v", got, list)
	}
	if err := s.Report(ctx, "u", "a", 25); err != nil {
		t.Fatal(err)
	}
	list, _, _ = s.Follows(ctx, "u", "", 0)
	if list[0].Card.Drama.ID == "a" && list[0].HasUpdate {
		t.Errorf("看过最新集后不再算有更新 %+v", list[0])
	}
	if r, _ := s.SetFollow(ctx, "u", "b", false); r.Following {
		t.Error("取消追剧")
	}
	if r, err := s.SetFollow(ctx, "u", "b", false); err != nil || r.Following {
		t.Errorf("重复取消也成功 %v", err)
	}
	delete(ds, "c") // 下架
	list, _, _ = s.Follows(ctx, "u", "", 0)
	if got := fmt.Sprint(ids(list)); got != "[a]" {
		t.Errorf("下架的剧不出现：%s", got)
	}
	if _, err := s.SetFollow(ctx, "u", "zzz", true); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("不存在的剧 404，得到 %v", err)
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	ds := dramas("a", "b")
	s := newSvc(ds)
	if err := s.Report(ctx, "u", "a", 3); err != nil {
		t.Fatal(err)
	}
	_ = s.Report(ctx, "u", "b", 1)
	_ = s.Report(ctx, "u", "a", 5) // 覆盖旧记录并排到最前
	list, _, _ := s.History(ctx, "u", "", 0)
	if got := fmt.Sprint(ids(list)); got != "[a b]" || list[0].LastSerialNo != 5 {
		t.Fatalf("最近观看 %s %+v", got, list)
	}
	if r, _ := s.Relation(ctx, "u", "a"); r.LastSerialNo != 5 || r.Following {
		t.Errorf("关系 %+v", r)
	}
	if err := s.Report(ctx, "u", "a", 21); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("超出总集数 400，得到 %v", err)
	}
	page1, next, _ := s.History(ctx, "u", "", 1)
	page2, next2, _ := s.History(ctx, "u", next, 1)
	if len(page1) != 1 || next != "1" || len(page2) != 1 || next2 != "" {
		t.Errorf("分页 %v %q %v %q", ids(page1), next, ids(page2), next2)
	}
	if err := s.ClearHistory(ctx, "u"); err != nil {
		t.Fatal(err)
	}
	if list, _, _ := s.History(ctx, "u", "", 0); len(list) != 0 {
		t.Errorf("清空后为空 %v", ids(list))
	}
}

func TestHistoryCap(t *testing.T) {
	ctx := context.Background()
	ds := fakeDramas{}
	for i := range MaxHistory + 3 {
		ds[fmt.Sprintf("d%03d", i)] = &drama.Drama{TotalEpisodes: 10}
	}
	s := newSvc(ds)
	for i := range MaxHistory + 3 {
		if err := s.Report(ctx, "u", fmt.Sprintf("d%03d", i), 1); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.repo.Watches(ctx, "u", 1000)
	if err != nil || len(list) != MaxHistory || list[len(list)-1].DramaID != "d003" {
		t.Fatalf("只保留最近 %d 部，最旧的被淘汰：%d 条，最后 %s", MaxHistory, len(list), list[len(list)-1].DramaID)
	}
}
