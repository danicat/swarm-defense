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
	"testing"
)

func TestGenerateWaveAndStartWave(t *testing.T) {
	s := New(1, 0)
	s.State = StateBuild
	s.Wave = 3

	wave3 := s.GenerateWave(3)
	if len(wave3) == 0 {
		t.Fatalf("GenerateWave(3) returned empty wave")
	}
	seenTypes := map[EnemyType]bool{}
	for w := 1; w <= MaxWaves; w++ {
		for _, e := range s.GenerateWave(w) {
			seenTypes[e] = true
		}
	}
	for _, want := range []EnemyType{
		EnemyGoblin, EnemyOrc, EnemyTroll, EnemyBat,
		EnemyFireElem, EnemyAssassin, EnemyNecro, EnemyDragonBoss,
	} {
		if !seenTypes[want] {
			t.Errorf("waves 1..%d missing enemy archetype %v", MaxWaves, want)
		}
	}

	wave10 := s.GenerateWave(10)
	if len(wave10) == 0 || wave10[len(wave10)-1] != EnemyDragonBoss {
		t.Fatalf("GenerateWave(10) = %v, want final enemy EnemyDragonBoss", wave10)
	}

	s.StartWave()
	if s.State != StateAttack {
		t.Errorf("StartWave() state = %v, want StateAttack", s.State)
	}
	if len(s.SpawnQueue) != len(wave3) || s.WaveTotalCount != len(wave3) {
		t.Errorf("StartWave() spawnQueue=%d waveTotal=%d, want %d/%d",
			len(s.SpawnQueue), s.WaveTotalCount, len(wave3), len(wave3))
	}
}

func TestFindPathFollowsRoad(t *testing.T) {
	s := New(1, 0)
	path := FindPath(&s.Grid, SpawnGridX, SpawnGridY, BaseGridX, BaseGridY)
	if len(path) == 0 {
		t.Fatalf("FindPath() on default map returned empty path")
	}
	for i, step := range path {
		tile := s.Grid[step[0]][step[1]]
		if tile != TilePath && tile != TilePlayerBase && tile != TileEnemyBase {
			t.Errorf("path[%d] = %v is tile %v, want road/base tile", i, step, tile)
		}
	}
}

func TestResetRestoresFullStateAndGrid(t *testing.T) {
	s := New(42, 777)
	s.State = StateOver
	s.Gold = 12
	s.Lives = 0
	s.Wave = 8
	s.Score = 900
	s.BaseHealth = 15
	s.SelectedCatalog = 2
	s.Grid[2][2] = TileBuilding
	s.Enemies = []*Enemy{NewEnemy(EnemyGoblin, 16, 16)}
	s.Buildings = []*Building{NewBuilding(BldArrow, 2, 2)}
	s.Units = []*Unit{NewUnit(UnitKnight, 3, 3)}
	s.Projectiles = []*Projectile{NewProjectile(ProjArrow, 0, 0, 10, 10, nil, nil, 10)}
	s.Particles = []*Particle{NewParticle(s.rng, 0, 0, 0xFFFFFFFF)}
	s.SpawnQueue = []EnemyType{EnemyGoblin}

	s.Reset()

	if s.State != StateIntro {
		t.Errorf("Reset() state = %v, want StateIntro", s.State)
	}
	if s.Gold != InitialGold || s.Lives != InitialLives || s.Wave != 1 || s.Score != 0 || s.BaseHealth != InitialBaseHealth {
		t.Errorf("Reset() metrics = (gold=%d, lives=%d, wave=%d, score=%d, baseHP=%d)",
			s.Gold, s.Lives, s.Wave, s.Score, s.BaseHealth)
	}
	if s.HighScore != 777 {
		t.Errorf("Reset() HighScore = %d, want 777 preserved", s.HighScore)
	}
	if s.SelectedCatalog != -1 {
		t.Errorf("Reset() SelectedCatalog = %d, want -1", s.SelectedCatalog)
	}
	if s.Grid[2][2] != TileEmpty {
		t.Errorf("Reset() did not restore grid tile (2,2) to TileEmpty")
	}
	if s.Grid[SpawnGridX][SpawnGridY] != TileEnemyBase || s.Grid[BaseGridX][BaseGridY] != TilePlayerBase {
		t.Errorf("Reset() did not restore spawn/base tiles")
	}
	if len(s.Enemies) != 0 || len(s.Buildings) != 0 || len(s.Units) != 0 ||
		len(s.Projectiles) != 0 || len(s.Particles) != 0 || len(s.SpawnQueue) != 0 {
		t.Errorf("Reset() did not clear entity slices and spawn queue")
	}
}

