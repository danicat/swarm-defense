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
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"

	"swarm-defense/internal/assets"
	"swarm-defense/internal/sim"
)

// IntroPlayer streams the embedded Gemini Omni anime opening FMV at 60 TPS
// using a single reusable GPU image and synced MP3 audio player.
type IntroPlayer struct {
	stream       *assets.VideoStream
	rgba         *image.RGBA
	frameImg     *ebiten.Image
	lastFrameIdx int

	audioCtx    *audio.Context
	audioPlayer *audio.Player
	audioActive bool
}

// NewIntroPlayer prepares the embedded opening FMV stream and reusable frame buffer.
func NewIntroPlayer(audioCtx *audio.Context) (*IntroPlayer, error) {
	stream, err := assets.ParseVideoStream(assets.IntroVideoFrames)
	if err != nil {
		return nil, err
	}
	return &IntroPlayer{
		stream:       stream,
		rgba:         image.NewRGBA(image.Rect(0, 0, stream.Width, stream.Height)),
		frameImg:     ebiten.NewImage(stream.Width, stream.Height),
		lastFrameIdx: -1,
		audioCtx:     audioCtx,
	}, nil
}

// Sync updates the decoded video frame and audio playback to match the current
// simulation state and tick counter.
func (p *IntroPlayer) Sync(state sim.GameState, stateTicks int, muted bool) {
	if p == nil || p.stream == nil {
		return
	}

	inVideo := state == sim.StateIntro && stateTicks >= sim.IntroCreditsTicks
	if !inVideo {
		p.StopAudio()
		p.lastFrameIdx = -1
		return
	}

	videoTicks := stateTicks - sim.IntroCreditsTicks
	if videoTicks < 0 {
		videoTicks = 0
	}
	frameIdx := (videoTicks * p.stream.FPS) / sim.TickRate
	if frameIdx >= len(p.stream.Frames) {
		frameIdx = len(p.stream.Frames) - 1
	}
	if frameIdx != p.lastFrameIdx {
		if err := p.stream.DecodeFrameInto(frameIdx, p.rgba); err == nil {
			p.frameImg.WritePixels(p.rgba.Pix)
			p.lastFrameIdx = frameIdx
		}
	}

	p.syncAudio(muted)
}

func (p *IntroPlayer) syncAudio(muted bool) {
	if p.audioCtx == nil || len(assets.IntroVideoAudio) == 0 {
		return
	}
	if p.audioPlayer == nil {
		dec, err := mp3.DecodeWithoutResampling(bytes.NewReader(assets.IntroVideoAudio))
		if err != nil {
			return
		}
		pl, err := p.audioCtx.NewPlayer(dec)
		if err != nil {
			return
		}
		p.audioPlayer = pl
	}
	if muted {
		p.audioPlayer.SetVolume(0)
	} else {
		p.audioPlayer.SetVolume(0.75)
	}
	if !p.audioActive {
		_ = p.audioPlayer.Rewind()
		p.audioPlayer.Play()
		p.audioActive = true
	}
}

// StopAudio pauses and rewinds the opening video soundtrack.
func (p *IntroPlayer) StopAudio() {
	if p == nil || !p.audioActive {
		return
	}
	if p.audioPlayer != nil {
		p.audioPlayer.Pause()
		_ = p.audioPlayer.Rewind()
	}
	p.audioActive = false
}

// CurrentFrame returns the reusable GPU image containing the active video frame.
func (p *IntroPlayer) CurrentFrame() *ebiten.Image {
	if p == nil || p.lastFrameIdx < 0 {
		return nil
	}
	return p.frameImg
}
