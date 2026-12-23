package co

import "testing"

func TestScript(t *testing.T) {
	n, closed := 0, false
	c := New(func(c *C) {
		defer func() { closed = true }()
		n = 1
		c.Wait(3)
		n = 2
		c.Wait(1)
		n = 3
		c.Wait(1000)
		n = 4
	})
	want := []int{1, 1, 1, 2, 3, 3}
	for i, w := range want {
		c.Step()
		if n != w {
			t.Fatalf("after step %d: %d, not %d", i+1, n, w)
		}
	}
	c.Kill()
	if !c.Done() || !closed || n != 3 {
		t.Fatal("not stopped properly", c.Done(), closed, n)
	}
	c.Step()
	c.Kill()
	New(func(*C) {}).Kill()
}
