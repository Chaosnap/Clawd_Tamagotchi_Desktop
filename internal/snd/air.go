package snd

import "math"

// What is in the air: rain, wind, the sea, birds, fire, people. Everything has an amount between 0 and 1 and changes slowly.

const (
	aMuffle   = iota // everything of the music sounds as if behind a wall
	aRoof            // rain and wind are heard from inside
	aRain            // from drizzle to a downpour
	aWind            //
	aSea             // waves on a beach
	aBirds           // by day
	aCrickets        // on warm nights
	aCicada          // on hot days
	aFrogs           // at the water on warm nights
	aFire            // it crackles
	aWater           // a brook or a fountain
	aCrowd           // people
	aCave            // drops and a deep hum
	aMachine         // fans and small lights
	aOwl             // now and then, at night in the wood
	aSnow            // it is quieter than usual
	aCount
)

var airNames = map[string]int{"muffle": aMuffle, "roof": aRoof, "rain": aRain, "wind": aWind, "sea": aSea, "birds": aBirds, "crickets": aCrickets, "cicada": aCicada, "frogs": aFrogs, "fire": aFire,
	"water": aWater, "crowd": aCrowd, "cave": aCave, "machine": aMachine, "owl": aOwl, "snow": aSnow}

type air struct {
	e     *Engine
	v, to [aCount]float32
	d     dice
	t     float32 // seconds
	f     [40]filter
	x     [24]float32
	when  [aCount]float32 // the next event of each kind
	wave  [2]float32      // how far the two waves on the beach are
	drop  [6]bubble
}

// bubble is a drop that falls into water: a very short tone that rises.
type bubble struct{ ph, f, up, g float32 }

func (a *air) set(name string, v float32) {
	if i, ok := airNames[name]; ok {
		a.to[i] = v
	}
}

// AirNames lists what can be in the air.
func AirNames() (l []string) {
	for n := range airNames {
		l = append(l, n)
	}
	return
}

// soon lets something happen every so many seconds, in irregular distances.
func (a *air) soon(i int, every float32) bool {
	if a.t < a.when[i] {
		if a.when[i] > a.t+every*2.5 {
			a.when[i] = a.t + every
		}
		return false
	}
	first := a.when[i] == 0
	a.when[i] = a.t + every*(0.35+1.3*a.d.unit())
	return !first
}

func (a *air) call(name string, vol float32) {
	if s := sounds[name]; s != nil {
		a.e.play(s, name, vol, a.d.white()*0.9, 0)
	}
}

// noise fills a block with it.
func (a *air) noise(b *[block]float32) {
	for k := range b {
		b[k] = a.d.white()
	}
}

