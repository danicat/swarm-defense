// Copyright 2026 Daniela Petruzalek
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	audioSampleRate     = 44100
	audioChannels       = 2
	audioBytesPerSample = 2
	audioFrameBytes     = audioChannels * audioBytesPerSample // 4 bytes per stereo frame
	maxVoicesPerCue     = 2
	maxConcurrentVoices = 8
	bgmVolume           = 0.24
)

// SoundID identifies a pre-rendered procedural sound effect.
type SoundID int

const (
	SoundArrowShoot SoundID = iota
	SoundExplosion
	SoundIceFreeze
	SoundGoldMineClick
	SoundUnitHurt
	SoundEnemyDeath
	SoundBaseHurt
	SoundWin
	SoundGameOver
	SoundBuildPlace
	SoundSelectSlot
	SoundInvalidPlace
	SoundWaveStart
	SoundCannonShoot
	SoundIceShoot
	SoundMageShoot
	SoundHeal
	soundCount
)

// SoundSystem manages pre-rendered 44.1 kHz stereo PCM sound effects and
// looping procedural background music with voice capping, per-cue cooldowns,
// and zero runtime allocations during Play().
type SoundSystem struct {
	context       *audio.Context
	clips         [soundCount][]byte
	voices        [soundCount][maxVoicesPerCue]*audio.Player
	voiceCount    [soundCount]int
	nextVoice     [soundCount]int
	cooldownTicks [soundCount]int
	lastPlayTick  [soundCount]int
	tick          int

	bgmPCM    []byte
	bgmPlayer *audio.Player
	muted     bool
}

// SynthParams contains configuration options for mathematical waveform rendering.
type SynthParams struct {
	WaveType     string  // "sine", "square", "triangle", "sawtooth", "noise"
	Duration     float64 // sound length in seconds
	StartFreq    float64 // starting frequency in Hz
	EndFreq      float64 // ending frequency in Hz (enables pitch sweeping)
	VibratoFreq  float64 // vibrato frequency in Hz
	VibratoDepth float64 // vibrato depth in Hz
	NoiseFilter  float64 // 0.0 to 1.0 (coefficient for lowpass noise filtering)
	NoiseBlend   float64 // 0.0 to 1.0 (blend factor between pure tone and noise)
	DutyCycle    float64 // 0.0 to 1.0 (for square wave pulse width)
	Volume       float64 // 0.0 to 1.0
	Pan          float64 // -1.0 (left) to +1.0 (right)
	Attack       float64 // attack duration in seconds
	Decay        float64 // decay duration in seconds
	Sustain      float64 // sustain amplitude level (0.0 to 1.0)
	Release      float64 // release duration in seconds
}

// alignPCM ensures a stereo 16-bit PCM buffer is 4-byte frame aligned.
func alignPCM(pcm []byte) []byte {
	return pcm[:len(pcm)&^3]
}

