package httpclient

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"
)

// statusError — HTTP-статус >= 400.
type statusError struct {
	code int
	url  string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("httpclient: status %d for %s", e.code, e.url)
}

// retryableStatus — ретраим только на 429 и 5xx.
func retryableStatus(err error) bool {
	var se *statusError
	if !errors.As(err, &se) {
		return true // не статусная ошибка (сетевая) — ретраим
	}
	return se.code == http.StatusTooManyRequests || se.code >= 500
}

// sleepWithBackoff — экспоненциальная задержка: 250мс * 2^(attempt-1), максимум 5с.
func sleepWithBackoff(ctx context.Context, attempt int) error {
	d := time.Duration(250*math.Pow(2, float64(attempt-1))) * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
