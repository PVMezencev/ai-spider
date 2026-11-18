package core

import "time"

// Item — единый формат напарсенных данных любого ресурса.
type Item struct {
	Source    string         // имя ресурса (ozon, avito, ...)
	Type      string         // тип сущности: product, offer, review...
	ID        string         // уникальный id внутри источника
	URL       string         // URL, откуда извлечён элемент
	Fields    map[string]any // нормализованные поля ресурса
	Raw       []byte         // опционально: сырой HTML/JSON
	FetchedAt time.Time      // время получения
}

// NewItem создаёт Item с заполненным FetchedAt (текущее время) и Fields.
func NewItem(source, typ, id, url string, fields map[string]any) Item {
	if fields == nil {
		fields = map[string]any{}
	}
	return Item{
		Source:    source,
		Type:      typ,
		ID:        id,
		URL:       url,
		Fields:    fields,
		FetchedAt: time.Now().UTC(),
	}
}
