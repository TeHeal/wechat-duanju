// Package archtest 用测试强制检查代码结构规则（见 server/AGENTS.md）。
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "duanju/server/"

// forbidden 左边目录里的代码不能 import 右边的包（前缀匹配）。
var forbidden = map[string][]string{
	"internal/platform":  {"internal/module", "internal/app", "internal/httpx"},
	"internal/httpx":     {"internal/module", "internal/app", "internal/platform"},
	"internal/config":    {"internal/module", "internal/app", "internal/platform", "internal/httpx"},
	"internal/buildinfo": {"internal/"},
	"internal/gen":       {"internal/"},
	"internal/module":    {"internal/app"},
}

func TestDependencyDirection(t *testing.T) {
	root := ".."
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for dir, banned := range forbidden {
			if !strings.HasPrefix(rel, dir+"/") {
				continue
			}
			for _, imp := range f.Imports {
				p, _ := strconv.Unquote(imp.Path.Value)
				for _, b := range banned {
					if strings.HasPrefix(p, modulePath+b) && !strings.HasPrefix(p, modulePath+dir) {
						t.Errorf("%s 不能 import %s（规则：%s 不依赖 %s）", rel, p, dir, b)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