// NewSoundSystem creates a SoundSystem instance and pre-renders all SFX and BGM
// PCM buffers and voice pools once at startup.
func NewSoundSystem(ctx *audio.Context) *SoundSystem {
	sys := &SoundSystem{context: ctx}
	for i := range sys.lastPlayTick {
		sys.lastPlayTick[i] = -1000
	}

	// Pre-render all SFX clips (even if ctx == nil so tests can inspect PCM).
	sys.clips[SoundArrowShoot] = mixLayers(
		SynthParams{WaveType: "noise", Duration: 0.035, NoiseFilter: 0.82, NoiseBlend: 1.0, Volume: 0.14, Attack: 0.002, Decay: 0.015, Sustain: 0.0, Release: 0.018},
		SynthParams{WaveType: "square", Duration: 0.11, StartFreq: 880, EndFreq: 210, DutyCycle: 0.25, Volume: 0.18, Attack: 0.003, Decay: 0.04, Sustain: 0.15, Release: 0.067},
	)
	sys.cooldownTicks[SoundArrowShoot] = 4

	sys.clips[SoundCannonShoot] = mixLayers(
		SynthParams{WaveType: "sine", Duration: 0.22, StartFreq: 165, EndFreq: 42, Volume: 0.36, Attack: 0.004, Decay: 0.08, Sustain: 0.2, Release: 0.136},
		SynthParams{WaveType: "noise", Duration: 0.18, NoiseFilter: 0.24, NoiseBlend: 1.0, Volume: 0.24, Attack: 0.003, Decay: 0.07, Sustain: 0.15, Release: 0.107},
	)
	sys.cooldownTicks[SoundCannonShoot] = 6

	sys.clips[SoundIceShoot] = mixLayers(
		SynthParams{WaveType: "sine", Duration: 0.16, StartFreq: 1600, EndFreq: 2400, VibratoFreq: 24, VibratoDepth: 110, Volume: 0.18, Attack: 0.006, Decay: 0.05, Sustain: 0.3, Release: 0.104},
		SynthParams{WaveType: "triangle", Duration: 0.12, StartFreq: 1200, EndFreq: 1800, Volume: 0.12, Attack: 0.004, Decay: 0.04, Sustain: 0.2, Release: 0.076},
	)
	sys.cooldownTicks[SoundIceShoot] = 5

	sys.clips[SoundMageShoot] = mixLayers(
		SynthParams{WaveType: "triangle", Duration: 0.18, StartFreq: 520, EndFreq: 1040, VibratoFreq: 18, VibratoDepth: 80, Volume: 0.20, Attack: 0.008, Decay: 0.05, Sustain: 0.35, Release: 0.122},
		SynthParams{WaveType: "sine", Duration: 0.18, StartFreq: 780, EndFreq: 1560, Volume: 0.12, Attack: 0.01, Decay: 0.06, Sustain: 0.25, Release: 0.11},
	)
	sys.cooldownTicks[SoundMageShoot] = 5

	sys.clips[SoundHeal] = generateSequence([]SynthParams{
		{WaveType: "sine", Duration: 0.07, StartFreq: 659.25, EndFreq: 659.25, Volume: 0.16, Attack: 0.006, Decay: 0.02, Sustain: 0.6, Release: 0.044},
		{WaveType: "sine", Duration: 0.14, StartFreq: 880.00, EndFreq: 1046.50, Volume: 0.16, Attack: 0.008, Decay: 0.04, Sustain: 0.5, Release: 0.092},
	})
	sys.cooldownTicks[SoundHeal] = 8

	sys.clips[SoundExplosion] = mixLayers(
		SynthParams{WaveType: "noise", Duration: 0.05, NoiseFilter: 0.88, NoiseBlend: 1.0, Volume: 0.26, Attack: 0.002, Decay: 0.02, Sustain: 0.0, Release: 0.028},
		SynthParams{WaveType: "sine", Duration: 0.42, StartFreq: 130, EndFreq: 28, Volume: 0.34, Attack: 0.005, Decay: 0.15, Sustain: 0.2, Release: 0.265},
		SynthParams{WaveType: "noise", Duration: 0.48, NoiseFilter: 0.14, NoiseBlend: 1.0, Volume: 0.28, Attack: 0.01, Decay: 0.18, Sustain: 0.15, Release: 0.29},
	)
	sys.cooldownTicks[SoundExplosion] = 6

	sys.clips[SoundIceFreeze] = mixLayers(
		SynthParams{WaveType: "sine", Duration: 0.28, StartFreq: 1300, EndFreq: 2300, VibratoFreq: 20, VibratoDepth: 140, Volume: 0.20, Attack: 0.01, Decay: 0.08, Sustain: 0.35, Release: 0.19},
		SynthParams{WaveType: "noise", Duration: 0.18, NoiseFilter: 0.72, NoiseBlend: 1.0, Volume: 0.10, Attack: 0.005, Decay: 0.06, Sustain: 0.1, Release: 0.115},
	)
	sys.cooldownTicks[SoundIceFreeze] = 6

	sys.clips[SoundGoldMineClick] = generateSequence([]SynthParams{
		{WaveType: "triangle", Duration: 0.06, StartFreq: 987.77, EndFreq: 987.77, Volume: 0.20, Attack: 0.004, Decay: 0.02, Sustain: 0.5, Release: 0.036},
		{WaveType: "triangle", Duration: 0.18, StartFreq: 1318.51, EndFreq: 1318.51, Volume: 0.22, Attack: 0.004, Decay: 0.05, Sustain: 0.4, Release: 0.126},
	})
	sys.cooldownTicks[SoundGoldMineClick] = 6

	sys.clips[SoundBuildPlace] = mixLayers(
		SynthParams{WaveType: "triangle", Duration: 0.12, StartFreq: 190, EndFreq: 85, Volume: 0.30, Attack: 0.003, Decay: 0.04, Sustain: 0.2, Release: 0.077},
		SynthParams{WaveType: "square", Duration: 0.07, StartFreq: 523.25, EndFreq: 659.25, DutyCycle: 0.25, Volume: 0.14, Attack: 0.003, Decay: 0.02, Sustain: 0.3, Release: 0.047},
	)
	sys.cooldownTicks[SoundBuildPlace] = 4

	sys.clips[SoundSelectSlot] = generateSound(SynthParams{
		WaveType: "triangle", Duration: 0.055, StartFreq: 660, EndFreq: 880,
		Volume: 0.18, Attack: 0.003, Decay: 0.02, Sustain: 0.3, Release: 0.032,
	})
	sys.cooldownTicks[SoundSelectSlot] = 3

	sys.clips[SoundInvalidPlace] = generateSequence([]SynthParams{
		{WaveType: "square", Duration: 0.06, StartFreq: 180, EndFreq: 150, DutyCycle: 0.5, Volume: 0.18, Attack: 0.004, Decay: 0.02, Sustain: 0.4, Release: 0.036},
		{WaveType: "square", Duration: 0.09, StartFreq: 140, EndFreq: 110, DutyCycle: 0.5, Volume: 0.18, Attack: 0.004, Decay: 0.03, Sustain: 0.3, Release: 0.056},
	})
	sys.cooldownTicks[SoundInvalidPlace] = 10

	sys.clips[SoundWaveStart] = generateSequence([]SynthParams{
		{WaveType: "sawtooth", Duration: 0.09, StartFreq: 261.63, EndFreq: 261.63, Volume: 0.18, Attack: 0.008, Decay: 0.02, Sustain: 0.7, Release: 0.062},
		{WaveType: "sawtooth", Duration: 0.09, StartFreq: 392.00, EndFreq: 392.00, Volume: 0.20, Attack: 0.008, Decay: 0.02, Sustain: 0.7, Release: 0.062},
		{WaveType: "sawtooth", Duration: 0.28, StartFreq: 523.25, EndFreq: 523.25, Volume: 0.22, Attack: 0.01, Decay: 0.06, Sustain: 0.6, Release: 0.21},
	})
	sys.cooldownTicks[SoundWaveStart] = 20

	sys.clips[SoundUnitHurt] = mixLayers(
		SynthParams{WaveType: "sawtooth", Duration: 0.10, StartFreq: 300, EndFreq: 95, Volume: 0.18, Attack: 0.003, Decay: 0.03, Sustain: 0.2, Release: 0.067},
		SynthParams{WaveType: "noise", Duration: 0.05, NoiseFilter: 0.55, NoiseBlend: 1.0, Volume: 0.12, Attack: 0.002, Decay: 0.02, Sustain: 0.0, Release: 0.028},
	)
	sys.cooldownTicks[SoundUnitHurt] = 4

	sys.clips[SoundEnemyDeath] = mixLayers(
		SynthParams{WaveType: "sawtooth", Duration: 0.20, StartFreq: 240, EndFreq: 55, Volume: 0.20, Attack: 0.004, Decay: 0.06, Sustain: 0.25, Release: 0.136},
		SynthParams{WaveType: "noise", Duration: 0.16, NoiseFilter: 0.30, NoiseBlend: 1.0, Volume: 0.16, Attack: 0.004, Decay: 0.05, Sustain: 0.2, Release: 0.106},
	)
	sys.cooldownTicks[SoundEnemyDeath] = 5

	sys.clips[SoundBaseHurt] = mixLayers(
		SynthParams{WaveType: "square", Duration: 0.32, StartFreq: 145, EndFreq: 52, DutyCycle: 0.5, Volume: 0.30, Attack: 0.006, Decay: 0.10, Sustain: 0.35, Release: 0.214},
		SynthParams{WaveType: "noise", Duration: 0.25, NoiseFilter: 0.35, NoiseBlend: 1.0, Volume: 0.18, Attack: 0.005, Decay: 0.08, Sustain: 0.2, Release: 0.165},
	)
	sys.cooldownTicks[SoundBaseHurt] = 10

	sys.clips[SoundWin] = generateSequence([]SynthParams{
		{WaveType: "triangle", Duration: 0.09, StartFreq: 523.25, EndFreq: 523.25, Volume: 0.26, Attack: 0.008, Decay: 0.02, Sustain: 0.7, Release: 0.062},
		{WaveType: "triangle", Duration: 0.09, StartFreq: 659.25, EndFreq: 659.25, Volume: 0.26, Attack: 0.008, Decay: 0.02, Sustain: 0.7, Release: 0.062},
		{WaveType: "triangle", Duration: 0.09, StartFreq: 783.99, EndFreq: 783.99, Volume: 0.26, Attack: 0.008, Decay: 0.02, Sustain: 0.7, Release: 0.062},
		{WaveType: "triangle", Duration: 0.42, StartFreq: 1046.50, EndFreq: 1046.50, Volume: 0.28, Attack: 0.015, Decay: 0.10, Sustain: 0.6, Release: 0.305},
	})
	sys.cooldownTicks[SoundWin] = 30

	sys.clips[SoundGameOver] = generateSequence([]SynthParams{
		{WaveType: "square", Duration: 0.15, StartFreq: 392.00, EndFreq: 392.00, DutyCycle: 0.25, Volume: 0.22, Attack: 0.008, Decay: 0.03, Sustain: 0.5, Release: 0.112},
		{WaveType: "square", Duration: 0.15, StartFreq: 349.23, EndFreq: 349.23, DutyCycle: 0.25, Volume: 0.22, Attack: 0.008, Decay: 0.03, Sustain: 0.5, Release: 0.112},
		{WaveType: "square", Duration: 0.20, StartFreq: 311.13, EndFreq: 311.13, DutyCycle: 0.25, Volume: 0.22, Attack: 0.008, Decay: 0.04, Sustain: 0.5, Release: 0.152},
		{WaveType: "square", Duration: 0.60, StartFreq: 261.63, EndFreq: 130.81, DutyCycle: 0.25, Volume: 0.24, Attack: 0.015, Decay: 0.10, Sustain: 0.4, Release: 0.485},
	})
	sys.cooldownTicks[SoundGameOver] = 30

	sys.bgmPCM = generateBattleBGM()

	if ctx == nil {
		return sys
	}

	// Pre-allocate voice players so Play() performs zero heap allocations.
	for id := SoundID(0); id < soundCount; id++ {
		pcm := alignPCM(sys.clips[id])
		sys.clips[id] = pcm
		if len(pcm) == 0 {
			continue
		}
		voices := maxVoicesPerCue
		if id == SoundWin || id == SoundGameOver || id == SoundWaveStart {
			voices = 1
		}
		sys.voiceCount[id] = voices
		for v := 0; v < voices; v++ {
			sys.voices[id][v] = ctx.NewPlayerFromBytes(pcm)
		}
	}

	if len(sys.bgmPCM) > 0 {
		alignedBGM := alignPCM(sys.bgmPCM)
		sys.bgmPCM = alignedBGM
		loop := audio.NewInfiniteLoop(bytes.NewReader(alignedBGM), int64(len(alignedBGM)))
		if p, err := ctx.NewPlayer(loop); err == nil {
			p.SetVolume(bgmVolume)
			sys.bgmPlayer = p
		}
	}

	return sys
}

