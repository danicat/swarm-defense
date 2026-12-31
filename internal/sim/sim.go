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
	"fmt"
	"math"
	"math/rand"
)

// Sim holds the complete, deterministic fixed-step game simulation state.
// It has zero dependencies on Ebitengine, wall-clock time, or OS I/O.
type Sim struct {
	State      GameState
	StateTicks int
	TotalTicks int

	Gold       int
	Lives      int
	Wave       int
	Score      int
	HighScore  int
	BaseHealth int
	GameSpeed  int // 1 or 2
	ArtStyle   ArtStyle

	TitleCursor   int
	OptionsCursor int
	OverCursor    int

	Grid [GridWidth][GridHeight]TileType

	SelectedCatalog int // -1 = none, 0..7 = Catalog index
	CursorX         int
	CursorY         int

	Units         []*Unit
	Buildings     []*Building
	Enemies       []*Enemy
	Projectiles   []*Projectile
	Particles     []*Particle
	FloatingTexts []*FloatingText

	SpawnQueue     []EnemyType
	WaveTotalCount int
	SpawnTicks     int
	WaveTicks      int

	ScreenShakeTicks int
	ScreenShakeMag   float64
	WaveBannerTicks  int
	WaveBannerText   string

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

// Reset restores the simulation to a fresh match at StateIntro while preserving
// HighScore and user settings (ArtStyle, GameSpeed).
func (s *Sim) Reset() {
	s.resetMatch()
	s.setState(StateIntro)
}

// ResetToTitle restores match state and opens the Title screen.
func (s *Sim) ResetToTitle() {
	s.resetMatch()
	s.TitleCursor = TitleMenuStart
	s.setState(StateTitle)
}

// ResetToBuild restores match state and begins Wave 1 build phase immediately.
func (s *Sim) ResetToBuild() {
	s.resetMatch()
	s.setState(StateBuild)
	s.WaveTicks = BuildPhaseTicks
	s.WaveBannerText = fmt.Sprintf("WAVE %d: %s", s.Wave, WaveName(s.Wave))
	s.WaveBannerTicks = 120
}

func (s *Sim) resetMatch() {
	s.rng = rand.New(rand.NewSource(s.seed))
	s.TotalTicks = 0
	s.Gold = InitialGold
	s.Lives = InitialLives
	s.Wave = 1
	s.Score = 0
	s.BaseHealth = InitialBaseHealth
	if s.GameSpeed != 2 {
		s.GameSpeed = 1
	}
	s.TitleCursor = TitleMenuStart
	s.OptionsCursor = OptionsMenuArtStyle
	s.OverCursor = OverMenuRetry
	s.SelectedCatalog = -1
	s.CursorX = 0
	s.CursorY = 0
	s.Units = nil
	s.Buildings = nil
	s.Enemies = nil
	s.Projectiles = nil
	s.Particles = nil
	s.FloatingTexts = nil
	s.SpawnQueue = nil
	s.WaveTotalCount = 0
	s.SpawnTicks = 0
	s.WaveTicks = 0
	s.ScreenShakeTicks = 0
	s.ScreenShakeMag = 0
	s.WaveBannerTicks = 0
	s.WaveBannerText = ""
	s.initGrid()
}

func (s *Sim) initGrid() {
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			s.Grid[x][y] = TileEmpty
		}
	}

	// Winding road: (0,5) -> (4,5) -> (4,2) -> (10,2) -> (10,9) -> (15,9) -> (15,5) -> (19,5)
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

	// Tactical terrain obstacles framing the valley without sealing sightlines.
	obstacles := [][2]int{
		{2, 0}, {2, 1}, {1, 9}, {2, 10},
		{7, 0}, {13, 1}, {17, 1}, {18, 2},
		{6, 10}, {7, 10}, {17, 9}, {18, 10},
		{0, 0}, {19, 0}, {0, 11}, {19, 11},
	}
	for _, ob := range obstacles {
		if s.Grid[ob[0]][ob[1]] == TileEmpty {
			s.Grid[ob[0]][ob[1]] = TileObstacle
		}
	}

	s.Grid[SpawnGridX][SpawnGridY] = TileEnemyBase
	s.Grid[BaseGridX][BaseGridY] = TilePlayerBase
}

func (s *Sim) addFloatingText(x, y float64, text string, rgba uint32) {
	if len(s.FloatingTexts) >= 32 {
		s.FloatingTexts = s.FloatingTexts[1:]
	}
	s.FloatingTexts = append(s.FloatingTexts, &FloatingText{
		X:       x,
		Y:       y,
		VY:      -0.6,
		Text:    text,
		MaxLife: 45,
		Color:   rgba,
	})
}

