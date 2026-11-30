// Package maskrec keeps the record of what masking swapped for
// placeholders before a request went to a vendor, for Settings → Privacy
// to show: which kinds, found by which finder, going to whom.
//
// A value itself is never written down. A record holds each value's
// placeholder, its kind, its finder, and a hint (its first character or a
// key's prefix, and its length). The value behind a placeholder is known
// only to the masker's memory while magpie runs (gwmw.Teller.Value), and
// the text around it as the vendor saw it is kept in memory only, for the
// latest records.
//
// A day is a file of its own, one request a line, under
// ~/.config/magpie/masking, kept keepDays days and keepBytes in all.
package maskrec

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/filelock"
	"github.com/yetone/magpie/internal/steady"
)

const (
	keepDays  = 30
	keepBytes = 100 << 20
	// keepSnips is how many of the latest records memory keeps, with the
	// text around their values
	keepSnips = 400
	// keepSent is how many of the latest requests memory keeps whole, as
	// the vendor got them, up to sentMax each: the 脱敏 page shows a
	// request's text from it, its values put back from the masker's
	// memory, and sentBudget in all, as stored: zstd, since a request is
	// JSON that repeats itself and a busy gateway held 64 MB of them
	// (#2278). A screenshot's base64 hardly compresses, so the budget is
	// half what it was whole.
	keepSent   = 100
	sentMax    = 4 << 20
	sentBudget = 32 << 20
	dayForm    = "2006-01-02"
)

// SentMax is the longest request a record keeps as sent; a longer one is
// kept as nothing, so a caller need not copy it.
const SentMax = sentMax

// Value is one value a request had masked, as often as it had it.
type Value struct {
	Placeholder string `json:"p"`
	Kind        string `json:"k"`
	By          string `json:"b"`           // the finder: rule, yours, word, model or known
	Head        string `json:"h,omitempty"` // its first character, or a key's prefix
	Len         int    `json:"l"`           // its length in characters
	N           int    `json:"n"`           // the places the request had it
	// Action: "" masked, "warn" sent as written (the user asked to be
	// told only), "block" masked and the request held back
	Action string `json:"a,omitempty"`
}

// Record is one request's masking.
type Record struct {
	Key      int64     `json:"key"` // unique, later records larger
	Time     time.Time `json:"t"`
	Route    int64     `json:"route,omitempty"` // its route in the trace, where it has one
	What     string    `json:"what"`            // chat, search, image, video, embeddings, audio, count
	Agent    string    `json:"agent,omitempty"`
	Session  string    `json:"session,omitempty"`
	Provider string    `json:"provider,omitempty"`
	Model    string    `json:"model,omitempty"`
	N        int       `json:"n"` // values swapped, each place counted
	Values   []Value   `json:"values,omitempty"`
	// Blocked: the request was held back, sent to no one, for a value
	// of a kind the user set to block
	Blocked bool `json:"blocked,omitempty"`
	// Snips: by placeholder, the text around its first place as the
	// vendor saw it; in memory only
	Snips map[string]string `json:"snips,omitempty"`
	// Took is how long masking the request took, in microseconds
	Took int64 `json:"took,omitempty"`
	// Back: by placeholder, the places the answer had it put back; in
	// memory only, told once the answer is done (Restored)
	Back map[string]int `json:"back,omitempty"`
	// Sent is the request as the vendor got it; in memory only, for the
	// latest keepSent, and never in a list (SentOf)
	Sent string `json:"-"`
}

// Dir is where the days are kept.
var Dir = func() string { return filepath.Join(appdir.Config(), "masking") }

// clock is what day it is; a variable for the tests.
var clock = time.Now

// renameArchive replaces a completed day's archive
var renameArchive = steady.Rename

var store struct {
	mu     sync.Mutex
	last   int64
	pruned time.Time
	days   map[string]*dayAgg // a day's file → what it holds, as of its size
	snips  []Record           // the latest records, with their snips
	sent   []kept             // the latest records' Sent, oldest first
	// sentBytes is their bodies in all, as stored
	sentBytes int
	// first is each placeholder by the key of the first record that had
	// it, and firstRead whether the days on disk are in it (first.go)
	first     map[string]int64
	firstRead bool
}

// kept is a record's Sent, zstd.
type kept struct {
	key  int64
	body []byte
}

