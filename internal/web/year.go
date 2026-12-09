package web

import (
	"math"
	"net/http"

	"training-calendar/internal/diary"
)

type yearView struct {
	Year   diary.Year
	Totals periodTotals
	Months [12]yearMonth
}

// yearMonth is a month's row of the year, with a bar as long as its share of the longest
// month's time.
type yearMonth struct {
	Month   diary.Month
	Totals  diary.Totals
	Percent int
	Current bool // the month today is in
}

func (a *app) yearPage(w http.ResponseWriter, r *http.Request) {
	y, err := diary.ParseYear(r.PathValue("year"))
	if err != nil {
		http.Error(w, "No such year. Write it as YYYY, as in /year/2026.", http.StatusNotFound)
		return
	}
	list, err := a.Store.ActivitiesBetween(r.Context(), y.First(), y.Last())
	if err != nil {
		failed(w, "read the year "+y.String(), err)
		return
	}
	a.showPeriod(w, r, toYear, yearViewOf(y, a.Clock.Today(), list))
}

// yearViewOf sums the year's activities by month, leaving out the excluded ones.
func yearViewOf(y diary.Year, today diary.Date, list []diary.Activity) yearView {
	view := yearView{Year: y, Totals: periodTotals{Totals: diary.Sum(list)}}
	var longest float64
	for i, m := range y.Months() {
		totals := diary.Sum(diary.Between(list, m.First(), m.Last()))
		view.Months[i] = yearMonth{Month: m, Totals: totals, Current: m.Contains(today)}
		longest = max(longest, float64(totals.Duration))
	}
	if longest > 0 {
		for i := range view.Months {
			view.Months[i].Percent = int(math.Round(100 * float64(view.Months[i].Totals.Duration) / longest))
		}
	}
	return view
}
