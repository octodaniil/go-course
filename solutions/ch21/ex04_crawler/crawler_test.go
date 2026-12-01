package crawler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestExtractLinks(t *testing.T) {
	base, _ := url.Parse("http://h.test/dir/page.html")
	body := `<html><body>
		<a href="/abs">абсолютная</a>
		<a href='rel'>относительная</a>
		<a href="../up">вверх</a>
		<a href="https://other.org/x#y">внешняя</a>
		<a href="#top">якорь</a>
		<a href="mailto:me@h.test">почта</a>
		<A HREF="/abs">дубль</A>
		<a href="javascript:void(0)">js</a>
		<link href="/style.css" rel="stylesheet">
	</body></html>`
	got := ExtractLinks(base, body)
	want := []string{
		"http://h.test/abs",
		"http://h.test/dir/rel",
		"http://h.test/up",
		"https://other.org/x",
		"http://h.test/dir/page.html",
		"http://h.test/style.css",
	}
	if !slices.Equal(got, want) {
		t.Errorf("ExtractLinks:\n получено %q\n ожидалось %q", got, want)
	}
}

// site — тестовый «сайт»: путь → HTML. Считает обращения к каждой странице.
type site struct {
	mu    sync.Mutex
	hits  map[string]int
	pages map[string]string
	delay time.Duration

	inflight, maxInflight atomic.Int32
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := s.inflight.Add(1)
	defer s.inflight.Add(-1)
	for {
		m := s.maxInflight.Load()
		if n <= m || s.maxInflight.CompareAndSwap(m, n) {
			break
		}
	}
	s.mu.Lock()
	s.hits[r.URL.Path]++
	s.mu.Unlock()

	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-r.Context().Done():
			return
		}
	}
	body, ok := s.pages[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, body)
}

func newSite(pages map[string]string) (*site, *httptest.Server) {
	s := &site{hits: map[string]int{}, pages: pages}
	return s, httptest.NewServer(s)
}

func linkPage(hrefs ...string) string {
	var b strings.Builder
	b.WriteString("<html><body>")
	for _, h := range hrefs {
		fmt.Fprintf(&b, `<a href="%s">%s</a>`, h, h)
	}
	b.WriteString("</body></html>")
	return b.String()
}

func graphSite() (*site, *httptest.Server) {
	return newSite(map[string]string{
		"/":  linkPage("/a", "/b", "http://external.example/x", "/a#frag", "mailto:x@y.z"),
		"/a": linkPage("/b", "/c", "/"),
		"/b": linkPage("/a", "/missing"),
		"/c": linkPage("/d"),
		"/d": linkPage("/"),
	})
}

// runCrawl запускает Crawl с общим таймаутом, чтобы тест не завис.
func runCrawl(t *testing.T, ctx context.Context, start string, opts Options) ([]Page, error) {
	t.Helper()
	type result struct {
		pages []Page
		err   error
	}
	ch := make(chan result, 1)
	go func() {
		p, err := Crawl(ctx, start, opts)
		ch <- result{p, err}
	}()
	select {
	case r := <-ch:
		return r.pages, r.err
	case <-time.After(10 * time.Second):
		t.Fatal("Crawl не завершился за 10 секунд")
		return nil, nil
	}
}

func byPath(t *testing.T, srvURL string, pages []Page) map[string]Page {
	t.Helper()
	m := map[string]Page{}
	for _, p := range pages {
		m[strings.TrimPrefix(p.URL, srvURL)] = p
	}
	return m
}

