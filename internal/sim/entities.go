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

type Unit struct {
	Type           UnitType
	X, Y           float64
	GridX, GridY   int
	Health         float64
	MaxHealth      float64
	Damage         float64
	Range          float64
	AttackCooldown int
	AnimFrame      int
	AnimTick       int
	Direction      int // 0: Down, 1: Up, 2: Left, 3: Right
	HitFlashTicks  int
	RecoilTicks    int
	Target         *Enemy
}

type Building struct {
	Type          BuildingType
	GridX, GridY  int
	X, Y          float64
	Health        float64
	MaxHealth     float64
	Range         float64
	Damage        float64
	ShootTimer    int
	MineTimer     int
	HitFlashTicks int
	RecoilTicks   int
}

type Enemy struct {
	Type           EnemyType
	X, Y           float64
	Health         float64
	MaxHealth      float64
	Speed          float64
	Damage         float64
	GoldReward     int
	Path           [][2]int
	PathIndex      int
	AnimFrame      int
	AnimTick       int
	Direction      int // 0: Down, 1: Up, 2: Left, 3: Right
	SlowDuration   int
	HitFlashTicks  int
	NecroTimer     int
	FireTrailTimer int
	IsStealth      bool
}

type Projectile struct {
	Type             ProjectileType
	X, Y             float64
	TargetX, TargetY float64
	Speed            float64
	Damage           float64
	IsSplash         bool
	IsSlow           bool
	Target           *Enemy
	TargetUnit       *Unit
}

type Particle struct {
	X, Y    float64
	VX, VY  float64
	Life    int
	MaxLife int
	Size    float32
	Color   uint32
}

type FloatingText struct {
	X, Y    float64
	VY      float64
	Text    string
	Life    int
	MaxLife int
	Color   uint32
}

func NewUnit(t UnitType, gridX, gridY int) *Unit {
	spec := UnitSpecs[t]
	return &Unit{
		Type:      t,
		GridX:     gridX,
		GridY:     gridY,
		X:         float64(gridX*TileSize + TileSize/2),
		Y:         float64(gridY*TileSize + TileSize/2),
		Health:    spec.MaxHealth,
		MaxHealth: spec.MaxHealth,
		Damage:    spec.Damage,
		Range:     spec.Range,
	}
}

func NewBuilding(t BuildingType, gridX, gridY int) *Building {
	spec := BuildingSpecs[t]
	return &Building{
		Type:      t,
		GridX:     gridX,
		GridY:     gridY,
		X:         float64(gridX*TileSize + TileSize/2),
		Y:         float64(gridY*TileSize + TileSize/2),
		Health:    spec.MaxHealth,
		MaxHealth: spec.MaxHealth,
		Damage:    spec.Damage,
		Range:     spec.Range,
	}
}

func NewEnemy(t EnemyType, startX, startY float64) *Enemy {
	spec := EnemySpecs[t]
	return &Enemy{
		Type:       t,
		X:          startX,
		Y:          startY,
		Health:     spec.MaxHealth,
		MaxHealth:  spec.MaxHealth,
		Speed:      spec.Speed,
		Damage:     spec.Damage,
		GoldReward: spec.GoldReward,
		IsStealth:  spec.IsStealth,
	}
}

func NewProjectile(t ProjectileType, x, y, tx, ty float64, target *Enemy, targetUnit *Unit, damage float64) *Projectile {
	spec := ProjectileSpecs[t]
	return &Projectile{
		Type:       t,
		X:          x,
		Y:          y,
		TargetX:    tx,
		TargetY:    ty,
		Speed:      spec.Speed,
		Damage:     damage,
		IsSplash:   spec.IsSplash,
		IsSlow:     spec.IsSlow,
		Target:     target,
		TargetUnit: targetUnit,
	}
}

func NewParticle(rng *rand.Rand, x, y float64, rgba uint32) *Particle {
	angle := rng.Float64() * 2 * math.Pi
	speed := rng.Float64()*2.2 + 0.8
	return &Particle{
		X:       x,
		Y:       y,
		VX:      math.Cos(angle) * speed,
		VY:      math.Sin(angle) * speed,
		MaxLife: 18 + rng.Intn(18),
		Size:    2 + float32(rng.Intn(2)),
		Color:   rgba,
	}
}

func Distance(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x1-x2, y1-y2)
}

// FindPath computes the lowest-cost walkable grid path from (startX, startY) to
// (endX, endY) using stack-allocated Dijkstra. Road tiles (TilePath, TileEnemyBase,
// TilePlayerBase) cost 1 while open grass (TileEmpty) costs 20 so ground enemies
// naturally follow the carved road while still falling back to detours on open grids.
// Returns nil if no path exists.
func FindPath(grid *[GridWidth][GridHeight]TileType, startX, startY, endX, endY int) [][2]int {
	if startX < 0 || startX >= GridWidth || startY < 0 || startY >= GridHeight ||
		endX < 0 || endX >= GridWidth || endY < 0 || endY >= GridHeight {
		return nil
	}
	if startX == endX && startY == endY {
		return [][2]int{}
	}

	dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

	const inf = 1 << 20
	var dist [GridWidth][GridHeight]int
	var visited [GridWidth][GridHeight]bool
	var parent [GridWidth][GridHeight][2]int

	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			dist[x][y] = inf
		}
	}
	dist[startX][startY] = 0

	found := false
	for step := 0; step < GridWidth*GridHeight; step++ {
		bestX, bestY, bestD := -1, -1, inf
		for x := 0; x < GridWidth; x++ {
			for y := 0; y < GridHeight; y++ {
				if !visited[x][y] && dist[x][y] < bestD {
					bestD = dist[x][y]
					bestX, bestY = x, y
				}
			}
		}
		if bestX < 0 {
			break
		}
		visited[bestX][bestY] = true
		if bestX == endX && bestY == endY {
			found = true
			break
		}

		for _, d := range dirs {
			nx, ny := bestX+d[0], bestY+d[1]
			if nx < 0 || nx >= GridWidth || ny < 0 || ny >= GridHeight || visited[nx][ny] {
				continue
			}
			val := grid[nx][ny]
			cost := 0
			switch val {
			case TilePath, TileEnemyBase, TilePlayerBase:
				cost = 1
			case TileEmpty:
				cost = 20
			default:
				continue
			}
			nd := bestD + cost
			if nd < dist[nx][ny] {
				dist[nx][ny] = nd
				parent[nx][ny] = [2]int{bestX, bestY}
			}
		}
	}

	if !found {
		return nil
	}

	var path [][2]int
	curr := [2]int{endX, endY}
	start := [2]int{startX, startY}
	for curr != start {
		path = append(path, curr)
		curr = parent[curr[0]][curr[1]]
	}

	// Reverse in place.
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func directionFromDelta(dx, dy float64) int {
	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			return 3 // Right
		}
		return 2 // Left
	}
	if dy < 0 {
		return 1 // Up
	}
	return 0 // Down
}
