// Package httpclient — обёртка net/http для парсеров: прокси, ретраи, UA, таймауты.
package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Options — настройки клиента.
type Options struct {
	Timeout    time.Duration // таймаут запроса, по умолчанию 30с
	Retries    int           // число ретраев после первого尝试а, по умолчанию 3
	UserAgents []string      // список UA для ротации; пустой — один дефолтный
	ProxyPool  *ProxyPool    // пул прокси; nil — без прокси
}

const defaultUserAgent = "spider-go/0.1 (+https://github.com/spider-go)"

// Response — результат GET-запроса.
type Response struct {
	Body     []byte
	Status   int
	Headers  http.Header
	FinalURL string
}

// Client — HTTP-клиент парсера.
type Client struct {
	http      *http.Client
	uas       []string
	proxyPool *ProxyPool
	retries   int
}

// New создаёт клиента, применяя дефолты к Options.
func New(opts Options) *Client {
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.Retries < 0 {
		opts.Retries = 0
	}
	uas := opts.UserAgents
	if len(uas) == 0 {
		uas = []string{defaultUserAgent}
	}
	return &Client{
		http: &http.Client{
			Timeout: opts.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		uas:       uas,
		proxyPool: opts.ProxyPool,
		retries:   opts.Retries,
	}
}

// Get выполняет GET-запрос с ретраями (см. retry.go) и ротацией UA/прокси.
func (c *Client) Get(ctx context.Context, rawURL string) (*Response, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			if err := sleepWithBackoff(ctx, attempt); err != nil {
				return nil, err
			}
		}
		resp, err := c.doGet(ctx, rawURL, attempt)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !retryableStatus(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) doGet(ctx context.Context, rawURL string, attempt int) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, &url.Error{Op: "new request", URL: rawURL, Err: err}
	}
	req.Header.Set("User-Agent", c.uas[attempt%len(c.uas)])
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru,en;q=0.7")

	httpClient := c.http
	if c.proxyPool != nil {
		if proxy := c.proxyPool.Next(); proxy != nil {
			base := c.http.Transport.(*http.Transport)
			transport := base.Clone()
			transport.Proxy = http.ProxyURL(proxy)
			httpClient = &http.Client{Transport: transport, Timeout: c.http.Timeout}
		}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &statusError{code: resp.StatusCode, url: rawURL}
	}
	return &Response{
		Body:     body,
		Status:   resp.StatusCode,
		Headers:  resp.Header,
		FinalURL: resp.Request.URL.String(),
	}, nil
}