// Step advances the audio system's deterministic 60 Hz tick counter for cooldowns.
func (s *SoundSystem) Step() {
	if s == nil {
		return
	}
	s.tick++
}

// StartBGM starts looping background music if it is not already playing and not muted.
func (s *SoundSystem) StartBGM() {
	if s == nil || s.bgmPlayer == nil || s.muted {
		return
	}
	if !s.bgmPlayer.IsPlaying() {
		s.bgmPlayer.Play()
	}
}

// PauseBGM pauses background music without changing the mute flag (e.g. during FMV).
func (s *SoundSystem) PauseBGM() {
	if s == nil || s.bgmPlayer == nil {
		return
	}
	if s.bgmPlayer.IsPlaying() {
		s.bgmPlayer.Pause()
	}
}

// SetMuted sets the audio mute state explicitly.
func (s *SoundSystem) SetMuted(muted bool) {
	if s == nil {
		return
	}
	s.muted = muted
	if s.bgmPlayer != nil && s.muted {
		s.bgmPlayer.Pause()
	}
}

// ToggleMute toggles audio mute state for both BGM and SFX.
func (s *SoundSystem) ToggleMute() {
	if s == nil {
		return
	}
	s.muted = !s.muted
	if s.bgmPlayer != nil {
		if s.muted {
			s.bgmPlayer.Pause()
		} else {
			s.bgmPlayer.Play()
		}
	}
}

