package game

import (
	"encoding/json"
	"reflect"
	"time"
)

// Samples are saves of this version by name. "every" has something in every field and shows the whole format; "lived" is a world with a
// little of everything that somebody could have. The check writes them down; those of each version that was given to players are kept in
// testdata, and a test reads them all: an old world must open in every new version.
func Samples() map[string][]byte {
	type all struct {
		World    World
		Settings Settings
	}
	var a all
	fill(reflect.ValueOf(&a).Elem())
	every, _ := json.MarshalIndent(&a, "", " ")

	files := memStore{}
	g := New(files, noSpeaker{}, time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC))
	w := richWorld(g, "小克", 1, 5, 600)
	w.Stay = false
	f := fieldSizes[0]
	for i, c := range []string{"radish", "siliconbud", "strawberry"} {
		p := w.dig("land", f[0]+i, f[1])
		p.Crop, p.Gene, p.Wet = c, [3]int{1, 1, 1}, 200
	}
	w.newAnimal("chicken", 2)
	w.newAnimal("cow", 1)
	g.Swap(&play{})
	g.idle(3 * 3600)
	w.save(g, 1)
	w.leave()
	return map[string][]byte{"every": every, "lived": files[slotName(1)]}
}

// fill puts something into every field that is saved.
func fill(v reflect.Value) {
	switch t := v.Type(); v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if t.Field(i).IsExported() {
				fill(v.Field(i))
			}
		}
	case reflect.Pointer:
		v.Set(reflect.New(t.Elem()))
		fill(v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(t, 1, 1))
		fill(v.Index(0))
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i))
		}
	case reflect.Map:
		k, e := reflect.New(t.Key()).Elem(), reflect.New(t.Elem()).Elem()
		fill(k)
		fill(e)
		v.Set(reflect.MakeMap(t))
		v.SetMapIndex(k, e)
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	default:
		if v.CanInt() {
			v.SetInt(1)
		} else if v.CanUint() {
			v.SetUint(1)
		}
	}
}