func TestFindPath(t *testing.T) {
	var grid [GridWidth][GridHeight]TileType
	grid[0][5] = TileEnemyBase
	grid[19][5] = TilePlayerBase

	path := FindPath(&grid, 0, 5, 19, 5)
	if len(path) == 0 {
		t.Fatalf("FindPath() on open grid returned empty path")
	}
	if last := path[len(path)-1]; last != [2]int{19, 5} {
		t.Errorf("FindPath() end = %v, want [19 5]", last)
	}

	// Block the entire column 10 with obstacles to verify blocked path returns nil.
	for y := 0; y < GridHeight; y++ {
		grid[10][y] = TileObstacle
	}
	if blocked := FindPath(&grid, 0, 5, 19, 5); blocked != nil {
		t.Errorf("FindPath() on blocked grid = %v, want nil", blocked)
	}
}

func TestPlacementRulesAndPathBlockingGuard(t *testing.T) {
	s := New(1, 0)
	s.State = StateBuild
	s.Gold = 5000

	// Cannot stack two units on the same tile.
	s.SelectedCatalog = 4 // Knight
	if !s.PlaceSelected(1, 1) {
		t.Fatalf("first unit placement at (1,1) failed")
	}
	if s.PlaceSelected(1, 1) {
		t.Errorf("second unit placement at (1,1) should be rejected")
	}

	// Seal column 1 except (1,0), then verify placing a building on (1,0) is rejected.
	for y := 1; y < GridHeight; y++ {
		s.Grid[1][y] = TileObstacle
	}
	s.SelectedCatalog = 0 // Arrow tower
	if s.PlaceSelected(1, 0) {
		t.Errorf("building placement that seals the path should be rejected")
	}
	if s.Grid[1][0] != TileEmpty {
		t.Errorf("rejected building placement left grid mutated: %v", s.Grid[1][0])
	}
}

func TestBuildingGoldMineAndTargeting(t *testing.T) {
	s := New(1, 0)
	s.State = StateAttack
	s.SpawnQueue = []EnemyType{EnemyGoblin}
	s.SpawnTicks = 9999

	mine := NewBuilding(BldGoldMine, 2, 2)
	s.Buildings = []*Building{mine}
	startGold := s.Gold

	for i := 0; i < BuildingSpecs[BldGoldMine].CooldownTicks; i++ {
		s.updateBuildings()
	}
	if s.Gold-startGold != 10 {
		t.Errorf("BldGoldMine earned %d gold, want 10", s.Gold-startGold)
	}

	tower := NewBuilding(BldArrow, 5, 5)
	s.Buildings = []*Building{tower}
	farStealth := NewEnemy(EnemyAssassin, tower.X+100, tower.Y)
	s.Enemies = []*Enemy{farStealth}
	s.updateBuildings()
	if len(s.Projectiles) != 0 {
		t.Errorf("BldArrow targeted stealthed assassin beyond 64px")
	}

	nearEnemy := NewEnemy(EnemyGoblin, tower.X+32, tower.Y)
	s.Enemies = []*Enemy{nearEnemy}
	s.updateBuildings()
	if len(s.Projectiles) != 1 || s.Projectiles[0].Type != ProjArrow {
		t.Errorf("BldArrow spawned %d projectiles, want 1 ProjArrow", len(s.Projectiles))
	}
}

func TestUnitCombatHealingAndDeathRemoval(t *testing.T) {
	s := New(1, 0)
	knight := NewUnit(UnitKnight, 3, 3)
	goblin := NewEnemy(EnemyGoblin, knight.X+16, knight.Y)
	startHP := goblin.Health

	s.Units = []*Unit{knight}
	s.Enemies = []*Enemy{goblin}
	s.updateUnits()
	if goblin.Health >= startHP {
		t.Errorf("UnitKnight did not damage enemy in range (hp=%v, start=%v)", goblin.Health, startHP)
	}

	healer := NewUnit(UnitHealer, 3, 3)
	damagedTower := NewBuilding(BldArrow, 4, 3)
	damagedTower.Health = 200
	s.Units = []*Unit{healer}
	s.Buildings = []*Building{damagedTower}
	s.Enemies = nil
	s.updateUnits()
	if damagedTower.Health != 210 {
		t.Errorf("UnitHealer healed building to %v, want 210", damagedTower.Health)
	}

	// Dead units should be removed on the next update.
	healer.Health = 0
	s.updateUnits()
	if len(s.Units) != 0 {
		t.Errorf("dead unit was not removed; len(Units) = %d", len(s.Units))
	}
}