// IsMuted reports whether audio output is muted.
func (s *SoundSystem) IsMuted() bool {
	if s == nil {
		return false
	}
	return s.muted
}

func (s *SoundSystem) activeVoiceCount() int {
	active := 0
	for id := SoundID(0); id < soundCount; id++ {
		for v := 0; v < s.voiceCount[id]; v++ {
			if p := s.voices[id][v]; p != nil && p.IsPlaying() {
				active++
			}
		}
	}
	return active
}

// Play triggers a pre-rendered sound effect from its pre-allocated voice pool
// with per-cue cooldown and global voice capping (zero allocations).
func (s *SoundSystem) Play(id SoundID) {
	if s == nil || s.context == nil || s.muted || id < 0 || id >= soundCount {
		return
	}
	n := s.voiceCount[id]
	if n == 0 {
		return
	}
	if s.tick-s.lastPlayTick[id] < s.cooldownTicks[id] {
		return
	}
	if s.activeVoiceCount() >= maxConcurrentVoices {
		return
	}

	// Prefer an idle voice; fall back to round-robin voice stealing within this cue.
	idx := s.nextVoice[id]
	for i := 0; i < n; i++ {
		cand := (idx + i) % n
		if p := s.voices[id][cand]; p != nil && !p.IsPlaying() {
			idx = cand
			break
		}
	}
	s.nextVoice[id] = (idx + 1) % n
	s.lastPlayTick[id] = s.tick

	player := s.voices[id][idx]
	if player == nil {
		return
	}
	_ = player.Rewind()
	player.Play()
}

