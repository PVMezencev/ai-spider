package habr

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// listResult — результат разбора страницы списка.
type listResult struct {
	articles   []articleRef
	nextPage   string
	pageLinks  []string
}

// articleRef — ссылка на статью из списка.
type articleRef struct {
	URL    string
	Title  string
}

var articleIDRe = regexp.MustCompile(`/articles/(\d+)/?`)

// parseList разбирает HTML страницы списка статей.
func parseList(html []byte) (listResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return listResult{}, err
	}

	var res listResult
	doc.Find(selArticleLink).Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		if href == "" {
			return
		}
		u, err := url.Parse(href)
		if err != nil {
			return
		}
		full, err := url.Parse("https://habr.com" + u.String())
		if err != nil {
			return
		}
		title := strings.TrimSpace(s.Find(selArticleTitle).First().Text())
		res.articles = append(res.articles, articleRef{
			URL:   full.String(),
			Title: title,
		})
	})

	// Следующая страница.
	if href, ok := doc.Find(selNextPage).First().Attr("href"); ok {
		res.nextPage = "https://habr.com" + href
	}

	// Все страницы пагинации (для генерации задач).
	doc.Find(selPageLinks).Each(func(i int, s *goquery.Selection) {
		if href, ok := s.Attr("href"); ok {
			res.pageLinks = append(res.pageLinks, "https://habr.com"+href)
		}
	})

	return res, nil
}

// articleIDFromURL извлекает ID статьи из URL.
func articleIDFromURL(rawURL string) string {
	m := articleIDRe.FindStringSubmatch(rawURL)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}
