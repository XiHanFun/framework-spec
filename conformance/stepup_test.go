package conformance_test

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xihanfun/framework-spec/conformance"
)

// jsonNumber 是 RFC-0008「二次验证」认的 auth_time 写法：JSON 数字的文法，不带空白与 + 号。
var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// stepUpOutcome 按 RFC-0008「二次验证」第 2 条独立判定：满足时为空串，否则为错误码。
func stepUpOutcome(c conformance.StepUpEvaluation) string {
	if !c.Authenticated {
		return "SECURITY_DENIED_001"
	}
	if len(c.Actor) > 0 {
		return "SECURITY_DENIED_008"
	}
	if len(c.AuthTime) != 1 || !jsonNumber.MatchString(c.AuthTime[0]) {
		return "SECURITY_DENIED_007"
	}
	authTime, err := strconv.ParseFloat(c.AuthTime[0], 64)
	if err != nil || math.IsInf(authTime, 0) || math.IsNaN(authTime) {
		return "SECURITY_DENIED_007"
	}
	if float64(c.Now)-authTime > float64(c.MaxAge) {
		return "SECURITY_DENIED_007"
	}
	return ""
}

// TestStepUpEvaluationsFollowTheRules 按判定顺序重算每条样例。
func TestStepUpEvaluationsFollowTheRules(t *testing.T) {
	vectors, err := conformance.StepUp()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range vectors.Evaluations {
		if got := stepUpOutcome(c); got != c.Code {
			t.Errorf("%s: got %q, want %q", c.Name, got, c.Code)
		}
	}
}

// TestStepUpChallengesNameThePresentedScheme 按 protocol/http.md 重算质询：只质询出示的方案，按已登记的写法输出，Bearer 带 RFC 9470 的参数。
func TestStepUpChallengesNameThePresentedScheme(t *testing.T) {
	vectors, err := conformance.StepUp()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range vectors.Challenges {
		scheme := c.Presented
		for _, registered := range c.Schemes {
			if strings.EqualFold(registered, c.Presented) {
				scheme = registered
				break
			}
		}
		want := scheme
		if strings.EqualFold(scheme, "Bearer") {
			want = fmt.Sprintf(`%s error="insufficient_user_authentication", max_age="%d"`, scheme, c.MaxAge)
		}
		if want != c.Challenge {
			t.Errorf("%s: got %q, want %q", c.Name, want, c.Challenge)
		}
	}
}