// mixLayers synthesizes and sums multiple SynthParams layers with soft limiting
// into a single 4-byte-aligned 44.1 kHz 16-bit stereo PCM buffer.
func mixLayers(layers ...SynthParams) []byte {
	maxSamples := 0
	for _, l := range layers {
		n := int(l.Duration * audioSampleRate)
		if n > maxSamples {
			maxSamples = n
		}
	}
	if maxSamples <= 0 {
		return nil
	}
	mixL := make([]float64, maxSamples)
	mixR := make([]float64, maxSamples)

	for i, l := range layers {
		renderLayerInto(mixL, mixR, l, int64(i+1))
	}

	return floatToStereoPCM(mixL, mixR, 0.88)
}

// generateSound creates a deterministic raw stereo, 16-bit, 44100Hz PCM byte buffer.
func generateSound(params SynthParams) []byte {
	numSamples := int(params.Duration * audioSampleRate)
	if numSamples <= 0 {
		return nil
	}
	mixL := make([]float64, numSamples)
	mixR := make([]float64, numSamples)
	renderLayerInto(mixL, mixR, params, 1)
	return floatToStereoPCM(mixL, mixR, 0.90)
}

func renderLayerInto(mixL, mixR []float64, params SynthParams, seed int64) {
	numSamples := int(params.Duration * audioSampleRate)
	if numSamples <= 0 {
		return
	}
	if numSamples > len(mixL) {
		numSamples = len(mixL)
	}

	rng := rand.New(rand.NewSource(seed))
	var phase float64
	var filterVal float64

	blend := math.Max(0, math.Min(1, params.NoiseBlend))
	filterCoeff := params.NoiseFilter
	if filterCoeff <= 0 {
		filterCoeff = 1.0
	}

	pan := math.Max(-1.0, math.Min(1.0, params.Pan))
	angle := (pan + 1.0) * math.Pi * 0.25
	gainL := math.Cos(angle) * math.Sqrt2 * 0.70710678
	gainR := math.Sin(angle) * math.Sqrt2 * 0.70710678

	fadeSamples := audioSampleRate * 2 / 1000
	if fadeSamples*2 > numSamples {
		fadeSamples = numSamples / 4
	}

	for i := 0; i < numSamples; i++ {
		t := float64(i) / audioSampleRate
		progress := t / params.Duration

		var oscAmp float64
		if blend < 1.0 && params.WaveType != "noise" {
			var currentFreq float64
			if params.StartFreq == params.EndFreq {
				currentFreq = params.StartFreq
			} else if params.StartFreq > 0 && params.EndFreq > 0 {
				currentFreq = params.StartFreq * math.Pow(params.EndFreq/params.StartFreq, progress)
			} else {
				currentFreq = params.StartFreq + progress*(params.EndFreq-params.StartFreq)
			}

			if params.VibratoFreq > 0 && params.VibratoDepth > 0 {
				currentFreq += math.Sin(2.0*math.Pi*params.VibratoFreq*t) * params.VibratoDepth
			}

			phase += currentFreq / audioSampleRate
			phase -= math.Floor(phase)

			switch params.WaveType {
			case "sine":
				oscAmp = math.Sin(2.0 * math.Pi * phase)
			case "square":
				duty := params.DutyCycle
				if duty <= 0 || duty >= 1.0 {
					duty = 0.5
				}
				if phase < duty {
					oscAmp = 1.0
				} else {
					oscAmp = -1.0
				}
			case "triangle":
				if phase < 0.5 {
					oscAmp = 4.0*phase - 1.0
				} else {
					oscAmp = 3.0 - 4.0*phase
				}
			case "sawtooth":
				oscAmp = 2.0*phase - 1.0
			default:
				oscAmp = math.Sin(2.0 * math.Pi * phase)
			}
		}

		var noiseAmp float64
		if blend > 0 {
			rawNoise := rng.Float64()*2.0 - 1.0
			filterVal += filterCoeff * (rawNoise - filterVal)
			noiseAmp = filterVal
		}

		amp := (1.0-blend)*oscAmp + blend*noiseAmp
		env := getEnvelope(t, params.Duration, params.Attack, params.Decay, params.Sustain, params.Release)
		boundary := 1.0
		if fadeSamples > 0 {
			if i < fadeSamples {
				boundary = float64(i) / float64(fadeSamples)
			} else if i >= numSamples-fadeSamples {
				boundary = float64(numSamples-1-i) / float64(fadeSamples)
			}
		}
		sample := amp * env * boundary * params.Volume
		mixL[i] += sample * gainL
		mixR[i] += sample * gainR
	}
}

