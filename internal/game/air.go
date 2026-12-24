package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Air is the weather of one minute. Amounts go from 0 to 256. It is worked out from the number of the world and the calendar alone, so
// that it goes on by itself: clouds come before the rain, the ground stays wet after it, snow grows and melts, and a letter with the
// forecast can know what tomorrow brings.
type Air struct {
	Cloud, Rain, Snow, Fog int
	Storm                  int // thunder
	Wind                   int
	Way                    int // 1: it blows to the right, -1: to the left
	Blow                   int // how far it has come, 1/16 of a pixel
	Wet                    int // the ground
	Puddle                 int
	White                  int // snow that lies on things
	Heat, Frost            int
	Bow                    int // rainbow
	Aurora                 int
	Meteor                 int
	Temp                   int // degrees
}

// dayWeather is the plan of a day: what comes, from when to when (minutes after dawn), and how it is before and after it.
type dayWeather struct {
	W, Rest  Weather
	From, To int
	Power    int  // how heavy it is
	Sun      bool // rain while the sun shines
	Cover    int  // clouds of an ordinary hour
	Breeze   int
	Way      int
	Mist     int // in the early morning
	Warm     int // degrees more or less than usual
	Lights   int // in the northern sky
	Stars    int // that fall
}

var weatherOdds = [4][7]int{{44, 20, 24, 2, 0, 5, 5}, {60, 13, 12, 12, 0, 1, 2}, {44, 20, 14, 0, 0, 8, 14}, {38, 20, 0, 0, 34, 6, 2}} // sunny cloudy rain storm snow fog windy

func planOf(seed, day int, s Season) dayWeather {
	n := hash(day, 1, seed) % 100
	p := dayWeather{To: 1440, Way: 1}
	for i, o := range weatherOdds[s] {
		if n < o {
			p.W = Weather(i)
			break
		}
		n -= o
	}
	q := func(i, n int) int { return hash(day, 10+i, seed) % n }
	switch p.W {
	case Rain, Storm, Snow:
		p.Rest = Cloudy
		p.From = hash(day, 2, seed) % 14 * 60
		p.To = p.From + (4+hash(day, 3, seed)%9)*60
	case Fog:
		p.From, p.To = 0, 360+q(0, 5)*60
	case Windy:
		p.From, p.To = 180, 900
	}
	p.fill(q)
	if s == 3 && q(8, 4) == 0 && p.W != Snow {
		p.Lights = 140 + q(9, 110)
	}
	if q(7, 9) == 0 {
		p.Stars = 200
	}
	return p
}

// fill sets what belongs to the kind of the day; q gives numbers for it.
func (p *dayWeather) fill(q func(i, n int) int) {
	if q(1, 3) == 0 {
		p.Way = -1
	}
	p.Breeze = 24 + q(2, 70)
	p.Warm = q(3, 9) - 4
	p.Power = 170 + q(4, 60)
	p.Cover = 16 + q(5, 90)
	switch p.W {
	case Cloudy:
		p.Cover = 170 + q(5, 50)
	case Rain:
		switch q(6, 5) {
		case 0:
			p.Power = 74 + q(4, 30) // hardly more than mist
		case 1:
			p.Power = 236
		case 2:
			p.Power, p.Sun, p.To = 120, true, min(p.To, p.From+100)
		}
	case Storm:
		p.Power, p.Breeze = 240, 120
	case Snow:
		switch q(6, 5) {
		case 0, 1:
			p.Power = 84 + q(4, 30)
		case 2:
			p.Power, p.Breeze = 250, 200
		}
	case Fog:
		p.Power, p.Breeze = 190+q(4, 50), 12
	case Windy:
		p.Power = 200 + q(4, 50)
	}
	if p.Rest == Cloudy {
		p.Cover = 120 + q(5, 60)
	}
	if p.W != Windy && p.Breeze < 60 && q(0, 100) < 40 {
		p.Mist = 60 + q(9, 70)
	}
}

