package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestPlanDraftNormalize_TrimsAndClampsStrings(t *testing.T) {
	long := strings.Repeat("あ", 300)
	got := PlanDraft{
		Title:       "  長野 温泉と蕎麦の旅  ",
		Description: "\n説明\n",
		Destination: long,
	}.Normalize()

	if got.Title != "長野 温泉と蕎麦の旅" {
		t.Errorf("Title = %q", got.Title)
	}
	if got.Description != "説明" {
		t.Errorf("Description = %q", got.Description)
	}
	if n := len([]rune(got.Destination)); n != 255 {
		t.Errorf("Destination length = %d runes, want 255", n)
	}
}

func TestPlanDraftNormalize_Amounts(t *testing.T) {
	tests := []struct {
		name string
		in   *int
		want *int
	}{
		{"nil stays nil", nil, nil},
		{"zero is kept", intPtr(0), intPtr(0)},
		{"positive is kept", intPtr(50000), intPtr(50000)},
		{"negative is cleared", intPtr(-1), nil},
		{"too large for the column is cleared", intPtr(1 << 40), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanDraft{
				Title:      "t",
				Budget:     tt.in,
				Activities: []PlanDraftActivity{{Day: 1, Title: "a", EstimatedCost: tt.in}},
			}.Normalize()
			if !reflect.DeepEqual(got.Budget, tt.want) {
				t.Errorf("Budget = %v, want %v", got.Budget, tt.want)
			}
			if !reflect.DeepEqual(got.Activities[0].EstimatedCost, tt.want) {
				t.Errorf("EstimatedCost = %v, want %v", got.Activities[0].EstimatedCost, tt.want)
			}
		})
	}
}

func TestPlanDraftNormalize_DoesNotShareAmountPointers(t *testing.T) {
	budget := intPtr(100)
	got := PlanDraft{Title: "t", Budget: budget}.Normalize()
	*budget = 999
	if *got.Budget != 100 {
		t.Errorf("Budget changed with the input: %d", *got.Budget)
	}
}

func TestPlanDraftNormalize_Dates(t *testing.T) {
	tests := []struct {
		name               string
		start, end         string
		days               []int
		wantStart, wantEnd string
	}{
		{"valid dates are kept", "2027-01-10", "2027-01-12", nil, "2027-01-10", "2027-01-12"},
		{"unreadable dates are cleared", "来月", "2027/01/12", nil, "", ""},
		{"end before start is cleared", "2027-01-10", "2027-01-09", nil, "2027-01-10", ""},
		{"end is filled from the last day", "2027-01-10", "", []int{1, 3}, "2027-01-10", "2027-01-12"},
		{"end is extended to the last day", "2027-01-10", "2027-01-11", []int{4}, "2027-01-10", "2027-01-13"},
		{"longer end is kept", "2027-01-10", "2027-01-20", []int{2}, "2027-01-10", "2027-01-20"},
		{"month boundary", "2027-01-31", "", []int{2}, "2027-01-31", "2027-02-01"},
		{"no start leaves end alone", "", "2027-01-12", []int{5}, "", "2027-01-12"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := PlanDraft{Title: "t", StartDate: tt.start, EndDate: tt.end}
			for _, day := range tt.days {
				d.Activities = append(d.Activities, PlanDraftActivity{Day: day, Title: "a"})
			}
			got := d.Normalize()
			if got.StartDate != tt.wantStart || got.EndDate != tt.wantEnd {
				t.Errorf("dates = %q..%q, want %q..%q", got.StartDate, got.EndDate, tt.wantStart, tt.wantEnd)
			}
		})
	}
}

