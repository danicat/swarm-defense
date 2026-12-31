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

	"github.com/hajimehoshi/ebiten/v2"

	"swarm-defense/internal/assets"
	"swarm-defense/internal/sim"
)

// SpritePack holds one complete art style's pre-sliced sprite clips.
type SpritePack struct {
	GrassA      *assets.SpriteClip
	GrassB      *assets.SpriteClip
	Path        *assets.SpriteClip
	Obstacle    *assets.SpriteClip
	Foundation  *assets.SpriteClip
	EnemyBase   *assets.SpriteClip
	PlayerBase  *assets.SpriteClip
	Buildings   [4]*assets.SpriteClip
	Units       [4]*assets.SpriteClip
	Enemies     [9]*assets.SpriteClip
	Projectiles [6]*assets.SpriteClip
}

// SpriteSystem holds both art styles (Anime Pixel and Classic) plus 2D anime
// key visuals pre-loaded once at boot so toggling styles is instant and zero-alloc.
type SpriteSystem struct {
	Anime      *SpritePack
	Classic    *SpritePack
	TitleArt   *ebiten.Image
	WinArt     *ebiten.Image
	GameOverArt *ebiten.Image
}

// Pack returns the active SpritePack for the given sim.ArtStyle.
func (s *SpriteSystem) Pack(style sim.ArtStyle) *SpritePack {
	if s == nil {
		return nil
	}
	if style == sim.ArtStyleClassic {
		return s.Classic
	}
	return s.Anime
}

func loadSpritePack(dir string) (*SpritePack, error) {
	mustLoad := func(name string) (*assets.SpriteClip, error) {
		clip, err := assets.LoadClipFrom(dir, name)
		if err != nil {
			return nil, fmt.Errorf("sprites(%s): load %q: %w", dir, name, err)
		}
		return clip, nil
	}

	p := &SpritePack{}
	var err error

	if p.GrassA, err = mustLoad("tile_grass_a"); err != nil {
		return nil, err
	}
	if p.GrassB, err = mustLoad("tile_grass_b"); err != nil {
		return nil, err
	}
	if p.Path, err = mustLoad("tile_path"); err != nil {
		return nil, err
	}
	if p.Obstacle, err = mustLoad("tile_obstacle"); err != nil {
		return nil, err
	}
	if p.Foundation, err = mustLoad("tile_foundation"); err != nil {
		return nil, err
	}
	if p.EnemyBase, err = mustLoad("tile_enemy_base"); err != nil {
		return nil, err
	}
	if p.PlayerBase, err = mustLoad("tile_player_base"); err != nil {
		return nil, err
	}

	buildingNames := [4]string{
		sim.BldArrow:    "bld_arrow",
		sim.BldCannon:   "bld_cannon",
		sim.BldIce:      "bld_ice",
		sim.BldGoldMine: "bld_mine",
	}
	for i, name := range buildingNames {
		if p.Buildings[i], err = mustLoad(name); err != nil {
			return nil, err
		}
	}

	unitNames := [4]string{
		sim.UnitKnight: "unit_knight",
		sim.UnitArcher: "unit_archer",
		sim.UnitMage:   "unit_mage",
		sim.UnitHealer: "unit_healer",
	}
	for i, name := range unitNames {
		if p.Units[i], err = mustLoad(name); err != nil {
			return nil, err
		}
	}

	enemyNames := [9]string{
		sim.EnemyGoblin:     "enemy_goblin",
		sim.EnemyOrc:        "enemy_orc",
		sim.EnemyTroll:      "enemy_troll",
		sim.EnemyBat:        "enemy_bat",
		sim.EnemyFireElem:   "enemy_fire_elem",
		sim.EnemyAssassin:   "enemy_assassin",
		sim.EnemyNecro:      "enemy_necro",
		sim.EnemySkeleton:   "enemy_skeleton",
		sim.EnemyDragonBoss: "enemy_dragon_boss",
	}
	for i, name := range enemyNames {
		if p.Enemies[i], err = mustLoad(name); err != nil {
			return nil, err
		}
	}

	projNames := [6]string{
		sim.ProjArrow:      "proj_arrow",
		sim.ProjCannonBall: "proj_cannon",
		sim.ProjIceShard:   "proj_ice",
		sim.ProjFireBall:   "proj_fire",
		sim.ProjMagicBall:  "proj_magic",
		sim.ProjHealBeam:   "proj_heal",
	}
	for i, name := range projNames {
		if p.Projectiles[i], err = mustLoad(name); err != nil {
			return nil, err
		}
	}

	return p, nil
}

// NewSpriteSystem loads both embedded sprite sets (Anime Pixel and Classic)
// and the 2D anime key visuals once at boot.
func NewSpriteSystem() (*SpriteSystem, error) {
	classic, err := loadSpritePack(assets.StyleDirClassic)
	if err != nil {
		return nil, err
	}
	anime, err := loadSpritePack(assets.StyleDirAnime)
	if err != nil {
		return nil, err
	}
	titleArt, err := assets.LoadArtImage("title_anime")
	if err != nil {
		return nil, err
	}
	winArt, err := assets.LoadArtImage("win_anime")
	if err != nil {
		return nil, err
	}
	overArt, err := assets.LoadArtImage("gameover_anime")
	if err != nil {
		return nil, err
	}
	return &SpriteSystem{
		Anime:       anime,
		Classic:     classic,
		TitleArt:    titleArt,
		WinArt:      winArt,
		GameOverArt: overArt,
	}, nil
}