// air is what the plan has for a minute of the day (clock) in a season; next tells how near the following season is.
func (p *dayWeather) air(day, clock int, s Season, next int) (a Air) {
	m := (clock - dawn + 1440) % 1440
	here := func(in, out, lead, tail int) int { // how much of what comes is here
		from, to := p.From-lead, p.To+tail
		k := 256
		if p.From > 0 {
			k = min(k, (m-from)*256/in)
		}
		if p.To < 1440 {
			k = min(k, (to-m)*256/out)
		}
		return clamp(k, 0, 256)
	}
	now, sky := here(40, 50, 0, 0), here(80, 60, 110, 50)
	slow := noise(m+day*1440, day, 170, 91)
	quick := noise(m+day*1440, 7, 23, 92)
	a.Cloud = clamp(p.Cover+(slow-128)*(30+p.Cover)>>8, 0, 256)
	a.Wind = p.Breeze * (150 + slow/2) >> 8
	a.Way = p.Way
	fall := p.Power * now >> 8 * (200 + quick*56>>8) >> 8
	cover := func(to int) { a.Cloud += max(0, to-a.Cloud) * sky >> 8 }
	switch p.W {
	case Rain:
		a.Rain = fall
		if p.Sun {
			cover(104)
		} else {
			cover(200 + p.Power/5)
		}
		a.Wind += p.Power * now >> 11
	case Storm:
		a.Rain, a.Storm = fall, now*p.Power>>8
		cover(256)
		a.Wind += 90 * now >> 8 * (130 + quick/2) >> 8
	case Snow:
		a.Snow = fall
		cover(190 + p.Power/5)
	case Fog:
		a.Fog = p.Power * here(60, 120, 0, 0) >> 8
		cover(150)
	case Windy:
		a.Wind = max(a.Wind, p.Power*now>>8*(184+quick*72>>8)>>8)
	}
	if m < 200 {
		a.Fog = max(a.Fog, p.Mist*min(256, (200-m)*3)>>8*max(0, 200-a.Cloud)>>8)
	}
	warm := [4]int{14, 27, 15, -1}
	t := warm[s] + (warm[(s+1)&3]-warm[s])*next>>8 + p.Warm
	t += px.Sin((clock-540)*256/1440) * 5 >> 14 * (300 - a.Cloud) >> 8
	a.Temp = t - (a.Rain*4+a.Snow*3)>>8
	if a.Temp > 29 && a.Cloud < 120 && clock > 600 && clock < 1020 {
		a.Heat = min(256, (a.Temp-29)*64)
	}
	if a.Temp < 3 && a.Cloud < 130 && a.Rain+a.Snow == 0 && (m < 220 || clock > 1320 || clock < dawn) {
		a.Frost = min(256, (4-a.Temp)*50)
	}
	if clock > 1230 || clock < 200 {
		clear := max(0, 170-a.Cloud)
		a.Aurora = p.Lights * min(256, clear*3) >> 8 * (110 + slow*146>>8) >> 8
		a.Meteor = p.Stars * min(256, clear*3) >> 8
	}
	return
}

// planFor gives the plan of any day.
func (w *World) planFor(day int) dayWeather {
	switch day - w.Clock.Day() {
	case 0:
		return w.plan
	case 1:
		return w.next
	}
	return planOf(w.Seed, day, w.seasonOf(day))
}

func (w *World) seasonOf(day int) Season {
	s := w.Clock.dateOf(day).Season()
	if w.g.Set.South && !w.Clock.Own {
		s = (s + 2) & 3
	}
	return s
}

// airAt is what falls and blows at a minute of the calendar.
func (w *World) airAt(civ int64) Air {
	day := int((civ - dawn) / 1440)
	p := w.planFor(day)
	return p.air(day, int(civ%1440), w.seasonOf(day), w.Clock.dateOf(day).Turn())
}

// setAir works out the weather of this minute together with what the hours before have left on the ground.
func (w *World) setAir() {
	now := w.Clock.Civ
	w.airMin = now
	a := w.airAt(now)
	for i := int64(48); i >= 0; i-- { // the last eight hours in steps of ten minutes
		q := w.airAt(now - i*10)
		if q.Rain > 20 {
			a.Wet = min(256, a.Wet+14+q.Rain/5)
			if a.Wet > 150 {
				a.Puddle = min(256, a.Puddle+q.Rain/9)
			}
			continue
		}
		dry := 4 + max(0, 256-q.Cloud)/40 + q.Wind/50
		a.Wet, a.Puddle = max(0, a.Wet-dry), max(0, a.Puddle-dry*2/3)
	}
	if a.Fog > 100 {
		a.Wet = max(a.Wet, a.Fog/4)
	}
	if day := w.Clock.Day(); w.seasonOf(day) == 3 {
		a.White = 110
		for i := int64(72); i >= 0; i-- { // the last three days, hour by hour
			q := w.airAt(now - i*60)
			a.White = clamp(a.White+q.Snow/7-max(0, q.Temp)*2-1, 60, 256)
		}
	}
	if m := w.Clock.Min(); m > 380 && m < 1110 && a.Cloud < 160 {
		if was := w.airAt(now - 35); a.Rain > 30 || was.Rain > 60 {
			a.Bow = 230 - a.Rain/3
		}
	}
	w.airTo = a
}