func (s *Sim) triggerShake(ticks int, mag float64) {
	if ticks > s.ScreenShakeTicks {
		s.ScreenShakeTicks = ticks
	}
	if mag > s.ScreenShakeMag {
		s.ScreenShakeMag = mag
	}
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
	s.TotalTicks++

	if s.ScreenShakeTicks > 0 {
		s.ScreenShakeTicks--
		if s.ScreenShakeTicks == 0 {
			s.ScreenShakeMag = 0
		}
	}
	if s.WaveBannerTicks > 0 {
		s.WaveBannerTicks--
	}

	if in.ToggleSpeed && (s.State == StateBuild || s.State == StateAttack) {
		if s.GameSpeed == 1 {
			s.GameSpeed = 2
		} else {
			s.GameSpeed = 1
		}
		s.emit(EventSelectSlot)
	}

	switch s.State {
	case StateIntro:
		if s.StateTicks >= IntroDurationTicks || in.Confirm || in.Cancel {
			s.TitleCursor = TitleMenuStart
			s.setState(StateTitle)
		}
	case StateTitle:
		s.updateTitleMenu(in)
	case StateOptions:
		s.updateOptionsMenu(in)
	case StateBuild:
		s.updateBuildPhase(in)
	case StateAttack:
		s.handlePlacementInput(in)
		s.updateAttackPhase()
	case StateWin:
		if s.StateTicks >= WinDurationTicks || in.Confirm || in.Cancel {
			s.setState(StateCredits)
		}
	case StateOver:
		s.updateGameOverMenu(in)
	case StateCredits:
		if s.StateTicks >= CreditsDurationTicks || in.Confirm || in.Cancel {
			s.ResetToTitle()
		}
	}

	return s.events
}

func (s *Sim) updateTitleMenu(in Input) {
	if in.MenuHover >= 0 && in.MenuHover < TitleMenuCount {
		s.TitleCursor = in.MenuHover
	}
	if in.MenuUp {
		s.TitleCursor = (s.TitleCursor + TitleMenuCount - 1) % TitleMenuCount
		s.emit(EventSelectSlot)
	}
	if in.MenuDown {
		s.TitleCursor = (s.TitleCursor + 1) % TitleMenuCount
		s.emit(EventSelectSlot)
	}
	activate := in.Confirm
	if in.MenuClick >= 0 && in.MenuClick < TitleMenuCount {
		s.TitleCursor = in.MenuClick
		activate = true
	}
	if !activate {
		return
	}
	s.emit(EventSelectSlot)
	switch s.TitleCursor {
	case TitleMenuStart:
		s.setState(StateBuild)
		s.WaveTicks = BuildPhaseTicks
		s.WaveBannerText = fmt.Sprintf("WAVE %d: %s", s.Wave, WaveName(s.Wave))
		s.WaveBannerTicks = 120
	case TitleMenuOptions:
		s.OptionsCursor = OptionsMenuArtStyle
		s.setState(StateOptions)
	case TitleMenuCredits:
		s.setState(StateCredits)
	}
}

func (s *Sim) updateOptionsMenu(in Input) {
	if in.Cancel {
		s.emit(EventSelectSlot)
		s.setState(StateTitle)
		return
	}
	if in.MenuHover >= 0 && in.MenuHover < OptionsMenuCount {
		s.OptionsCursor = in.MenuHover
	}
	if in.MenuUp {
		s.OptionsCursor = (s.OptionsCursor + OptionsMenuCount - 1) % OptionsMenuCount
		s.emit(EventSelectSlot)
	}
	if in.MenuDown {
		s.OptionsCursor = (s.OptionsCursor + 1) % OptionsMenuCount
		s.emit(EventSelectSlot)
	}
	activate := in.Confirm || in.MenuLeft || in.MenuRight
	if in.MenuClick >= 0 && in.MenuClick < OptionsMenuCount {
		s.OptionsCursor = in.MenuClick
		activate = true
	}
	if !activate {
		return
	}
	switch s.OptionsCursor {
	case OptionsMenuArtStyle:
		if s.ArtStyle == ArtStyleAnime {
			s.ArtStyle = ArtStyleClassic
		} else {
			s.ArtStyle = ArtStyleAnime
		}
		s.emit(EventSelectSlot)
		s.emit(EventSettingsChanged)
	case OptionsMenuAudio:
		s.emit(EventToggleMute)
		s.emit(EventSettingsChanged)
	case OptionsMenuSpeed:
		if s.GameSpeed == 1 {
			s.GameSpeed = 2
		} else {
			s.GameSpeed = 1
		}
		s.emit(EventSelectSlot)
		s.emit(EventSettingsChanged)
	case OptionsMenuReplayIntro:
		if in.Confirm || in.MenuClick == OptionsMenuReplayIntro {
			s.emit(EventSelectSlot)
			s.setState(StateIntro)
		}
	case OptionsMenuBack:
		if in.Confirm || in.MenuClick == OptionsMenuBack {
			s.emit(EventSelectSlot)
			s.setState(StateTitle)
		}
	}
}

