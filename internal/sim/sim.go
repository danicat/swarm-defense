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

package sim

import (
	"math"
	"math/rand"
)

// Sim holds the complete, deterministic fixed-step game simulation state.
// It has zero dependencies on Ebitengine, wall-clock time, or OS I/O.
type Sim struct {
	State      GameState
	StateTicks int

	Gold       int
	Lives      int
	Wave       int
	Score      int
	HighScore  int
	BaseHealth int

	Grid [GridWidth][GridHeight]TileType

	SelectedCatalog int // -1 = none, 0..7 = Catalog index
	CursorX         int
	CursorY         int

	Units       []*Unit
	Buildings   []*Building
	Enemies     []*Enemy
	Projectiles []*Projectile
	Particles   []*Particle

	SpawnQueue     []EnemyType
	WaveTotalCount int
	SpawnTicks     int
	WaveTicks      int

	seed   int64
	rng    *rand.Rand
	events []EventKind
}

// New creates a new deterministic simulation initialized at StateIntro.
func New(seed int64, highScore int) *Sim {
	s := &Sim{
		HighScore: highScore,
		seed:      seed,
	}
	s.Reset()
	return s
}

// Reset restores the simulation to a fresh match while preserving HighScore.
func (s *Sim) Reset() {
	s.rng = rand.New(rand.NewSource(s.seed))
	s.setState(StateIntro)
	s.Gold = InitialGold
	s.Lives = InitialLives
	s.Wave = 1
	s.Score = 0
	s.BaseHealth = InitialBaseHealth
	s.SelectedCatalog = -1
	s.CursorX = 0
	s.CursorY = 0
	s.Units = nil
	s.Buildings = nil
	s.Enemies = nil
	s.Projectiles = nil
	s.Particles = nil
	s.SpawnQueue = nil
	s.WaveTotalCount = 0
	s.SpawnTicks = 0
	s.WaveTicks = 0
	s.initGrid()
}

func (s *Sim) initGrid() {
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			s.Grid[x][y] = TileEmpty
		}
	}

	// Winding path: (0,5) -> (4,5) -> (4,2) -> (10,2) -> (10,9) -> (15,9) -> (15,5) -> (19,5)
	for x := 0; x <= 4; x++ {
		s.Grid[x][5] = TilePath
	}
	for y := 2; y <= 5; y++ {
		s.Grid[4][y] = TilePath
	}
	for x := 4; x <= 10; x++ {
		s.Grid[x][2] = TilePath
	}
	for y := 2; y <= 9; y++ {
		s.Grid[10][y] = TilePath
	}
	for x := 10; x <= 15; x++ {
		s.Grid[x][9] = TilePath
	}
	for y := 5; y <= 9; y++ {
		s.Grid[15][y] = TilePath
	}
	for x := 15; x <= 19; x++ {
		s.Grid[x][5] = TilePath
	}

	s.Grid[SpawnGridX][SpawnGridY] = TileEnemyBase
	s.Grid[BaseGridX][BaseGridY] = TilePlayerBase
}

func (s *Sim) setState(next GameState) {
	s.State = next
	s.StateTicks = 0
}

func (s *Sim) emit(ev EventKind) {
	s.events = append(s.events, ev)
}

func (s *Sim) recordHighScore() {
	if s.Score > s.HighScore {
		s.HighScore = s.Score
		s.emit(EventNewHighScore)
	}
}

// Step advances the simulation by one fixed 60 Hz tick and returns any audio
// or persistence events emitted during the tick.
func (s *Sim) Step(in Input) []EventKind {
	s.events = s.events[:0]
	s.StateTicks++

	switch s.State {
	case StateIntro:
		if s.StateTicks >= IntroDurationTicks || in.Confirm {
			s.setState(StateTitle)
		}
	case StateTitle:
		if in.Confirm {
			s.setState(StateBuild)
			s.WaveTicks = BuildPhaseTicks
		}
	case StateBuild:
		s.updateBuildPhase(in)
	case StateAttack:
		s.updateAttackPhase()
	case StateWin, StateOver:
		if in.Confirm {
			s.Reset()
		}
	}

	return s.events
}

func (s *Sim) updateBuildPhase(in Input) {
	s.WaveTicks--
	s.CursorX = in.CursorGridX
	s.CursorY = in.CursorGridY

	if in.SelectSlot >= 0 && in.SelectSlot < len(Catalog) {
		s.SelectedCatalog = in.SelectSlot
		if in.ClickHUD {
			s.emit(EventGoldMineClick)
		}
	} else if in.ClickPlayfield {
		s.PlaceSelected(in.CursorGridX, in.CursorGridY)
	}

	// Gold mines continue producing during the build phase.
	for _, b := range s.Buildings {
		if b.Type == BldGoldMine {
			s.updateGoldMine(b)
		}
	}

	s.updateParticles()

	if s.WaveTicks <= 0 || in.StartWave {
		s.StartWave()
	}
}

