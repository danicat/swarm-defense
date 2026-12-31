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

	"swarm-defense/internal/assets"
	"swarm-defense/internal/sim"
)

// SpriteSystem holds all pre-sliced, zero-allocation sprite clips loaded from
// embedded PNG sprite sheets and Aseprite JSON manifests at boot.
type SpriteSystem struct {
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

// NewSpriteSystem loads and pre-slices every embedded PNG + Aseprite JSON
// sprite sheet once at boot. It fails fast if any embedded asset is missing or invalid.
func NewSpriteSystem() (*SpriteSystem, error) {
	mustLoad := func(name string) (*assets.SpriteClip, error) {
		clip, err := assets.LoadClip(name)
		if err != nil {
			return nil, fmt.Errorf("sprites: load %q: %w", name, err)
		}
		return clip, nil
	}

	sys := &SpriteSystem{}
	var err error

	if sys.GrassA, err = mustLoad("tile_grass_a"); err != nil {
		return nil, err
	}
	if sys.GrassB, err = mustLoad("tile_grass_b"); err != nil {
		return nil, err
	}
	if sys.Path, err = mustLoad("tile_path"); err != nil {
		return nil, err
	}
	if sys.Obstacle, err = mustLoad("tile_obstacle"); err != nil {
		return nil, err
	}
	if sys.Foundation, err = mustLoad("tile_foundation"); err != nil {
		return nil, err
	}
	if sys.EnemyBase, err = mustLoad("tile_enemy_base"); err != nil {
		return nil, err
	}
	if sys.PlayerBase, err = mustLoad("tile_player_base"); err != nil {
		return nil, err
	}

	buildingNames := [4]string{
		sim.BldArrow:    "bld_arrow",
		sim.BldCannon:   "bld_cannon",
		sim.BldIce:      "bld_ice",
		sim.BldGoldMine: "bld_mine",
	}
	for i, name := range buildingNames {
		if sys.Buildings[i], err = mustLoad(name); err != nil {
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
		if sys.Units[i], err = mustLoad(name); err != nil {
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
		if sys.Enemies[i], err = mustLoad(name); err != nil {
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
		if sys.Projectiles[i], err = mustLoad(name); err != nil {
			return nil, err
		}
	}

	return sys, nil
}
