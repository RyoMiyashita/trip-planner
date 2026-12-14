package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// PlanDraftMaxActivities is the upper bound of activities kept in a draft.
	PlanDraftMaxActivities = 100
	// PlanDraftMaxDays is the longest trip a draft can describe.
	PlanDraftMaxDays = 60

	planDraftDateLayout  = "2006-01-02"
	planDraftShortLength = 255  // VARCHAR(255) columns
	planDraftLongLength  = 2000 // TEXT columns; kept short enough to stay readable
)

var (
	ErrPlanDraftTitleRequired     = errors.New("plan draft: title is required")
	ErrPlanDraftStartDateRequired = errors.New("plan draft: start_date is required when the draft has activities")
)

// PlanDraft is a plan that has not been saved yet. It is produced by the chat
// based plan creation flow and converted into a Plan and its PlanActivities
// when the user commits it.
//
// A draft comes from outside the system (the client or an AI model), so call
// Normalize before trusting its contents.
type PlanDraft struct {
	Title       string
	Description string
	Destination string
	// StartDate and EndDate are "YYYY-MM-DD", or empty when undecided.
	StartDate  string
	EndDate    string
	Budget     *int
	Activities []PlanDraftActivity
}

// PlanDraftActivity is one activity of a draft. Its date is relative to the
// start of the trip so that a draft can exist before the dates are decided.
type PlanDraftActivity struct {
	// Day is 1 based: 1 is the first day of the trip.
	Day int
	// StartTime and EndTime are "HH:MM", or empty.
	StartTime     string
	EndTime       string
	Title         string
	Description   string
	Location      string
	Category      PlanActivityCategory
	EstimatedCost *int
	Memo          string
}

// Normalize returns a cleaned copy of the draft: strings are trimmed and
// clamped to what the database accepts, unusable values are cleared, unusable
// activities are dropped and the rest are ordered by day and start time.
//
// It never fails. Whether the result can be saved is decided by Validate and
// ValidateForCommit.
func (d PlanDraft) Normalize() PlanDraft {
	out := PlanDraft{
		Title:       clampRunes(strings.TrimSpace(d.Title), planDraftShortLength),
		Description: clampRunes(strings.TrimSpace(d.Description), planDraftLongLength),
		Destination: clampRunes(strings.TrimSpace(d.Destination), planDraftShortLength),
		Budget:      nonNegative(d.Budget),
	}

	start, hasStart := parseDraftDate(d.StartDate)
	end, hasEnd := parseDraftDate(d.EndDate)
	if hasStart && hasEnd && end.Before(start) {
		hasEnd = false
	}

	activities := make([]PlanDraftActivity, 0, len(d.Activities))
	for _, a := range d.Activities {
		na, ok := a.normalize()
		if !ok {
			continue
		}
		activities = append(activities, na)
		if len(activities) == PlanDraftMaxActivities {
			break
		}
	}
	sort.SliceStable(activities, func(i, j int) bool {
		a, b := activities[i], activities[j]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		if a.StartTime == "" || b.StartTime == "" {
			// Untimed activities go after timed ones and keep their order.
			return a.StartTime != "" && b.StartTime == ""
		}
		return a.StartTime < b.StartTime
	})
	out.Activities = activities

	if hasStart {
		out.StartDate = start.Format(planDraftDateLayout)
		lastDay := start.AddDate(0, 0, out.DayCount()-1)
		if out.DayCount() > 0 && (!hasEnd || end.Before(lastDay)) {
			end, hasEnd = lastDay, true
		}
	}
	if hasEnd {
		out.EndDate = end.Format(planDraftDateLayout)
	}
	return out
}

// Validate reports whether the draft is usable as a draft.
func (d PlanDraft) Validate() error {
	if strings.TrimSpace(d.Title) == "" {
		return ErrPlanDraftTitleRequired
	}
	return nil
}

// ValidateForCommit reports whether the draft can be saved as a plan.
// Activities are stored with a concrete date, so a draft that has activities
// needs a start date.
func (d PlanDraft) ValidateForCommit() error {
	if err := d.Validate(); err != nil {
		return err
	}
	if len(d.Activities) == 0 {
		return nil
	}
	if _, ok := parseDraftDate(d.StartDate); !ok {
		return ErrPlanDraftStartDateRequired
	}
	return nil
}