func (a *air) render(l, r, wet *[block]float32) {
	const dt = float32(block) / Rate
	a.t += dt
	if a.t > 86400 {
		a.t = 0
		clear(a.when[:])
	}
	for i := range a.v {
		a.v[i] += (a.to[i] - a.v[i]) * 0.0016
		if a.v[i] < 0.0005 && a.to[i] == 0 {
			a.v[i] = 0
		}
	}
	roof := a.v[aRoof]
	var n [block]float32
	if v := a.v[aRain]; v > 0 {
		a.rain(l, r, wet, v, roof)
	}
	if v := a.v[aWind]; v > 0 {
		// two currents that wander up and down, and gusts
		for i := range 2 {
			k := float32(i)
			w := sine(a.t*0.061+k*0.4) * sine(a.t*0.023+k*0.7)
			gust := 0.5 + 0.5*sine(a.t*0.11+k*0.23+0.2*sine(a.t*0.037))
			g := v * v * (0.25 + 0.75*gust*gust) * 0.55 * (1 - roof*0.72)
			f := (260 + 420*v + 300*w + 260*gust*v) * (1 - roof*0.45)
			a.f[i].set(f, 1.6+2.2*v)
			a.f[i+2].set(f*0.42, 0.8)
			a.noise(&n)
			o := l
			if i == 1 {
				o = r
			}
			for k, x := range n {
				_, b, _ := a.f[i].run(x)
				o[k] += (b*0.5 + a.f[i+2].low(x)*0.5) * g
			}
		}
	}
	if v := a.v[aSea]; v > 0 {
		a.sea(l, r, v)
	}
	if v := a.v[aWater]; v > 0 {
		a.brook(l, r, wet, v)
	}
	if v := a.v[aFire]; v > 0 {
		a.f[12].set(170, 0.7)
		a.f[13].set(2600, 0.9)
		for k := range l {
			x := a.d.white()
			g := a.f[12].low(x) * (0.16 + 0.1*sine(a.t*1.7)*sine(a.t*0.6))
			if a.d.unit() < 0.00022 {
				a.x[0] = 0.25 + 0.75*a.d.unit()
			}
			a.x[0] *= 0.9975
			_, b, _ := a.f[13].run(x * a.x[0] * a.x[0])
			l[k] += (g + b*0.5) * v
			r[k] += (g + b*0.42) * v
		}
	}
	if v := a.v[aCrickets]; v > 0 {
		a.crickets(l, r, v)
	}
	if v := a.v[aCicada]; v > 0 {
		for i := range 2 {
			k := float32(i)
			g := sine(a.t*0.071 + k*0.37)
			g = max(g, 0) * v * 0.075
			a.f[16+i].set(5200+900*k, 5)
			o := l
			if i == 1 {
				o = r
			}
			for j := range o {
				a.x[1+i] += (108 + 9*k) / Rate
				if a.x[1+i] > 1 {
					a.x[1+i]--
				}
				p := a.x[1+i]
				_, b, _ := a.f[16+i].run(a.d.white() * (0.25 + 0.75*(1-p)*(1-p)))
				o[j] += b * g
			}
		}
	}
	if v := a.v[aCrowd]; v > 0 {
		a.crowd(l, r, wet, v)
	}
	if v := a.v[aCave]; v > 0 {
		a.f[18].set(110+20*sine(a.t*0.05), 1.2)
		for k := range l {
			x := a.f[18].low(a.d.white()) * v * 0.3
			l[k] += x
			r[k] += x
		}
		if a.soon(aCave, 2.6) {
			a.call("drip", 0.25+0.4*a.d.unit()*v)
		}
	}
	if v := a.v[aMachine]; v > 0 {
		a.f[19].set(420, 0.8)
		for k := range l {
			for i, f := range [3]float32{100, 150.6, 299} {
				if a.x[8+i] += f / Rate; a.x[8+i] > 1 {
					a.x[8+i]--
				}
			}
			x := (sine(a.x[8])*0.02+sine(a.x[9])*0.01+sine(a.x[10])*0.006)*v + a.f[19].low(a.d.white())*0.03*v
			l[k] += x
			r[k] += x
		}
		if a.soon(aMachine, 5) {
			a.call("bip", 0.1+0.1*v)
		}
	}
	if v := a.v[aBirds]; v > 0 && a.soon(aBirds, 4.6-3.4*v) {
		a.call([]string{"bird1", "bird2", "bird3", "bird4", "bird5", "bird6"}[a.d.bits()%6], (0.12+0.3*a.d.unit())*(0.5+0.5*v)*(1-roof*0.7))
	}
	if v := a.v[aFrogs]; v > 0 && a.soon(aFrogs, 2.6-1.5*v) {
		a.call([]string{"frog1", "frog2", "frog1"}[a.d.bits()%3], (0.12+0.25*a.d.unit())*v)
	}
	if v := a.v[aOwl]; v > 0 && a.soon(aOwl, 26) {
		a.call("owl", (0.12+0.2*a.d.unit())*v)
	}
}

// rain: many drops far away are a hiss, some near ones can be told apart. Under a roof one hears it on the tiles.
func (a *air) rain(l, r, wet *[block]float32, v, roof float32) {
	low := (900 + 1500*v) * (1 - roof*0.6)
	high := (4200 + 3800*v) * float32(math.Exp2(-3*float64(roof)))
	for i := range 2 {
		a.f[4+i].set(low, 0.6)
		a.f[6+i].set(high, 0.7)
	}
	breath := 1 + 0.12*sine(a.t*0.13) + 0.08*sine(a.t*0.31)
	g := (0.03 + 0.17*v*v) * breath * (1 - roof*0.35)
	near := 0.00002 + 0.00055*v
	for k := range l {
		x, y := a.d.white(), a.d.white()
		_, _, h1 := a.f[4].run(x)
		_, _, h2 := a.f[5].run(y)
		l[k] += (a.f[6].low(h1)*0.55 + a.f[4].s2*0.5*v) * g
		r[k] += (a.f[7].low(h2)*0.55 + a.f[5].s2*0.5*v) * g
		if a.d.unit() < near {
			q := &a.drop[a.d.bits()%6]
			u := a.d.unit()
			*q = bubble{f: (900 + 3200*u*u) * (1 - roof*0.6) / Rate, up: 1 + 0.00002*u, g: (0.03 + 0.1*a.d.unit()) * (0.4 + 0.6*v)}
		}
		for i := range a.drop {
			q := &a.drop[i]
			if q.g < 0.0004 {
				continue
			}
			x := sine(q.ph) * q.g
			q.ph += q.f
			q.f *= q.up
			q.g *= 0.9972
			s := float32(i) / 5
			l[k] += x * (1 - s)
			r[k] += x * s
			wet[k] += x * 0.3
		}
	}
}