func TestPlanDraftNormalize_DropsUnusableActivities(t *testing.T) {
	got := PlanDraft{
		Title: "t",
		Activities: []PlanDraftActivity{
			{Day: 1, Title: "   "},
			{Day: 0, Title: "day zero"},
			{Day: -2, Title: "negative day"},
			{Day: PlanDraftMaxDays + 1, Title: "too far"},
			{Day: PlanDraftMaxDays, Title: "last allowed day"},
			{Day: 1, Title: " 善光寺 "},
		},
	}.Normalize()

	var titles []string
	for _, a := range got.Activities {
		titles = append(titles, a.Title)
	}
	want := []string{"善光寺", "last allowed day"}
	if !reflect.DeepEqual(titles, want) {
		t.Errorf("titles = %v, want %v", titles, want)
	}
}

func TestPlanDraftNormalize_CapsActivities(t *testing.T) {
	d := PlanDraft{Title: "t"}
	for i := 0; i < PlanDraftMaxActivities+20; i++ {
		d.Activities = append(d.Activities, PlanDraftActivity{Day: 1, Title: "a"})
	}
	if n := len(d.Normalize().Activities); n != PlanDraftMaxActivities {
		t.Errorf("activities = %d, want %d", n, PlanDraftMaxActivities)
	}
}

func TestPlanDraftNormalize_Category(t *testing.T) {
	tests := []struct {
		in, want PlanActivityCategory
	}{
		{PlanActivityCategoryMeal, PlanActivityCategoryMeal},
		{PlanActivityCategoryTransport, PlanActivityCategoryTransport},
		{"", PlanActivityCategoryActivity},
		{"onsen", PlanActivityCategoryActivity},
		{"MEAL", PlanActivityCategoryActivity},
	}
	for _, tt := range tests {
		got := PlanDraft{
			Title:      "t",
			Activities: []PlanDraftActivity{{Day: 1, Title: "a", Category: tt.in}},
		}.Normalize()
		if got.Activities[0].Category != tt.want {
			t.Errorf("category %q -> %q, want %q", tt.in, got.Activities[0].Category, tt.want)
		}
	}
}

func TestPlanDraftNormalize_Times(t *testing.T) {
	tests := []struct {
		name               string
		start, end         string
		wantStart, wantEnd string
	}{
		{"plain", "09:00", "10:30", "09:00", "10:30"},
		{"single digit hour is padded", "9:00", "10:30", "09:00", "10:30"},
		{"seconds are dropped", "09:00:00", "10:30:59", "09:00", "10:30"},
		{"surrounding spaces", " 09:00 ", "10:30", "09:00", "10:30"},
		{"same start and end is kept", "09:00", "09:00", "09:00", "09:00"},
		{"end before start is cleared", "22:00", "01:00", "22:00", ""},
		{"end without start is cleared", "", "10:30", "", ""},
		{"hour out of range", "24:00", "", "", ""},
		{"minute out of range", "09:60", "", "", ""},
		{"second out of range", "09:00:60", "", "", ""},
		{"words", "朝", "夜", "", ""},
		{"signed numbers", "+9:00", "", "", ""},
		{"minutes need two digits", "9:5", "", "", ""},
		{"unreadable end is cleared", "09:00", "noon", "09:00", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanDraft{
				Title:      "t",
				Activities: []PlanDraftActivity{{Day: 1, Title: "a", StartTime: tt.start, EndTime: tt.end}},
			}.Normalize()
			a := got.Activities[0]
			if a.StartTime != tt.wantStart || a.EndTime != tt.wantEnd {
				t.Errorf("times = %q-%q, want %q-%q", a.StartTime, a.EndTime, tt.wantStart, tt.wantEnd)
			}
		})
	}
}

