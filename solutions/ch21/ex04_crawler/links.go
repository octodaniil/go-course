package crawler

import (
	"net/url"
	"regexp"
)

// hrefRe компилируется один раз при инициализации пакета.
// (?i) — без учёта регистра: HREF, Href, href.
var hrefRe = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']*)["']`)

// ExtractLinks возвращает абсолютные http(s)-ссылки из HTML.
func ExtractLinks(base *url.URL, body string) []string {
	var links []string
	seen := make(map[string]bool)
	for _, m := range hrefRe.FindAllStringSubmatch(body, -1) {
		u, err := base.Parse(m[1]) // разрешение относительно base (RFC 3986)
		if err != nil {
			continue // битая ссылка — пропускаем, а не роняем обход
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			continue
		}
		u.Fragment = ""
		u.RawFragment = ""
		if u.Path == "" {
			u.Path = "/"
		}
		s := u.String()
		if !seen[s] {
			seen[s] = true
			links = append(links, s)
		}
	}
	return links
}
