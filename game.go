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
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"swarm-defense/internal/sim"
)

const (
	hudCatalogX   = 156
	hudCatalogY   = 396
	hudSlotSize   = 36
	hudSlotStride = hudSlotSize + 8
)

var slotKeys = [8]ebiten.Key{
	ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4,
	ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8,
}

// Game is the thin Ebitengine shell around the pure sim.Sim simulation.
type Game struct {
	sim     *sim.Sim
	sounds  *SoundSystem
	sprites *SpriteSystem
	store   ScoreStore
	drawOp  ebiten.DrawImageOptions
}

// NewGame initializes the simulation, pre-renders audio buffers, and pre-slices
// all embedded sprite sheets once at startup.
func NewGame() (*Game, error) {
	sprites, err := NewSpriteSystem()
	if err != nil {
		return nil, fmt.Errorf("init sprites: %w", err)
	}
	store := NewDefaultScoreStore()
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(audioSampleRate)
	}
	return &Game{
		sim:     sim.New(time.Now().UnixNano(), store.Load()),
		sounds:  NewSoundSystem(ctx),
		sprites: sprites,
		store:   store,
	}, nil
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) ||
		(ebiten.IsKeyPressed(ebiten.KeyAlt) && inpututil.IsKeyJustPressed(ebiten.KeyEnter)) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.sounds.ToggleMute()
	}

	g.sounds.Step()

	in := g.pollInput()
	if in.Confirm || in.ClickPlayfield || in.ClickHUD || in.StartWave || in.SelectSlot >= 0 {
		g.sounds.StartBGM()
	}

	events := g.sim.Step(in)
	g.dispatchEvents(events)

	// Run an extra simulation tick when 2x speed is active during gameplay.
	if g.sim.GameSpeed == 2 && (g.sim.State == sim.StateBuild || g.sim.State == sim.StateAttack) {
		extraEvents := g.sim.Step(sim.EmptyInput())
		g.dispatchEvents(extraEvents)
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	DrawUI(screen, g.sim, g.sprites, g.sounds, &g.drawOp)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return sim.ScreenWidth, sim.ScreenHeight
}

func (g *Game) pollInput() sim.Input {
	mx, my := ebiten.CursorPosition()
	in := sim.Input{
		CursorGridX: mx / sim.TileSize,
		CursorGridY: my / sim.TileSize,
		SelectSlot:  -1,
		Confirm:     inpututil.IsKeyJustPressed(ebiten.KeyEnter),
		StartWave:   inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Cancel:      inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		ToggleSpeed: inpututil.IsKeyJustPressed(ebiten.KeyF) || inpututil.IsKeyJustPressed(ebiten.KeyTab),
	}

	for i, k := range slotKeys {
		if inpututil.IsKeyJustPressed(k) {
			in.SelectSlot = i
			break
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if g.sim.State == sim.StateIntro || g.sim.State == sim.StateTitle || g.sim.State == sim.StateWin || g.sim.State == sim.StateOver {
			in.Confirm = true
		} else if my >= sim.PlayfieldHeight {
			if slot := hitTestCatalog(mx, my); slot >= 0 {
				in.SelectSlot = slot
				in.ClickHUD = true
			}
		} else {
			in.ClickPlayfield = true
		}
	}

	return in
}

func hitTestCatalog(mx, my int) int {
	if my < hudCatalogY || my > hudCatalogY+hudSlotSize+16 {
		return -1
	}
	for i := 0; i < len(sim.Catalog); i++ {
		x1 := hudCatalogX + i*hudSlotStride
		if mx >= x1 && mx <= x1+hudSlotSize {
			return i
		}
	}
	return -1
}

func (g *Game) dispatchEvents(events []sim.EventKind) {
	for _, ev := range events {
		switch ev {
		case sim.EventArrowShoot:
			g.sounds.Play(SoundArrowShoot)
		case sim.EventCannonShoot:
			g.sounds.Play(SoundCannonShoot)
		case sim.EventIceShoot:
			g.sounds.Play(SoundIceShoot)
		case sim.EventMageShoot:
			g.sounds.Play(SoundMageShoot)
		case sim.EventHeal:
			g.sounds.Play(SoundHeal)
		case sim.EventExplosion:
			g.sounds.Play(SoundExplosion)
		case sim.EventIceFreeze:
			g.sounds.Play(SoundIceFreeze)
		case sim.EventGoldMineClick:
			g.sounds.Play(SoundGoldMineClick)
		case sim.EventBuildPlace:
			g.sounds.Play(SoundBuildPlace)
		case sim.EventSelectSlot:
			g.sounds.Play(SoundSelectSlot)
		case sim.EventInvalidPlace:
			g.sounds.Play(SoundInvalidPlace)
		case sim.EventWaveStart:
			g.sounds.Play(SoundWaveStart)
		case sim.EventUnitHurt:
			g.sounds.Play(SoundUnitHurt)
		case sim.EventEnemyDeath:
			g.sounds.Play(SoundEnemyDeath)
		case sim.EventBaseHurt:
			g.sounds.Play(SoundBaseHurt)
		case sim.EventWin:
			g.sounds.Play(SoundWin)
		case sim.EventGameOver:
			g.sounds.Play(SoundGameOver)
		case sim.EventNewHighScore:
			if g.store != nil {
				g.store.Save(g.sim.HighScore)
			}
		}
	}
}