// PlaceSelected attempts to place the currently selected catalog item at (gx, gy).
func (s *Sim) PlaceSelected(gx, gy int) bool {
	if s.SelectedCatalog < 0 || s.SelectedCatalog >= len(Catalog) {
		return false
	}
	if gx < 0 || gx >= GridWidth || gy < 0 || gy >= GridHeight {
		return false
	}
	if s.Grid[gx][gy] != TileEmpty {
		return false
	}

	item := Catalog[s.SelectedCatalog]
	if s.Gold < item.Cost {
		return false
	}

	if item.IsBuilding {
		// Ensure placing a building cannot seal off the path from spawn to base.
		s.Grid[gx][gy] = TileBuilding
		if FindPath(&s.Grid, SpawnGridX, SpawnGridY, BaseGridX, BaseGridY) == nil {
			s.Grid[gx][gy] = TileEmpty
			return false
		}
		s.Gold -= item.Cost
		s.Buildings = append(s.Buildings, NewBuilding(BuildingType(item.Type), gx, gy))
		s.emit(EventExplosion)
		return true
	}

	// Prevent stacking multiple units on the same tile.
	for _, u := range s.Units {
		if u.GridX == gx && u.GridY == gy {
			return false
		}
	}
	s.Gold -= item.Cost
	s.Units = append(s.Units, NewUnit(UnitType(item.Type), gx, gy))
	s.emit(EventUnitHurt)
	return true
}

// StartWave transitions into StateAttack and populates the spawn queue for the current wave.
func (s *Sim) StartWave() {
	s.setState(StateAttack)
	s.SpawnQueue = s.GenerateWave(s.Wave)
	s.WaveTotalCount = len(s.SpawnQueue)
	s.SpawnTicks = SpawnIntervalTicks
}

// GenerateWave builds the enemy sequence for waveNum (1..MaxWaves).
func (s *Sim) GenerateWave(waveNum int) []EnemyType {
	if waveNum == MaxWaves {
		return []EnemyType{EnemyDragonBoss}
	}
	count := waveNum * 5
	queue := make([]EnemyType, count)
	for i := range queue {
		queue[i] = EnemyGoblin
	}
	return queue
}

func (s *Sim) spawnEnemy(t EnemyType) {
	startX := float64(SpawnGridX*TileSize + TileSize/2)
	startY := float64(SpawnGridY*TileSize + TileSize/2)
	s.Enemies = append(s.Enemies, NewEnemy(t, startX, startY))
}

func (s *Sim) updateAttackPhase() {
	if len(s.SpawnQueue) > 0 {
		s.SpawnTicks--
		if s.SpawnTicks <= 0 {
			s.spawnEnemy(s.SpawnQueue[0])
			s.SpawnQueue = s.SpawnQueue[1:]
			s.SpawnTicks = SpawnIntervalTicks
		}
	} else if len(s.Enemies) == 0 {
		s.Wave++
		if s.Wave > MaxWaves {
			s.setState(StateWin)
			s.emit(EventWin)
			s.recordHighScore()
			return
		}
		s.setState(StateBuild)
		s.WaveTicks = BuildPhaseTicks
		return
	}

	s.updateUnits()
	s.updateBuildings()
	s.updateEnemies()
	s.updateProjectiles()
	s.updateParticles()
}

func (s *Sim) updateGoldMine(b *Building) {
	b.MineTimer++
	if b.MineTimer >= BuildingSpecs[BldGoldMine].CooldownTicks {
		s.Gold += 10
		s.Score += 5
		s.emit(EventGoldMineClick)
		b.MineTimer = 0
	}
}

