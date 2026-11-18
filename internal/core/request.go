package core

// Request — что парсить: конкретный URL или страница списка.
type Request struct {
	URL     string         // адрес для парсинга
	Page    int            // номер страницы (для пагинации)
	Options map[string]any // параметры конкретного парсера (фильтры, категории)
}

// Source — источник URL-ов для обхода ресурса.
type Source struct {
	Kind  string // "list" | "sitemap" | "api" | "manual"
	Value string // URL/endpoint списка
}
