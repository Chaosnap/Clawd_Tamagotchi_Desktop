// Package co runs scripts that can wait. A script is a function that walks on, step by step, whenever the game lets it; only one
// thing runs at a time, so nothing has to be locked.
package co

import "fmt"

// C is a running script.
type C struct {
	resume chan bool // true: go on, false: stop
	yield  chan bool
	wait   int
	inside bool
	done   bool
	failed any
}

type stopped struct{}

// New makes a script. It begins with the first Step.
func New(f func(c *C)) *C {
	c := &C{resume: make(chan bool), yield: make(chan bool)}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(stopped); !ok {
					c.failed = r
				}
			}
			c.done = true
			c.yield <- true
		}()
		if <-c.resume {
			f(c)
		}
	}()
	return c
}

// Done tells whether the script has ended.
func (c *C) Done() bool { return c == nil || c.done }

// Step lets one tick pass.
func (c *C) Step() {
	if c == nil || c.done || c.inside {
		return
	}
	if c.wait > 1 {
		c.wait--
		return
	}
	c.wait, c.inside = 0, true
	c.resume <- true
	<-c.yield
	c.inside = false
	c.check()
}

// Wait is called by the script itself: go on after n ticks.
func (c *C) Wait(n int) {
	if n < 1 {
		n = 1
	}
	c.wait = n
	c.yield <- true
	if !<-c.resume {
		panic(stopped{})
	}
}

// Wake ends a Wait early.
func (c *C) Wake() {
	if c != nil {
		c.wait = 0
	}
}

// Kill ends the script where it waits; deferred functions run. A script that kills itself ends at once.
func (c *C) Kill() {
	if c == nil || c.done {
		return
	}
	if c.inside {
		panic(stopped{})
	}
	c.inside = true
	c.resume <- false
	<-c.yield
	c.inside = false
	c.check()
}

func (c *C) check() {
	if f := c.failed; f != nil {
		c.failed = nil
		if e, ok := f.(error); ok {
			panic(fmt.Errorf("in a script: %w", e))
		}
		panic(fmt.Sprintf("in a script: %v", f))
	}
}