func (s *Sim) updateUnits() {
	activeUnits := s.Units[:0]
	for _, u := range s.Units {
		if u.Health <= 0 {
			continue
		}
		activeUnits = append(activeUnits, u)
	}
	s.Units = activeUnits

	for _, u := range s.Units {
		if u.AttackCooldown > 0 {
			u.AttackCooldown--
		}

		var target *Enemy
		minDist := u.Range
		for _, e := range s.Enemies {
			d := Distance(u.X, u.Y, e.X, e.Y)
			if e.IsStealth && d > 64 {
				continue
			}
			if d <= minDist {
				minDist = d
				target = e
			}
		}
		u.Target = target

		if u.Target != nil && u.AttackCooldown <= 0 {
			switch u.Type {
			case UnitKnight:
				u.Target.Health -= u.Damage
				u.AttackCooldown = TickRate
			case UnitArcher:
				s.Projectiles = append(s.Projectiles, NewProjectile(ProjArrow, u.X, u.Y, u.Target.X, u.Target.Y, u.Target, nil, u.Damage))
				u.AttackCooldown = TickRate
			case UnitMage:
				s.Projectiles = append(s.Projectiles, NewProjectile(ProjMagicBall, u.X, u.Y, u.Target.X, u.Target.Y, u.Target, nil, u.Damage))
				u.AttackCooldown = TickRate
			}
		}

		if u.Type == UnitHealer && u.AttackCooldown <= 0 {
			var healTargetUnit *Unit
			var healTargetBld *Building
			hMinDist := u.Range

			for _, ou := range s.Units {
				if ou.Health < ou.MaxHealth {
					d := Distance(u.X, u.Y, ou.X, ou.Y)
					if d <= hMinDist {
						hMinDist = d
						healTargetUnit = ou
					}
				}
			}
			for _, b := range s.Buildings {
				if b.Health < b.MaxHealth {
					d := Distance(u.X, u.Y, b.X, b.Y)
					if d <= hMinDist {
						hMinDist = d
						healTargetBld = b
						healTargetUnit = nil
					}
				}
			}

			if healTargetUnit != nil {
				s.Projectiles = append(s.Projectiles, NewProjectile(ProjHealBeam, u.X, u.Y, healTargetUnit.X, healTargetUnit.Y, nil, healTargetUnit, u.Damage))
				u.AttackCooldown = TickRate
			} else if healTargetBld != nil {
				healTargetBld.Health = math.Min(healTargetBld.MaxHealth, healTargetBld.Health-u.Damage)
				u.AttackCooldown = TickRate
			}
		}

		u.AnimTick++
		if u.AnimTick > 10 {
			u.AnimTick = 0
			u.AnimFrame = (u.AnimFrame + 1) % 4
		}
	}
}

func (s *Sim) updateBuildings() {
	for _, b := range s.Buildings {
		if b.Type == BldGoldMine {
			s.updateGoldMine(b)
			continue
		}

		if b.ShootTimer > 0 {
			b.ShootTimer--
		}
		if b.ShootTimer > 0 {
			continue
		}

		var target *Enemy
		minDist := b.Range
		for _, e := range s.Enemies {
			d := Distance(b.X, b.Y, e.X, e.Y)
			if e.IsStealth && d > 64 {
				continue
			}
			if d <= minDist {
				minDist = d
				target = e
			}
		}

		if target != nil {
			var pType ProjectileType
			switch b.Type {
			case BldArrow:
				pType = ProjArrow
			case BldCannon:
				pType = ProjCannonBall
			case BldIce:
				pType = ProjIceShard
			}
			b.ShootTimer = BuildingSpecs[b.Type].CooldownTicks
			s.Projectiles = append(s.Projectiles, NewProjectile(pType, b.X, b.Y, target.X, target.Y, target, nil, b.Damage))
			s.emit(EventArrowShoot)
		}
	}
}

func (s *Sim) updateEnemies() {
	baseX := float64(BaseGridX*TileSize + TileSize/2)
	baseY := float64(BaseGridY*TileSize + TileSize/2)

	var activeEnemies []*Enemy
	for _, e := range s.Enemies {
		if e.Path == nil && e.Type != EnemyBat {
			e.Path = FindPath(&s.Grid, SpawnGridX, SpawnGridY, BaseGridX, BaseGridY)
		}

		reachedBase := s.stepEnemy(e, baseX, baseY, &activeEnemies)
		if reachedBase {
			s.BaseHealth -= int(e.Damage)
			s.emit(EventBaseHurt)
			if s.BaseHealth <= 0 {
				s.Lives--
				s.BaseHealth = InitialBaseHealth
				if s.Lives <= 0 {
					s.setState(StateOver)
					s.recordHighScore()
					s.emit(EventGameOver)
				}
			}
		} else if e.Health <= 0 {
			s.Gold += e.GoldReward
			s.Score += e.GoldReward * 5
			s.emit(EventEnemyDeath)
			for i := 0; i < 15; i++ {
				s.Particles = append(s.Particles, NewParticle(s.rng, e.X, e.Y, 0xFFFFFFFF))
			}
		} else {
			activeEnemies = append(activeEnemies, e)
		}
	}
	s.Enemies = activeEnemies
}