func (s *Sim) updateGameOverMenu(in Input) {
	if in.MenuHover >= 0 && in.MenuHover < OverMenuCount {
		s.OverCursor = in.MenuHover
	}
	if in.MenuUp || in.MenuLeft {
		s.OverCursor = (s.OverCursor + OverMenuCount - 1) % OverMenuCount
		s.emit(EventSelectSlot)
	}
	if in.MenuDown || in.MenuRight {
		s.OverCursor = (s.OverCursor + 1) % OverMenuCount
		s.emit(EventSelectSlot)
	}
	activate := in.Confirm
	if in.MenuClick >= 0 && in.MenuClick < OverMenuCount {
		s.OverCursor = in.MenuClick
		activate = true
	}
	if !activate {
		return
	}
	s.emit(EventSelectSlot)
	if s.OverCursor == OverMenuRetry {
		s.ResetToBuild()
	} else {
		s.ResetToTitle()
	}
}

func (s *Sim) handlePlacementInput(in Input) {
	s.CursorX = in.CursorGridX
	s.CursorY = in.CursorGridY

	if in.Cancel {
		if s.SelectedCatalog >= 0 {
			s.SelectedCatalog = -1
			s.emit(EventSelectSlot)
		}
		return
	}

	if in.SelectSlot >= 0 && in.SelectSlot < len(Catalog) {
		s.SelectedCatalog = in.SelectSlot
		s.emit(EventSelectSlot)
	} else if in.ClickPlayfield {
		if !s.PlaceSelected(in.CursorGridX, in.CursorGridY) && s.SelectedCatalog >= 0 {
			s.emit(EventInvalidPlace)
		}
	}
}

func (s *Sim) updateBuildPhase(in Input) {
	s.WaveTicks--
	s.handlePlacementInput(in)

	// Gold mines continue producing during the build phase.
	for _, b := range s.Buildings {
		if b.Type == BldGoldMine {
			s.updateGoldMine(b)
		}
		if b.RecoilTicks > 0 {
			b.RecoilTicks--
		}
		if b.HitFlashTicks > 0 {
			b.HitFlashTicks--
		}
	}

	s.updateParticles()
	s.updateFloatingTexts()

	if s.WaveTicks <= 0 || in.StartWave {
		s.StartWave()
	}
}

// CanPlaceAt reports whether the currently selected catalog item can be placed at (gx, gy).
func (s *Sim) CanPlaceAt(gx, gy int) bool {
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
	if !item.IsBuilding {
		for _, u := range s.Units {
			if u.GridX == gx && u.GridY == gy {
				return false
			}
		}
	}
	return true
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

	cx := float64(gx*TileSize + TileSize/2)
	cy := float64(gy*TileSize + TileSize/2)

	if item.IsBuilding {
		// Ensure placing a building cannot seal off the path from spawn to base.
		s.Grid[gx][gy] = TileBuilding
		if FindPath(&s.Grid, SpawnGridX, SpawnGridY, BaseGridX, BaseGridY) == nil {
			s.Grid[gx][gy] = TileEmpty
			return false
		}
		s.Gold -= item.Cost
		b := NewBuilding(BuildingType(item.Type), gx, gy)
		b.RecoilTicks = 6
		s.Buildings = append(s.Buildings, b)
		s.emit(EventBuildPlace)
		for i := 0; i < 8; i++ {
			s.Particles = append(s.Particles, NewParticle(s.rng, cx, cy, 0xD8E4FFFF))
		}
		s.addFloatingText(cx, cy-12, fmt.Sprintf("-%dG", item.Cost), 0xFFD700FF)
		return true
	}

	// Prevent stacking multiple units on the same tile.
	for _, u := range s.Units {
		if u.GridX == gx && u.GridY == gy {
			return false
		}
	}
	s.Gold -= item.Cost
	u := NewUnit(UnitType(item.Type), gx, gy)
	u.RecoilTicks = 6
	s.Units = append(s.Units, u)
	s.emit(EventBuildPlace)
	for i := 0; i < 8; i++ {
		s.Particles = append(s.Particles, NewParticle(s.rng, cx, cy, 0x80FFFFFF))
	}
	s.addFloatingText(cx, cy-12, fmt.Sprintf("-%dG", item.Cost), 0xFFD700FF)
	return true
}

