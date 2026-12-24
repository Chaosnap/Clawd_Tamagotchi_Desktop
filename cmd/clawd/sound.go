package main

// speaker will play the synthesizer of internal/snd; it is silent until that is finished.
type speaker struct{}

func newSpeaker() *speaker { return &speaker{} }

// Play plays an effect.
func (*speaker) Play(string, int, int) {}

// Tune changes the music.
func (*speaker) Tune(string) {}

// Mood changes how everything sounds.
func (*speaker) Mood(string, int) {}

// Volume sets how loud music and effects are.
func (*speaker) Volume(int, int) {}
