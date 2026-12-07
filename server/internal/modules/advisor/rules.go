package advisor

import (
	"context"
	"slices"

	"lunapulse/server/internal/modules/dailylog"
)

// RuleService is the offline advisor used when no API key is configured.
type RuleService struct{}

type rule struct {
	match                 func(Input) bool
	eat, avoid, lifestyle string
}

func has(code string) func(Input) bool {
	return func(in Input) bool { return slices.Contains(in.Lifestyle, code) }
}

// Ordered by priority: the first match wins, which keeps each line very short.
var rules = []rule{
	{
		func(in Input) bool { return in.BodyState == dailylog.BodySeverePain },
		"Súp ấm, thực phẩm giàu magie (chuối, hạt bí)",
		"Đồ lạnh, rượu bia, caffeine",
		"Ôm túi chườm, nằm nghỉ; đau không giảm thì đi khám",
	},
	{
		func(in Input) bool { return in.Flow == dailylog.FlowHeavy || in.Flow == dailylog.FlowVeryHeavy },
		"Bổ sung sắt (thịt bò, rau bina) kèm vitamin C (cam, ổi)",
		"Trà đặc, cà phê ngay sau bữa ăn (giảm hấp thu sắt)",
		"Dâu rào rào thì nghỉ nhiều, uống đủ nước, đừng gắng sức",
	},
	{
		func(in Input) bool {
			return in.BodyState == dailylog.BodyModeratePain || in.BodyState == dailylog.BodyMildPain
		},
		"Tăng magie (hạt, chocolate đen), trà gừng ấm",
		"Đồ lạnh, đồ quá mặn",
		"Ôm túi chườm 15–20 phút cho bụng dịu, rồi ngủ sớm nha",
	},
	{
		has(dailylog.Insomnia),
		"Thực phẩm giàu magie, sữa ấm, yến mạch",
		"Caffeine sau 14 giờ, ăn no sát giờ ngủ",
		"Tắt màn hình 30 phút trước ngủ, ngủ trước 23 giờ",
	},
	{
		has(dailylog.Stress),
		"Cá béo, các loại hạt, trà hoa cúc",
		"Đồ ngọt nhiều đường, thêm cà phê",
		"Thở chậm 5 phút, đi bộ nhẹ",
	},
	{
		func(in Input) bool { return in.BodyState == dailylog.BodyFatigue },
		"Đủ đạm và sắt, chia nhỏ bữa ăn",
		"Bỏ bữa, nước tăng lực",
		"Chợp mắt 20 phút, ưu tiên ngủ đủ 7–9 giờ",
	},
	{
		has(dailylog.SleepLate),
		"Bữa tối nhẹ, giàu rau và đạm",
		"Caffeine buổi chiều, đồ ăn khuya",
		"Đi ngủ sớm hơn 30 phút so với hôm qua",
	},
	{
		has(dailylog.Caffeine),
		"Nước lọc, trà thảo mộc",
		"Thêm cà phê hoặc trà đặc hôm nay",
		"Uống đủ 1,5–2 lít nước",
	},
	{
		has(dailylog.IrregularEating),
		"3 bữa đúng giờ, có rau xanh và tinh bột nguyên hạt",
		"Nhịn ăn, ăn bù quá no",
		"Đặt giờ ăn cố định",
	},
	{
		has(dailylog.IntenseExercise),
		"Bù nước và điện giải, đủ đạm",
		"Tập khi bụng đói",
		"Xen ngày tập nhẹ như yoga, đi bộ",
	},
}

var phaseDefaults = map[string]rule{
	PhaseMenstrual:  {eat: "Thực phẩm giàu sắt và vitamin C", avoid: "Đồ lạnh, rượu bia", lifestyle: "Mùa dâu nhớ giữ ấm, vận động nhẹ thôi"},
	PhaseFollicular: {eat: "Đạm nạc, rau xanh, ngũ cốc nguyên hạt", avoid: "Thức ăn nhiều dầu mỡ", lifestyle: "Lúc này hợp để tập đều đặn đó"},
	PhaseOvulatory:  {eat: "Rau củ nhiều màu, đủ nước", avoid: "Rượu bia, thức khuya", lifestyle: "Mùa hoa nở: ngủ đủ giấc, vận động vừa sức"},
	PhaseLuteal:     {eat: "Magie và vitamin B6 (chuối, hạt, cá)", avoid: "Đồ mặn, đường tinh luyện", lifestyle: "Chờ bà dì ghé: ngủ đủ, bớt áp lực"},
	PhaseLate:       {eat: "Ăn đủ bữa, đủ chất béo tốt", avoid: "Ăn kiêng khắt khe, thức khuya", lifestyle: "Bà dì đến muộn: thư giãn; nếu có thể mang thai thì thử thai nhé"},
	PhaseUnknown:    {eat: "Rau xanh, trái cây, đủ đạm", avoid: "Thức khuya, quá nhiều caffeine", lifestyle: "Ghi nhận mỗi ngày để mình hiểu bạn hơn"},
}

func (RuleService) Advise(_ context.Context, in Input) (Advice, error) {
	chosen, ok := phaseDefaults[in.Phase]
	if !ok {
		chosen = phaseDefaults[PhaseUnknown]
	}
	for _, r := range rules {
		if r.match(in) {
			chosen = r
			break
		}
	}
	return Advice{
		EatRecommendation:   chosen.eat,
		AvoidRecommendation: chosen.avoid,
		LifestyleTip:        chosen.lifestyle,
		TrendInsight:        describeTrend(in.Trend),
		Source:              SourceRules,
	}, nil
}
