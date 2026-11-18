package httpclient

import (
	"fmt"
	"net/url"
	"sync/atomic"
)

// ProxyPool — round-robin пул прокси.
type ProxyPool struct {
	proxies []url.URL
	idx     atomic.Int64
}

// NewProxyPool создаёт пул из списка прокси. Пустой список — пул без прокси
// (Next всегда возвращает nil).
func NewProxyPool(proxyURLs []string) (*ProxyPool, error) {
	p := &ProxyPool{}
	for _, raw := range proxyURLs {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" {
			return nil, fmt.Errorf("httpclient: invalid proxy scheme %q in %s", u.Scheme, raw)
		}
		p.proxies = append(p.proxies, *u)
	}
	return p, nil
}

// Next возвращает следующий прокси по кругу (nil, если пул пуст).
func (p *ProxyPool) Next() *url.URL {
	if len(p.proxies) == 0 {
		return nil
	}
	i := int(p.idx.Add(1)-1) % len(p.proxies)
	u := p.proxies[i]
	return &u
}

// Len — количество прокси в пуле.
func (p *ProxyPool) Len() int { return len(p.proxies) }
