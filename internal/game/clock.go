package game

import "time"

// Clock is the time of the world. It either follows the clock of the computer or runs by itself, one minute per second, with seasons
// of seven days. A new day begins at 5:00.
type Clock struct {
	Own bool  `json:"own"`
	Civ int64 `json:"civ"` // minutes of the calendar: since 1970 in local time, or since the first day of his own time
	Age int64 `json:"age"` // minutes that the world has lived
	sub int
}

const dawn = 300 // minutes after midnight when the day changes

// civil gives the minutes since 1970 as the clock on the wall shows them.
func civil(t time.Time) int64 {
	_, off := t.Zone()
	return (t.Unix() + int64(off)) / 60
}

// tick gives the number of minutes that went by.
func (c *Clock) tick(now time.Time, speed int) int {
	if c.Own {
		if c.sub += speed; c.sub < 60 {
			return 0
		}
		n := c.sub / 60
		c.sub %= 60
		c.Civ += int64(n)
		c.Age += int64(n)
		return n
	}
	n := civil(now)
	d := n - c.Civ
	c.Civ = n
	if d <= 0 { // the clock of the computer was set back
		return 0
	}
	d = min(d, 7*1440)
	c.Age += d
	return int(d)
}

// Min is the minute of the day.
func (c *Clock) Min() int { return int(c.Civ % 1440) }

// Day counts days.
func (c *Clock) Day() int { return int((c.Civ - dawn) / 1440) }

// Date is a day of the calendar. In his own time M is the season (1..4) and D the day in it (1..7).
type Date struct {
	Y, M, D, Wd int // Wd 0: Sunday
	Own         bool
}

func (c *Clock) dateOf(day int) Date {
	if c.Own {
		return Date{day/28 + 1, day/7%4 + 1, day%7 + 1, (day + 1) % 7, true}
	}
	t := time.Unix(int64(day)*86400, 0).UTC()
	return Date{t.Year(), int(t.Month()), t.Day(), int(t.Weekday()), false}
}

// Today is the date; the night belongs to the day before.
func (c *Clock) Today() Date { return c.dateOf(c.Day()) }

// Wall is the date as a calendar on the wall shows it: after midnight it is already tomorrow.
func (c *Clock) Wall() Date {
	if c.Own {
		return c.Today()
	}
	return c.dateOf(int(c.Civ / 1440))
}

// Season of the day.
func (d Date) Season() Season {
	if d.Own {
		return Season(d.M - 1)
	}
	return Season((d.M + 9) % 12 / 3)
}

// Turn tells how far the next season has come, 0..256.
func (d Date) Turn() int {
	if d.Own {
		if d.D == 7 {
			return 110
		}
		return 0
	}
	if d.M%3 != 2 || d.D < 16 {
		return 0
	}
	return min(256, (d.D-15)*17)
}

var weekdays = [7]Tx{T("Sun", "周日"), T("Mon", "周一"), T("Tue", "周二"), T("Wed", "周三"), T("Thu", "周四"), T("Fri", "周五"), T("Sat", "周六")}
var months = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func (d Date) String() string {
	if d.Own {
		return d.Season().String() + pick(" "+num(d.D), num(d.D)+"日")
	}
	return pick(months[d.M-1]+" "+num(d.D), num(d.M)+"月"+num(d.D)+"日")
}

// Hour writes a minute of the day like 18:05.
func clockText(min int) string {
	h, m := min/60%24, min%60
	return num(h/10) + num(h%10) + ":" + num(m/10) + num(m%10)
}
