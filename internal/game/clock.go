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

// ---- weather

// dayWeather is the plan of a day: what comes, from when to when, and what is before and after it.
type dayWeather struct {
	W        Weather
	From, To int
	Rest     Weather
}

var weatherOdds = [4][7]int{{44, 20, 24, 2, 0, 5, 5}, {60, 13, 12, 12, 0, 1, 2}, {44, 20, 14, 0, 0, 8, 14}, {38, 20, 0, 0, 34, 6, 2}} // sunny cloudy rain storm snow fog windy

func planOf(seed, day int, s Season) dayWeather {
	n := hash(day, 1, seed) % 100
	p := dayWeather{To: 1440}
	for i, o := range weatherOdds[s] {
		if n < o {
			p.W = Weather(i)
			break
		}
		n -= o
	}
	switch p.W {
	case Rain, Storm, Snow:
		p.Rest = Cloudy
		p.From = hash(day, 2, seed) % 14 * 60
		p.To = p.From + (4+hash(day, 3, seed)%9)*60
	case Fog:
		p.From, p.To = 240, 600
	case Windy:
		p.From, p.To = 480, 1200
	}
	return p
}

// at gives the weather of a minute, counted from dawn on.
func (p dayWeather) at(min int) Weather {
	m := (min - dawn + 1440) % 1440
	if m >= p.From && m < p.To {
		return p.W
	}
	return p.Rest
}

var weatherNames = [7]Tx{T("Clear", "晴"), T("Cloudy", "多云"), T("Rain", "雨"), T("Thunderstorm", "雷雨"), T("Snow", "雪"), T("Fog", "雾"), T("Windy", "大风")}

func (w Weather) String() string { return weatherNames[w].String() }
