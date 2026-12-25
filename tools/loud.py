#!/usr/bin/env python3
"""Balances the tunes with numbers: first the instruments within a tune, then the tunes against each other.

    python3 tools/loud.py mix home title     how loud every instrument should be, written into the scores
    python3 tools/loud.py gain               all tunes equally loud
    python3 tools/loud.py sounds             every effect as loud as its kind should be

An ear is still better; what somebody has set by ear is marked with a dot at the end of the number (v=.5.) and stays.
"""
import glob
import os
import re
import subprocess
import sys
import tempfile

SUNG = 'flute ocarina whistle recorder dizi reed erhu brass suona synth pulse accordion organ'.split()
SECOND = 'cello strings square hum bell'.split()
PADS = 'pad warm air glass strings hum bowl'.split()
DRUMS = {'kick': -13, 'kickm': -14, 'kickb': -12, 'taiko': -8, 'tom': -10, 'tomh': -10, 'toml': -12, 'snare': -10, 'snareb': -10, 'clap': -11, 'brush': -12.5, 'sweep_': -13, 'rim': -14,
         'snap': -13, 'wood': -15, 'woodl': -15, 'clave': -17, 'cowbell': -17, 'conga': -14, 'congal': -14, 'bongo': -15, 'hat': -19, 'shaker': -19, 'tamb': -19, 'ride': -19,
         'sleigh': -17, 'trian': -20, 'trianm': -19, 'hato': -18, 'splash_': -13, 'crash': -13, 'gongs': -12, 'gong': -10, 'cymc': -15, 'anvil': -19, 'glitch_': -25, 'beep_': -25,
         'drip_': -19, 'heart_': -14, 'crackle': -31, 'taikor': -15}
FADES = {'box': -7, 'celesta': -7, 'glock': -13, 'kalimba': -7.5, 'marimba': -7.5, 'vibes': -7, 'steel': -6.5, 'pipa': -8, 'zheng': -7, 'pluck': -8, 'pizz': -7, 'felt': -7, 'steelg': -8,
         'harp': -9, 'banjo': -8, 'thin': -10}


# effects, in dB as an ear hears them, in the loudest tenth of a second
KINDS = {-31: 'tick', -29: 'tock seed reel', -28: 'key', -27: 'step step_path step_grass step_sand step_wood step_stone step_snow hat scratch', -25: 'click paint bip', -23: 'tab page zip paper brush cloth stir',
         -21: 'voice_hero voice_moss voice_pagu voice_pip voice_otto voice_hoot voice_bolt voice_fern voice_kernel voice_lumi voice_null voice_oracle voice pour sweep scrub saw rustle fizz sizzle drip '
              'bubble hop sip swish radio robot shake',
         -16: 'happy idea level star piano cheer bonk hammer axe pick splash snare kick drum train crack', -13: 'fanfare levelup bang burst thunder', -18.5: ''}
TORN = .85  # no effect may come nearer to the edge than this: what is deep would else be made louder and louder, and an ear hears only that it tears


def ask(*a):
    with tempfile.TemporaryDirectory() as d:
        j = os.path.join(d, 'jukebox')
        subprocess.run(['go', 'build', '-o', j, './cmd/jukebox'], check=True)
        return subprocess.run([j, d, *a], capture_output=True, text=True, check=True).stdout


def songs():
    for p in sorted(glob.glob('internal/snd/tunes*.go')):
        s = open(p, encoding='utf-8').read()
        yield p, s


def aim(name, patch, melodies, first):
    if patch in DRUMS:
        return DRUMS[patch]
    if name[0] == 'b' and patch in ('upright', 'pickbass', 'trib', 'sbass', 'acid'):
        return -7.5 if patch != 'acid' else -13
    if patch in ('sub', 'chime'):
        return None
    if name in melodies:
        if patch in FADES:
            return FADES[patch]
        if patch in SECOND:
            return -8.5
        return -4.5 if name == first else -6
    if patch in PADS:
        return -12
    return -10


