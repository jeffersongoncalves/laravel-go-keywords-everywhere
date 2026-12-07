package keywordseverywhere_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-keywords-everywhere"
)

func client() *keywordseverywhere.Client {
	cfg := keywordseverywhere.DefaultConfig()
	cfg.APIKey = "key"
	return keywordseverywhere.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{keywordseverywhere.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"data": []any{map[string]any{"keyword": "laravel", "vol": 74000}}}))
	ctx := app.Context()
	ke := client()

	data, err := ke.KeywordData(ctx, []string{"laravel", "rust"}, keywordseverywhere.Market{})
	if err != nil || data["data"].([]any)[0].(map[string]any)["vol"] != float64(74000) {
		t.Fatalf("data = %v, %v", data, err)
	}
	if _, err := ke.DomainTraffic(ctx, "laravel.com", keywordseverywhere.Market{Country: "br"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ke.Credits(ctx); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.keywordseverywhere.com/v1/get_keyword_data" || !sent[0].HasHeader("Authorization", "Bearer key") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	body, _ := sent[0].JSON[map[string]any]()
	if !reflect.DeepEqual(body, map[string]any{"country": "us", "currency": "USD", "dataSource": "gkp", "kw": []any{"laravel", "rust"}}) {
		t.Errorf("body = %v", body)
	}
	traffic, _ := sent[1].JSON[map[string]any]()
	if !reflect.DeepEqual(traffic, map[string]any{"country": "br", "domain": "laravel.com"}) {
		t.Errorf("traffic = %v", traffic)
	}
	if sent[2].Method != "GET" {
		t.Errorf("sent[2] = %s", sent[2].Method)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"message": "Insufficient credits"}).WithStatus(402))

	_, err := client().URLBacklinks(app.Context(), "https://laravel.com/docs")
	var api *keywordseverywhere.APIError
	if !errors.As(err, &api) || api.Status != 402 || api.Message != "Insufficient credits" {
		t.Errorf("err = %v", err)
	}
}
