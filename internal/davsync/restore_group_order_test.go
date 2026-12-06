package davsync

import (
	"context"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestRestoreUndoReturnsToDefaultGroupOrder(t *testing.T) {
	fake := &fakeDAV{files: map[string][]byte{}, etags: map[string]string{}, dirs: map[string]bool{"/dav": true}}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	ctx := context.Background()
	cfg := Config{URL: srv.URL + "/dav/", User: "me", Password: "pw", Passphrase: "correct horse", Keys: true}
	groups := func() {
		t.Helper()
		if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Chat: "http://127.0.0.1:1/v1", Key: "fake", Models: []string{"m"}}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"alpha", "beta"} {
			if err := provider.SaveGroup(provider.Group{ID: id, Name: id, Members: []string{"relay/m"}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	a, b := newComputer(t), newComputer(t)
	a.use(t)
	groups()
	if err := provider.SetGroupOrder([]string{"beta", "alpha"}); err != nil {
		t.Fatal(err)
	}
	if err := Configure(cfg); err != nil {
		t.Fatal(err)
	}
	if err := Now(ctx); err != nil {
		t.Fatal(err)
	}
	b.use(t)
	groups()
	if order, err := provider.StoredGroupOrder(); err != nil || len(order) != 0 {
		t.Fatalf("before Restore: order %v, error %v", order, err)
	}
	if err := Configure(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(ctx); err != nil {
		t.Fatal(err)
	}
	if err := provider.MirrorGroupOrder(nil); err != nil {
		t.Fatal(err)
	}
	if order, err := provider.StoredGroupOrder(); err != nil || !slices.Equal(order, []string{"beta", "alpha"}) {
		t.Fatalf("after Restore and mirroring an old backup: order %v, error %v", order, err)
	}
	if back, err := Undo(); err != nil || !slices.Contains(back, "providers") {
		t.Fatalf("Undo returned %v, error %v", back, err)
	}
	if order, err := provider.StoredGroupOrder(); err != nil || len(order) != 0 {
		t.Fatalf("Undo left order %v, error %v; want default order", order, err)
	}
	if Status().Undo {
		t.Fatal("Undo left its saved restore available")
	}
}
