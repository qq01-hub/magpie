package routes

import (
	"slices"
	"testing"
	"time"
)

// wowbbs on Discord: a group of check-in accounts, each given free quota
// that lapses on its own day, and a paid one. Free quota by expiry spends
// the free quota lost soonest first, goes on to the next free one as one
// is used up, and the paid one only when no free one has quota left.
func TestFreeExpiringSpendsSoonestFreeFirst(t *testing.T) {
	now := time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
	at := func(h int) time.Time { return now.Add(time.Duration(h) * time.Hour) }
	cases := []struct {
		name  string
		seats []Seat
		want  []int
	}{
		{
			// the paid one listed first, renewing soonest of all (Smart
			// would put it first): it waits behind every free one, and the
			// free go by when theirs is lost — a lapse as a renewal
			name: "free by expiry, paid last",
			seats: []Seat{
				{Key: "paid", Known: true, Used: 10, Soon: []time.Time{at(1)}},
				{Key: "workbuddy", Known: true, FreePlan: true, Used: 40, Soon: []time.Time{at(72)}},
				{Key: "minimax", Known: true, FreePlan: true, Used: 5, Lapse: at(20)},
				{Key: "trae", Known: true, Free: true, Used: 70, Soon: []time.Time{at(300), at(48)}},
			},
			want: []int{2, 3, 1, 0},
		},
		{
			// the soonest free one used up: the next free one, not the paid
			name: "used up goes last",
			seats: []Seat{
				{Key: "paid", Known: true, Used: 10},
				{Key: "a", Known: true, FreePlan: true, Used: 100, Soon: []time.Time{at(2)}},
				{Key: "b", FreePlan: true, Spent: true, Soon: []time.Time{at(3)}},
				{Key: "c", Known: true, FreePlan: true, Used: 50, Soon: []time.Time{at(30)}},
			},
			want: []int{3, 0, 2, 1},
		},
		{
			// a free one that tells no expiry after those that do; those
			// expiring in the same hour keep their listed order
			name: "unknown expiry and ties",
			seats: []Seat{
				{Key: "x", FreePlan: true},
				{Key: "y", Known: true, FreePlan: true, Soon: []time.Time{at(5).Add(10 * time.Minute)}},
				{Key: "z", Known: true, FreePlan: true, Soon: []time.Time{at(5)}},
			},
			want: []int{1, 2, 0},
		},
		{
			// no free one: the paid as Smart orders them
			name: "none free is Smart",
			seats: []Seat{
				{Key: "late", Known: true, Used: 10, Soon: []time.Time{at(100)}},
				{Key: "soon", Known: true, Used: 10, Soon: []time.Time{at(10)}},
				{Key: "low", Known: true, Used: 95, Soon: []time.Time{at(1)}},
			},
			want: []int{1, 0, 2},
		},
	}
	for _, c := range cases {
		if got := Apply(FreeExpiring, "group/x", c.seats); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestExpiresIsTheSoonest(t *testing.T) {
	a, b, c := time.Unix(300, 0), time.Unix(100, 0), time.Unix(200, 0)
	if got := Expires(Seat{Soon: []time.Time{a, b}, Lapse: c}); !got.Equal(b) {
		t.Errorf("renewals and lapse: %v, want %v", got, b)
	}
	if got := Expires(Seat{Lapse: c}); !got.Equal(c) {
		t.Errorf("lapse alone: %v", got)
	}
	if got := Expires(Seat{}); !got.IsZero() {
		t.Errorf("nothing told: %v", got)
	}
}

// A group whose free accounts are given quota that lapses on one day (a
// check-in group whose accounts all reset together, e.g. WorkBuddy's daily
// credits): those renewing in the same hour go by how much of what is left
// would be lost soon unspent, most first, as Least used first does. So the
// one with the most to lose is spent first, and the second's own quota
// isn't left to expire while the first is drained in its listed order. The
// seat with the biggest Lapsing is listed last, so listed order alone would
// put it behind the others.
func TestFreeExpiringSpendsLapsingFirstWhenRenewingTogether(t *testing.T) {
	now := time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)
	renew := now.Add(21 * time.Hour)
	seats := []Seat{
		{Key: "durable", Known: true, FreePlan: true, Used: 5, Soon: []time.Time{renew}, Lapsing: 2},
		{Key: "small-lapse", Known: true, FreePlan: true, Used: 12, Soon: []time.Time{renew}, Lapsing: 20},
		{Key: "big-lapse", Known: true, FreePlan: true, Used: 30, Soon: []time.Time{renew}, Lapsing: 60},
	}
	got := keys(seats, Apply(FreeExpiring, "group/x", seats))
	want := []string{"big-lapse", "small-lapse", "durable"}
	if !slices.Equal(got, want) {
		t.Fatalf("%v, want %v", got, want)
	}
}

func TestFreeQuotaTiesBreakByLapsingWithinKnownExpiryHour(t *testing.T) {
	now := time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)
	at := func(h int) time.Time { return now.Add(time.Duration(h) * time.Hour) }
	seats := []Seat{
		{Key: "later-big", Known: true, FreePlan: true, Used: 20, Soon: []time.Time{at(22)}, Lapsing: 90},
		{Key: "unknown-first", Known: true, FreePlan: true, Lapsing: 0.1},
		{Key: "same-small", Known: true, FreePlan: true, Used: 10, Soon: []time.Time{at(21).Add(5 * time.Minute)}, Lapsing: 2},
		{Key: "paid-smart-a", Known: true, Used: 20, Soon: []time.Time{at(30)}, Lapsing: 100, Priced: true, Cost: 0.5},
		{Key: "same-big", Known: true, FreePlan: true, Used: 40, Lapse: at(21).Add(50 * time.Minute), Lapsing: 60},
		{Key: "unknown-second", Known: true, FreePlan: true, Lapsing: 88},
		{Key: "same-middle", Known: true, FreePlan: true, Used: 30, Soon: []time.Time{at(21).Add(30 * time.Minute)}, Lapsing: 20},
		{Key: "same-equal-first", Known: true, FreePlan: true, Used: 15, Soon: []time.Time{at(21).Add(10 * time.Minute)}, Lapsing: 1},
		{Key: "paid-smart-b", Known: true, Used: 60, Soon: []time.Time{at(31)}, Priced: true, Cost: 0.2},
		{Key: "same-equal-second", Known: true, FreePlan: true, Used: 25, Soon: []time.Time{at(21).Add(40 * time.Minute)}, Lapsing: 1},
		{Key: "spent-free", Known: true, FreePlan: true, Used: 100, Soon: []time.Time{at(21)}, Lapsing: 100},
	}
	cases := []struct {
		name     string
		strategy Strategy
		want     []string
	}{
		{
			name:     "expiring keeps expiry and tier order",
			strategy: FreeExpiring,
			want:     []string{"same-big", "same-middle", "same-small", "same-equal-first", "same-equal-second", "later-big", "unknown-first", "unknown-second", "paid-smart-a", "paid-smart-b", "spent-free"},
		},
		{
			name:     "free-cheapest keeps its paid price order",
			strategy: FreeCheapest,
			want:     []string{"same-big", "same-middle", "same-small", "same-equal-first", "same-equal-second", "later-big", "unknown-first", "unknown-second", "paid-smart-b", "paid-smart-a", "spent-free"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := keys(seats, Apply(c.strategy, "group/x", seats)); !slices.Equal(got, c.want) {
				t.Fatalf("%v, want %v", got, c.want)
			}
		})
	}
}