// WaveName returns a short display title for waveNum (1..MaxWaves).
func WaveName(waveNum int) string {
	names := [...]string{
		"",
		"SCOUT RAID",
		"ORC VANGUARD",
		"NIGHT WINGS",
		"IRON TROLLS",
		"EMBER SURGE",
		"SHADOW BLADES",
		"GRAVE MARCH",
		"INFERNO ASSAULT",
		"SIEGE HORDE",
		"DRAGON KING",
	}
	if waveNum >= 1 && waveNum < len(names) {
		return names[waveNum]
	}
	return "SWARM"
}

// WaveSpawnInterval returns the tick spacing between spawns for waveNum.
func WaveSpawnInterval(waveNum int) int {
	interval := 56 - (waveNum-1)*3
	if interval < 28 {
		interval = 28
	}
	return interval
}

// StartWave transitions into StateAttack and populates the spawn queue for the current wave.
func (s *Sim) StartWave() {
	s.setState(StateAttack)
	s.SpawnQueue = s.GenerateWave(s.Wave)
	s.WaveTotalCount = len(s.SpawnQueue)
	s.SpawnTicks = 20 // Fast first spawn for responsive wave start
	s.WaveBannerText = fmt.Sprintf("WAVE %d: %s", s.Wave, WaveName(s.Wave))
	s.WaveBannerTicks = 120
	s.emit(EventWaveStart)
	if s.Wave == MaxWaves {
		s.triggerShake(18, 4.0)
	}
}

// GenerateWave builds the enemy sequence for waveNum (1..MaxWaves).
func (s *Sim) GenerateWave(waveNum int) []EnemyType {
	switch waveNum {
	case 1:
		return repeatEnemies(EnemyGoblin, 6)
	case 2:
		return concatEnemies(
			repeatEnemies(EnemyGoblin, 4),
			repeatEnemies(EnemyOrc, 2),
			repeatEnemies(EnemyGoblin, 2),
			repeatEnemies(EnemyOrc, 1),
		)
	case 3:
		return concatEnemies(
			repeatEnemies(EnemyGoblin, 4),
			repeatEnemies(EnemyBat, 3),
			repeatEnemies(EnemyOrc, 3),
			repeatEnemies(EnemyBat, 1),
		)
	case 4:
		return concatEnemies(
			repeatEnemies(EnemyOrc, 3),
			repeatEnemies(EnemyTroll, 1),
			repeatEnemies(EnemyGoblin, 4),
			repeatEnemies(EnemyTroll, 1),
		)
	case 5:
		return concatEnemies(
			repeatEnemies(EnemyFireElem, 2),
			repeatEnemies(EnemyOrc, 4),
			repeatEnemies(EnemyFireElem, 2),
			repeatEnemies(EnemyGoblin, 4),
		)
	case 6:
		return concatEnemies(
			repeatEnemies(EnemyAssassin, 2),
			repeatEnemies(EnemyBat, 4),
			repeatEnemies(EnemyOrc, 4),
			repeatEnemies(EnemyAssassin, 2),
		)
	case 7:
		return concatEnemies(
			repeatEnemies(EnemyNecro, 1),
			repeatEnemies(EnemyOrc, 4),
			repeatEnemies(EnemyNecro, 2),
			repeatEnemies(EnemyTroll, 2),
		)
	case 8:
		return concatEnemies(
			repeatEnemies(EnemyFireElem, 3),
			repeatEnemies(EnemyAssassin, 3),
			repeatEnemies(EnemyNecro, 2),
			repeatEnemies(EnemyFireElem, 2),
		)
	case 9:
		return concatEnemies(
			repeatEnemies(EnemyTroll, 2),
			repeatEnemies(EnemyNecro, 2),
			repeatEnemies(EnemyFireElem, 4),
			repeatEnemies(EnemyBat, 5),
			repeatEnemies(EnemyTroll, 1),
		)
	case MaxWaves:
		return concatEnemies(
			repeatEnemies(EnemyOrc, 2),
			repeatEnemies(EnemyBat, 3),
			repeatEnemies(EnemyFireElem, 2),
			[]EnemyType{EnemyDragonBoss},
		)
	default:
		count := waveNum * 5
		if count < 5 {
			count = 5
		}
		return repeatEnemies(EnemyGoblin, count)
	}
}

