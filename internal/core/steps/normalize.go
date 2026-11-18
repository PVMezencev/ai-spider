package steps

import (
	"context"
	"strings"

	"spider-go/internal/core"
)

// Transform — кастомная трансформация полей для конкретного источника.
type Transform func(fields map[string]any) map[string]any

// NormalizeOptions — настройки шага нормализации.
type NormalizeOptions struct {
	// Transforms — кастомные трансформы по источнику (name → функция).
	Transforms map[string]Transform
}

// Normalize приводит поля элемента к каноническому виду:
//   - строки обрезаются (trim);
//   - nil-значения удаляются из Fields;
//   - числа приводятся к float64;
//   - применяются кастомные трансформы источника.
func Normalize(opts NormalizeOptions) core.Step {
	return func(ctx context.Context, item core.Item) (core.Item, error) {
		fields := item.Fields
		if fields == nil {
			fields = map[string]any{}
		}
		for k, v := range fields {
			switch val := v.(type) {
			case nil:
				delete(fields, k)
			case string:
				fields[k] = strings.TrimSpace(val)
			case int:
				fields[k] = float64(val)
			case int32:
				fields[k] = float64(val)
			case int64:
				fields[k] = float64(val)
			case float32:
				fields[k] = float64(val)
			}
		}
		if tf, ok := opts.Transforms[item.Source]; ok {
			fields = tf(fields)
		}
		item.Fields = fields
		return item, nil
	}
}
