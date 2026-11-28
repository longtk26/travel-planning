package rules

import "github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"

// Short "why" notes for items the heuristic planner adds (E2-S3). They are stored with the item, so they must not
// quote Google content (ratings, review counts, names of discovered places).

var tagNotes = []struct {
	tag  string
	note entity.LocalizedText
}{
	{"sunrise", entity.LocalizedText{Vi: "Đẹp nhất lúc bình minh, nên đi sớm", En: "Best at sunrise, go early"}},
	{"sunset", entity.LocalizedText{Vi: "Ngắm hoàng hôn đẹp", En: "Lovely at sunset"}},
	{"history", entity.LocalizedText{Vi: "Hiểu thêm về lịch sử địa phương", En: "A window into local history"}},
	{"culture", entity.LocalizedText{Vi: "Đậm chất văn hóa địa phương", En: "Steeped in local culture"}},
	{"adventure", entity.LocalizedText{Vi: "Cho ai thích vận động, nhớ mang giày thể thao", En: "For the active ones: wear trainers"}},
	{"family", entity.LocalizedText{Vi: "Hợp đi cùng gia đình, trẻ nhỏ", En: "Good with kids and family"}},
	{"beach", entity.LocalizedText{Vi: "Tắm biển, thư giãn", En: "Swim and unwind by the sea"}},
	{"view", entity.LocalizedText{Vi: "Toàn cảnh đẹp, nhớ mang máy ảnh", En: "Sweeping views, bring a camera"}},
	{"check-in", entity.LocalizedText{Vi: "Nhiều góc chụp ảnh đẹp", En: "Plenty of photo spots"}},
}

var categoryNotes = map[string]entity.LocalizedText{
	entity.CategoryAttraction: {Vi: "Điểm tham quan được yêu thích", En: "A well-loved sight"},
	entity.CategoryNature:     {Vi: "Không khí trong lành, hợp đi dạo", En: "Fresh air and easy walks"},
	entity.CategoryViewpoint:  {Vi: "Toàn cảnh đẹp, nhớ mang máy ảnh", En: "Sweeping views, bring a camera"},
	entity.CategoryMarket:     {Vi: "Ăn vặt và mua đặc sản về làm quà", En: "Snacks and local specialities to bring home"},
	entity.CategoryCafe:       {Vi: "Nghỉ chân với một ly cà phê", En: "Time for a coffee break"},
	entity.CategoryNightlife:  {Vi: "Thư giãn buổi tối", En: "Unwind in the evening"},
	entity.CategoryFood:       {Vi: "Quán được khách đánh giá cao", En: "A well-reviewed local spot"},
}

var morningNote = entity.LocalizedText{Vi: "Nên đến buổi sáng, trời mát và ít đông", En: "Go in the morning: cooler and quieter"}

// PlaceNote picks the editorial note when there is one, otherwise a phrase from the place's tags or category.
func PlaceNote(p *entity.PlaceFacts) entity.LocalizedText {
	if p.EditorialNote.Vi != "" {
		return p.EditorialNote
	}
	for _, tn := range tagNotes {
		if p.HasTag(tn.tag) {
			return tn.note
		}
	}
	if p.BestTimeOfDay == "morning" {
		return morningNote
	}
	if n, ok := categoryNotes[p.Category]; ok {
		return n
	}
	return entity.LocalizedText{}
}

var mealNotes = map[string]entity.LocalizedText{
	entity.KindBreakfast: {Vi: "Bữa sáng gần lịch trình", En: "Breakfast on the way"},
	entity.KindLunch:     {Vi: "Ăn trưa gần điểm trước", En: "Lunch close to the last stop"},
	entity.KindDinner:    {Vi: "Bữa tối món địa phương", En: "Dinner with local dishes"},
}

// MealNote prefers the place's editorial note, otherwise a phrase for the meal.
func MealNote(p *entity.PlaceFacts, kind string) entity.LocalizedText {
	if p != nil && p.EditorialNote.Vi != "" {
		return p.EditorialNote
	}
	return mealNotes[kind]
}
