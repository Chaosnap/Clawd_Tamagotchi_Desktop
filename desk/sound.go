package desk

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"sync/atomic"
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
	ear        *ear // only while a package is being checked
}

// ear counts what the loudspeaker takes and how loud it is.
type ear struct {
	from  io.Reader
	bytes atomic.Int64
	peak  atomic.Uint32 // thousandths of full loudness
}

func (e *ear) Read(b []byte) (int, error) {
	n, err := e.from.Read(b)
	top := e.peak.Load()
	for i := 0; i+4 <= n; i += 4 {
		top = max(top, uint32(1000*math.Abs(float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:]))))))
	}
	e.peak.Store(top)
	e.bytes.Add(int64(n))
	return n, err
}

func (e *ear) String() string {
	return fmt.Sprintf("sound: %.1f s taken by the loudspeaker, loudest %.2f", float64(e.bytes.Load())/8/snd.Rate, float64(e.peak.Load())/1000)
}

func newSpeaker(check bool) *speaker {
	s := &speaker{Engine: snd.New()}
	if check {
		s.ear = &ear{from: s.Engine}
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
		if s.ear != nil {
			s.out = ctx.NewPlayer(s.ear)
		} else {
			s.out = ctx.NewPlayer(s.Engine)
		}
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
