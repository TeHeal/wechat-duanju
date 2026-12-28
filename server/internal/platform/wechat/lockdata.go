package wechat

import (
	"bytes"
	"crypto/aes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// SerialItem 播放器解锁状态的一段连续区间（含两端）。
type SerialItem struct {
	Start  int `json:"start_serial_no"`
	End    int `json:"end_serial_no"`
	Status int `json:"status"` // 1 已解锁，2 未解锁
}

// 解锁状态。
const (
	SerialUnlocked = 1
	SerialLocked   = 2
)

// LockData 播放器解锁数据明文（官方 LockDataReq）。见 docs/wechat/player-plugin.md「解锁数据加密」。
type LockData struct {
	OpenID       string       `json:"openid"`
	SrcAppID     string       `json:"src_appid"`
	DramaID      string       `json:"drama_id"`
	SerialList   []SerialItem `json:"serial_list"`
	DataExpireAt int64        `json:"data_expire_at"`
}

// 密钥取法：官方只说"session_key 的前 16 字节，不足补零"，没说清是 base64 字符串还是解码后的字节，做成可配置。
const (
	LockKeyString  = "string"  // 取 session_key 字符串的前 16 个字节
	LockKeyDecoded = "decoded" // 取 base64 解码后的前 16 个字节
)

// ErrNoSessionKey 没有可用的 session_key（用户需要重新登录）。
var ErrNoSessionKey = errors.New("wechat: 缺少 session_key")

// LockKey 由 session_key 推出 AES-128 密钥。
func LockKey(sessionKey, mode string) ([]byte, error) {
	if sessionKey == "" {
		return nil, ErrNoSessionKey
	}
	raw := []byte(sessionKey)
	if mode == LockKeyDecoded {
		b, err := base64.StdEncoding.DecodeString(sessionKey)
		if err != nil {
			return nil, fmt.Errorf("wechat: session_key 不是 base64: %w", err)
		}
		raw = b
	}
	key := make([]byte, aes.BlockSize)
	copy(key, raw)
	return key, nil
}

// EncryptLockData AES-128-ECB + PKCS#7，输出标准 base64。
func EncryptLockData(d LockData, key []byte) (string, error) {
	plain, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	plain = append(plain, bytes.Repeat([]byte{byte(pad)}, pad)...)
	out := make([]byte, len(plain))
	for i := 0; i < len(plain); i += aes.BlockSize { // ECB：逐块独立加密（播放器协议规定，不是我们的选择）
		block.Encrypt(out[i:i+aes.BlockSize], plain[i:i+aes.BlockSize])
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

// DecryptLockData 解密（测试与排障用）。
func DecryptLockData(s string, key []byte) (LockData, error) {
	var d LockData
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return d, err
	}
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return d, errors.New("wechat: 密文长度不对")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return d, err
	}
	out := make([]byte, len(data))
	for i := 0; i < len(data); i += aes.BlockSize {
		block.Decrypt(out[i:i+aes.BlockSize], data[i:i+aes.BlockSize])
	}
	pad := int(out[len(out)-1])
	if pad < 1 || pad > aes.BlockSize {
		return d, errors.New("wechat: 填充不对")
	}
	err = json.Unmarshal(out[:len(out)-pad], &d)
	return d, err
}

// CompressSerials 把每集是否解锁压缩成连续区间。unlocked[i] 表示第 i+1 集。
func CompressSerials(unlocked []bool) []SerialItem {
	var out []SerialItem
	for i, u := range unlocked {
		st := SerialLocked
		if u {
			st = SerialUnlocked
		}
		if n := len(out); n > 0 && out[n-1].Status == st {
			out[n-1].End = i + 1
			continue
		}
		out = append(out, SerialItem{Start: i + 1, End: i + 1, Status: st})
	}
	return out
}
