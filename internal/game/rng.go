package game

// Rand is a small random generator. Every part of the world has its own, so that the same world stays the same on all machines.
type Rand uint64

// NewRand begins a row of numbers.
func NewRand(seed uint64) *Rand { r := Rand(seed*0x9E3779B97F4A7C15 + 0x1234567); return &r }

func (r *Rand) next() uint64 {
	x := uint64(*r)
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*r = Rand(x)
	return x * 0x2545F4914F6CDD1D
}

// N gives 0..n-1.
func (r *Rand) N(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.next()>>33) % n
}

// In gives a..b.
func (r *Rand) In(a, b int) int { return a + r.N(b-a+1) }

// P is true in n of 100 cases.
func (r *Rand) P(n int) bool { return r.N(100) < n }

// One picks an element.
func One[V any](r *Rand, l []V) V { return l[r.N(len(l))] }

// hash gives a number for a place that is always the same.
func hash(x, y, seed int) int {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	h = (h ^ h>>13) * 1274126177
	h ^= h >> 16
	h *= 2654435769
	return int(h>>8) & 0xFFFF
}

// noise is smooth, 0..255, its bumps are about n pixels wide.
func noise(x, y, n, seed int) int {
	i, j := fdiv(x, n), fdiv(y, n)
	u, v := (x-i*n)*256/n, (y-j*n)*256/n
	u, v = u*u*(768-2*u)>>16, v*v*(768-2*v)>>16
	a, b := hash(i, j, seed)&255, hash(i+1, j, seed)&255
	c, d := hash(i, j+1, seed)&255, hash(i+1, j+1, seed)&255
	return ((a*(256-u)+b*u)*(256-v) + (c*(256-u)+d*u)*v) >> 16
}

func fdiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

func clamp(v, a, b int) int { return max(a, min(b, v)) }

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func sgn(a int) int {
	switch {
	case a < 0:
		return -1
	case a > 0:
		return 1
	}
	return 0
}

// dist is a cheap distance.
func dist(dx, dy int) int {
	dx, dy = abs(dx), abs(dy)
	return max(dx, dy) + min(dx, dy)*3/8
}
