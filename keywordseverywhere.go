// Package keywordseverywhere is a Keywords Everywhere API v1 client for Laravel for Go: keyword
// data, related and "people also search for" keywords, domain and URL keywords, traffic and
// backlinks, credits.
package keywordseverywhere

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from KEYWORDS_EVERYWHERE_* env vars.
type Config struct {
	// APIKey (KEYWORDS_EVERYWHERE_API_KEY) is sent as a bearer token.
	APIKey string
	// BaseURL (KEYWORDS_EVERYWHERE_BASE_URL), default https://api.keywordseverywhere.com/v1.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.keywordseverywhere.com/v1"}
}

// APIError is a call the API refused: its message (or error), the HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Market is the country, currency and data source (gkp = Google Keyword Planner, cli =
// clickstream). Empty fields mean us, USD and gkp.
type Market struct {
	Country, Currency, DataSource string
}

func (m Market) country() string { return cmp.Or(m.Country, "us") }

func (m Market) currency() string { return cmp.Or(m.Currency, "USD") }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads KEYWORDS_EVERYWHERE_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("KEYWORDS_EVERYWHERE_API_KEY", "")
	cfg.BaseURL = cmp.Or(env.String("KEYWORDS_EVERYWHERE_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Token(c.config.APIKey).AcceptJSON()
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message := fmt.Sprintf("Keywords Everywhere API error (HTTP %d).", res.Status)
		if m, ok := data["message"].(string); ok {
			message = m
		} else if m, ok := data["error"].(string); ok {
			message = m
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Get calls any GET endpoint.
func (c *Client) Get(ctx context.Context, endpoint string) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, endpoint, nil)
}

// Post calls any POST endpoint with a JSON body.
func (c *Client) Post(ctx context.Context, endpoint string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, endpoint, body)
}

func (c *Client) keywords(ctx context.Context, endpoint string, keywords []string, m Market) (map[string]any, error) {
	return c.Post(ctx, endpoint, map[string]any{
		"country": m.country(), "currency": m.currency(), "dataSource": cmp.Or(m.DataSource, "gkp"), "kw": keywords})
}

// KeywordData returns volume, CPC and competition.
func (c *Client) KeywordData(ctx context.Context, keywords []string, m Market) (map[string]any, error) {
	return c.keywords(ctx, "/get_keyword_data", keywords, m)
}

func (c *Client) RelatedKeywords(ctx context.Context, keywords []string, m Market) (map[string]any, error) {
	return c.keywords(ctx, "/get_related_keywords", keywords, m)
}

// PASFKeywords returns "people also search for" keywords.
func (c *Client) PASFKeywords(ctx context.Context, keywords []string, m Market) (map[string]any, error) {
	return c.keywords(ctx, "/get_pasf_keywords", keywords, m)
}

func (c *Client) DomainKeywords(ctx context.Context, domain string, m Market) (map[string]any, error) {
	return c.Post(ctx, "/get_domain_keywords", map[string]any{"country": m.country(), "currency": m.currency(), "domain": domain})
}

func (c *Client) DomainTraffic(ctx context.Context, domain string, m Market) (map[string]any, error) {
	return c.Post(ctx, "/get_domain_traffic", map[string]any{"country": m.country(), "domain": domain})
}

func (c *Client) DomainBacklinks(ctx context.Context, domain string) (map[string]any, error) {
	return c.Post(ctx, "/get_domain_backlinks", map[string]any{"domain": domain})
}

func (c *Client) DomainUniqueBacklinks(ctx context.Context, domain string) (map[string]any, error) {
	return c.Post(ctx, "/get_unique_domain_backlinks", map[string]any{"domain": domain})
}

func (c *Client) URLKeywords(ctx context.Context, url string, m Market) (map[string]any, error) {
	return c.Post(ctx, "/get_url_keywords", map[string]any{"country": m.country(), "currency": m.currency(), "url": url})
}

func (c *Client) URLTraffic(ctx context.Context, url string, m Market) (map[string]any, error) {
	return c.Post(ctx, "/get_url_traffic", map[string]any{"country": m.country(), "url": url})
}

func (c *Client) URLBacklinks(ctx context.Context, url string) (map[string]any, error) {
	return c.Post(ctx, "/get_page_backlinks", map[string]any{"url": url})
}

func (c *Client) URLUniqueBacklinks(ctx context.Context, url string) (map[string]any, error) {
	return c.Post(ctx, "/get_unique_page_backlinks", map[string]any{"url": url})
}

func (c *Client) Credits(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/get_credits")
}

func (c *Client) Countries(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/get_countries")
}

func (c *Client) Currencies(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/get_currencies")
}