var (
	sentEnc = sync.OnceValue(func() *zstd.Encoder {
		e, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest), zstd.WithEncoderCRC(false),
			zstd.WithWindowSize(1<<20), zstd.WithEncoderConcurrency(2), zstd.WithLowerEncoderMem(true))
		return e
	})
	sentDec = sync.OnceValue(func() *zstd.Decoder {
		d, _ := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true),
			zstd.WithDecoderMaxMemory(sentMax))
		return d
	})
)

// inTest says Add writes nothing: in a test binary testenv isolated, a
// write still going as a test ends would put masking/ back into its
// temporary HOME (see the gateway's keepsRoutes).
func inTest() bool { return os.Getenv("MAGPIE_TEST_SANDBOX") != "" && !ownTest }

// ownTest is set by this package's tests, which read what they write.
var ownTest = false

// Add records r, its Values made from hits as they came: one for each
// placeholder, counted. It returns r as recorded. Errors are swallowed:
// keeping the record must never break a request.
func Add(r Record) Record {
	r, done := Hold(r)
	done("", "")
	return r
}

// Hold is Add for a request whose provider isn't known yet: a group's
// member that fails passes it to the next, so the one it is planned for
// may never get it (Max You and Linka on Discord: the records named the
// group's first member, which no request had reached). r is in memory at
// once, for its route's badge and the answer's Restored, and goes on disk,
// where the summary counts it, once done is told the provider and model
// that had it last ("" keeps r's). Only done's first call counts.
func Hold(r Record) (Record, func(provider, model string)) {
	if len(r.Values) == 0 && r.N == 0 {
		return r, func(string, string) {}
	}
	r.Values = merged(r.Values)
	if r.Time.IsZero() {
		r.Time = clock()
	}
	var body []byte
	if r.Sent != "" && len(r.Sent) <= sentMax {
		// the encoder may make room for all of Sent; keep what it wrote
		body = bytes.Clone(sentEnc().EncodeAll([]byte(r.Sent), nil))
	}
	r.Sent = ""
	store.mu.Lock()
	defer store.mu.Unlock()
	r.Key = r.Time.UnixNano()
	if r.Key <= store.last {
		r.Key = store.last + 1
	}
	store.last = r.Key
	if body != nil {
		store.sent = append(store.sent, kept{r.Key, body})
		store.sentBytes += len(body)
	}
	for len(store.sent) > keepSent || store.sentBytes > sentBudget {
		store.sentBytes -= len(store.sent[0].body)
		store.sent[0] = kept{}
		store.sent = store.sent[1:]
	}
	store.snips = append(store.snips, r)
	if store.first != nil {
		noteFirst(store.first, r)
	}
	if len(store.snips) > keepSnips {
		store.snips = append([]Record(nil), store.snips[len(store.snips)-keepSnips:]...)
	}
	var once sync.Once
	return r, func(provider, model string) { once.Do(func() { settle(r, provider, model) }) }
}

// settle gives r the provider and model that had it, in memory, and
// writes it to its day.
func settle(r Record, provider, model string) {
	r.Provider, r.Model = cmp.Or(provider, r.Provider), cmp.Or(model, r.Model)
	store.mu.Lock()
	defer store.mu.Unlock()
	if i := at(r.Key); i >= 0 {
		store.snips[i].Provider, store.snips[i].Model = r.Provider, r.Model
	}
	if inTest() {
		return
	}
	disk := r
	disk.Snips, disk.Back = nil, nil
	b, err := json.Marshal(disk)
	if err != nil {
		return
	}
	dir := Dir()
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	path := filepath.Join(dir, r.Time.Local().Format(dayForm)+".jsonl")
	if !appendDay(path, append(b, '\n')) {
		return
	}
	if now := clock(); now.Sub(store.pruned) > time.Hour {
		store.pruned = now
		prune(dir, now)
	}
}

// appendDay holds the same persistent lock as archiveDay until the append
// is closed, and releases it before settle prunes completed days
func appendDay(path string, b []byte) bool {
	unlock, held := filelock.Lock(path+".lock", filelock.Wait)
	if !held {
		return false
	}
	defer unlock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	return err == nil && closeErr == nil
}