// DayCount returns the number of days covered by the activities, which is the
// largest Day among them. It is 0 for a draft without activities.
func (d PlanDraft) DayCount() int {
	days := 0
	for _, a := range d.Activities {
		if a.Day > days {
			days = a.Day
		}
	}
	return days
}

// ActivityDate returns the calendar date of the given 1 based day. The second
// value is false when the draft has no usable start date or day is not positive.
func (d PlanDraft) ActivityDate(day int) (time.Time, bool) {
	start, ok := parseDraftDate(d.StartDate)
	if !ok || day < 1 {
		return time.Time{}, false
	}
	return start.AddDate(0, 0, day-1), true
}

// SortOrders returns, for each activity, its position within its own day.
// Call it on a normalized draft so the positions follow the display order.
func (d PlanDraft) SortOrders() []int32 {
	orders := make([]int32, len(d.Activities))
	next := map[int]int32{}
	for i, a := range d.Activities {
		orders[i] = next[a.Day]
		next[a.Day]++
	}
	return orders
}

func (a PlanDraftActivity) normalize() (PlanDraftActivity, bool) {
	title := clampRunes(strings.TrimSpace(a.Title), planDraftShortLength)
	if title == "" || a.Day < 1 || a.Day > PlanDraftMaxDays {
		return PlanDraftActivity{}, false
	}

	out := PlanDraftActivity{
		Day:           a.Day,
		Title:         title,
		Description:   clampRunes(strings.TrimSpace(a.Description), planDraftLongLength),
		Location:      clampRunes(strings.TrimSpace(a.Location), planDraftShortLength),
		Category:      normalizeDraftCategory(a.Category),
		EstimatedCost: nonNegative(a.EstimatedCost),
		Memo:          clampRunes(strings.TrimSpace(a.Memo), planDraftLongLength),
	}
	if t, ok := normalizeDraftTime(a.StartTime); ok {
		out.StartTime = t
		// An end time only makes sense after a start time on the same day.
		if e, ok := normalizeDraftTime(a.EndTime); ok && e >= t {
			out.EndTime = e
		}
	}
	return out, true
}

func normalizeDraftCategory(c PlanActivityCategory) PlanActivityCategory {
	switch c {
	case PlanActivityCategoryTransport,
		PlanActivityCategorySightseeing,
		PlanActivityCategoryMeal,
		PlanActivityCategoryAccommodation,
		PlanActivityCategoryActivity,
		PlanActivityCategoryShopping,
		PlanActivityCategoryOther:
		return c
	default:
		return PlanActivityCategoryActivity
	}
}

// normalizeDraftTime accepts "H:MM", "HH:MM" and "HH:MM:SS" and returns "HH:MM".
func normalizeDraftTime(s string) (string, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 && len(parts) != 3 {
		return "", false
	}
	if len(parts[0]) < 1 || len(parts[0]) > 2 || len(parts[1]) != 2 {
		return "", false
	}
	if len(parts) == 3 {
		if sec, err := parseDraftUint(parts[2]); err != nil || len(parts[2]) != 2 || sec > 59 {
			return "", false
		}
	}
	h, err := parseDraftUint(parts[0])
	if err != nil || h > 23 {
		return "", false
	}
	m, err := parseDraftUint(parts[1])
	if err != nil || m > 59 {
		return "", false
	}
	return fmt.Sprintf("%02d:%02d", h, m), true
}

// parseDraftUint parses a string made only of ASCII digits.
func parseDraftUint(s string) (int, error) {
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, strconv.ErrSyntax
		}
	}
	return strconv.Atoi(s)
}

func parseDraftDate(s string) (time.Time, bool) {
	t, err := time.Parse(planDraftDateLayout, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// nonNegative clears amounts that are negative or do not fit the INT columns.
func nonNegative(v *int) *int {
	if v == nil || *v < 0 || *v > math.MaxInt32 {
		return nil
	}
	n := *v
	return &n
}

func clampRunes(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return strings.TrimSpace(string(r[:limit]))
}
