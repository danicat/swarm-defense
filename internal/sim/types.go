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

const (
	GridWidth       = 20
	GridHeight      = 12
	TileSize        = 32
	PlayfieldWidth  = GridWidth * TileSize  // 640
	PlayfieldHeight = GridHeight * TileSize // 384
	ScreenWidth     = 640
	ScreenHeight    = 480

	TickRate             = 60
	IntroCreditsTicks    = 5 * TickRate
	IntroVideoTicks      = 25 * TickRate
	IntroDurationTicks   = IntroCreditsTicks + IntroVideoTicks
	WinDurationTicks     = 12 * TickRate
	CreditsDurationTicks = 28 * TickRate
	BuildPhaseTicks      = 30 * TickRate
	SpawnIntervalTicks   = TickRate
	MaxWaves             = 10

	InitialGold       = 500
	InitialLives      = 20
	InitialBaseHealth = 100

	SpawnGridX = 0
	SpawnGridY = 5
	BaseGridX  = 19
	BaseGridY  = 5
)

type GameState int

const (
	StateIntro GameState = iota
	StateTitle
	StateOptions
	StateBuild
	StateAttack
	StateWin
	StateOver
	StateCredits
)

// ArtStyle selects between the Anime Pixel and Classic sprite sets.
type ArtStyle int

const (
	ArtStyleAnime ArtStyle = iota
	ArtStyleClassic
)

// String returns the human-readable menu label for the art style.
func (a ArtStyle) String() string {
	if a == ArtStyleClassic {
		return "CLASSIC"
	}
	return "ANIME PIXEL"
}

const (
	TitleMenuStart = iota
	TitleMenuOptions
	TitleMenuCredits
	TitleMenuCount
)

const (
	OptionsMenuArtStyle = iota
	OptionsMenuAudio
	OptionsMenuSpeed
	OptionsMenuReplayIntro
	OptionsMenuBack
	OptionsMenuCount
)

const (
	OverMenuRetry = iota
	OverMenuTitle
	OverMenuCount
)

type TileType int

const (
	TileEmpty TileType = iota
	TilePath
	TileObstacle
	TileBuilding
	TileEnemyBase
	TilePlayerBase
)

type UnitType int

const (
	UnitKnight UnitType = iota
	UnitArcher
	UnitMage
	UnitHealer
)

type BuildingType int

const (
	BldArrow BuildingType = iota
	BldCannon
	BldIce
	BldGoldMine
)

type EnemyType int

const (
	EnemyGoblin EnemyType = iota
	EnemyOrc
	EnemyTroll
	EnemyBat
	EnemyFireElem
	EnemyAssassin
	EnemyNecro
	EnemySkeleton
	EnemyDragonBoss
)

type ProjectileType int

const (
	ProjArrow ProjectileType = iota
	ProjCannonBall
	ProjIceShard
	ProjFireBall
	ProjMagicBall
	ProjHealBeam
)

type EventKind int

const (
	EventArrowShoot EventKind = iota
	EventExplosion
	EventIceFreeze
	EventGoldMineClick
	EventUnitHurt
	EventEnemyDeath
	EventBaseHurt
	EventWin
	EventGameOver
	EventNewHighScore
	EventBuildPlace
	EventSelectSlot
	EventInvalidPlace
	EventWaveStart
	EventCannonShoot
	EventIceShoot
	EventMageShoot
	EventHeal
	EventToggleMute
	EventSettingsChanged
)

type CatalogItem struct {
	Name       string
	Cost       int
	IsBuilding bool
	Type       int
}

var Catalog = [8]CatalogItem{
	{Name: "ARROW", Cost: 100, IsBuilding: true, Type: int(BldArrow)},
	{Name: "CANNON", Cost: 200, IsBuilding: true, Type: int(BldCannon)},
	{Name: "ICE", Cost: 150, IsBuilding: true, Type: int(BldIce)},
	{Name: "MINE", Cost: 120, IsBuilding: true, Type: int(BldGoldMine)},
	{Name: "KNIGHT", Cost: 120, IsBuilding: false, Type: int(UnitKnight)},
	{Name: "ARCHER", Cost: 100, IsBuilding: false, Type: int(UnitArcher)},
	{Name: "MAGE", Cost: 150, IsBuilding: false, Type: int(UnitMage)},
	{Name: "HEALER", Cost: 110, IsBuilding: false, Type: int(UnitHealer)},
}