// Clear deletes every record kept: each day's file, and what memory has
// of them (their snips, the requests' text), and each agent's counts of
// turns looked over (checked.go). A day goes whole, never
// rewritten, so nothing is left half-cleared for a reader; a request still
// going is written to a new day's file once it is done. A day that can't
// be removed stays, and is named in the error. What a placeholder stood
// for is the masker's, in memory alone, and stays there for the answers
// still to come.
func Clear() error {
	store.mu.Lock()
	defer store.mu.Unlock()
	var errs []error
	for _, d := range files(Dir()) {
		if err := os.Remove(d.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
			continue
		}
	}
	store.days = nil
	store.snips, store.sent, store.sentBytes = nil, nil, 0
	errs = append(errs, clearChecked()...)
	return errors.Join(errs...)
}

// merged is vs with one Value for each placeholder, its N the sum, in the
// order they first came. A value found by a finder and later only known
// (masked before) keeps the finder that found it.
func merged(vs []Value) []Value {
	at := map[string]int{}
	var out []Value
	for _, v := range vs {
		if v.N == 0 {
			v.N = 1
		}
		if i, ok := at[v.Placeholder]; ok {
			out[i].N += v.N
			if out[i].By == "known" && v.By != "known" {
				out[i].By = v.By
			}
			if v.Action == "block" {
				out[i].Action = v.Action
			}
			continue
		}
		at[v.Placeholder] = len(out)
		out = append(out, v)
	}
	return out
}

type dayFile struct {
	day, path string
	size, mod int64
}

// files are the days kept, oldest first.
func files(dir string) []dayFile {
	es, _ := os.ReadDir(dir)
	var out []dayFile
	for _, e := range es {
		n := e.Name()
		day, ok := strings.CutSuffix(n, ".jsonl")
		if !ok {
			day, ok = strings.CutSuffix(n, ".jsonl.gz")
		}
		if !ok {
			continue
		}
		if _, err := time.Parse(dayForm, day); err != nil {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, dayFile{day: day, path: filepath.Join(dir, n), size: fi.Size(), mod: fi.ModTime().UnixNano()})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].day != out[j].day {
			return out[i].day < out[j].day
		}
		gi := strings.HasSuffix(out[i].path, ".jsonl.gz")
		gj := strings.HasSuffix(out[j].path, ".jsonl.gz")
		if gi != gj {
			return gi
		}
		return out[i].path < out[j].path
	})
	return out
}

// prune archives completed days, drops the days older than keepDays, then
// drops the oldest completed days until the archives and late plain files
// fit keepBytes. Today's plain file stays for appends.
func prune(dir string, now time.Time) {
	removeArchiveTemps(dir, now)
	today := now.Local().Format(dayForm)
	oldest := now.Local().AddDate(0, 0, -keepDays+1).Format(dayForm)
	for _, d := range files(dir) {
		if d.day >= oldest && d.day < today && strings.HasSuffix(d.path, ".jsonl") {
			archiveDay(d.path)
		}
	}

	fs := files(dir)
	var total int64
	for _, d := range fs {
		total += d.size
	}
	byDay := map[string][]dayFile{}
	for _, d := range fs {
		byDay[d.day] = append(byDay[d.day], d)
	}
	days := make([]string, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	sort.Strings(days)
	for _, day := range days {
		if day >= oldest && (total <= keepBytes || day == today) {
			continue
		}
		for _, d := range byDay[day] {
			if os.Remove(d.path) == nil {
				total -= d.size
			}
		}
	}
	store.days = nil
}

// removeArchiveTemps removes a temp left by a magpie stopped before its
// archive was renamed, once it is old enough not to be another magpie's.
func removeArchiveTemps(dir string, now time.Time) {
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if !strings.Contains(e.Name(), ".jsonl.gz.tmp") {
			continue
		}
		if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > time.Hour {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

type fileState struct {
	size int64
	mod  time.Time
}

func state(fi os.FileInfo) fileState {
	return fileState{size: fi.Size(), mod: fi.ModTime()}
}

func stateSame(path string, was *fileState) bool {
	fi, err := os.Stat(path)
	if was == nil {
		return errors.Is(err, os.ErrNotExist)
	}
	return err == nil && state(fi) == *was
}

// archiveDay merges a completed day with an archive a late write left
// beside it, and replaces the archive whole under the same file lock as
// appends, from the first stat through removal of the plain file
func archiveDay(path string) bool {
	unlock, held := filelock.Lock(path+".lock", filelock.Wait)
	if !held {
		return false
	}
	defer unlock()
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return false
	}
	source := state(fi)
	gzPath := path + ".gz"
	var archive *fileState
	if fi, err := os.Stat(gzPath); err == nil {
		s := state(fi)
		archive = &s
	} else if !errors.Is(err, os.ErrNotExist) {
		return false
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".gz.tmp-*")
	if err != nil {
		return false
	}
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			os.Remove(tmp.Name())
		}
	}()

	z := gzip.NewWriter(tmp)
	seen := map[int64]bool{}
	var writeErr error
	for _, from := range []string{gzPath, path} {
		if from == gzPath && archive == nil {
			continue
		}
		err := readLines(from, func(line []byte) bool {
			var r struct {
				Key int64 `json:"key"`
			}
			if json.Unmarshal(line, &r) != nil {
				return true
			}
			if r.Key != 0 {
				if seen[r.Key] {
					return true
				}
				seen[r.Key] = true
			}
			if _, writeErr = z.Write(line); writeErr != nil {
				return false
			}
			_, writeErr = z.Write([]byte{'\n'})
			return writeErr == nil
		})
		if err != nil || writeErr != nil {
			return false
		}
	}
	if z.Close() != nil || tmp.Sync() != nil || tmp.Close() != nil {
		return false
	}
	if !stateSame(path, &source) || !stateSame(gzPath, archive) {
		return false
	}
	if renameArchive(tmp.Name(), gzPath) != nil {
		return false
	}
	ok = true
	os.Remove(path)
	return true
}

