package game

import (
	"strconv"
	"strings"

	"github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/px"
)

// The colours of plants and earth in spring, summer, autumn and winter. The game mixes two of them, so that a season comes slowly.
var seasonColours = map[string][4]string{
	"grass": {"2f5440 457049 629052 82a95c a5c26c c4d886 e2eaaa", "2c4a3c 3f6345 587f4e 74985a 93b168 b4c97e d6e0a0", "3c4434 566040 768048 949a52 b0ae60 cac47a e6dca0", "5c7488 8398aa a9bccb c6d4df dfe8ee f0f5f8 ffffff"},
	"leaf":  {"23443a 36603f 508048 6f9f50 94ba5e b9d276 dde69e", "1d3530 2c4c3c 426747 5c8450 7da05c a2bb70 c9d694", "4a2a2a 6e3a2c 96502e bd6c34 d98f45 eab564 f6d894", "3d4f55 566c6c 7d928e a8b9b6 d0dcdc ebf1f2 ffffff"},
	"pine":  {"16302e 224541 34604c 4d7a55 6d9562", "14282c 1e3b38 2d5145 42694f 60845c", "18292a 243b34 38513f 526a48 748656", "1b3238 2b4a4c 5b7b80 b4c6cc eaf1f4"},
	"bloom": {"8a3a5c c2607f e88fa6 f7bcc6 fde6e4", "35543e 4f7448 6f944f 94b260 bccf7e", "6e3a2c a85a34 d08240 e8ac5c f6d894", "4a4450 6b6470 98939c c8c8d0 eef1f4"},
	"earth": {"2a1a1e 432a28 5f3c31 7d5340 a0714f c2956a", "2a1a1e 432a28 5f3c31 7d5340 a0714f c2956a", "2a1a1e 432a28 5f3c31 7d5340 a0714f be9468", "2a1a1e 463230 66504a 8a766c b4aaa6 d3cdcb"},
}

var seasonRGB = map[string][4][]uint32{}

func init() {
	for n, s := range seasonColours {
		var q [4][]uint32
		for i, l := range s {
			for _, h := range strings.Fields(l) {
				v, _ := strconv.ParseUint(h, 16, 32)
				q[i] = append(q[i], px.RGB(int(v>>16), int(v>>8&255), int(v&255)))
			}
		}
		seasonRGB[n] = q
	}
}

// Season is a time of the year: 0 spring, 1 summer, 2 autumn, 3 winter.
type Season int

var seasonNames = [4]Tx{T("Spring", "春"), T("Summer", "夏"), T("Autumn", "秋"), T("Winter", "冬")}

func (s Season) String() string { return seasonNames[s&3].String() }

// paintSeason sets the colours: from season a towards b, t: 0..256.
func paintSeason(a, b Season, t int) {
	for n, q := range seasonRGB {
		r := px.Ramps[n]
		for i := range r {
			px.Pal[r[i]] = px.Mix(q[a][i], q[b][i], t)
		}
	}
}

// Trees change their picture: bare in winter, blossoms in spring, fruit when it is time.
var bare = map[string]string{"n_oak": "n_oak_bare", "n_maple": "n_oak_bare", "n_cherry": "n_oak_bare", "n_willow": "n_oak_bare", "n_oak2": "n_oak2_bare", "n_birch": "n_birch_bare", "n_apple": "n_oak_bare", "n_orange": "n_oak_bare", "n_peach": "n_oak_bare",
	"n_rosebush": "n_bush", "n_hydrangea": "n_bush2", "n_apple_plain": "n_oak_bare", "n_orange_plain": "n_oak_bare", "n_peach_plain": "n_oak_bare", "y_flowerbed": "y_flowerbed_bare"}

var bareSprite, redLeaves = map[*px.Sprite]*px.Sprite{}, [4]*px.Map{}

func init() {
	for a, b := range bare {
		bareSprite[px.Get(a)] = px.Get(b)
	}
	redLeaves[1] = px.Swap(px.Leaf, px.Red)
	redLeaves[2] = px.Swap(px.Leaf, px.Gold)
}
