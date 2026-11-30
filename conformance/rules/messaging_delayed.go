package rules

import (
	"slices"
	"time"
)

// 延迟投递的档位（RFC-0009「延迟投递」第 6 条，ADR-0366）。
const (
	// MinDelayTier 是一个档位的下限。
	MinDelayTier = time.Second
	// MaxDelayTier 是一个档位的上限。
	MaxDelayTier = 24 * time.Hour
	// MaxDelayTierCount 是档位个数的上限。
	MaxDelayTierCount = 32
)

// DefaultDelayTiers 是缺省档位（升序）：1、5、10、30 秒，1、5、10、30 分钟，1、2、6、12 小时，1 天。
var DefaultDelayTiers = []time.Duration{
	time.Second, 5 * time.Second, 10 * time.Second, 30 * time.Second,
	time.Minute, 5 * time.Minute, 10 * time.Minute, 30 * time.Minute,
	time.Hour, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
}

// ParseDelayTiers 按配置 DelayTiersSeconds 的各项文本读出档位（升序），不合法时返回假：
// 每项只收十进制数字，是 1 到 86400 之间的整秒，各项不能重复，项数 1 到 32；次序不限。
func ParseDelayTiers(values []string) ([]time.Duration, bool) {
	if len(values) == 0 || len(values) > MaxDelayTierCount {
		return nil, false
	}
	tiers := make([]time.Duration, 0, len(values))
	for _, value := range values {
		if value == "" || len(value) > 10 {
			return nil, false
		}
		var seconds int64
		for _, c := range value {
			if c < '0' || c > '9' {
				return nil, false
			}
			seconds = seconds*10 + int64(c-'0')
		}
		tier := time.Duration(seconds) * time.Second
		if tier < MinDelayTier || tier > MaxDelayTier || slices.Contains(tiers, tier) {
			return nil, false
		}
		tiers = append(tiers, tier)
	}
	slices.Sort(tiers)
	return tiers, true
}

// DelayTier 按剩余延迟选档（tiers 升序）：剩余延迟不大于 0 时直接投递（deliver 为真）；
// 否则取不超过剩余延迟的最大档位，剩余延迟不到最小档位时取最小档位。
func DelayTier(tiers []time.Duration, remaining time.Duration) (tier time.Duration, deliver bool) {
	if remaining <= 0 {
		return 0, true
	}
	tier = tiers[0]
	for _, candidate := range tiers {
		if candidate <= remaining {
			tier = candidate
		}
	}
	return tier, false
}

// OutboxRow 是发件箱的一行里与积压有关的字段：NotBefore 为 nil 表示立即发布的行，NextAttemptAt 为 nil 表示旧行。
type OutboxRow struct {
	CreatedAt     time.Time
	NotBefore     *time.Time
	NextAttemptAt *time.Time
	Attempts      int
	Dispatched    bool
	DeadLettered  bool
}

// OutboxBacklog 数出发件箱健康项的积压（RFC-0009「发件箱」的健康项，ADR-0366）：
// pending 是该投递的未投递行（没有投递成功、没有进死信、NotBefore 为空或不晚于 now，含退避中的），
// oldest 是其中最老一条的等待时间（从 NotBefore 起算，为空时从创建时间起算，起算时刻在 now 之后时为 0；没有这样的行为 nil），
// deadLettered 是死信行数。下一次投递时间与尝试次数不影响计数。
func OutboxBacklog(rows []OutboxRow, now time.Time) (pending int, oldest *time.Duration, deadLettered int) {
	var since *time.Time
	for _, row := range rows {
		if row.Dispatched {
			continue
		}
		if row.DeadLettered {
			deadLettered++
			continue
		}
		start := row.CreatedAt
		if row.NotBefore != nil {
			if row.NotBefore.After(now) {
				continue
			}
			start = *row.NotBefore
		}
		pending++
		if since == nil || start.Before(*since) {
			since = &start
		}
	}
	if since != nil {
		age := max(now.Sub(*since), 0)
		oldest = &age
	}
	return pending, oldest, deadLettered
}
