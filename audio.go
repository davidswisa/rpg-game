package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"sync"
	"time"

	ebitaudio "github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	audioSampleRate = 44100
)

type soundEffect string

const (
	sfxSwordSwing soundEffect = "sword_swing"
	sfxMagicCast  soundEffect = "magic_cast"
	sfxBossCast   soundEffect = "boss_cast"
	sfxMonsterHit soundEffect = "monster_hit"
	sfxMonsterDie soundEffect = "monster_die"
	sfxPlayerHurt soundEffect = "player_hurt"
	sfxPickup     soundEffect = "pickup"
	sfxChestOpen  soundEffect = "chest_open"
	sfxTalk       soundEffect = "talk"
	sfxStairs     soundEffect = "stairs"
	sfxLevelUp    soundEffect = "level_up"
	sfxVictory    soundEffect = "victory"
	sfxGameOver   soundEffect = "game_over"
)

type activeVoice struct {
	samples []int16
	pos     int
}

type synthStream struct{}

// Read generates stereo 16-bit little-endian PCM (4 bytes per sample frame) for Ebitengine's audio player.
func (s *synthStream) Read(p []byte) (int, error) {
	n := len(p) &^ 3 // align to 4-byte stereo S16LE frame
	if n == 0 {
		return 0, nil
	}
	mixStereoChunk(p[:n])
	return n, nil
}

var (
	audioMu      sync.Mutex
	audioCtx     *ebitaudio.Context
	audioPlayer  *ebitaudio.Player
	audioEnabled bool
	audioMuted   bool
	sfxBank        map[soundEffect][]int16
	activeVoices   []activeVoice
	overworldMusic []int16
	dungeonMusic   []int16
	musicLoop      []int16
	musicCursor    int
)

func initAudio() {
	buildSoundBank()

	audioCtx = ebitaudio.CurrentContext()
	if audioCtx == nil {
		audioCtx = ebitaudio.NewContext(audioSampleRate)
	}

	p, err := audioCtx.NewPlayer(&synthStream{})
	if err != nil {
		audioEnabled = false
		return
	}
	p.SetBufferSize(50 * time.Millisecond)
	p.Play()

	audioPlayer = p
	audioEnabled = true
}

func closeAudio() {
	if audioPlayer != nil {
		_ = audioPlayer.Close()
		audioPlayer = nil
	}
	audioEnabled = false
}

func toggleMute() {
	audioMu.Lock()
	audioMuted = !audioMuted
	if audioMuted {
		activeVoices = nil
	}
	audioMu.Unlock()
}

func playSFX(effect soundEffect) {
	audioMu.Lock()
	defer audioMu.Unlock()

	if audioMuted || sfxBank == nil {
		return
	}
	samples, ok := sfxBank[effect]
	if !ok || len(samples) == 0 {
		return
	}
	// Cap simultaneous voices so bursts stay crisp and never clip harshly
	if len(activeVoices) >= 12 {
		activeVoices = activeVoices[1:]
	}
	activeVoices = append(activeVoices, activeVoice{samples: samples, pos: 0})
}

func mixNextChunk(outMonoBytes []byte) {
	// Retained helper for mono buffer mixing tests (2 bytes per sample)
	stereo := make([]byte, len(outMonoBytes)*2)
	mixStereoChunk(stereo)
	for i := 0; i < len(outMonoBytes)/2; i++ {
		outMonoBytes[i*2] = stereo[i*4]
		outMonoBytes[i*2+1] = stereo[i*4+1]
	}
}

func mixStereoChunk(outBytes []byte) {
	audioMu.Lock()
	defer audioMu.Unlock()

	if audioMuted || gamePaused {
		for i := range outBytes {
			outBytes[i] = 0
		}
		return
	}

	numFrames := len(outBytes) / 4
	playMusic := len(musicLoop) > 0 && !gameOver

	for i := 0; i < numFrames; i++ {
		var mix int32

		if playMusic {
			mix += int32(musicLoop[musicCursor])
			musicCursor++
			if musicCursor >= len(musicLoop) {
				musicCursor = 0
			}
		}

		for v := 0; v < len(activeVoices); v++ {
			voice := &activeVoices[v]
			if voice.pos < len(voice.samples) {
				mix += int32(voice.samples[voice.pos])
				voice.pos++
			}
		}

		if mix > 32767 {
			mix = 32767
		} else if mix < -32768 {
			mix = -32768
		}
		u := uint16(int16(mix))
		binary.LittleEndian.PutUint16(outBytes[i*4:], u)
		binary.LittleEndian.PutUint16(outBytes[i*4+2:], u)
	}

	// Compact finished voices
	kept := activeVoices[:0]
	for _, v := range activeVoices {
		if v.pos < len(v.samples) {
			kept = append(kept, v)
		}
	}
	activeVoices = kept
}

func setMusicZone(zone mapZone) {
	audioMu.Lock()
	defer audioMu.Unlock()
	if zone == zoneDungeon && len(dungeonMusic) > 0 {
		musicLoop = dungeonMusic
	} else if len(overworldMusic) > 0 {
		musicLoop = overworldMusic
	}
	musicCursor = 0
}