// floatToStereoPCM soft-limits and encodes float64 stereo channels into a
// 4-byte aligned 16-bit signed little-endian PCM byte buffer.
func floatToStereoPCM(mixL, mixR []float64, ceiling float64) []byte {
	n := len(mixL)
	if len(mixR) < n {
		n = len(mixR)
	}
	if n <= 0 {
		return nil
	}

	peak := 0.0
	for i := 0; i < n; i++ {
		if a := math.Abs(mixL[i]); a > peak {
			peak = a
		}
		if a := math.Abs(mixR[i]); a > peak {
			peak = a
		}
	}
	scale := 1.0
	if peak > ceiling && peak > 0 {
		scale = ceiling / peak
	}

	buf := make([]byte, n*audioFrameBytes)
	for i := 0; i < n; i++ {
		l := math.Max(-1.0, math.Min(1.0, mixL[i]*scale))
		r := math.Max(-1.0, math.Min(1.0, mixR[i]*scale))
		lv := uint16(int16(l * 32760))
		rv := uint16(int16(r * 32760))
		idx := i * audioFrameBytes
		buf[idx] = byte(lv)
		buf[idx+1] = byte(lv >> 8)
		buf[idx+2] = byte(rv)
		buf[idx+3] = byte(rv >> 8)
	}
	return alignPCM(buf)
}

