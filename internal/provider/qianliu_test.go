package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
)

func TestQianliuPresetUsesItsKeyModelList(t *testing.T) {
	detectHome(t)
	useMakerOwnCatalog(t)

	p, err := FromPreset("qianliu")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Qianliu API" || p.Chat != "https://www.plusapi.cn/v1" || p.Website != "https://www.plusapi.cn/" {
		t.Fatalf("preset: %+v", p)
	}
	if p.Responses != "" || p.Anthropic != "" || p.Decide != "" || p.Catalog != "" || len(p.Models) != 0 ||
		!slices.Equal(p.Speaks(), []Protocol{Chat}) {
		t.Fatalf("Qianliu must be chat-only with no preset catalog or model list: %+v; speaks %v", p, p.Speaks())
	}
	if pr := Preset("qianliu"); pr == nil || pr.Kind != KindRelay || pr.NoKey || pr.Sponsored || pr.NoList || pr.Catalog != "" || len(pr.Models) != 0 {
		t.Fatalf("Qianliu preset definition: %+v", pr)
	}
	if price, ok := MakerPrice("deepseek-v4-pro"); !ok || price.Input != 0.66 {
		t.Fatalf("DeepSeek fixture price: %+v %v", price, ok)
	}

	var mu sync.Mutex
	var requests []struct{ method, path, host, auth string }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := struct{ method, path, host, auth string }{r.Method, r.URL.Path, r.Header.Get("X-Host"), r.Header.Get("Authorization")}
		mu.Lock()
		requests = append(requests, got)
		mu.Unlock()
		if got.method != http.MethodGet || got.path != "/v1/models" || got.host != "www.plusapi.cn" || got.auth != "Bearer fake" {
			http.Error(w, `{"error":{"message":"unexpected request"}}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"deepseek-v4-pro"},{"id":"qianliu-group-model"}]}`))
	}))
	defer srv.Close()
	oldTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = rewrite{srv}
	t.Cleanup(func() { http.DefaultClient.Transport = oldTransport })

	p.Key = "fake"
	if err := Save(p); err != nil {
		t.Fatal(err)
	}
	saved, err := Find(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	models, err := saved.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, model := range models {
		ids = append(ids, model.ID)
	}
	if !slices.Equal(ids, []string{"deepseek-v4-pro", "qianliu-group-model"}) {
		t.Fatalf("models from the Qianliu key: %v", ids)
	}
	mu.Lock()
	gotRequests := slices.Clone(requests)
	mu.Unlock()
	if len(gotRequests) != 1 || gotRequests[0].method != http.MethodGet || gotRequests[0].path != "/v1/models" ||
		gotRequests[0].host != "www.plusapi.cn" || gotRequests[0].auth != "Bearer fake" {
		if len(gotRequests) == 0 {
			t.Fatal("Qianliu model-list request was not made")
		}
		t.Fatalf("model-list request: calls=%d method=%s path=%s host=%q", len(gotRequests), gotRequests[0].method, gotRequests[0].path, gotRequests[0].host)
	}
	if price, ok, source := saved.listPrice("deepseek-v4-pro"); !ok || source != pricedMaker || price.Input != 0.66 {
		t.Errorf("Qianliu list price %+v, %v, source %d; want the maker reference, not a catalog price", price, ok, source)
	}
	if got, _, ok := catalog.Live("qianliu"); !ok || len(got) == 0 {
		t.Fatal("Qianliu's fetched model list was not kept")
	}
}