func buildSoundBank() {
	if sfxBank != nil {
		return
	}
	rng := rand.New(rand.NewSource(42))

	sfxBank = map[soundEffect][]int16{
		sfxSwordSwing: synthMissile(0.11, 0.22, rng),
		sfxMagicCast:  synthSweep(0.16, 460, 960, 0.24, waveTriangle),
		sfxBossCast:   synthSweep(0.22, 320, 120, 0.25, waveSquare),
		sfxMonsterHit: synthExplosion(0.12, 220, 90, 0.28, rng),
		sfxMonsterDie: synthExplosion(0.28, 170, 45, 0.34, rng),
		sfxPlayerHurt: synthSweep(0.18, 280, 95, 0.34, waveSquare),
		sfxPickup:     synthArpeggio([]float64{587.33, 880.00}, 0.055, 0.22),
		sfxChestOpen:  synthArpeggio([]float64{392.00, 493.88, 587.33, 783.99}, 0.075, 0.25),
		sfxTalk:       synthArpeggio([]float64{523.25, 659.25}, 0.04, 0.16),
		sfxStairs:     synthArpeggio([]float64{440.00, 349.23, 293.66}, 0.08, 0.22),
		sfxLevelUp:    synthArpeggio([]float64{440.00, 554.37, 659.25, 880.00}, 0.09, 0.28),
		sfxVictory:    synthArpeggio([]float64{523.25, 659.25, 783.99, 1046.50, 783.99, 1046.50}, 0.11, 0.30),
		sfxGameOver:   synthArpeggio([]float64{392, 349.23, 311.13, 261.63}, 0.16, 0.28),
	}

	overworldMusic = synthMelodyLoop([]float64{
		261.63, 329.63, 392.00, 329.63, // C4 E4 G4 E4
		293.66, 349.23, 440.00, 349.23, // D4 F4 A4 F4
		329.63, 392.00, 493.88, 392.00, // E4 G4 B4 G4
		261.63, 329.63, 392.00, 523.25, // C4 E4 G4 C5
	}, 0.22, waveTriangle, 0.08)

	dungeonMusic = synthMelodyLoop([]float64{
		110.00, 130.81, 164.81, 130.81, // A2 C3 E3 C3
		103.83, 130.81, 155.56, 130.81, // G#2 C3 D#3 C3
		98.00, 123.47, 146.83, 123.47, // G2 B2 D3 B2
		92.50, 110.00, 138.59, 110.00, // F#2 A2 C#3 A2
	}, 0.26, waveSquare, 0.07)

	musicLoop = overworldMusic
}

type waveType int

const (
	waveSquare waveType = iota
	waveTriangle
	waveSine
)

func oscSample(phase float64, kind waveType) float64 {
	p := phase - math.Floor(phase)
	switch kind {
	case waveSquare:
		if p < 0.5 {
			return 1.0
		}
		return -1.0
	case waveTriangle:
		if p < 0.5 {
			return 4.0*p - 1.0
		}
		return 3.0 - 4.0*p
	default:
		return math.Sin(2 * math.Pi * p)
	}
}

func synthSweep(durationSec, startFreq, endFreq, volume float64, kind waveType) []int16 {
	n := int(durationSec * audioSampleRate)
	out := make([]int16, n)
	var phase float64

	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		freq := startFreq * math.Pow(endFreq/startFreq, t)
		phase += freq / audioSampleRate
		env := math.Pow(1.0-t, 1.4)
		if i < 60 {
			env *= float64(i) / 60.0
		}
		val := oscSample(phase, kind) * env * volume
		out[i] = int16(val * 32767)
	}
	return out
}

func synthMissile(durationSec, volume float64, rng *rand.Rand) []int16 {
	n := int(durationSec * audioSampleRate)
	out := make([]int16, n)
	var phase float64
	var heldNoise float64

	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		freq := 420.0 * math.Pow(110.0/420.0, t)
		phase += freq / audioSampleRate
		if i%8 == 0 {
			heldNoise = rng.Float64()*2.0 - 1.0
		}
		env := math.Pow(1.0-t, 1.2)
		val := (0.6*oscSample(phase, waveSquare) + 0.4*heldNoise) * env * volume
		out[i] = int16(val * 32767)
	}
	return out
}

func synthExplosion(durationSec, startFreq, endFreq, volume float64, rng *rand.Rand) []int16 {
	n := int(durationSec * audioSampleRate)
	out := make([]int16, n)
	var phase float64
	var heldNoise float64

	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		// Sample-and-hold bitcrushed noise (retro 8-bit explosion texture)
		holdStep := 6 + int(t*22)
		if i%holdStep == 0 {
			heldNoise = rng.Float64()*2.0 - 1.0
		}
		freq := startFreq * math.Pow(endFreq/startFreq, t)
		phase += freq / audioSampleRate
		subBoom := math.Sin(2 * math.Pi * phase)
		env := math.Pow(1.0-t, 1.6)
		val := (0.65*heldNoise + 0.35*subBoom) * env * volume
		out[i] = int16(val * 32767)
	}
	return out
}

func synthArpeggio(notes []float64, noteDurSec, volume float64) []int16 {
	perNote := int(noteDurSec * audioSampleRate)
	out := make([]int16, perNote*len(notes))
	var phase float64

	for idx, freq := range notes {
		for i := 0; i < perNote; i++ {
			t := float64(i) / float64(perNote)
			phase += freq / audioSampleRate
			env := 1.0 - 0.55*t
			if i < 80 {
				env *= float64(i) / 80.0
			}
			val := oscSample(phase, waveTriangle) * env * volume
			out[idx*perNote+i] = int16(val * 32767)
		}
	}
	return out
}

func synthMelodyLoop(notes []float64, stepDur float64, kind waveType, volume float64) []int16 {
	samplesPerStep := int(stepDur * audioSampleRate)
	out := make([]int16, samplesPerStep*len(notes))
	var phase float64

	for sIdx, freq := range notes {
		for i := 0; i < samplesPerStep; i++ {
			t := float64(i) / float64(samplesPerStep)
			phase += freq / audioSampleRate
			env := math.Pow(1.0-t, 1.3)
			if i < 60 {
				env *= float64(i) / 60.0
			}
			val := oscSample(phase, kind) * env * volume
			out[sIdx*samplesPerStep+i] = int16(val * 32767)
		}
	}
	return out
}