// generateSequence chains multiple sound configurations into a continuous buffer.
func generateSequence(notes []SynthParams) []byte {
	var totalBuf []byte
	for _, note := range notes {
		totalBuf = append(totalBuf, generateSound(note)...)
	}
	return alignPCM(totalBuf)
}

// getEnvelope computes the ADSR multiplier for the given time.
func getEnvelope(t, duration, attack, decay, sustain, release float64) float64 {
	if t < 0 || t > duration {
		return 0.0
	}
	if attack+decay+release > duration {
		rampUp := duration * 0.1
		if t < rampUp {
			return t / rampUp
		}
		return 1.0 - (t-rampUp)/(duration-rampUp)
	}

	if t < attack {
		if attack > 0 {
			return t / attack
		}
		return 1.0
	}
	if t < attack+decay {
		if decay > 0 {
			progress := (t - attack) / decay
			return 1.0 - (1.0-sustain)*progress
		}
		return sustain
	}
	if t < duration-release {
		return sustain
	}
	timeInRelease := t - (duration - release)
	if release > 0 {
		progress := timeInRelease / release
		if progress > 1.0 {
			progress = 1.0
		}
		return sustain * (1.0 - progress)
	}
	return 0.0
}

// midiToFreq converts a MIDI note number to frequency in Hz.
func midiToFreq(note int) float64 {
	return 440.0 * math.Pow(2.0, float64(note-69)/12.0)
}

