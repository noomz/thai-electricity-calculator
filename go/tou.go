package tec

import "time"

// IsPeak reports whether the given moment falls within the PEA TOU peak window
// (Mon-Fri 09:00-22:00 Asia/Bangkok). Public holidays are NOT detected; callers
// who need holiday-aware classification must filter beforehand.
func (c *Calculator) IsPeak(t time.Time) bool {
	loc, err := time.LoadLocation(c.tou.Timezone)
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	local := t.In(loc)
	dow := int(local.Weekday())
	hour := local.Hour()

	weekdayMatch := false
	for _, d := range c.tou.Peak.Weekdays {
		if d == dow {
			weekdayMatch = true
			break
		}
	}
	if !weekdayMatch {
		return false
	}
	return hour >= c.tou.Peak.HourStart && hour < c.tou.Peak.HourEndExclus
}
