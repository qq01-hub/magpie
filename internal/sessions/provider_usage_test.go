package sessions

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/settings"
)

// Provider carry follows Pi's and omp's actual line formats, including
// usage outside assistant messages and a file read on after a restart
func TestPiProviderSharesSurviveCacheAndAppend(t *testing.T) {
	setup(t)
	path := filepath.Join(t.TempDir(), "provider.jsonl")
	body := `{"type":"session","id":"providers","cwd":"/w","timestamp":"2026-09-30T10:00:00Z"}` + "\n" +
		`{"type":"model_change","provider":"nano-gpt","modelId":"typesafe/jev-1.14","timestamp":"2026-09-30T10:01:00Z"}` + "\n" +
		`{"type":"compaction","timestamp":"2026-09-30T10:02:00Z","usage":{"input":1}}` + "\n" +
		`{"type":"model_change","model":"openrouter/typesafe/jev-1.14","timestamp":"2026-09-30T10:03:00Z"}` + "\n" +
		`{"type":"branch_summary","timestamp":"2026-09-30T10:04:00Z","usage":{"input":2}}` + "\n" +
		`{"type":"message","timestamp":"2026-09-30T10:05:00Z","message":{"role":"assistant","provider":"nano-gpt","model":"typesafe/jev-1.14","usage":{"input":3}}}` + "\n" +
		`{"type":"message","timestamp":"2026-09-30T10:06:00Z","message":{"role":"toolResult","usage":{"input":4}}}` + "\n" +
		`{"type":"model_usage","timestamp":"2026-09-30T10:07:00Z","provider":"openrouter","model":"typesafe/jev-1.14","usage":{"input":5}}` + "\n" +
		`{"type":"usage","timestamp":"2026-09-30T10:08:00Z","model":"typesafe/jev-1.14","usage":{"input":6}}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	fileOf := func() file {
		t.Helper()
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return file{agent: "omp", key: "omp:providers", path: path, size: fi.Size(), mod: modOf(fi.ModTime()), main: true}
	}
	st := parse(fileOf(), nil)
	var b bytes.Buffer
	if err := encodeCache(&b, cacheFile{Version: cacheVersion, Zone: "UTC", Parsers: parseVersions, Files: map[string]*state{path: st}}); err != nil {
		t.Fatal(err)
	}
	kept, ok := decodeCache(b.Bytes(), "UTC")
	if !ok || kept[path] == nil {
		t.Fatal("the cached omp parse was not read")
	}
	old := kept[path]
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := f.WriteString(`{"type":"message","timestamp":"2026-10-01T10:06:00Z","message":{"role":"toolResult","usage":{"input":7}}}` + "\n")
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatalf("append: %v, close: %v", writeErr, closeErr)
	}
	next := parse(fileOf(), old)
	want := map[string]map[string]int{
		"":           {"nano-gpt": 15, "openrouter": 7, "": 6},
		"2026-09-30": {"nano-gpt": 8, "openrouter": 7, "": 6},
		"2026-10-01": {"nano-gpt": 7},
	}
	for date, expected := range want {
		got := map[string]int{}
		next.eachModelUse(date, func(k priceKey, tok Tokens) { got[k.provider] += tok.Input })
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("%q provider token shares %v, want %v", date, got, expected)
		}
	}
	if old.Models.of("typesafe/jev-1.14").Input != 21 || !old.Last.Equal(time.Date(2026, 9, 30, 10, 8, 0, 0, time.UTC)) {
		t.Fatal("reading on changed the earlier cached parse")
	}
	if got := old.more().ProviderUses[0].Input; got != 8 {
		t.Fatalf("reading on changed the earlier provider share to %d", got)
	}
}

// Cindy alone imports magpie's gateway under magpie-<eight hex digits>
// The same provider name in Pi's own file is the user's own provider
func TestCindyImportedGatewayKeepsSessionPrice(t *testing.T) {
	global, _ := cindySetup(t)
	PriceOf = priceOf
	if err := os.MkdirAll(filepath.Dir(catalog.CachePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catalog.CachePath(), []byte(`{"magpie-beedee1a":{"id":"magpie-beedee1a","models":{"relay/typesafe/jev-1.14":{"id":"relay/typesafe/jev-1.14","cost":{"input":2,"output":0}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog.Reset()
	t.Cleanup(catalog.Reset)
	if err := settings.Save(settings.Settings{ModelPrices: map[string]settings.ModelPrice{
		"relay/typesafe/jev-1.14": settings.StatedPrice(catalog.Price{Input: 1}),
	}}); err != nil {
		t.Fatal(err)
	}
	const id = "019a4c2e-5b1d-7f3a-9c6e-2d8f0a1b3c4e"
	for agent, dir := range map[string]string{"cindy": global, "pi": filepath.Join(os.Getenv("PI_CODING_AGENT_DIR"), "sessions", "--gateway-price--")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"type":"session","id":%q,"cwd":"/work/gateway-price","timestamp":"2026-11-03T09:30:00Z"}`+"\n"+
			`{"type":"message","timestamp":"2026-11-03T09:31:00Z","message":{"role":"assistant","provider":"magpie-beedee1a","model":"relay/typesafe/jev-1.14","usage":{"input":100000}}}`+"\n"+
			`{"type":"compaction","timestamp":"2026-11-03T09:32:00Z","usage":{"input":50000}}`+"\n", id)
		if err := os.WriteFile(filepath.Join(dir, "2026-11-03_"+id+".jsonl"), []byte(body), 0o600); err != nil {
			t.Fatalf("%s fixture: %v", agent, err)
		}
	}
	ss := List(All)
	for agent, want := range map[string]float64{"cindy": 0.15, "pi": 0.3} {
		s := find(t, ss, agent, id)
		if s.Cost != want || s.Unpriced != 0 || s.Input != 150000 {
			t.Errorf("%s gateway-provider listing %+v, want cost %v and 150000 input", agent, s, want)
		}
	}
}

// A model left with zero tokens by a later correction is still listed,
// with the price-known flag and unpriced-model count it had before
func TestZeroTokenModelKeepsListingPriceState(t *testing.T) {
	f := file{agent: "claude", key: "claude:zero", path: "/zero.jsonl", main: true, mod: modOf(time.Unix(1790000000, 0))}
	st := &state{ID: "zero", Title: "A corrected model"}
	*st.Models.at("zero-model") = Tokens{}
	cache = map[string]*state{f.path: st}
	t.Cleanup(func() { cache = nil })
	for _, known := range []bool{false, true} {
		wantUnpriced := 1
		if known {
			wantUnpriced = 0
		}
		price := func(string, ...string) *catalog.Price {
			if known {
				return &catalog.Price{}
			}
			return nil
		}
		s, ok := assembleListed([]file{f}, price, func(string) string { return "" })
		if !ok || len(s.Models) != 1 || s.Models[0].Priced != known || s.Unpriced != wantUnpriced {
			t.Fatalf("known=%v zero-token model %+v", known, s)
		}
	}
}