// sea: every wave swells, breaks and runs back over the sand.
func (a *air) sea(l, r *[block]float32, v float32) {
	const dt = float32(block) / Rate
	for i := range a.wave {
		w := &a.wave[i]
		if *w += dt / (7.4 + 2.3*float32(i)); *w > 1 {
			*w -= 1 + 0.12*a.d.unit()
		}
		t := max(*w, 0)
		var g, cut float32
		switch {
		case t < 0.34: // it comes
			x := t / 0.34
			g, cut = x*x, 260+900*x*x
		case t < 0.46: // it breaks
			x := (t - 0.34) / 0.12
			g, cut = 1, 1160+3200*x
		default: // it runs back
			x := (t - 0.46) / 0.54
			g, cut = (1-x)*(1-x)*(1-x), 4360-2400*x
		}
		a.f[20+i*2].set(cut, 0.6)
		a.f[21+i*2].set(cut*0.85, 0.6)
		g = (0.08 + 0.92*g) * v * 0.34
		s := 0.3 + 0.4*float32(i)
		for k := range l {
			x := a.d.white()
			l[k] += a.f[20+i*2].low(x) * g * (1 - s)
			r[k] += a.f[21+i*2].low(x*0.6+a.d.white()*0.5) * g * s
		}
	}
	a.f[24].set(130, 0.7)
	for k := range l {
		x := a.f[24].low(a.d.white()) * v * 0.3
		l[k] += x
		r[k] += x
	}
}

// brook: water over stones, or a fountain.
func (a *air) brook(l, r, wet *[block]float32, v float32) {
	a.f[25].set(1500+260*sine(a.t*0.9), 0.8)
	a.f[26].set(2300+320*sine(a.t*0.7+0.3), 0.8)
	for k := range l {
		_, x, _ := a.f[25].run(a.d.white())
		_, y, _ := a.f[26].run(a.d.white())
		l[k] += (x*0.6 + y*0.25) * v * 0.075
		r[k] += (x*0.25 + y*0.6) * v * 0.075
		if a.d.unit() < 0.0009 {
			q := &a.drop[a.d.bits()%6]
			u := a.d.unit()
			*q = bubble{f: (380 + 1300*u) / Rate, up: 1 + 0.00005 + 0.00006*u, g: (0.02 + 0.05*a.d.unit()) * v}
		}
		if a.v[aRain] > 0 { // the rain lets the drops fall already
			continue
		}
		for i := range a.drop {
			q := &a.drop[i]
			if q.g < 0.0004 {
				continue
			}
			z := sine(q.ph) * q.g
			q.ph += q.f
			q.f *= q.up
			q.g *= 0.9975
			s := float32(i) / 5
			l[k] += z * (1 - s)
			r[k] += z * s
			wet[k] += z * 0.25
		}
	}
}

// crickets: three of them, each with its own pitch and its own idea of time.
func (a *air) crickets(l, r *[block]float32, v float32) {
	for i := range 3 {
		k := float32(i)
		f := 4150 + 340*k
		rate := 2.1 + 0.27*k
		t := a.t*rate + k*0.37
		t -= float32(math.Floor(float64(t)))
		on := float32(0)
		if t < 0.42 && sine(a.t*0.043+k*0.31) > -0.55 { // three short strokes and a pause
			x := t / 0.42 * 3
			x -= float32(int32(x))
			if x < 0.62 {
				on = sine(x / 0.62 / 2)
			}
		}
		g := a.x[14+i]
		a.x[14+i] += (on - g) * 0.45
		dg := (a.x[14+i] - g) / block
		s := 0.15 + 0.35*k
		m := v * (0.03 - 0.006*k)
		for j := range l {
			a.x[17+i] += f / Rate
			if a.x[17+i] > 1 {
				a.x[17+i]--
			}
			x := sine(a.x[17+i]) * g * m
			g += dg
			l[j] += x * (1 - s)
			r[j] += x * s
		}
	}
}

// crowd: five people who say something that cannot be understood.
func (a *air) crowd(l, r, wet *[block]float32, v float32) {
	for i := range 5 {
		k := float32(i)
		talk := sine(a.t*(0.13+0.021*k)+k*0.27) > -0.2
		beat := 0.5 + 0.5*sine(a.t*(3.1+0.4*k)+k*0.41)*sine(a.t*(1.3+0.17*k))
		g := float32(0)
		if talk {
			g = beat * v * 0.05
		}
		f := (118 + 46*k) * (1 + 0.13*sine(a.t*(0.9+0.1*k)+k*0.3))
		m := 0.5 + 0.5*sine(a.t*(2.2+0.3*k)+0.2*k)
		a.f[28+i*2].set(380+430*m, 4)
		a.f[29+i*2].set(1050+900*(1-m), 5)
		s := k / 4
		for j := range l {
			d := f / Rate
			if a.x[19+i] += d; a.x[19+i] > 1 {
				a.x[19+i]--
			}
			x := osc(wSaw, a.x[19+i], d, 0.5) + a.d.white()*0.2
			_, b1, _ := a.f[28+i*2].run(x)
			_, b2, _ := a.f[29+i*2].run(x)
			y := (b1*0.5 + b2*0.25) * g
			l[j] += y * (1 - s)
			r[j] += y * s
			wet[j] += y * 0.5
		}
	}
}