func TestPlanDraftNormalize_OrdersByDayThenTime(t *testing.T) {
	got := PlanDraft{
		Title: "t",
		Activities: []PlanDraftActivity{
			{Day: 2, Title: "day2 no time A"},
			{Day: 2, Title: "day2 13:00", StartTime: "13:00"},
			{Day: 1, Title: "day1 18:00", StartTime: "18:00"},
			{Day: 2, Title: "day2 no time B"},
			{Day: 1, Title: "day1 9:00", StartTime: "9:00"},
			{Day: 1, Title: "day1 no time"},
		},
	}.Normalize()

	var titles []string
	for _, a := range got.Activities {
		titles = append(titles, a.Title)
	}
	want := []string{
		"day1 9:00", "day1 18:00", "day1 no time",
		"day2 13:00", "day2 no time A", "day2 no time B",
	}
	if !reflect.DeepEqual(titles, want) {
		t.Errorf("order = %v\nwant    %v", titles, want)
	}
	if orders, want := got.SortOrders(), []int32{0, 1, 2, 0, 1, 2}; !reflect.DeepEqual(orders, want) {
		t.Errorf("SortOrders = %v, want %v", orders, want)
	}
}

func TestPlanDraftNormalize_IsIdempotent(t *testing.T) {
	once := PlanDraft{
		Title:     " 長野 ",
		StartDate: "2027-01-10",
		Budget:    intPtr(50000),
		Activities: []PlanDraftActivity{
			{Day: 3, Title: "帰路", StartTime: "15:00:00", Category: "transport"},
			{Day: 1, Title: "善光寺", StartTime: "9:30", EndTime: "11:00", Category: "temple"},
			{Day: 1, Title: ""},
		},
	}.Normalize()
	twice := once.Normalize()
	if !reflect.DeepEqual(once, twice) {
		t.Errorf("Normalize is not idempotent:\nonce  %+v\ntwice %+v", once, twice)
	}
}

func TestPlanDraftValidate(t *testing.T) {
	if err := (PlanDraft{Title: "  "}).Validate(); !errors.Is(err, ErrPlanDraftTitleRequired) {
		t.Errorf("blank title: err = %v", err)
	}
	if err := (PlanDraft{Title: "長野"}).Validate(); err != nil {
		t.Errorf("valid draft: err = %v", err)
	}
}

func TestPlanDraftValidateForCommit(t *testing.T) {
	activity := []PlanDraftActivity{{Day: 1, Title: "善光寺"}}
	tests := []struct {
		name string
		in   PlanDraft
		want error
	}{
		{"title is required", PlanDraft{StartDate: "2027-01-10"}, ErrPlanDraftTitleRequired},
		{"no activities needs no date", PlanDraft{Title: "長野"}, nil},
		{"activities need a start date", PlanDraft{Title: "長野", Activities: activity}, ErrPlanDraftStartDateRequired},
		{"unreadable start date", PlanDraft{Title: "長野", StartDate: "来月", Activities: activity}, ErrPlanDraftStartDateRequired},
		{"activities with a start date", PlanDraft{Title: "長野", StartDate: "2027-01-10", Activities: activity}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.in.ValidateForCommit(); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestPlanDraftActivityDate(t *testing.T) {
	d := PlanDraft{StartDate: "2027-02-27"}
	tests := []struct {
		day    int
		want   string
		wantOK bool
	}{
		{1, "2027-02-27", true},
		{2, "2027-02-28", true},
		{3, "2027-03-01", true},
		{0, "", false},
	}
	for _, tt := range tests {
		got, ok := d.ActivityDate(tt.day)
		if ok != tt.wantOK {
			t.Errorf("day %d: ok = %v, want %v", tt.day, ok, tt.wantOK)
			continue
		}
		if ok && got.Format("2006-01-02") != tt.want {
			t.Errorf("day %d: date = %s, want %s", tt.day, got.Format("2006-01-02"), tt.want)
		}
	}
	if _, ok := (PlanDraft{}).ActivityDate(1); ok {
		t.Error("draft without a start date returned a date")
	}
}

func TestPlanDraftDayCount(t *testing.T) {
	if n := (PlanDraft{}).DayCount(); n != 0 {
		t.Errorf("empty draft: DayCount = %d", n)
	}
	d := PlanDraft{Activities: []PlanDraftActivity{{Day: 2}, {Day: 5}, {Day: 1}}}
	if n := d.DayCount(); n != 5 {
		t.Errorf("DayCount = %d, want 5", n)
	}
}
