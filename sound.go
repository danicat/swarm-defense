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
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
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
	soundCount
)

// SoundSystem handles retro-synthesized audio effects using pure mathematics
// (sine, square, triangle, sawtooth, and noise waves with ADSR envelopes).
type SoundSystem struct {
	context *audio.Context
	clips   [soundCount][]byte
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
	Attack       float64 // attack duration in seconds
	Decay        float64 // decay duration in seconds
	Sustain      float64 // sustain amplitude level (0.0 to 1.0)
	Release      float64 // release duration in seconds
}

// NewSoundSystem creates a SoundSystem instance and pre-renders all audio assets in memory.
func NewSoundSystem(ctx *audio.Context) *SoundSystem {
	sys := &SoundSystem{context: ctx}
	if ctx == nil {
		return sys
	}

	sys.clips[SoundArrowShoot] = generateSound(SynthParams{
		WaveType:  "square",
		Duration:  0.15,
		StartFreq: 800,
		EndFreq:   150,
		DutyCycle: 0.5,
		Volume:    0.15,
		Attack:    0.01,
		Decay:     0.05,
		Sustain:   0.2,
		Release:   0.09,
	})

	sys.clips[SoundExplosion] = generateSound(SynthParams{
		WaveType:    "noise",
		Duration:    0.8,
		NoiseFilter: 0.12,
		NoiseBlend:  1.0,
		Volume:      0.4,
		Attack:      0.02,
		Decay:       0.3,
		Sustain:     0.2,
		Release:     0.48,
	})

	sys.clips[SoundIceFreeze] = generateSound(SynthParams{
		WaveType:     "sine",
		Duration:     0.4,
		StartFreq:    1200,
		EndFreq:      2200,
		VibratoFreq:  18,
		VibratoDepth: 150,
		Volume:       0.25,
		Attack:       0.05,
		Decay:        0.1,
		Sustain:      0.4,
		Release:      0.25,
	})

	sys.clips[SoundGoldMineClick] = generateSequence([]SynthParams{
		{
			WaveType: "square", Duration: 0.07, StartFreq: 988, EndFreq: 988,
			DutyCycle: 0.5, Volume: 0.15, Attack: 0.01, Decay: 0.02, Sustain: 0.5, Release: 0.04,
		},
		{
			WaveType: "square", Duration: 0.22, StartFreq: 1319, EndFreq: 1319,
			DutyCycle: 0.5, Volume: 0.15, Attack: 0.01, Decay: 0.05, Sustain: 0.4, Release: 0.16,
		},
	})

	sys.clips[SoundUnitHurt] = generateSound(SynthParams{
		WaveType:  "sawtooth",
		Duration:  0.15,
		StartFreq: 320,
		EndFreq:   90,
		Volume:    0.25,
		Attack:    0.01,
		Decay:     0.04,
		Sustain:   0.3,
		Release:   0.1,
	})

	sys.clips[SoundEnemyDeath] = generateSound(SynthParams{
		WaveType:    "sawtooth",
		Duration:    0.3,
		StartFreq:   200,
		EndFreq:     50,
		NoiseBlend:  0.6,
		NoiseFilter: 0.25,
		Volume:      0.3,
		Attack:      0.01,
		Decay:       0.08,
		Sustain:     0.3,
		Release:     0.21,
	})

	sys.clips[SoundBaseHurt] = generateSound(SynthParams{
		WaveType:    "square",
		Duration:    0.4,
		StartFreq:   130,
		EndFreq:     50,
		NoiseBlend:  0.2,
		NoiseFilter: 0.5,
		Volume:      0.4,
		Attack:      0.02,
		Decay:       0.12,
		Sustain:     0.4,
		Release:     0.26,
	})

	sys.clips[SoundWin] = generateSequence([]SynthParams{
		{WaveType: "triangle", Duration: 0.08, StartFreq: 523.25, EndFreq: 523.25, Volume: 0.25, Attack: 0.01, Decay: 0.02, Sustain: 0.7, Release: 0.05},
		{WaveType: "triangle", Duration: 0.08, StartFreq: 659.25, EndFreq: 659.25, Volume: 0.25, Attack: 0.01, Decay: 0.02, Sustain: 0.7, Release: 0.05},
		{WaveType: "triangle", Duration: 0.08, StartFreq: 783.99, EndFreq: 783.99, Volume: 0.25, Attack: 0.01, Decay: 0.02, Sustain: 0.7, Release: 0.05},
		{WaveType: "triangle", Duration: 0.40, StartFreq: 1046.50, EndFreq: 1046.50, Volume: 0.25, Attack: 0.02, Decay: 0.10, Sustain: 0.6, Release: 0.28},
	})

	sys.clips[SoundGameOver] = generateSequence([]SynthParams{
		{WaveType: "square", Duration: 0.15, StartFreq: 392.00, EndFreq: 392.00, Volume: 0.25, Attack: 0.01, Decay: 0.03, Sustain: 0.5, Release: 0.11},
		{WaveType: "square", Duration: 0.15, StartFreq: 349.23, EndFreq: 349.23, Volume: 0.25, Attack: 0.01, Decay: 0.03, Sustain: 0.5, Release: 0.11},
		{WaveType: "square", Duration: 0.20, StartFreq: 311.13, EndFreq: 311.13, Volume: 0.25, Attack: 0.01, Decay: 0.04, Sustain: 0.5, Release: 0.15},
		{WaveType: "square", Duration: 0.65, StartFreq: 261.63, EndFreq: 130.81, Volume: 0.25, Attack: 0.02, Decay: 0.10, Sustain: 0.4, Release: 0.53},
	})

	return sys
}

// Play triggers a pre-rendered sound effect by ID.
func (s *SoundSystem) Play(id SoundID) {
	if s == nil || s.context == nil || id < 0 || id >= soundCount {
		return
	}
	pcm := s.clips[id]
	if len(pcm) == 0 {
		return
	}
	player := s.context.NewPlayerFromBytes(pcm)
	player.Play()
}

// generateSound creates a deterministic raw stereo, 16-bit, 44100Hz PCM byte buffer.
func generateSound(params SynthParams) []byte {
	const sampleRate = 44100
	const numChannels = 2
	const bytesPerSample = 2

	numSamples := int(params.Duration * sampleRate)
	if numSamples <= 0 {
		return nil
	}

	buf := make([]byte, numSamples*numChannels*bytesPerSample)
	rng := rand.New(rand.NewSource(1))

	var phase float64
	var filterVal float64

	blend := math.Max(0, math.Min(1, params.NoiseBlend))
	filterCoeff := params.NoiseFilter
	if filterCoeff <= 0 {
		filterCoeff = 1.0
	}

	for i := 0; i < numSamples; i++ {
		t := float64(i) / sampleRate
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

			phase += currentFreq / sampleRate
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
		finalAmp := math.Max(-1.0, math.Min(1.0, amp*env*params.Volume))

		val := uint16(int16(finalAmp * 32760))
		idx := i * 4
		buf[idx] = byte(val)
		buf[idx+1] = byte(val >> 8)
		buf[idx+2] = byte(val)
		buf[idx+3] = byte(val >> 8)
	}

	return buf
}

// generateSequence chains multiple sound configurations into a continuous buffer.
func generateSequence(notes []SynthParams) []byte {
	var totalBuf []byte
	for _, note := range notes {
		totalBuf = append(totalBuf, generateSound(note)...)
	}
	return totalBuf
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
