package main

import (
	"log"
	"time"

	"github.com/ebitengine/oto/v3"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/snd"
)

// speaker hands what the synthesizer makes to the loudspeaker. A computer without one gets a silent game.
type speaker struct {
	*snd.Engine
	music, sfx int
	hush       bool // another window is in front
	ctx        *oto.Context
	out        *oto.Player
}

func newSpeaker(silent bool) *speaker {
	s := &speaker{Engine: snd.New()}
	if silent {
		return s
	}
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{SampleRate: snd.Rate, ChannelCount: 2, Format: oto.FormatFloat32LE, BufferSize: 30 * time.Millisecond})
	if err != nil {
		log.Println("no sound:", err)
		return s
	}
	s.ctx = ctx
	go func() { // it may take a moment until the device is there
		<-ready
		if err := ctx.Err(); err != nil {
			log.Println("no sound:", err)
			return
		}
		s.out = ctx.NewPlayer(s.Engine)
		s.out.SetBufferSize(snd.Rate * 8 / 1000 * 45) // 45 ms: short enough for steps and keys, long enough for a busy computer
		s.out.Play()
	}()
	return s
}

// Volume sets how loud music and effects are.
func (s *speaker) Volume(music, sfx int) {
	s.music, s.sfx = music, sfx
	s.tell()
}

// Hush makes everything silent for as long as another window is in front, if the player wants that.
func (s *speaker) Hush(on bool) {
	if s.hush != on {
		s.hush = on
		s.tell()
	}
}

func (s *speaker) tell() {
	if s.hush {
		s.Engine.Volume(0, 0)
	} else {
		s.Engine.Volume(s.music, s.sfx)
	}
}
