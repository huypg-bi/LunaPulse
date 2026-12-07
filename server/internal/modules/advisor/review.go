package advisor

import (
	"context"
	"fmt"
	"strings"
)

// Cycle lengths outside this range get a plain "see a doctor" note.
const (
	shortestNormalCycle = 21
	longestNormalCycle  = 45
	notableDisturbed    = 3 // days of poor sleep or stress worth mentioning
)

// ReviewInput is a closed cycle in numbers only: no identity, dates or notes.
type ReviewInput struct {
	CycleDays      int `json:"cycle_days"`
	UsualCycleDays int `json:"usual_cycle_days"` // 0 when there is no earlier cycle
	LoggedDays     int `json:"logged_days"`      // check-ins before ovulation
	InsomniaDays   int `json:"insomnia_days"`
	LateSleepDays  int `json:"late_sleep_days"`
	StressDays     int `json:"stress_days"`
	DisturbedDays  int `json:"disturbed_days"` // days with any of the three
	SupplementDays int `json:"supplement_days"`
}

// Comment is one or two warm sentences about a cycle.
type Comment struct {
	Text   string `json:"comment"`
	Source string `json:"source"`
}

func outOfRange(days int) bool { return days < shortestNormalCycle || days > longestNormalCycle }

// Review writes the comment from fixed rules. It never claims a cause.
func (RuleService) Review(_ context.Context, in ReviewInput) (Comment, error) {
	gap := 0
	if in.UsualCycleDays > 0 {
		gap = in.CycleDays - in.UsualCycleDays
	}
	disturbed := in.DisturbedDays >= notableDisturbed

	var main string
	switch {
	case outOfRange(in.CycleDays):
		main = fmt.Sprintf("Chu kỳ này dài %d ngày, ngoài khoảng thường gặp; nếu còn lặp lại, bạn nên đi khám nhé.", in.CycleDays)
	case in.LoggedDays == 0:
		main = "Check-in thêm ở nửa đầu chu kỳ để mình nhìn ra thói quen nào hợp với bạn nhé."
	case disturbed && gap >= 2:
		main = fmt.Sprintf("Có %d ngày ngủ chưa ngon hoặc căng thẳng và bà dì ghé muộn hơn %d ngày; hai chuyện có thể liên quan đó.", in.DisturbedDays, gap)
	case disturbed:
		main = fmt.Sprintf("Dù có %d ngày ngủ chưa ngon hoặc căng thẳng, bạn đã đi qua chu kỳ này; tối nay thương mình ngủ sớm nha.", in.DisturbedDays)
	case gap >= 2:
		main = fmt.Sprintf("Sinh hoạt khá êm mà bà dì vẫn ghé muộn hơn %d ngày; cơ thể đôi khi đổi nhịp, mình theo dõi tiếp nhé.", gap)
	case gap <= -2:
		main = fmt.Sprintf("Bà dì ghé sớm hơn thường lệ %d ngày, mình cùng để ý thêm ở chu kỳ sau nhé.", -gap)
	default:
		main = "Chu kỳ vừa rồi khá êm, giữ nhịp ăn ngủ này là tuyệt lắm đó!"
	}

	parts := []string{main}
	if in.SupplementDays > 0 && !outOfRange(in.CycleDays) {
		parts = append(parts, fmt.Sprintf("Bạn còn nhớ bổ sung %d ngày, giỏi ghê!", in.SupplementDays))
	}
	return Comment{Text: strings.Join(parts, " "), Source: SourceRules}, nil
}