def mix(names):
    said = {}
    for l in ask('-mix', *names).splitlines():
        head, *rest = l.split('|')
        said[head.split()[0]] = {r.split()[0]: float(r.split()[1]) for r in rest if 'NaN' not in r}
    for p, s in songs():
        out, song, body = [], '', {}
        for block in re.split(r'\n(?=song )', s):
            m = re.match(r'(?:.*\n)*?song (\S+) ', block)
            if m and m[1] in said:
                tracks = re.findall(r'^track (\S+) (\S+)', block, re.M)
                names_ = {t for t, _ in tracks}
                melodies = {l.split()[0] for l in block.split('\n') if l.split() and l.split()[0] in names_ and not re.match(r'\S+ (v=\S+ )?!', l)}
                sung = [t for t, q in tracks if t in melodies and q in SUNG]
                first = sung[0] if sung else ''
                # what all of them have in common is the loudness of the tune, not its balance
                off = sorted(aim(t, q, melodies, first) - said[m[1]][t] for t, q in tracks
                             if t in said[m[1]] and aim(t, q, melodies, first) is not None and q not in DRUMS)
                off = off[len(off) // 2] if off else 0
                for t, q in tracks:
                    want, now = aim(t, q, melodies, first), said[m[1]].get(t)
                    if want is None or now is None:
                        continue
                    want -= off

                    def change(k):
                        if k[2].endswith('.') and k[2].count('.') == 2:
                            return k[0]
                        v = float(k[2]) * min(max(10 ** ((want - now) / (20 if q in DRUMS else 40)), .4), 2.5)
                        return k[1] + ('%.2f' % min(max(v, .02), 3)).lstrip('0')
                    block = re.sub(r'(?m)(^track %s \S+ (?:.*? )?v=)(\S+)' % re.escape(t), change, block, count=1)
            out.append(block)
        t = '\n'.join(out)
        if t != s:
            open(p, 'w', encoding='utf-8').write(t)
            print(p)


def gain(names):
    want = dict(l.split() for l in ask('-gain', *names).splitlines() if l.strip())
    for p, s in songs():
        o = []
        for l in s.split('\n'):
            m = re.match(r'song (\S+) ', l)
            if m and m[1] in want:
                l = re.sub(r' gain=\S+', '', l) + ' gain=' + want[m[1]]
            if m and m[1] + '@night' in want:
                l = re.sub(r' night\.gain=\S+', '', l) + ' night.gain=' + want[m[1] + '@night']
            o.append(l)
        if '\n'.join(o) != s:
            open(p, 'w', encoding='utf-8').write('\n'.join(o))
            print(p)


def raw(peak):
    """How high it would be without the rounding of snd.bound."""
    u = (peak - .6) / .4
    return peak if u <= 0 else .6 + .4 * u / max(.98 - u, .001)


def sounds(names):
    said = {}
    for l in ask('-sounds', *names).splitlines():
        f = l.split()
        said[f[0]] = (float(f[4]), float(f[6]))
    p = 'internal/snd/sounds.go'
    o = []
    for l in open(p, encoding='utf-8').read().split('\n'):
        m = re.match(r'(\w+): ', l)
        if m and m[1] in said:
            want = next((k for k, v in KINDS.items() if m[1] in v.split()), -18.5)
            g = re.search(r' gain=(\S+)', l)
            peak, now = said[m[1]]
            v = (float(g[1]) if g else 1) * min(10 ** ((want - now) / 20), raw(TORN) / raw(peak))
            l = re.sub(r' gain=\S+', '', l) + ' gain=%.3f' % v
        o.append(l)
    open(p, 'w', encoding='utf-8').write('\n'.join(o))


{'mix': mix, 'gain': gain, 'sounds': sounds}[sys.argv[1]](sys.argv[2:])
