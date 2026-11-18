// Селекторы Хабра (CSS). Все выражения — в одном месте для удобства поддержки.
package habr

const (
	// Список статей.
	selArticleLink = `a.tm-title__link[data-article-link="true"]`
	selArticleTitle = "span"
	selNextPage    = `#pagination-next-page`
	selPageLinks   = `a.tm-pagination__page`

	// Статья.
	selH1         = `h1.tm-title_h1 span`
	selOGTitle    = `meta[property="og:title"]`
	selOGDesc     = `meta[property="og:description"]`
	selDateTime   = `time[datetime]`
	selAuthorName = `a.tm-user-info__username`
)

// listBaseURL — база списка статей.
const listBaseURL = "https://habr.com/ru/articles/"
