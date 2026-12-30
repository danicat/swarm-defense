package main

import (
	"testing"
)

func TestGameLayout(t *testing.T) {
	g := &Game{}
	w, h := g.Layout(1280, 960)
	if w != 640 || h != 480 {
		t.Errorf("Layout() = (%d, %d), want (640, 480)", w, h)
	}
}

func TestGenerateWaveAndStartWave(t *testing.T) {
	g := &Game{state: StateBuild, wave: 3}

	wave3 := g.generateWave(3)
	if len(wave3) != 15 {
		t.Fatalf("generateWave(3) len = %d, want 15", len(wave3))
	}
	for i, e := range wave3 {
		if e != EnemyGoblin {
			t.Fatalf("generateWave(3)[%d] = %v, want EnemyGoblin", i, e)
		}
	}

	wave10 := g.generateWave(10)
	if len(wave10) != 1 || wave10[0] != EnemyDragonBoss {
		t.Fatalf("generateWave(10) = %v, want [EnemyDragonBoss]", wave10)
	}

	g.startWave()
	if g.state != StateAttack {
		t.Errorf("startWave() state = %v, want StateAttack", g.state)
	}
	if !g.waveActive {
		t.Errorf("startWave() waveActive = false, want true")
	}
	if len(g.spawnQueue) != 15 {
		t.Errorf("startWave() spawnQueue len = %d, want 15", len(g.spawnQueue))
	}
}

func TestResetGame(t *testing.T) {
	g := &Game{
		state:       StateOver,
		gold:        12,
		lives:       0,
		wave:        8,
		score:       900,
		enemies:     []*Enemy{NewEnemy(EnemyGoblin, 16, 16)},
		buildings:   []*Building{NewBuilding(BldArrow, 1, 1)},
		units:       []*Unit{NewUnit(UnitKnight, 2, 2)},
		projectiles: []*Projectile{NewProjectile(ProjArrow, 0, 0, 10, 10, nil, nil, 10)},
		particles:   []*Particle{NewParticle(0, 0, 0xFFFFFFFF)},
	}

	g.resetGame()

	if g.state != StateIntro {
		t.Errorf("resetGame() state = %v, want StateIntro", g.state)
	}
	if g.gold != 500 || g.lives != 20 || g.wave != 1 || g.score != 0 {
		t.Errorf("resetGame() metrics = (gold=%d, lives=%d, wave=%d, score=%d), want (500, 20, 1, 0)",
			g.gold, g.lives, g.wave, g.score)
	}
	if len(g.enemies) != 0 || len(g.buildings) != 0 || len(g.units) != 0 || len(g.projectiles) != 0 || len(g.particles) != 0 {
		t.Errorf("resetGame() did not clear entity slices")
	}
}

func TestFindPath(t *testing.T) {
	var grid [20][12]int
	grid[0][5] = 4  // Spawn
	grid[19][5] = 5 // Base

	path := FindPath(&grid, 0, 5, 19, 5)
	if len(path) == 0 {
		t.Fatalf("FindPath() on open grid returned empty path")
	}
	if last := path[len(path)-1]; last != [2]int{19, 5} {
		t.Errorf("FindPath() end = %v, want [19 5]", last)
	}

	// Block the entire column 10 with obstacles to verify blocked path returns nil.
	for y := 0; y < 12; y++ {
		grid[10][y] = 2
	}
	if blocked := FindPath(&grid, 0, 5, 19, 5); blocked != nil {
		t.Errorf("FindPath() on blocked grid = %v, want nil", blocked)
	}
}

func TestBuildingGoldMineAndTargeting(t *testing.T) {
	mine := NewBuilding(BldGoldMine, 2, 2)
	earned := 0
	for i := 0; i < 300; i++ {
		mine.Update(nil, nil, func(g int) { earned += g }, func(*Projectile) {})
	}
	if earned != 10 {
		t.Errorf("BldGoldMine earned %d gold after 300 ticks, want 10", earned)
	}

	tower := NewBuilding(BldArrow, 5, 5)
	farStealth := NewEnemy(EnemyAssassin, tower.X+100, tower.Y)
	spawned := 0
	tower.Update([]*Enemy{farStealth}, nil, func(int) {}, func(*Projectile) { spawned++ })
	if spawned != 0 {
		t.Errorf("BldArrow targeted stealthed assassin beyond 64px")
	}

	nearEnemy := NewEnemy(EnemyGoblin, tower.X+32, tower.Y)
	tower.Update([]*Enemy{nearEnemy}, nil, func(int) {}, func(p *Projectile) {
		spawned++
		if p.Type != ProjArrow {
			t.Errorf("BldArrow spawned projectile type %v, want ProjArrow", p.Type)
		}
	})
	if spawned != 1 {
		t.Errorf("BldArrow spawned %d projectiles, want 1", spawned)
	}
}

func TestUnitCombatAndHealing(t *testing.T) {
	knight := NewUnit(UnitKnight, 3, 3)
	goblin := NewEnemy(EnemyGoblin, knight.X+16, knight.Y)
	startHP := goblin.Health

	knight.Update([]*Enemy{goblin}, nil, []*Unit{knight}, func(*Projectile) {})
	if goblin.Health >= startHP {
		t.Errorf("UnitKnight did not damage enemy in range (hp=%v, start=%v)", goblin.Health, startHP)
	}

	healer := NewUnit(UnitHealer, 3, 3)
	damagedTower := NewBuilding(BldArrow, 4, 3)
	damagedTower.Health = 200
	healer.Update(nil, []*Building{damagedTower}, []*Unit{healer}, func(*Projectile) {})
	if damagedTower.Health != 210 {
		t.Errorf("UnitHealer healed building to %v, want 210", damagedTower.Health)
	}
}

func TestEnemyMovementAndProjectileHit(t *testing.T) {
	bat := NewEnemy(EnemyBat, 100, 100)
	reached := false
	for i := 0; i < 200 && !reached; i++ {
		reached = bat.Update(120, 100, func(*Enemy) {}, func(*Projectile) {}, nil, func(*Particle) {})
	}
	if !reached {
		t.Errorf("EnemyBat did not reach base")
	}

	target := NewEnemy(EnemyOrc, 10, 10)
	ice := NewProjectile(ProjIceShard, 10, 10, 10, 10, target, nil, 15)
	hit := ice.Update([]*Enemy{target}, nil, func(*Particle) {})
	if !hit {
		t.Errorf("ProjIceShard did not hit target at same coordinates")
	}
	if target.Health != target.MaxHealth-15 {
		t.Errorf("target health after hit = %v, want %v", target.Health, target.MaxHealth-15)
	}
	if target.SlowDuration != 120 {
		t.Errorf("target SlowDuration = %v, want 120", target.SlowDuration)
	}
}
