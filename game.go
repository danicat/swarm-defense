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
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"swarm-defense/internal/sim"
)

const (
	hudCatalogX   = 160
	hudCatalogY   = 400
	hudSlotSize   = 32
	hudSlotStride = hudSlotSize + 12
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
}

func NewGame() *Game {
	store := NewDefaultScoreStore()
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(44100)
	}
	return &Game{
		sim:     sim.New(time.Now().UnixNano(), store.Load()),
		sounds:  NewSoundSystem(ctx),
		sprites: NewSpriteSystem(),
		store:   store,
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) ||
		(ebiten.IsKeyPressed(ebiten.KeyAlt) && inpututil.IsKeyJustPressed(ebiten.KeyEnter)) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	in := g.pollInput()
	events := g.sim.Step(in)
	g.dispatchEvents(events)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	DrawUI(screen, g.sim, g.sprites)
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
	}

	for i, k := range slotKeys {
		if inpututil.IsKeyJustPressed(k) {
			in.SelectSlot = i
			break
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if my >= sim.PlayfieldHeight {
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
	if my < hudCatalogY || my > hudCatalogY+hudSlotSize {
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
		case sim.EventExplosion:
			g.sounds.Play(SoundExplosion)
		case sim.EventIceFreeze:
			g.sounds.Play(SoundIceFreeze)
		case sim.EventGoldMineClick:
			g.sounds.Play(SoundGoldMineClick)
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