// readLines calls each with each non-blank line of a plain or gzipped day.
func readLines(path string, each func([]byte) bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer z.Close()
		r = z
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if !each(line) {
			return nil
		}
	}
	return sc.Err()
}

// read calls each with the records of path, in the order written; a line
// that doesn't parse, one half-written by another magpie, is skipped.
func read(path string, each func(Record)) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	readLines(path, func(line []byte) bool {
		var r Record
		if json.Unmarshal(line, &r) == nil {
			each(r)
		}
		return true
	})
	return fi.Size()
}

// readDay calls each with one day's records from its archive and a late
// plain file, a record written to both once.
func readDay(fs []dayFile, each func(Record)) {
	fs = slices.Clone(fs)
	sort.Slice(fs, func(i, j int) bool {
		gi := strings.HasSuffix(fs[i].path, ".jsonl.gz")
		gj := strings.HasSuffix(fs[j].path, ".jsonl.gz")
		if gi != gj {
			return gi
		}
		return fs[i].path < fs[j].path
	})
	seen := map[int64]bool{}
	for _, d := range fs {
		read(d.path, func(r Record) {
			if r.Key != 0 {
				if seen[r.Key] {
					return
				}
				seen[r.Key] = true
			}
			each(r)
		})
	}
}

func dayKey(fs []dayFile) string {
	var key strings.Builder
	for _, d := range fs {
		key.WriteString(d.path)
		key.WriteByte(':')
		key.WriteString(strconv.FormatInt(d.size, 10))
		key.WriteByte(':')
		key.WriteString(strconv.FormatInt(d.mod, 10))
		key.WriteByte('|')
	}
	return key.String()
}

// at is where memory has the record of key, -1 where it hasn't.
func at(key int64) int {
	i := sort.Search(len(store.snips), func(i int) bool { return store.snips[i].Key >= key })
	if i < len(store.snips) && store.snips[i].Key == key {
		return i
	}
	return -1
}

// withSnips is r with what memory has for it: its snips and what the
// answer put back.
func withSnips(r Record) Record {
	if i := at(r.Key); i >= 0 {
		r.Snips, r.Back = store.snips[i].Snips, store.snips[i].Back
	}
	return r
}

