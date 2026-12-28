package seed

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// 封面配色（渐变起止色），悬疑类固定用深色组。
var palettes = [][2]string{
	{"#FF5F8F", "#6A3DE8"},
	{"#FF9A44", "#FC3D6E"},
	{"#21D4FD", "#3A47D5"},
	{"#2AF598", "#08AEEA"},
	{"#F7B733", "#E2435B"},
	{"#FFB199", "#8E44AD"},
	{"#11998E", "#38EF7D"},
	{"#FF7EB3", "#FF758C"},
}

var darkPalettes = [][2]string{
	{"#232526", "#414345"},
	{"#141E30", "#243B55"},
}

var catLabel = map[string]string{
	"sweet": "甜宠", "comeback": "逆袭", "costume": "古装", "urban": "都市",
	"suspense": "悬疑", "family": "萌宝", "fantasy": "玄幻",
}

func pick(id, category string) [2]string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	if category == "suspense" {
		return darkPalettes[h.Sum32()%uint32(len(darkPalettes))]
	}
	return palettes[h.Sum32()%uint32(len(palettes))]
}

// wrapTitle 按逗号断开，每行最多 6 个字，最多 4 行。
func wrapTitle(title string) []string {
	var lines []string
	for _, part := range strings.FieldsFunc(title, func(r rune) bool { return r == '，' || r == ',' || r == '：' || r == ':' }) {
		rs := []rune(part)
		for len(rs) > 6 {
			lines = append(lines, string(rs[:6]))
			rs = rs[6:]
		}
		if len(rs) > 0 {
			lines = append(lines, string(rs))
		}
	}
	if len(lines) > 4 {
		lines = lines[:4]
	}
	return lines
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// CoverSVG 生成示例封面（3:4，600×800）：渐变底 + 装饰圆 + 大字剧名 + 分类标签。只用于示例数据。
func CoverSVG(id, title, category string, episodes int) string {
	p := pick(id, category)
	lines := wrapTitle(title)
	size := 76
	if len(lines) >= 3 {
		size = 64
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 800" width="600" height="800">`)
	fmt.Fprintf(&b, `<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`, p[0], p[1])
	b.WriteString(`<linearGradient id="s" x1="0" y1="0" x2="0" y2="1"><stop offset="0.55" stop-color="#000" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity="0.45"/></linearGradient></defs>`)
	b.WriteString(`<rect width="600" height="800" fill="url(#g)"/>`)
	b.WriteString(`<circle cx="520" cy="120" r="180" fill="#fff" fill-opacity="0.12"/><circle cx="80" cy="640" r="220" fill="#fff" fill-opacity="0.08"/><circle cx="470" cy="560" r="70" fill="#fff" fill-opacity="0.10"/>`)
	b.WriteString(`<rect width="600" height="800" fill="url(#s)"/>`)
	if label := catLabel[category]; label != "" {
		fmt.Fprintf(&b, `<rect x="40" y="40" rx="22" width="%d" height="44" fill="#fff" fill-opacity="0.25"/>`, 40+len([]rune(label))*28)
		fmt.Fprintf(&b, `<text x="60" y="71" font-size="26" fill="#fff" font-family="PingFang SC, Microsoft YaHei, sans-serif">%s</text>`, esc(label))
	}
	startY := 400 - (len(lines)-1)*(size+16)/2
	for i, l := range lines {
		fmt.Fprintf(&b, `<text x="300" y="%d" text-anchor="middle" font-size="%d" font-weight="700" fill="#fff" font-family="PingFang SC, Microsoft YaHei, sans-serif" letter-spacing="4">%s</text>`, startY+i*(size+16), size, esc(l))
	}
	fmt.Fprintf(&b, `<text x="40" y="756" font-size="26" fill="#fff" fill-opacity="0.9" font-family="PingFang SC, Microsoft YaHei, sans-serif">全%d集</text>`, episodes)
	b.WriteString(`</svg>`)
	return b.String()
}