func (s *Sim) stepEnemy(e *Enemy, baseX, baseY float64, spawned *[]*Enemy) bool {
	if e.Type == EnemyTroll {
		e.Health = math.Min(e.MaxHealth, e.Health+2.0/float64(TickRate))
	}

	if e.Type == EnemyNecro {
		e.NecroTimer++
		if e.NecroTimer >= 240 {
			skel := NewEnemy(EnemySkeleton, e.X, e.Y)
			skel.Path = e.Path
			skel.PathIndex = e.PathIndex
			*spawned = append(*spawned, skel)
			e.NecroTimer = 0
		}
	}

	if e.Type == EnemyFireElem {
		e.FireTrailTimer++
		if e.FireTrailTimer >= 15 {
			s.Particles = append(s.Particles, NewParticle(s.rng, e.X, e.Y, 0xFF0000FF))
			e.FireTrailTimer = 0
		}
	}

	if e.Type == EnemyDragonBoss && len(s.Units) > 0 && s.rng.Float64() < 0.01 {
		targetUnit := s.Units[s.rng.Intn(len(s.Units))]
		s.Projectiles = append(s.Projectiles, NewProjectile(ProjFireBall, e.X, e.Y, targetUnit.X, targetUnit.Y, nil, targetUnit, 30))
	}

	speed := e.Speed
	if e.SlowDuration > 0 {
		speed *= 0.5
		e.SlowDuration--
	}

	if e.Type == EnemyBat {
		dx, dy := baseX-e.X, baseY-e.Y
		dist := math.Hypot(dx, dy)
		if dist < speed {
			e.X, e.Y = baseX, baseY
			return true
		}
		e.X += (dx / dist) * speed
		e.Y += (dy / dist) * speed
		e.Direction = directionFromDelta(dx, dy)
	} else if e.PathIndex < len(e.Path) {
		targetX := float64(e.Path[e.PathIndex][0]*TileSize + TileSize/2)
		targetY := float64(e.Path[e.PathIndex][1]*TileSize + TileSize/2)
		dx, dy := targetX-e.X, targetY-e.Y
		dist := math.Hypot(dx, dy)
		if dist < speed {
			e.X, e.Y = targetX, targetY
			e.PathIndex++
		} else {
			e.X += (dx / dist) * speed
			e.Y += (dy / dist) * speed
		}
		e.Direction = directionFromDelta(dx, dy)
	} else {
		return true
	}

	e.AnimTick++
	if e.AnimTick > 10 {
		e.AnimTick = 0
		e.AnimFrame = (e.AnimFrame + 1) % 4
	}
	return false
}

func (s *Sim) updateProjectiles() {
	var active []*Projectile
	for _, p := range s.Projectiles {
		if s.stepProjectile(p) {
			switch p.Type {
			case ProjCannonBall:
				s.emit(EventExplosion)
			case ProjIceShard:
				s.emit(EventIceFreeze)
			default:
				s.emit(EventUnitHurt)
			}
		} else {
			active = append(active, p)
		}
	}
	s.Projectiles = active
}

func (s *Sim) stepProjectile(p *Projectile) bool {
	targetX, targetY := p.TargetX, p.TargetY
	if p.Target != nil {
		targetX, targetY = p.Target.X, p.Target.Y
	} else if p.TargetUnit != nil {
		targetX, targetY = p.TargetUnit.X, p.TargetUnit.Y
	}

	dx, dy := targetX-p.X, targetY-p.Y
	dist := math.Hypot(dx, dy)
	if dist < p.Speed {
		if p.Target != nil {
			p.Target.Health -= p.Damage
			if p.IsSlow {
				p.Target.SlowDuration = 120
			}
			if p.IsSplash {
				for _, e := range s.Enemies {
					if Distance(p.Target.X, p.Target.Y, e.X, e.Y) < 64 {
						e.Health -= p.Damage * 0.5
					}
				}
				for i := 0; i < 10; i++ {
					s.Particles = append(s.Particles, NewParticle(s.rng, p.Target.X, p.Target.Y, 0xFFA500FF))
				}
			}
		} else if p.TargetUnit != nil {
			if p.Type == ProjHealBeam {
				p.TargetUnit.Health = math.Min(p.TargetUnit.MaxHealth, p.TargetUnit.Health-p.Damage)
				s.Particles = append(s.Particles, NewParticle(s.rng, p.TargetUnit.X, p.TargetUnit.Y, 0x00FF00FF))
			} else {
				p.TargetUnit.Health -= p.Damage
				if p.IsSplash {
					for _, u := range s.Units {
						if Distance(p.TargetUnit.X, p.TargetUnit.Y, u.X, u.Y) < 64 {
							u.Health -= p.Damage * 0.5
						}
					}
				}
			}
		}
		return true
	}

	p.X += (dx / dist) * p.Speed
	p.Y += (dy / dist) * p.Speed
	return false
}

func (s *Sim) updateParticles() {
	active := s.Particles[:0]
	for _, part := range s.Particles {
		part.X += part.VX
		part.Y += part.VY
		part.Life++
		if part.Life < part.MaxLife {
			active = append(active, part)
		}
	}
	s.Particles = active
}