func TestEnemyMovementAndProjectileHit(t *testing.T) {
	s := New(1, 0)
	bat := NewEnemy(EnemyBat, 100, 100)
	reached := false
	var spawned []*Enemy
	for i := 0; i < 200 && !reached; i++ {
		reached = s.stepEnemy(bat, 120, 100, &spawned)
	}
	if !reached {
		t.Errorf("EnemyBat did not reach base")
	}

	target := NewEnemy(EnemyOrc, 10, 10)
	s.Enemies = []*Enemy{target}
	ice := NewProjectile(ProjIceShard, 10, 10, 10, 10, target, nil, 15)
	if !s.stepProjectile(ice) {
		t.Errorf("ProjIceShard did not hit target at same coordinates")
	}
	if target.Health != target.MaxHealth-15 {
		t.Errorf("target health after hit = %v, want %v", target.Health, target.MaxHealth-15)
	}
	if target.SlowDuration != 120 {
		t.Errorf("target SlowDuration = %d, want 120", target.SlowDuration)
	}
}

func TestHighScoreOnlyUpdatesWhenHigher(t *testing.T) {
	s := New(1, 500)
	s.Score = 200
	s.events = nil
	s.recordHighScore()
	if s.HighScore != 500 || len(s.events) != 0 {
		t.Errorf("lower score overwrote HighScore=%d or emitted events=%v", s.HighScore, s.events)
	}

	s.Score = 900
	s.recordHighScore()
	if s.HighScore != 900 || len(s.events) != 1 || s.events[0] != EventNewHighScore {
		t.Errorf("higher score did not update HighScore=%d or emit EventNewHighScore (%v)", s.HighScore, s.events)
	}
}

// TestHeadlessProgressionLossAndDeterminism verifies that an undefended match
// deterministically progresses through Intro -> Title -> Build -> Attack -> Over
// and produces bit-for-bit identical results across two runs with the same seed.
func TestHeadlessProgressionLossAndDeterminism(t *testing.T) {
	runLoss := func(seed int64) (GameState, int, int, int, int) {
		s := New(seed, 0)
		// Use 2 lives so an undefended run reaches StateOver within the first few waves.
		s.Lives = 2
		// Advance through Intro by waiting out IntroDurationTicks.
		for i := 0; i < IntroDurationTicks; i++ {
			s.Step(EmptyInput())
		}
		if s.State != StateTitle {
			t.Fatalf("after intro ticks, state = %v, want StateTitle", s.State)
		}

		// Confirm on title screen to enter Build phase.
		in := EmptyInput()
		in.Confirm = true
		s.Step(in)
		if s.State != StateBuild {
			t.Fatalf("after title confirm, state = %v, want StateBuild", s.State)
		}

		// Keep starting waves immediately without placing defenses until Game Over.
		const maxTicks = 120000
		ticks := 0
		for ticks < maxTicks && s.State != StateOver {
			stepIn := EmptyInput()
			if s.State == StateBuild {
				stepIn.StartWave = true
			}
			s.Step(stepIn)
			ticks++
		}
		return s.State, s.Wave, s.Lives, s.Score, ticks
	}

	state1, wave1, lives1, score1, ticks1 := runLoss(12345)
	state2, wave2, lives2, score2, ticks2 := runLoss(12345)

	if state1 != StateOver {
		t.Fatalf("undefended run ended in state %v after %d ticks, want StateOver", state1, ticks1)
	}
	if lives1 != 0 {
		t.Errorf("lives at StateOver = %d, want 0", lives1)
	}
	if state1 != state2 || wave1 != wave2 || lives1 != lives2 || score1 != score2 || ticks1 != ticks2 {
		t.Errorf("non-deterministic loss run: (%v,%d,%d,%d,%d) vs (%v,%d,%d,%d,%d)",
			state1, wave1, lives1, score1, ticks1, state2, wave2, lives2, score2, ticks2)
	}
}

