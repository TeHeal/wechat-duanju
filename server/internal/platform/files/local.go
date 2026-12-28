// Package files 保存用户上传的文件。当前实现存服务器本地目录，通过 /files/ 对外提供；以后可换对象存储。
package files

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Local 本地目录存储。
type Local struct {
	dir       string
	publicURL string
}

// NewLocal dir 为保存目录，publicURL 为本服务对外地址（不带 /api/v1）。
func NewLocal(dir, publicURL string) *Local {
	return &Local{dir: dir, publicURL: strings.TrimRight(publicURL, "/")}
}

// Dir 保存目录（路由用它提供静态文件）。
func (l *Local) Dir() string { return l.dir }

// URLPrefix 某一类文件的地址前缀，例如 http://host/files/avatars/。
func (l *Local) URLPrefix(kind string) string { return l.publicURL + "/files/" + kind + "/" }

// Save 保存文件，返回对外地址。kind 为子目录（如 avatars），name 前缀通常是用户 ID。
func (l *Local) Save(_ context.Context, kind, namePrefix, ext string, data []byte) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%s.%s", namePrefix, hex.EncodeToString(b), ext)
	dir := filepath.Join(l.dir, kind)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("files: 创建目录: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return "", fmt.Errorf("files: 写入: %w", err)
	}
	return l.URLPrefix(kind) + name, nil
}

// Put 用固定文件名保存（覆盖同名文件），返回相对于文件服务的路径，例如 covers/m100001.jpg。
func (l *Local) Put(_ context.Context, kind, name string, data []byte) (string, error) {
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return "", fmt.Errorf("files: 文件名不合法 %q", name)
	}
	dir := filepath.Join(l.dir, kind)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		return "", err
	}
	return kind + "/" + name, nil
}
