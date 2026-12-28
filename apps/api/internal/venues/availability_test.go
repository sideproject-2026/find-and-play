package venues

import (
	"database/sql"
	"slices"
	"testing"
)

func num(n int64) sql.NullInt64 { return sql.NullInt64{Int64: n, Valid: true} }

func hoursFrom(open, closing int) []SlotHour {
	return slotHours([]Hours{{OpenHour: &open, CloseHour: &closing}}, nil)
}

// AC-06: at 3:20 PM, slots starting at 3 PM or earlier cannot be booked.
func TestStartedSlotsArePast(t *testing.T) {
	courts := []courtRow{{ID: 1}}
	for _, tc := range []struct {
		elapsed float64
		want    []string
	}{
		{15 + 20.0/60, []string{slotPast, slotPast, slotFree, slotFree}},
		{15, []string{slotPast, slotPast, slotFree, slotFree}},
		{-10, []string{slotFree, slotFree, slotFree, slotFree}},
	} {
		got := courtSlots(courts, hoursFrom(14, 18), nil, tc.elapsed)[0].Slots
		if !slices.Equal(got, tc.want) {
			t.Errorf("elapsed %v: got %v, want %v", tc.elapsed, got, tc.want)
		}
	}
}

func TestClosures(t *testing.T) {
	courts := []courtRow{{ID: 1}, {ID: 2}}
	const f, u = slotFree, slotUnavailable
	for name, tc := range map[string]struct {
		closure      closure
		first, other []string
	}{
		"one court, some hours": {closure{num(1), num(9), num(11)}, []string{f, u, u, f}, []string{f, f, f, f}},
		"one court, all day":    {closure{CourtID: num(1)}, []string{u, u, u, u}, []string{f, f, f, f}},
		"every court":           {closure{StartHour: num(8), EndHour: num(9)}, []string{u, f, f, f}, []string{u, f, f, f}},
	} {
		got := courtSlots(courts, hoursFrom(8, 12), []closure{tc.closure}, -1)
		if !slices.Equal(got[0].Slots, tc.first) || !slices.Equal(got[1].Slots, tc.other) {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestClosedDayHasNoSlots(t *testing.T) {
	if got := slotHours([]Hours{{IsClosed: true}}, nil); len(got) != 0 {
		t.Errorf("got %v", got)
	}
	if got := slotHours(nil, nil); len(got) != 0 {
		t.Errorf("no hours: got %v", got)
	}
}
