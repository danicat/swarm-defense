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
	"encoding/binary"
	"math"
	"testing"
)

func TestEnvelope(t *testing.T) {
	if e := getEnvelope(0.0, 1.0, 0.1, 0.2, 0.5, 0.2); e != 0.0 {
		t.Errorf("Expected 0.0 at t=0, got %f", e)
	}
	if e := getEnvelope(0.05, 1.0, 0.1, 0.2, 0.5, 0.2); e != 0.5 {
		t.Errorf("Expected 0.5 at t=0.05, got %f", e)
	}
	if e := getEnvelope(0.1, 1.0, 0.1, 0.2, 0.5, 0.2); e != 1.0 {
		t.Errorf("Expected 1.0 at t=0.1, got %f", e)
	}

	e := getEnvelope(0.2, 1.0, 0.1, 0.2, 0.5, 0.2)
	expectedDecayVal := 1.0 - (1.0-0.5)*0.5
	if math.Abs(e-expectedDecayVal) > 1e-9 {
		t.Errorf("Expected %f at t=0.2, got %f", expectedDecayVal, e)
	}

	if e := getEnvelope(0.5, 1.0, 0.1, 0.2, 0.5, 0.2); e != 0.5 {
		t.Errorf("Expected 0.5 in sustain, got %f", e)
	}

	e = getEnvelope(0.9, 1.0, 0.1, 0.2, 0.5, 0.2)
	if math.Abs(e-0.25) > 1e-9 {
		t.Errorf("Expected 0.25 at t=0.9, got %f", e)
	}

	if e := getEnvelope(1.1, 1.0, 0.1, 0.2, 0.5, 0.2); e != 0.0 {
		t.Errorf("Expected 0.0 post sound, got %f", e)
	}
}

func TestGenerateSoundDeterministic(t *testing.T) {
	params := SynthParams{
		WaveType:  "sine",
		Duration:  0.05,
		StartFreq: 440,
		EndFreq:   440,
		Volume:    0.5,
		Attack:    0.01,
		Decay:     0.01,
		Sustain:   0.8,
		Release:   0.01,
	}

	pcm := generateSound(params)
	expectedLength := int(0.05 * 44100 * 2 * 2)
	if len(pcm) != expectedLength {
		t.Errorf("Expected PCM buffer length of %d, got %d", expectedLength, len(pcm))
	}

	noiseParams := params
	noiseParams.WaveType = "noise"
	noiseParams.NoiseBlend = 1.0
	noisePcm1 := generateSound(noiseParams)
	noisePcm2 := generateSound(noiseParams)
	if len(noisePcm1) == 0 {
		t.Fatalf("Expected noise PCM buffer to be populated, got empty")
	}
	if !bytes.Equal(noisePcm1, noisePcm2) {
		t.Errorf("Expected deterministic noise PCM synthesis")
	}
}

func TestGenerateSequence(t *testing.T) {
	notes := []SynthParams{
		{WaveType: "square", Duration: 0.02, StartFreq: 200, EndFreq: 200, Volume: 0.1},
		{WaveType: "triangle", Duration: 0.03, StartFreq: 400, EndFreq: 400, Volume: 0.1},
	}

	seqPcm := generateSequence(notes)
	expectedLen := int((0.02 + 0.03) * 44100 * 4)
	if len(seqPcm) != expectedLen {
		t.Errorf("Expected sequence PCM length of %d, got %d", expectedLen, len(seqPcm))
	}
}

func TestAllSFXAndBGMAlignedAndNoClipping(t *testing.T) {
	sys := NewSoundSystem(nil)

	checkPCM := func(label string, pcm []byte) {
		t.Helper()
		if len(pcm) == 0 {
			t.Fatalf("%s PCM buffer is empty", label)
		}
		if len(pcm)%4 != 0 {
			t.Errorf("%s PCM length %d is not 4-byte stereo aligned", label, len(pcm))
		}
		var maxAbs int32
		for i := 0; i+1 < len(pcm); i += 2 {
			sample := int16(binary.LittleEndian.Uint16(pcm[i : i+2]))
			v := int32(sample)
			if v < 0 {
				v = -v
			}
			if v > maxAbs {
				maxAbs = v
			}
		}
		if maxAbs == 0 {
			t.Errorf("%s PCM is completely silent", label)
		}
		if maxAbs >= 32767 {
			t.Errorf("%s PCM clipped (peak=%d)", label, maxAbs)
		}
	}

	for id := SoundID(0); id < soundCount; id++ {
		checkPCM("SFX", sys.clips[id])
	}
	checkPCM("BGM", sys.bgmPCM)
}
