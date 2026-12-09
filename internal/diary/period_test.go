package diary_test

import (
	"testing"
	"time"

	"training-calendar/internal/diary"
)

func TestSumAddsTimeInZones(t *testing.T) {
	got := diary.Sum([]diary.Activity{
		{Duration: time.Hour, Zones: &diary.Zones{10 * time.Minute, 20 * time.Minute, 30 * time.Minute}},
		{Duration: time.Hour}, // Garmin recorded no zones
		{Duration: time.Hour, Zones: &diary.Zones{0, 0, 0, 40 * time.Minute, 20 * time.Minute}},
		{Duration: time.Hour, Zones: &diary.Zones{time.Hour}, Excluded: true},
	})
	want := diary.Zones{10 * time.Minute, 20 * time.Minute, 30 * time.Minute, 40 * time.Minute, 20 * time.Minute}
	if got.Zones != want {
		t.Errorf("Sum zones = %v, want %v", got.Zones, want)
	}
}

func TestBySportAddsUpToSum(t *testing.T) {
	run := func(minutes int, excluded bool) diary.Activity {
		return diary.Activity{Sport: "running", Duration: time.Duration(minutes) * time.Minute, Distance: 1000, Calories: 10,
			Zones: &diary.Zones{time.Minute}, Excluded: excluded}
	}
	list := []diary.Activity{
		run(30, false),
		{Sport: "strength_training", Duration: 45 * time.Minute, Calories: 200},
		run(40, false),
		{Sport: "walking", Duration: 45 * time.Minute, Distance: 3000},
		run(90, true),
	}

	parts := diary.BySport(list)

	var sports []string
	var sum diary.Totals
	for _, p := range parts {
		sports = append(sports, p.Sport)
		sum.Sessions += p.Sessions
		sum.Duration += p.Duration
		sum.Distance += p.Distance
		sum.Calories += p.Calories
		for i, d := range p.Zones {
			sum.Zones[i] += d
		}
	}
	if sum != diary.Sum(list) {
		t.Errorf("the sports add up to %+v, want %+v", sum, diary.Sum(list))
	}
	want := []string{"running", "strength_training", "walking"} // most time first, then by name
	if len(sports) != len(want) {
		t.Fatalf("sports = %v, want %v", sports, want)
	}
	for i := range want {
		if sports[i] != want[i] {
			t.Fatalf("sports = %v, want %v", sports, want)
		}
	}
}

func TestBetweenKeepsBothEnds(t *testing.T) {
	list := []diary.Activity{session(1, nil), session(2, nil), session(4, nil), session(5, nil)}
	got := diary.Between(list, diary.NewDate(2026, time.December, 2), diary.NewDate(2026, time.December, 4))
	if len(got) != 2 || got[0].LocalDate().String() != "2026-12-02" || got[1].LocalDate().String() != "2026-12-04" {
		t.Errorf("Between = %v, want the 2nd and the 4th", got)
	}
}

func TestWeekStepsAndDays(t *testing.T) {
	w := diary.WeekOf(diary.NewDate(2026, time.December, 31))
	if got := w.Next().Monday.String(); got != "2027-01-04" {
		t.Errorf("Next = %s", got)
	}
	if got := w.Prev().Monday.String(); got != "2026-12-21" {
		t.Errorf("Prev = %s", got)
	}
	days := w.Days()
	if days[0] != w.Monday || days[6] != w.Sunday() {
		t.Errorf("Days = %v", days)
	}
}

func TestMonthCoversItsWeeks(t *testing.T) {
	for _, c := range []struct {
		month       string
		weeks       int
		first, last string // Mondays of the first and last week
	}{
		{"2026-12", 5, "2026-11-30", "2026-12-28"},
		{"2027-02", 4, "2027-02-01", "2027-02-22"}, // starts on a Monday and ends on a Sunday
		{"2026-11", 6, "2026-10-26", "2026-11-30"},
	} {
		m, err := diary.ParseMonth(c.month)
		if err != nil {
			t.Fatal(err)
		}
		weeks := m.Weeks()
		if len(weeks) != c.weeks || weeks[0].Monday.String() != c.first || weeks[len(weeks)-1].Monday.String() != c.last {
			t.Errorf("%s has weeks %v, want %d from %s to %s", c.month, weeks, c.weeks, c.first, c.last)
		}
	}
}

func TestYearMonthsAndSteps(t *testing.T) {
	y := diary.YearOf(diary.NewDate(2028, time.February, 29))
	if y.String() != "2028" || y.First().String() != "2028-01-01" || y.Last().String() != "2028-12-31" {
		t.Errorf("2028 = %s from %s to %s", y, y.First(), y.Last())
	}
	if y.Next().String() != "2029" || y.Prev().String() != "2027" {
		t.Errorf("steps from %s: %s, %s", y, y.Next(), y.Prev())
	}
	months := y.Months()
	if months[0].String() != "2028-01" || months[1].Last().String() != "2028-02-29" || months[11].String() != "2028-12" {
		t.Errorf("Months = %v", months)
	}
	if _, err := diary.ParseYear("28"); err == nil {
		t.Error("ParseYear accepted 28")
	}
}

func TestMonthDaysAndSteps(t *testing.T) {
	m := diary.MonthOf(diary.NewDate(2028, time.February, 15))
	if m.String() != "2028-02" || m.First().String() != "2028-02-01" || m.Last().String() != "2028-02-29" {
		t.Errorf("February 2028 = %s from %s to %s", m, m.First(), m.Last())
	}
	if m.Next().String() != "2028-03" || m.Prev().String() != "2028-01" || m.Prev().Prev().String() != "2027-12" {
		t.Errorf("steps from %s: %s, %s", m, m.Next(), m.Prev())
	}
	if !m.Contains(m.Last()) || m.Contains(m.Next().First()) || m.Contains(m.First().AddDays(-1)) {
		t.Error("Contains is wrong at the month's ends")
	}
	if _, err := diary.ParseMonth("12/2026"); err == nil {
		t.Error("ParseMonth accepted 12/2026")
	}
}