// generateBattleBGM synthesizes a seamless, 4-byte aligned, 16-bar 16-bit
// tactical arcade soundtrack at 136 BPM in A minor / Dorian (44.1 kHz stereo).
// Bass sits in A1..G2 (< 260 Hz) so mid/high headroom stays open for SFX.
func generateBattleBGM() []byte {
	const (
		bpm          = 136.0
		stepsPerBar  = 8 // eighth-note grid
		totalBars    = 16
		totalSteps   = totalBars * stepsPerBar
		stepDuration = 60.0 / bpm / 2.0
	)
	samplesPerStep := int(math.Round(stepDuration * audioSampleRate))
	totalSamples := totalSteps * samplesPerStep

	mixL := make([]float64, totalSamples)
	mixR := make([]float64, totalSamples)

	// 8-bar chord progression repeated twice (Am - F - C - G | Am - F - Dm - E7).
	bassRoots := [16]int{
		33, 29, 36, 31, // A1, F1, C2, G1
		33, 29, 38, 40, // A1, F1, D2, E2
		33, 29, 36, 31,
		33, 29, 38, 40,
	}
	arpChords := [16][3]int{
		{57, 60, 64}, {53, 57, 60}, {60, 64, 67}, {55, 59, 62},
		{57, 60, 64}, {53, 57, 60}, {50, 53, 57}, {52, 56, 59},
		{57, 60, 64}, {53, 57, 60}, {60, 64, 67}, {55, 59, 62},
		{57, 60, 64}, {53, 57, 60}, {50, 53, 57}, {52, 56, 59},
	}

	// Melodic motif (MIDI notes, 0 = rest) over 16 bars, 8 steps per bar.
	melodyA := [32]int{
		69, 0, 72, 71, 69, 0, 64, 0,
		65, 0, 69, 67, 65, 0, 60, 0,
		67, 0, 72, 74, 76, 0, 72, 0,
		71, 0, 67, 0, 64, 67, 71, 0,
	}
	melodyB := [32]int{
		76, 0, 74, 72, 71, 0, 69, 0,
		69, 72, 74, 0, 72, 0, 69, 0,
		74, 0, 72, 69, 65, 0, 69, 0,
		71, 0, 76, 0, 74, 71, 68, 0,
	}

	addNote := func(startSample int, p SynthParams, seed int64) {
		if startSample < 0 || startSample >= totalSamples {
			return
		}
		renderLayerInto(mixL[startSample:], mixR[startSample:], p, seed)
	}

	for bar := 0; bar < totalBars; bar++ {
		root := bassRoots[bar]
		chord := arpChords[bar]

		for step := 0; step < stepsPerBar; step++ {
			globalStep := bar*stepsPerBar + step
			offset := globalStep * samplesPerStep

			// 1. Sub-bass (anchored in A1..E2, warm triangle + octave pulse)
			bassNote := root
			if step == 3 || step == 7 {
				bassNote = root + 12
			}
			if step%2 == 0 || step == 3 || step == 7 {
				addNote(offset, SynthParams{
					WaveType:  "triangle",
					Duration:  stepDuration * 0.92,
					StartFreq: midiToFreq(bassNote),
					EndFreq:   midiToFreq(bassNote),
					Volume:    0.34,
					Pan:       0.0,
					Attack:    0.006,
					Decay:     0.05,
					Sustain:   0.65,
					Release:   0.06,
				}, int64(globalStep+10))
			}

			// 2. Arpeggio pulse (panned slightly left/right for stereo width)
			arpNote := chord[step%3]
			if step >= 4 {
				arpNote = chord[(step+1)%3] + 12
			}
			pan := -0.25
			if step%2 == 1 {
				pan = 0.25
			}
			addNote(offset, SynthParams{
				WaveType:  "square",
				Duration:  stepDuration * 0.72,
				StartFreq: midiToFreq(arpNote),
				EndFreq:   midiToFreq(arpNote),
				DutyCycle: 0.25,
				Volume:    0.09,
				Pan:       pan,
				Attack:    0.005,
				Decay:     0.04,
				Sustain:   0.35,
				Release:   0.05,
			}, int64(globalStep+200))

			// 3. Lead melody (bars 4..15 for progressive arrangement)
			if bar >= 4 {
				var mNote int
				localIdx := (bar%4)*stepsPerBar + step
				if (bar/4)%2 == 1 {
					mNote = melodyA[localIdx]
				} else {
					mNote = melodyB[localIdx]
				}
				if mNote > 0 {
					addNote(offset, SynthParams{
						WaveType:     "square",
						Duration:     stepDuration * 1.45,
						StartFreq:    midiToFreq(mNote),
						EndFreq:      midiToFreq(mNote),
						DutyCycle:    0.5,
						VibratoFreq:  5.5,
						VibratoDepth: 2.5,
						Volume:       0.14,
						Pan:          -0.12,
						Attack:       0.01,
						Decay:        0.06,
						Sustain:      0.55,
						Release:      0.08,
					}, int64(globalStep+500))
				}
			}

			// 4. Percussion: kick on 0 & 4, snare on 2 & 6, light hi-hat on odd steps
			if step == 0 || step == 4 {
				addNote(offset, SynthParams{
					WaveType:  "sine",
					Duration:  0.11,
					StartFreq: 135,
					EndFreq:   38,
					Volume:    0.30,
					Pan:       0.0,
					Attack:    0.002,
					Decay:     0.04,
					Sustain:   0.1,
					Release:   0.068,
				}, int64(globalStep+900))
			}
			if step == 2 || step == 6 {
				addNote(offset, SynthParams{
					WaveType:    "noise",
					Duration:    0.09,
					NoiseFilter: 0.45,
					NoiseBlend:  1.0,
					Volume:      0.13,
					Pan:         0.08,
					Attack:      0.002,
					Decay:       0.035,
					Sustain:     0.05,
					Release:     0.053,
				}, int64(globalStep+1200))
			} else if step%2 == 1 {
				addNote(offset, SynthParams{
					WaveType:    "noise",
					Duration:    0.035,
					NoiseFilter: 0.85,
					NoiseBlend:  1.0,
					Volume:      0.055,
					Pan:         -0.15,
					Attack:      0.001,
					Decay:       0.015,
					Sustain:     0.0,
					Release:     0.019,
				}, int64(globalStep+1500))
			}
		}
	}

	return floatToStereoPCM(mixL, mixR, 0.82)
}