// air is the weather now; it changes softly.
func (w *World) nowAir() *Air {
	if w.light != nil {
		blow := w.air.Blow
		w.air = w.light.air
		w.air.Blow = blow // the wind goes on all the same
		return &w.air
	}
	if w.airMin != w.Clock.Civ {
		first := w.air.Way == 0
		w.setAir()
		if first {
			w.air = w.airTo
		}
	}
	return &w.air
}

// settleAir takes the weather over at once.
func (w *World) settleAir() {
	w.setAir()
	w.air = w.airTo
}

func (w *World) tickAir() {
	w.nowAir()
	w.air.Blow += w.air.Way * (20 + w.air.Wind/5)
	if w.T&1 == 0 {
		return
	}
	a, b := &w.air, &w.airTo
	for _, p := range [...][2]*int{{&a.Cloud, &b.Cloud}, {&a.Rain, &b.Rain}, {&a.Snow, &b.Snow}, {&a.Fog, &b.Fog}, {&a.Storm, &b.Storm}, {&a.Wind, &b.Wind}, {&a.Wet, &b.Wet}, {&a.Puddle, &b.Puddle}, {&a.White, &b.White},
		{&a.Heat, &b.Heat}, {&a.Frost, &b.Frost}, {&a.Bow, &b.Bow}, {&a.Aurora, &b.Aurora}, {&a.Meteor, &b.Meteor}} {
		if d := *p[1] - *p[0]; d != 0 {
			*p[0] += sgn(d) * (1 + abs(d)/90)
		}
	}
	a.Temp = b.Temp
	if a.Way != b.Way && a.Wind < 40 {
		a.Way = b.Way
	}
	if a.Way == 0 {
		a.Way = 1
	}
}

// Kind is the weather in one word.
func (a *Air) Kind() Weather {
	switch {
	case a.Storm > 90:
		return Storm
	case a.Snow > 26:
		return Snow
	case a.Rain > 22:
		return Rain
	case a.Fog > 110:
		return Fog
	case a.Wind > 140:
		return Windy
	case a.Cloud > 150:
		return Cloudy
	}
	return Sunny
}

// Name is more exact.
func (a *Air) Name() Tx {
	switch a.Kind() {
	case Storm:
		return T("Thunderstorm", "雷雨")
	case Snow:
		switch {
		case a.Snow > 170 && a.Wind > 130:
			return T("Blizzard", "暴风雪")
		case a.Snow > 160:
			return T("Heavy snow", "大雪")
		case a.Snow < 100:
			return T("Light snow", "小雪")
		}
		return T("Snow", "雪")
	case Rain:
		switch {
		case a.Cloud < 150:
			return T("Sun shower", "太阳雨")
		case a.Rain > 200:
			return T("Downpour", "暴雨")
		case a.Rain < 96:
			return T("Drizzle", "毛毛雨")
		}
		return T("Rain", "雨")
	case Fog:
		return T("Fog", "雾")
	case Windy:
		return T("Windy", "大风")
	case Cloudy:
		return T("Cloudy", "多云")
	}
	switch {
	case a.Bow > 120:
		return T("Rainbow", "彩虹")
	case a.Aurora > 70:
		return T("Northern lights", "极光")
	case a.Meteor > 120:
		return T("Shooting stars", "流星")
	case a.Heat > 100:
		return T("Hot", "热浪")
	case a.Fog > 40:
		return T("Morning mist", "晨雾")
	case a.Frost > 60:
		return T("Frost", "霜")
	case a.Cloud > 90:
		return T("Fair clouds", "少云")
	}
	return T("Clear", "晴")
}

var weatherNames = [7]Tx{T("Clear", "晴"), T("Cloudy", "多云"), T("Rain", "雨"), T("Thunderstorm", "雷雨"), T("Snow", "雪"), T("Fog", "雾"), T("Windy", "大风")}

func (w Weather) String() string { return weatherNames[w].String() }

// gust is the wind at a point of the land, negative: to the left. Waves of it run over the land; everything that moves in the wind asks
// here, so that grass, trees, leaves, smoke and snow feel the same gust one after the other.
func (a *Air) gust(x, y, t int) int {
	n := noise(x-a.Blow>>4, y*2, 120, 211)*7/8 + noise(t/3+x/2, y, 26, 215)/8
	return a.Way * a.Wind * (90 + max(0, n-90)*2) >> 8
}

func (w *World) weather() Weather { w.nowAir(); return w.airTo.Kind() }

// wetNow tells whether the ground gets wet from above.
func (w *World) wetNow() bool { return w.nowAir() != nil && w.airTo.Rain > 22 }
