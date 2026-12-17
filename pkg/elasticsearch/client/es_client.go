package client

import (
	"fmt"
	"net/http"

	"github.com/elastic/go-elasticsearch/v8"
)

// NewESClient builds an official Elasticsearch client that routes every request
// through the Grafana plugin-SDK http.Client. That keeps all the
// middleware the SDK gives us (TLS, proxy, Basic/API-Key/SigV4 auth, custom
// headers, tracing) in place while letting the official client own URL
// construction and typed API surface.
//
// Retries are disabled so behaviour matches the previous bespoke transport,
// which issued each request exactly once.
func NewESClient(httpCli *http.Client, url string) (*elasticsearch.Client, error) {
	if httpCli == nil {
		return nil, fmt.Errorf("http client is required to build elasticsearch client")
	}
	client := *httpCli
	// Auth middleware re-applies credentials on every hop, so redirects are returned, not followed.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	cfg := elasticsearch.Config{
		Addresses:         []string{url},
		Transport:         clientTransport{client: &client},
		DisableRetry:      true,
		DisableMetaHeader: true,
	}
	return elasticsearch.NewClient(cfg)
}

// clientTransport sends SDK requests through the http.Client so its Timeout applies.
type clientTransport struct {
	client *http.Client
}

func (t clientTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.client.Do(req)
}