func repeatEnemies(t EnemyType, n int) []EnemyType {
	out := make([]EnemyType, n)
	for i := range out {
		out[i] = t
	}
	return out
}

func concatEnemies(groups ...[]EnemyType) []EnemyType {
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	out := make([]EnemyType, 0, total)
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func (s *Sim) spawnEnemy(t EnemyType) {
	startX := float64(SpawnGridX*TileSize + TileSize/2)
	startY := float64(SpawnGridY*TileSize + TileSize/2)
	s.Enemies = append(s.Enemies, NewEnemy(t, startX, startY))
	if t == EnemyDragonBoss {
		s.triggerShake(20, 5.0)
		s.addFloatingText(startX+32, startY-16, "DRAGON BOSS!", 0xFF4040FF)
	}
}

func (s *Sim) updateAttackPhase() {
	if len(s.SpawnQueue) > 0 {
		s.SpawnTicks--
		if s.SpawnTicks <= 0 {
			s.spawnEnemy(s.SpawnQueue[0])
			s.SpawnQueue = s.SpawnQueue[1:]
			s.SpawnTicks = WaveSpawnInterval(s.Wave)
		}
	} else if len(s.Enemies) == 0 {
		bonusGold := 40 + s.Wave*15
		bonusScore := s.Wave * 100
		s.Gold += bonusGold
		s.Score += bonusScore
		s.Wave++
		if s.Wave > MaxWaves {
			s.setState(StateWin)
			s.emit(EventWin)
			s.recordHighScore()
			return
		}
		s.setState(StateBuild)
		s.WaveTicks = BuildPhaseTicks
		s.WaveBannerText = fmt.Sprintf("CLEAR! +%dG", bonusGold)
		s.WaveBannerTicks = 120
		s.emit(EventGoldMineClick)
		return
	}

	s.updateUnits()
	s.updateBuildings()
	s.updateEnemies()
	s.updateProjectiles()
	s.updateParticles()
	s.updateFloatingTexts()
}

func (s *Sim) updateGoldMine(b *Building) {
	b.MineTimer++
	if b.MineTimer >= BuildingSpecs[BldGoldMine].CooldownTicks {
		s.Gold += 10
		s.Score += 5
		b.RecoilTicks = 8
		s.emit(EventGoldMineClick)
		s.addFloatingText(b.X, b.Y-14, "+10G", 0xFFD700FF)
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
		if u.HitFlashTicks > 0 {
			u.HitFlashTicks--
		}
		if u.RecoilTicks > 0 {
			u.RecoilTicks--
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

		if u.Target != nil {
			u.Direction = directionFromDelta(u.Target.X-u.X, u.Target.Y-u.Y)
		}

		if u.Target != nil && u.AttackCooldown <= 0 {
			switch u.Type {
			case UnitKnight:
				u.Target.Health -= u.Damage
				u.Target.HitFlashTicks = 6
				u.RecoilTicks = 8
				u.AttackCooldown = TickRate
				s.emit(EventUnitHurt)
				for i := 0; i < 5; i++ {
					s.Particles = append(s.Particles, NewParticle(s.rng, u.Target.X, u.Target.Y, 0xFFE880FF))
				}
			case UnitArcher:
				s.Projectiles = append(s.Projectiles, NewProjectile(ProjArrow, u.X, u.Y, u.Target.X, u.Target.Y, u.Target, nil, u.Damage))
				u.RecoilTicks = 6
				u.AttackCooldown = TickRate
				s.emit(EventArrowShoot)
			case UnitMage:
				s.Projectiles = append(s.Projectiles, NewProjectile(ProjMagicBall, u.X, u.Y, u.Target.X, u.Target.Y, u.Target, nil, u.Damage))
				u.RecoilTicks = 8
				u.AttackCooldown = TickRate
				s.emit(EventMageShoot)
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
				u.RecoilTicks = 6
				u.AttackCooldown = TickRate
				s.emit(EventHeal)
			} else if healTargetBld != nil {
				healTargetBld.Health = math.Min(healTargetBld.MaxHealth, healTargetBld.Health-u.Damage)
				u.RecoilTicks = 6
				u.AttackCooldown = TickRate
				s.emit(EventHeal)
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
		if b.HitFlashTicks > 0 {
			b.HitFlashTicks--
		}
		if b.RecoilTicks > 0 {
			b.RecoilTicks--
		}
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
			var ev EventKind
			switch b.Type {
			case BldArrow:
				pType = ProjArrow
				ev = EventArrowShoot
			case BldCannon:
				pType = ProjCannonBall
				ev = EventCannonShoot
			case BldIce:
				pType = ProjIceShard
				ev = EventIceShoot
			}
			b.ShootTimer = BuildingSpecs[b.Type].CooldownTicks
			b.RecoilTicks = 8
			s.Projectiles = append(s.Projectiles, NewProjectile(pType, b.X, b.Y, target.X, target.Y, target, nil, b.Damage))
			s.emit(ev)
		}
	}
}

func (s *Sim) updateEnemies() {
	baseX := float64(BaseGridX*TileSize + TileSize/2)
	baseY := float64(BaseGridY*TileSize + TileSize/2)

	var activeEnemies []*Enemy
	for _, e := range s.Enemies {
		if e.HitFlashTicks > 0 {
			e.HitFlashTicks--
		}
		if e.Path == nil && e.Type != EnemyBat {
			e.Path = FindPath(&s.Grid, SpawnGridX, SpawnGridY, BaseGridX, BaseGridY)
		}

		reachedBase := s.stepEnemy(e, baseX, baseY, &activeEnemies)
		if reachedBase {
			s.BaseHealth -= int(e.Damage)
			s.emit(EventBaseHurt)
			s.triggerShake(12, 4.0)
			s.addFloatingText(baseX-16, baseY-16, fmt.Sprintf("-%d HP", int(e.Damage)), 0xFF4040FF)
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
			s.addFloatingText(e.X, e.Y-12, fmt.Sprintf("+%dG", e.GoldReward), 0xFFD700FF)
			burstCount := 14
			burstColor := uint32(0xFFE8A0FF)
			if e.Type == EnemyDragonBoss {
				burstCount = 36
				burstColor = uint32(0xFF6020FF)
				s.triggerShake(24, 6.0)
			}
			for i := 0; i < burstCount; i++ {
				s.Particles = append(s.Particles, NewParticle(s.rng, e.X, e.Y, burstColor))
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
			p.Target.HitFlashTicks = 5
			if p.IsSlow {
				p.Target.SlowDuration = 120
				for i := 0; i < 6; i++ {
					s.Particles = append(s.Particles, NewParticle(s.rng, p.Target.X, p.Target.Y, 0x80F0FFFF))
				}
			}
			if p.IsSplash {
				s.triggerShake(8, 2.5)
				for _, e := range s.Enemies {
					if e != p.Target && Distance(p.Target.X, p.Target.Y, e.X, e.Y) < 64 {
						e.Health -= p.Damage * 0.5
						e.HitFlashTicks = 4
					}
				}
				for i := 0; i < 12; i++ {
					s.Particles = append(s.Particles, NewParticle(s.rng, p.Target.X, p.Target.Y, 0xFFA520FF))
				}
			}
		} else if p.TargetUnit != nil {
			if p.Type == ProjHealBeam {
				p.TargetUnit.Health = math.Min(p.TargetUnit.MaxHealth, p.TargetUnit.Health-p.Damage)
				for i := 0; i < 4; i++ {
					s.Particles = append(s.Particles, NewParticle(s.rng, p.TargetUnit.X, p.TargetUnit.Y, 0x40FF80FF))
				}
			} else {
				p.TargetUnit.Health -= p.Damage
				p.TargetUnit.HitFlashTicks = 6
				if p.IsSplash {
					s.triggerShake(8, 2.5)
					for _, u := range s.Units {
						if u != p.TargetUnit && Distance(p.TargetUnit.X, p.TargetUnit.Y, u.X, u.Y) < 64 {
							u.Health -= p.Damage * 0.5
							u.HitFlashTicks = 4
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
		part.VX *= 0.94
		part.VY *= 0.94
		part.Life++
		if part.Life < part.MaxLife {
			active = append(active, part)
		}
	}
	s.Particles = active
}

func (s *Sim) updateFloatingTexts() {
	active := s.FloatingTexts[:0]
	for _, ft := range s.FloatingTexts {
		ft.Y += ft.VY
		ft.Life++
		if ft.Life < ft.MaxLife {
			active = append(active, ft)
		}
	}
	s.FloatingTexts = active
}
