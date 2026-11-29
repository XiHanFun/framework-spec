package conformance_test

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/xihanfun/framework-spec/conformance"
)

// rateLimitParams 按 RFC-0006「限流」核对额度并给出补充间隔与生效的 Burst；不合法时 ok 为 false。
func rateLimitParams(permitLimit, period int64, burst *int64) (interval, permits int64, ok bool) {
	if permitLimit < 1 || period < 1000 || period > 86_400_000_000 {
		return 0, 0, false
	}
	interval = period / permitLimit
	permits = permitLimit
	if burst != nil {
		permits = *burst
	}
	if interval < 1 || permits < 1 || permits > permitLimit {
		return 0, 0, false
	}
	return interval, permits, true
}

// TestRateLimitLimitsFollowTheRanges 按公式重算额度样例：合法的给出同样的间隔与 Burst，不合法的被拒绝。
func TestRateLimitLimitsFollowTheRanges(t *testing.T) {
	vectors, err := conformance.RateLimits()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range vectors.Limits.Valid {
		interval, permits, ok := rateLimitParams(c.PermitLimit, c.PeriodMicroseconds, c.Burst)
		if !ok || interval != c.IntervalMicroseconds || permits != c.BurstPermits {
			t.Errorf("%s: got interval %d, burst %d, valid %v; want %d, %d", c.Name, interval, permits, ok, c.IntervalMicroseconds, c.BurstPermits)
		}
	}
	for _, c := range vectors.Limits.Invalid {
		if _, _, ok := rateLimitParams(c.PermitLimit, c.PeriodMicroseconds, c.Burst); ok {
			t.Errorf("%s: the limit must be rejected", c.Name)
		}
	}
}

// TestRateLimitSequencesFollowGCRA 按 RFC-0006 的 GCRA 公式独立重算每个判定序列。
func TestRateLimitSequencesFollowGCRA(t *testing.T) {
	vectors, err := conformance.RateLimits()
	if err != nil {
		t.Fatal(err)
	}
	for _, sequence := range vectors.Sequences {
		interval, burst, ok := rateLimitParams(sequence.PermitLimit, sequence.PeriodMicroseconds, sequence.Burst)
		if !ok {
			t.Errorf("%s: the limit must be valid", sequence.Name)
			continue
		}
		for _, permits := range sequence.InvalidPermits {
			if permits >= 1 && permits <= burst {
				t.Errorf("%s: %d permits are valid for burst %d", sequence.Name, permits, burst)
			}
		}
		tolerance := interval * burst
		// 没有记录时 TAT 取现在；时刻从 0 起，所以用 -1 表示还没有记录
		tat := int64(-1)
		last := int64(0)
		for index, step := range sequence.Steps {
			if step.At < last {
				t.Errorf("%s step %d: the time goes backwards", sequence.Name, index)
			}
			last = step.At
			now := step.At
			start := max(tat, now)
			next := start + step.Permits*interval
			var allowed bool
			var remaining, retryAfter, resetAfter int64
			if next-now > tolerance {
				remaining = (tolerance - (start - now)) / interval
				retryAfter = next - now - tolerance
				resetAfter = start - now
			} else {
				allowed = true
				tat = next
				remaining = (tolerance - (next - now)) / interval
				resetAfter = next - now
			}
			if allowed != step.Allowed || remaining != step.Remaining || retryAfter != step.RetryAfter || resetAfter != step.ResetAfter {
				t.Errorf("%s step %d: got allowed %v, remaining %d, retryAfter %d, resetAfter %d; want %v, %d, %d, %d",
					sequence.Name, index, allowed, remaining, retryAfter, resetAfter, step.Allowed, step.Remaining, step.RetryAfter, step.ResetAfter)
			}
		}
	}
}

// TestRateLimitAddressesNormalize 按 RFC-0006 归一化来源地址：IPv4 整个地址，IPv6 前 64 位，解析不了的照原文。
func TestRateLimitAddressesNormalize(t *testing.T) {
	vectors, err := conformance.RateLimits()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range vectors.Addresses {
		got := c.Input
		if address, err := netip.ParseAddr(c.Input); err == nil {
			address = address.Unmap()
			if address.Is4() {
				got = address.String()
			} else if prefix, err := address.WithZone("").Prefix(64); err == nil {
				got = prefix.String()
			}
		}
		if got != c.Value {
			t.Errorf("%s: got %q, want %q", c.Name, got, c.Value)
		}
	}
}

// TestRateLimitPartitionsDerive 按 RFC-0006 重算规范串与分区键。
func TestRateLimitPartitionsDerive(t *testing.T) {
	vectors, err := conformance.RateLimits()
	if err != nil {
		t.Fatal(err)
	}
	field := func(value string) string { return fmt.Sprintf(":%d.%s", len(value), value) }
	for _, c := range vectors.Partitions {
		var canonical strings.Builder
		for _, dimension := range []struct {
			name   string
			fields []string
		}{
			{"operation", optional(c.Operation)},
			{"address", optional(c.Address)},
			{"tenant", optional(c.Tenant)},
			{"principal", principalFields(c.Principal)},
		} {
			if dimension.fields == nil {
				continue
			}
			canonical.WriteString(dimension.name)
			for _, value := range dimension.fields {
				canonical.WriteString(field(value))
			}
			canonical.WriteString(";")
		}
		digest := sha256.Sum256([]byte(canonical.String()))
		key := "ratelimit:" + c.Rule + ":" + base64.RawURLEncoding.EncodeToString(digest[:])
		if canonical.String() != c.Canonical || key != c.Key {
			t.Errorf("%s: got canonical %q and key %q; want %q and %q", c.Name, canonical.String(), key, c.Canonical, c.Key)
		}
	}
}

// optional 把一个可选维度写成它的字段：没有值即不分区（nil）。
func optional(value *string) []string {
	if value == nil {
		return nil
	}
	return []string{*value}
}

// principalFields 把主体写成认证方案与 ID 两个字段。
func principalFields(principal *conformance.RateLimitPrincipal) []string {
	if principal == nil {
		return nil
	}
	return []string{principal.Scheme, principal.ID}
}
