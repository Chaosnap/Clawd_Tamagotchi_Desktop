// Package game holds the rules, words and pictures of the world of Clawd. It draws on a px.Canvas and knows nothing of windows,
// clocks or files: the time, the input and the place for saves are handed to it.
package game

import "github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"

// Tx is a text in both languages.
type Tx struct{ En, Zh string }

// T makes a text: English, Chinese.
func T(en, zh string) Tx { return Tx{en, zh} }

var english bool // language of the moment; Chinese is the first language of the game

// Abroad lets every new game start in English, for pictures of the whole English version.
var Abroad bool

// SetEnglish chooses the language.
func SetEnglish(on bool) { english, px.Latin = on, on }

func (t Tx) String() string {
	if english {
		return t.En
	}
	return t.Zh
}

// pick gives one of two values by language.
func pick[V any](en, zh V) V {
	if english {
		return en
	}
	return zh
}