type UnitSpec struct {
	MaxHealth float64
	Damage    float64
	Range     float64
}

var UnitSpecs = [4]UnitSpec{
	UnitKnight: {MaxHealth: 200, Damage: 20, Range: 40},
	UnitArcher: {MaxHealth: 100, Damage: 15, Range: 120},
	UnitMage:   {MaxHealth: 80, Damage: 25, Range: 100},
	UnitHealer: {MaxHealth: 80, Damage: -10, Range: 120}, // Negative damage heals
}

type BuildingSpec struct {
	MaxHealth     float64
	Damage        float64
	Range         float64
	CooldownTicks int
}

var BuildingSpecs = [4]BuildingSpec{
	BldArrow:    {MaxHealth: 300, Damage: 10, Range: 150, CooldownTicks: 30},
	BldCannon:   {MaxHealth: 300, Damage: 30, Range: 120, CooldownTicks: 90},
	BldIce:      {MaxHealth: 300, Damage: 5, Range: 100, CooldownTicks: 60},
	BldGoldMine: {MaxHealth: 300, Damage: 0, Range: 0, CooldownTicks: 300},
}

type EnemySpec struct {
	MaxHealth  float64
	Speed      float64
	Damage     float64
	GoldReward int
	IsStealth  bool
}

var EnemySpecs = [9]EnemySpec{
	EnemyGoblin:     {MaxHealth: 50, Speed: 2.0, Damage: 5, GoldReward: 15},
	EnemyOrc:        {MaxHealth: 100, Speed: 1.0, Damage: 10, GoldReward: 25},
	EnemyTroll:      {MaxHealth: 300, Speed: 0.5, Damage: 20, GoldReward: 40},
	EnemyBat:        {MaxHealth: 40, Speed: 1.5, Damage: 5, GoldReward: 30},
	EnemyFireElem:   {MaxHealth: 80, Speed: 1.2, Damage: 10, GoldReward: 50},
	EnemyAssassin:   {MaxHealth: 60, Speed: 2.5, Damage: 15, GoldReward: 60, IsStealth: true},
	EnemyNecro:      {MaxHealth: 120, Speed: 0.8, Damage: 15, GoldReward: 75},
	EnemySkeleton:   {MaxHealth: 30, Speed: 1.5, Damage: 5, GoldReward: 5},
	EnemyDragonBoss: {MaxHealth: 1500, Speed: 0.6, Damage: 50, GoldReward: 500},
}

type ProjectileSpec struct {
	Speed    float64
	IsSplash bool
	IsSlow   bool
}

var ProjectileSpecs = [6]ProjectileSpec{
	ProjArrow:      {Speed: 5.0},
	ProjCannonBall: {Speed: 3.0, IsSplash: true},
	ProjIceShard:   {Speed: 4.0, IsSlow: true},
	ProjFireBall:   {Speed: 4.0, IsSplash: true},
	ProjMagicBall:  {Speed: 4.0, IsSplash: true},
	ProjHealBeam:   {Speed: 6.0},
}

// Input captures a single tick of player actions, decoupled from any engine.
type Input struct {
	CursorGridX    int
	CursorGridY    int
	ClickPlayfield bool
	Cancel         bool // Right-click or Escape to deselect / go back
	SelectSlot     int  // -1 for no change, 0..7 to select a catalog slot
	ClickHUD       bool // true when SelectSlot came from a HUD click
	Confirm        bool // Enter or left-click confirm
	StartWave      bool // Space
	ToggleSpeed    bool // F or Tab to toggle 1x/2x speed
	MenuUp         bool // Up / W in menus
	MenuDown       bool // Down / S in menus
	MenuLeft       bool // Left / A in options
	MenuRight      bool // Right / D in options
	MenuHover      int  // -1 for none, or 0..N when mouse hovers a menu row
	MenuClick      int  // -1 for none, or 0..N when mouse clicks a menu row
}

// EmptyInput returns a neutral Input with no actions pressed.
func EmptyInput() Input {
	return Input{SelectSlot: -1, MenuHover: -1, MenuClick: -1}
}