// Restored tells the record of key what its answer put back: by
// placeholder, the places, and how many placeholders had no value left to
// put back. The map stays in memory with the snips; the two totals are
// added to the day's checked counts, which keep them for the summary.
func Restored(key int64, put map[string]int, notPut int) {
	if key == 0 || len(put) == 0 && notPut == 0 {
		return
	}
	store.mu.Lock()
	var agent string
	var when time.Time
	total := 0
	if i := at(key); i >= 0 {
		back := map[string]int{}
		for p, n := range store.snips[i].Back {
			back[p] = n
		}
		for p, n := range put {
			back[p] += n
			total += n
		}
		store.snips[i].Back = back
		agent, when = store.snips[i].Agent, store.snips[i].Time
	}
	store.mu.Unlock()
	if !when.IsZero() {
		countDay(when.Local().Format(dayForm), agent, func(c *tally) {
			c.PutBack += total
			c.NotPutBack += notPut
		})
	}
}

// SentOf is the request of key as the vendor got it, while memory keeps
// it.
func SentOf(key int64) (string, bool) {
	var body []byte
	store.mu.Lock()
	for _, k := range store.sent {
		if k.key == key {
			body = k.body
			break
		}
	}
	store.mu.Unlock()
	if body == nil {
		return "", false
	}
	b, err := sentDec().DecodeAll(body, nil)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// Filter narrows List: by kind (one, or several split by commas), by
// finder, by agent or provider, "" is any; Blocked keeps only the requests
// masking held back. Value, where set, keeps a record only for a value it
// takes, one that also has the kind and finder asked for: the page's
// search, which asks the masker's memory what each placeholder stood for
// (a record holds no value). It is called under the store's lock, so it
// never calls back into this package.
type Filter struct {
	Kind, By, Agent, Provider string
	Blocked                   bool
	Value                     func(Value) bool
}

func (f Filter) takes(r Record) bool {
	if f.Agent != "" && r.Agent != f.Agent || f.Provider != "" && r.Provider != f.Provider || f.Blocked && !r.Blocked {
		return false
	}
	if f.Kind == "" && f.By == "" && f.Value == nil {
		return true
	}
	kinds := strings.Split(f.Kind, ",")
	for _, v := range r.Values {
		if (f.Kind == "" || slices.Contains(kinds, v.Kind)) && (f.By == "" || v.By == f.By) && (f.Value == nil || f.Value(v)) {
			return true
		}
	}
	return false
}

// List is up to limit records before key (0: the latest), newest first,
// that f takes, and whether there are more.
func List(before int64, limit int, f Filter) ([]Record, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if limit <= 0 {
		limit = 50
	}
	var out []Record
	fs := files(Dir())
	for i := len(fs) - 1; i >= 0; {
		dayName := fs[i].day
		j := i
		for j >= 0 && fs[j].day == dayName {
			j--
		}
		group := fs[j+1 : i+1]
		i = j
		if before > 0 && time.Unix(0, before).Local().Format(dayForm) < dayName {
			continue
		}
		var day []Record
		readDay(group, func(r Record) {
			if (before == 0 || r.Key < before) && f.takes(r) {
				day = append(day, r)
			}
		})
		// a record goes on disk once its request is done (Hold), so a
		// long one comes after later ones: the list is in key order, as
		// the next page's before needs
		slices.SortStableFunc(day, func(a, b Record) int { return cmp.Compare(a.Key, b.Key) })
		for j := len(day) - 1; j >= 0; j-- {
			if len(out) == limit {
				return out, true
			}
			out = append(out, withSnips(day[j]))
		}
	}
	if inTest() {
		// nothing on disk: the records in memory
		for j := len(store.snips) - 1; j >= 0; j-- {
			r := store.snips[j]
			if (before == 0 || r.Key < before) && f.takes(r) {
				if len(out) == limit {
					return out, true
				}
				out = append(out, r)
			}
		}
	}
	return out, false
}

// Get is the record of key, with its snips while memory has them.
func Get(key int64) (Record, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if i := at(key); i >= 0 {
		return store.snips[i], true
	}
	day := time.Unix(0, key).Local().Format(dayForm)
	var got Record
	ok := false
	var onDay []dayFile
	for _, f := range files(Dir()) {
		if f.day == day {
			onDay = append(onDay, f)
		}
	}
	readDay(onDay, func(r Record) {
		if r.Key == key {
			got, ok = r, true
		}
	})
	return got, ok
}

// OfRoute is the record of the trace's route id, while memory has it.
func OfRoute(id int64) (Record, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for j := len(store.snips) - 1; j >= 0; j-- {
		if store.snips[j].Route == id {
			return store.snips[j], true
		}
	}
	return Record{}, false
}