func TestCrawlWholeSite(t *testing.T) {
	s, srv := graphSite()
	defer srv.Close()

	pages, err := runCrawl(t, context.Background(), srv.URL+"/", Options{MaxDepth: 10, Concurrency: 4})
	if err != nil {
		t.Fatalf("Crawl: неожиданная ошибка %v", err)
	}
	got := byPath(t, srv.URL, pages)
	wantDepth := map[string]int{"/": 0, "/a": 1, "/b": 1, "/c": 2, "/missing": 2, "/d": 3}
	if len(got) != len(wantDepth) || len(pages) != len(wantDepth) {
		t.Fatalf("обойдено %d страниц (%v), ожидалось %d: %v", len(pages), keys(got), len(wantDepth), keys(wantDepth))
	}
	for path, d := range wantDepth {
		p, ok := got[path]
		if !ok {
			t.Errorf("страница %s не обойдена", path)
			continue
		}
		if p.Depth != d {
			t.Errorf("глубина %s = %d, ожидалось %d (кратчайший путь от старта)", path, p.Depth, d)
		}
	}
	if got["/missing"].Status != http.StatusNotFound {
		t.Errorf("статус /missing = %d, ожидался 404", got["/missing"].Status)
	}
	if got["/a"].Status != http.StatusOK {
		t.Errorf("статус /a = %d, ожидался 200", got["/a"].Status)
	}
	wantRootLinks := []string{srv.URL + "/a", srv.URL + "/b", "http://external.example/x"}
	if !slices.Equal(got["/"].Links, wantRootLinks) {
		t.Errorf("ссылки главной = %q, ожидалось %q", got["/"].Links, wantRootLinks)
	}

	// Результат отсортирован по URL.
	if !slices.IsSortedFunc(pages, func(a, b Page) int { return strings.Compare(a.URL, b.URL) }) {
		t.Errorf("результат должен быть отсортирован по URL")
	}
	// Дедупликация: каждую страницу запросили ровно один раз.
	s.mu.Lock()
	defer s.mu.Unlock()
	for path, n := range s.hits {
		if n != 1 {
			t.Errorf("страница %s запрошена %d раз, ожидался 1", path, n)
		}
	}
}

func TestCrawlMaxDepth(t *testing.T) {
	tests := []struct {
		depth int
		want  []string
	}{
		{0, []string{"/"}},
		{1, []string{"/", "/a", "/b"}},
		{2, []string{"/", "/a", "/b", "/c", "/missing"}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint("depth=", tt.depth), func(t *testing.T) {
			s, srv := graphSite()
			defer srv.Close()
			pages, err := runCrawl(t, context.Background(), srv.URL+"/", Options{MaxDepth: tt.depth, Concurrency: 2})
			if err != nil {
				t.Fatalf("Crawl: %v", err)
			}
			got := keys(byPath(t, srv.URL, pages))
			if !slices.Equal(got, tt.want) {
				t.Errorf("MaxDepth=%d: обойдены %v, ожидалось %v", tt.depth, got, tt.want)
			}
			s.mu.Lock()
			fetched := len(s.hits)
			s.mu.Unlock()
			if fetched != len(tt.want) {
				t.Errorf("MaxDepth=%d: сервер получил запросы к %d страницам, ожидалось %d (лишние запросы за пределами глубины?)",
					tt.depth, fetched, len(tt.want))
			}
		})
	}
}

func TestCrawlConcurrencyLimit(t *testing.T) {
	pages := map[string]string{}
	var children []string
	for i := range 12 {
		p := fmt.Sprintf("/p%d", i)
		children = append(children, p)
		pages[p] = linkPage()
	}
	pages["/"] = linkPage(children...)
	s, srv := newSite(pages)
	s.delay = 50 * time.Millisecond
	defer srv.Close()

	got, err := runCrawl(t, context.Background(), srv.URL+"/", Options{MaxDepth: 1, Concurrency: 3})
	if err != nil {
		t.Fatalf("Crawl: %v", err)
	}
	if len(got) != 13 {
		t.Fatalf("обойдено %d страниц, ожидалось 13", len(got))
	}
	if m := s.maxInflight.Load(); m > 3 {
		t.Errorf("одновременно выполнялось %d запросов при Concurrency=3", m)
	}
	if m := s.maxInflight.Load(); m < 2 {
		t.Errorf("максимум одновременных запросов = %d — краулер работает последовательно", m)
	}
}

func TestCrawlCancel(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer slow.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := runCrawl(t, ctx, slow.URL+"/", Options{MaxDepth: 3, Concurrency: 2})
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Crawl после отмены контекста работал ещё %v", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Crawl с истёкшим контекстом = %v, ожидалась context.DeadlineExceeded", err)
	}
}

func TestCrawlBadStart(t *testing.T) {
	if _, err := Crawl(context.Background(), "::not a url", Options{}); err == nil {
		t.Error("Crawl с некорректным стартовым URL должен вернуть ошибку")
	}
	if _, err := Crawl(context.Background(), "ftp://example.com/", Options{}); err == nil {
		t.Error("Crawl со схемой ftp должен вернуть ошибку")
	}
}

func keys[V any](m map[string]V) []string {
	res := make([]string, 0, len(m))
	for k := range m {
		res = append(res, k)
	}
	slices.Sort(res)
	return res
}
