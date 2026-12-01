// Итоговый проект 21.4 — Конкурентный веб-краулер (решение)
package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
)

// Options — параметры обхода.
type Options struct {
	MaxDepth    int
	Concurrency int
	Client      *http.Client
}

// Page — результат обработки одной страницы.
type Page struct {
	URL    string
	Depth  int
	Status int
	Links  []string
	Err    error
}

const maxBodySize = 1 << 20

// Crawl обходит сайт начиная со start.
//
// Алгоритм — обход в ширину по уровням. Внутри уровня страницы грузятся
// параллельно (не больше Concurrency одновременно), между уровнями —
// синхронизация. Так глубина каждой страницы гарантированно минимальна,
// а состояние visited меняется только в одной горутине (вызывающей) —
// никаких мьютексов для него не нужно.
func Crawl(ctx context.Context, start string, opts Options) ([]Page, error) {
	startURL, err := url.Parse(start)
	if err != nil {
		return nil, fmt.Errorf("crawler: некорректный стартовый URL: %w", err)
	}
	if (startURL.Scheme != "http" && startURL.Scheme != "https") || startURL.Host == "" {
		return nil, fmt.Errorf("crawler: нужен абсолютный http(s) URL, получено %q", start)
	}
	startURL.Fragment = ""
	if startURL.Path == "" {
		startURL.Path = "/" // "http://h" и "http://h/" — одна страница
	}

	client := opts.Client
	if client == nil {
		client = http.DefaultClient
	}
	conc := max(opts.Concurrency, 1)

	visited := map[string]bool{startURL.String(): true}
	frontier := []string{startURL.String()}
	var result []Page

	for depth := 0; len(frontier) > 0; depth++ {
		pages := fetchLevel(ctx, client, frontier, depth, conc)
		result = append(result, pages...)

		if err := ctx.Err(); err != nil {
			sortPages(result)
			return result, err
		}
		if depth >= opts.MaxDepth {
			break
		}

		var next []string
		for _, p := range pages {
			for _, link := range p.Links {
				if visited[link] || !sameHost(startURL, link) {
					continue
				}
				visited[link] = true
				next = append(next, link)
			}
		}
		frontier = next
	}

	sortPages(result)
	return result, nil
}

// fetchLevel загружает все URL уровня с ограничением параллелизма.
// Результаты пишутся в pages[i] — каждая горутина в свой элемент,
// поэтому синхронизация доступа к срезу не нужна (только WaitGroup).
func fetchLevel(ctx context.Context, client *http.Client, urls []string, depth, conc int) []Page {
	pages := make([]Page, len(urls))
	sem := make(chan struct{}, conc) // семафор: ёмкость = число «разрешений»
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}: // взяли разрешение
			case <-ctx.Done(): // отмена, пока ждали очереди
				pages[i] = Page{URL: u, Depth: depth, Err: ctx.Err()}
				return
			}
			defer func() { <-sem }() // вернули разрешение
			pages[i] = fetch(ctx, client, u, depth)
		}()
	}
	wg.Wait()
	return pages
}

// fetch загружает одну страницу.
func fetch(ctx context.Context, client *http.Client, rawURL string, depth int) Page {
	p := Page{URL: rawURL, Depth: depth}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		p.Err = err
		return p
	}
	resp, err := client.Do(req)
	if err != nil {
		p.Err = err
		return p
	}
	defer resp.Body.Close()
	p.Status = resp.StatusCode

	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		// Дочитываем (ограниченно) тело, чтобы соединение вернулось в пул
		// keep-alive и могло быть переиспользовано.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodySize))
		return p
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		p.Err = err
		return p
	}
	// resp.Request.URL — итоговый URL после редиректов: относительные ссылки
	// нужно разрешать относительно него.
	p.Links = ExtractLinks(resp.Request.URL, string(body))
	return p
}

func sameHost(start *url.URL, link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Host == start.Host
}

func sortPages(pages []Page) {
	slices.SortFunc(pages, func(a, b Page) int { return strings.Compare(a.URL, b.URL) })
}
