// Package buildinfo 提供程序版本信息，用于健康检查和日志。
package buildinfo

import "runtime/debug"

// version 可在构建时用 -ldflags "-X duanju/server/internal/buildinfo.version=xxx" 覆盖。
var version = ""

// Version 返回程序版本：优先用构建参数，其次用 Go 记录的 git 提交号（前 12 位），都没有时返回 dev。
func Version() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	rev, dirty := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}
