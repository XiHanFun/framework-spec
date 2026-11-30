package rules_test

import (
	"slices"
	"testing"
	"time"

	"github.com/xihanfun/framework-spec/conformance"
	"github.com/xihanfun/framework-spec/conformance/rules"
)

func TestDelayTiersFollowTheVectors(t *testing.T) {
	vectors, err := conformance.DelayTiers()
	if err != nil {
		t.Fatal(err)
	}
	seconds := func(values []int64) []time.Duration {
		tiers := make([]time.Duration, len(values))
		for i, value := range values {
			tiers[i] = time.Duration(value) * time.Second
		}
		return tiers
	}
	if !slices.Equal(seconds(vectors.DefaultSeconds), rules.DefaultDelayTiers) {
		t.Errorf("default tiers = %v, want %v", seconds(vectors.DefaultSeconds), rules.DefaultDelayTiers)
	}
	if time.Duration(vectors.MinSeconds)*time.Second != rules.MinDelayTier || time.Duration(vectors.MaxSeconds)*time.Second != rules.MaxDelayTier || vectors.MaxCount != rules.MaxDelayTierCount {
		t.Errorf("limits = %d s, %d s and %d tiers", vectors.MinSeconds, vectors.MaxSeconds, vectors.MaxCount)
	}
	for _, c := range vectors.Configurations.Valid {
		tiers, ok := rules.ParseDelayTiers(c.Values)
		if !ok || !slices.Equal(tiers, seconds(c.TiersSeconds)) {
			t.Errorf("%s: tiers = %v (%v), want %v", c.Name, tiers, ok, seconds(c.TiersSeconds))
		}
	}
	for _, c := range vectors.Configurations.Invalid {
		if tiers, ok := rules.ParseDelayTiers(c.Values); ok {
			t.Errorf("%s: %v must be rejected, got %v", c.Name, c.Values, tiers)
		}
	}
	for _, c := range vectors.Selections {
		tiers := rules.DefaultDelayTiers
		if c.TiersSeconds != nil {
			tiers = seconds(c.TiersSeconds)
		}
		tier, deliver := rules.DelayTier(tiers, time.Duration(c.RemainingMs)*time.Millisecond)
		switch {
		case c.TierMs == nil && !deliver:
			t.Errorf("%s: tier %v, want delivery", c.Name, tier)
		case c.TierMs != nil && (deliver || tier != time.Duration(*c.TierMs)*time.Millisecond):
			t.Errorf("%s: tier %v (deliver %v), want %d ms", c.Name, tier, deliver, *c.TierMs)
		}
	}
}

func TestOutboxBacklogFollowsTheVectors(t *testing.T) {
	vectors, err := conformance.OutboxBacklog()
	if err != nil {
		t.Fatal(err)
	}
	origin := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	at := func(ms int64) time.Time { return origin.Add(time.Duration(ms) * time.Millisecond) }
	optional := func(ms *int64) *time.Time {
		if ms == nil {
			return nil
		}
		value := at(*ms)
		return &value
	}
	for _, c := range vectors.Cases {
		rows := make([]rules.OutboxRow, len(c.Rows))
		for i, row := range c.Rows {
			rows[i] = rules.OutboxRow{CreatedAt: at(row.CreatedAtMs), NotBefore: optional(row.NotBeforeMs), NextAttemptAt: optional(row.NextAttemptAtMs), Attempts: row.Attempts, Dispatched: row.Dispatched, DeadLettered: row.DeadLettered}
		}
		pending, oldest, deadLettered := rules.OutboxBacklog(rows, at(c.NowMs))
		if pending != c.Pending || deadLettered != c.DeadLettered {
			t.Errorf("%s: pending %d and dead-lettered %d, want %d and %d", c.Name, pending, deadLettered, c.Pending, c.DeadLettered)
		}
		switch {
		case c.OldestPendingMs == nil && oldest != nil, c.OldestPendingMs != nil && oldest == nil:
			t.Errorf("%s: oldest %v, want %v", c.Name, oldest, c.OldestPendingMs)
		case c.OldestPendingMs != nil && *oldest != time.Duration(*c.OldestPendingMs)*time.Millisecond:
			t.Errorf("%s: oldest %v, want %d ms", c.Name, *oldest, *c.OldestPendingMs)
		}
	}
}
