package wechat

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func TestCompressSerials(t *testing.T) {
	got := CompressSerials([]bool{true, true, false, true, false, false})
	want := []SerialItem{{1, 2, 1}, {3, 3, 2}, {4, 4, 1}, {5, 6, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("得到 %v，期望 %v", got, want)
	}
	if CompressSerials(nil) != nil {
		t.Error("空列表应返回 nil")
	}
}

func TestLockKey(t *testing.T) {
	sk := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef")) // 24 个字符
	k, _ := LockKey(sk, LockKeyString)
	if string(k) != sk[:16] {
		t.Errorf("string 模式应取字符串前 16 字节，得到 %q", k)
	}
	k, _ = LockKey(sk, LockKeyDecoded)
	if string(k) != "0123456789abcdef" {
		t.Errorf("decoded 模式应取解码后的字节，得到 %q", k)
	}
	k, _ = LockKey("short", LockKeyString)
	if len(k) != 16 || string(k[:5]) != "short" || k[15] != 0 {
		t.Errorf("不足 16 字节应补零，得到 %v", k)
	}
	if _, err := LockKey("", LockKeyString); err != ErrNoSessionKey {
		t.Errorf("空 session_key 应报 ErrNoSessionKey，得到 %v", err)
	}
}

func TestEncryptRoundTrip(t *testing.T) {
	key, _ := LockKey("abcdefghijklmnopqrstuvwx", LockKeyString)
	in := LockData{OpenID: "o1", SrcAppID: "wx1", DramaID: "100001", SerialList: CompressSerials([]bool{true, false}), DataExpireAt: 1700000000}
	s, err := EncryptLockData(in, key)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := base64.StdEncoding.DecodeString(s); len(raw)%16 != 0 {
		t.Fatal("密文应为 16 字节的整数倍")
	}
	out, err := DecryptLockData(s, key)
	if err != nil || !reflect.DeepEqual(in, out) {
		t.Fatalf("解密不一致：%v %v", out, err)
	}
	other, _ := LockKey("zzzzzzzzzzzzzzzz", LockKeyString)
	if _, err := DecryptLockData(s, other); err == nil {
		t.Error("用错误的密钥不应解出合法明文")
	}
}
