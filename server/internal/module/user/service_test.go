package user

import (
	"context"
	"errors"
	"strings"
	"testing"

	"duanju/server/internal/httpx"
)

func TestUpdateProfile(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryRepo(), "http://x/files/avatars/")
	u, err := svc.LoginByOpenID(ctx, "o1", "")
	if err != nil {
		t.Fatal(err)
	}
	str := func(s string) *string { return &s }

	got, err := svc.UpdateProfile(ctx, u.ID, ProfilePatch{Nickname: str("  追剧小能手 "), AvatarURL: str("http://x/files/avatars/a.png")})
	if err != nil || got.Nickname != "追剧小能手" || got.AvatarURL != "http://x/files/avatars/a.png" {
		t.Fatalf("得到 %+v %v", got, err)
	}

	bad := map[string]ProfilePatch{
		"空昵称":    {Nickname: str("   ")},
		"昵称太长":   {Nickname: str(strings.Repeat("剧", MaxNicknameLen+1))},
		"外部头像地址": {AvatarURL: str("https://evil.example.com/a.png")},
	}
	for name, p := range bad {
		if _, err := svc.UpdateProfile(ctx, u.ID, p); !errors.Is(err, httpx.ErrBadRequest) {
			t.Errorf("%s：应返回 400，得到 %v", name, err)
		}
	}

	if _, err := svc.Get(ctx, "nope"); !errors.Is(err, httpx.ErrUnauthorized) {
		t.Errorf("不存在的用户应返回 401，得到 %v", err)
	}
}