// TestHeadlessProgressionVictory verifies that a defended match deterministically
// clears all 10 waves (including the Dragon Boss) and reaches StateWin with a new high score.
func TestHeadlessProgressionVictory(t *testing.T) {
	runWin := func(seed int64) (GameState, int, int, int, bool) {
		s := New(seed, 0)
		// Skip intro with Confirm, then start from Title with Confirm.
		confirm := EmptyInput()
		confirm.Confirm = true
		s.Step(confirm) // Intro -> Title
		s.Step(confirm) // Title -> Build
		if s.State != StateBuild {
			t.Fatalf("state = %v, want StateBuild", s.State)
		}

		// Candidate empty build slots near the central path corridor.
		buildSpots := [][2]int{
			{2, 4}, {3, 4}, {5, 4}, {6, 4}, {7, 4}, {8, 4},
			{2, 6}, {3, 6}, {5, 6}, {6, 6}, {7, 6}, {8, 6},
			{12, 4}, {13, 4}, {14, 4}, {12, 6}, {13, 6}, {14, 6},
		}
		spotIdx := 0
		sawHighScoreEvent := false

		const maxTicks = 120000
		for tick := 0; tick < maxTicks && s.State != StateWin && s.State != StateOver; tick++ {
			in := EmptyInput()
			if s.State == StateBuild {
				// Place Arrow towers (slot 0, cost 100) while we have gold and spots.
				if s.Gold >= Catalog[0].Cost && spotIdx < len(buildSpots) {
					if s.SelectedCatalog != 0 {
						in.SelectSlot = 0
					} else {
						in.CursorGridX = buildSpots[spotIdx][0]
						in.CursorGridY = buildSpots[spotIdx][1]
						in.ClickPlayfield = true
						spotIdx++
					}
				} else {
					in.StartWave = true
				}
			}
			for _, ev := range s.Step(in) {
				if ev == EventNewHighScore {
					sawHighScoreEvent = true
				}
			}
		}
		return s.State, s.Wave, s.Score, s.HighScore, sawHighScoreEvent
	}

	state1, wave1, score1, hi1, ev1 := runWin(99)
	state2, wave2, score2, hi2, ev2 := runWin(99)

	if state1 != StateWin {
		t.Fatalf("defended run ended in state %v (wave %d, score %d), want StateWin", state1, wave1, score1)
	}
	if score1 <= 0 || hi1 != score1 || !ev1 {
		t.Errorf("victory scoring invalid: score=%d highScore=%d sawHighScoreEvent=%v", score1, hi1, ev1)
	}
	if state1 != state2 || wave1 != wave2 || score1 != score2 || hi1 != hi2 || ev1 != ev2 {
		t.Errorf("non-deterministic victory run")
	}
}

func TestMenusOptionsArtStyleAndCreditsFlow(t *testing.T) {
	s := New(7, 0)
	if s.ArtStyle != ArtStyleAnime {
		t.Fatalf("default ArtStyle = %v, want ArtStyleAnime", s.ArtStyle)
	}

	// Skip intro -> Title
	confirm := EmptyInput()
	confirm.Confirm = true
	s.Step(confirm)
	if s.State != StateTitle {
		t.Fatalf("state = %v, want StateTitle", s.State)
	}

	// Move down to OPTIONS and confirm
	down := EmptyInput()
	down.MenuDown = true
	s.Step(down)
	if s.TitleCursor != TitleMenuOptions {
		t.Fatalf("TitleCursor = %d, want %d", s.TitleCursor, TitleMenuOptions)
	}
	s.Step(confirm)
	if s.State != StateOptions {
		t.Fatalf("state = %v, want StateOptions", s.State)
	}

	// Toggle ArtStyle to Classic
	right := EmptyInput()
	right.MenuRight = true
	evs := s.Step(right)
	if s.ArtStyle != ArtStyleClassic {
		t.Fatalf("ArtStyle = %v, want ArtStyleClassic", s.ArtStyle)
	}
	sawChanged := false
	for _, ev := range evs {
		if ev == EventSettingsChanged {
			sawChanged = true
		}
	}
	if !sawChanged {
		t.Errorf("toggling ArtStyle did not emit EventSettingsChanged")
	}

	// Replay Intro from Options
	clickReplay := EmptyInput()
	clickReplay.MenuClick = OptionsMenuReplayIntro
	s.Step(clickReplay)
	if s.State != StateIntro {
		t.Fatalf("after Replay Intro, state = %v, want StateIntro", s.State)
	}

	// Win -> Credits -> Title
	s.setState(StateWin)
	s.Step(confirm)
	if s.State != StateCredits {
		t.Fatalf("after Win confirm, state = %v, want StateCredits", s.State)
	}
	s.Step(confirm)
	if s.State != StateTitle {
		t.Fatalf("after Credits confirm, state = %v, want StateTitle", s.State)
	}

	// Game Over -> Retry -> Build (preserving ArtStyle)
	s.setState(StateOver)
	s.OverCursor = OverMenuRetry
	s.Step(confirm)
	if s.State != StateBuild {
		t.Fatalf("after Over retry, state = %v, want StateBuild", s.State)
	}
	if s.ArtStyle != ArtStyleClassic {
		t.Errorf("ArtStyle after retry = %v, want ArtStyleClassic preserved", s.ArtStyle)
	}
}
