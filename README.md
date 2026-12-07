![Laravel Go Keywords Everywhere](banners/laravel-go-keywords-everywhere.png)

# Laravel Go Keywords Everywhere

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-keywords-everywhere?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-keywords-everywhere/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-keywords-everywhere/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-keywords-everywhere/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-keywords-everywhere?style=flat-square)](LICENSE.md)

[Keywords Everywhere](https://api.keywordseverywhere.com/docs) API v1 client for [Laravel for Go](https://go.laravel.com): keyword data, related and "people also search for" keywords, domain and URL keywords, traffic and backlinks, credits.

Go port of [jeffersongoncalves/laravel-keywords-everywhere](https://github.com/jeffersongoncalves/laravel-keywords-everywhere).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-keywords-everywhere
```

```go
import keywordseverywhere "github.com/jeffersongoncalves/laravel-go-keywords-everywhere"

laravel.Options{
	Packages: []laravel.Package{keywordseverywhere.New()},
}
```

| Env | Default | |
|---|---|---|
| `KEYWORDS_EVERYWHERE_API_KEY` | | API key, sent as a bearer token |
| `KEYWORDS_EVERYWHERE_BASE_URL` | `https://api.keywordseverywhere.com/v1` | |

## Usage

```go
ke := keywordseverywhere.From(ctx)
us := keywordseverywhere.Market{} // empty fields: country us, currency USD, data source gkp

data, err := ke.KeywordData(ctx, []string{"laravel", "golang"}, us) // data["data"]: vol, cpc, competition
ke.RelatedKeywords(ctx, []string{"laravel"}, us)
ke.PASFKeywords(ctx, []string{"laravel"}, keywordseverywhere.Market{Country: "br", Currency: "BRL"})

ke.DomainKeywords(ctx, "laravel.com", us)
ke.DomainTraffic(ctx, "laravel.com", us)
ke.DomainBacklinks(ctx, "laravel.com")
ke.DomainUniqueBacklinks(ctx, "laravel.com")

ke.URLKeywords(ctx, "https://laravel.com/docs", us)
ke.URLTraffic(ctx, "https://laravel.com/docs", us)
ke.URLBacklinks(ctx, "https://laravel.com/docs")
ke.URLUniqueBacklinks(ctx, "https://laravel.com/docs")

ke.Credits(ctx)
ke.Countries(ctx)
ke.Currencies(ctx)
```

Results are the decoded JSON body. Errors come back as `error`: `*APIError` with the API's message, the status and the body, or the HTTP error. `keywordseverywhere.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
