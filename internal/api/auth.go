package api

import (
	"crypto/subtle"
	"net/http"
)

// AuthMiddleware — проверка API-ключа по заголовку X-API-Key.
// Если apiKey пустой — аутентификация выключена (все запросы проходят).
func AuthMiddleware(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			got := r.Header.Get("X-API-Key")
			// Постоянное время сравнения (защита от timing-атак).
			if subtle.ConstantTimeCompare([]byte(got), []byte(apiKey)) != 1 {
				w.Header().Set("WWW-Authenticate", "ApiKey")
				http.Error(w, "invalid or missing API key", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
