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
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"swarm-defense/internal/assets"
	"swarm-defense/internal/sim"
)

var (
	colorBg          = color.RGBA{0x10, 0x14, 0x20, 0xff}
	colorPanel       = color.RGBA{0x14, 0x19, 0x28, 0xff}
	colorCard        = color.RGBA{0x1e, 0x26, 0x3b, 0xff}
	colorCardBorder  = color.RGBA{0x38, 0x46, 0x66, 0xff}
	colorText        = color.RGBA{0xe8, 0xee, 0xf8, 0xff}
	colorTextMuted   = color.RGBA{0x8c, 0x9b, 0xb8, 0xff}
	colorHighlight   = color.RGBA{0x48, 0xe5, 0xff, 0xff}
	colorRed         = color.RGBA{0xff, 0x52, 0x5c, 0xff}
	colorGreen       = color.RGBA{0x4c, 0xe6, 0x8a, 0xff}
	colorGold        = color.RGBA{0xff, 0xd4, 0x47, 0xff}
	colorShadow      = color.NRGBA{0x06, 0x08, 0x0e, 0x70}
	colorOverlayDim  = color.NRGBA{0x0a, 0x0e, 0x18, 0xc8}
	colorBannerBg    = color.NRGBA{0x10, 0x16, 0x26, 0xd8}
	colorGridLine    = color.NRGBA{0x80, 0xa8, 0xd8, 0x32}
	colorRoadEdge    = color.NRGBA{0x18, 0x20, 0x12, 0x55}
	colorRangeHint   = color.NRGBA{0x48, 0xe5, 0xff, 0x68}
	colorRangeFill   = color.NRGBA{0x48, 0xe5, 0xff, 0x1c}
	colorValidTint   = color.NRGBA{0x4c, 0xe6, 0x8a, 0x44}
	colorInvalidTint = color.NRGBA{0xff, 0x52, 0x5c, 0x50}
)

var pixelFont = map[rune][]string{
	'A': {".###.", "#...#", "#####", "#...#", "#...#"},
	'B': {"####.", "#...#", "####.", "#...#", "####."},
	'C': {".###.", "#...#", "#....", "#...#", ".###."},
	'D': {"####.", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "####.", "#....", "#####"},
	'F': {"#####", "#....", "####.", "#....", "#...."},
	'G': {".###.", "#....", "#.###", "#...#", ".###."},
	'H': {"#...#", "#...#", "#####", "#...#", "#...#"},
	'I': {"#####", "..#..", "..#..", "..#..", "#####"},
	'J': {"..###", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "###..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "####.", "#....", "#...."},
	'Q': {".###.", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "####.", "#..#.", "#...#"},
	'S': {".####", "#....", ".###.", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", ".#.#.", "..#..", ".#.#.", "#...#"},
	'Y': {"#...#", ".#.#.", "..#..", "..#..", "..#.."},
	'Z': {"#####", "...#.", "..#..", ".#...", "#####"},
	'0': {".###.", "#..##", "#.#.#", "##..#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "...#.", "..#..", "#####"},
	'3': {"#####", "...#.", ".###.", "...#.", "#####"},
	'4': {"#...#", "#...#", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "####."},
	'6': {".###.", "#....", "####.", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#..."},
	'8': {".###.", "#...#", ".###.", "#...#", ".###."},
	'9': {".###.", "#...#", ".####", "....#", ".###."},
	' ': {".....", ".....", ".....", ".....", "....."},
	'.': {".....", ".....", ".....", ".....", "..#.."},
	',': {".....", ".....", ".....", "..#..", ".#..."},
	'!': {"..#..", "..#..", "..#..", ".....", "..#.."},
	'?': {".###.", "#...#", "...#.", "..#..", "..#.."},
	':': {".....", "..#..", ".....", "..#..", "....."},
	'-': {".....", ".....", "#####", ".....", "....."},
	'+': {".....", "..#..", "#####", "..#..", "....."},
	'/': {"....#", "...#.", "..#..", ".#...", "#...."},
	'(': {"..#..", ".#...", ".#...", ".#...", "..#.."},
	')': {"..#..", "...#.", "...#.", "...#.", "..#.."},
	'[': {".###.", ".#...", ".#...", ".#...", ".###."},
	']': {".###.", "...#.", "...#.", "...#.", ".###."},
}

// DrawText draws crisp retro pixel text at (x, y) with a subtle 1px drop shadow.
func DrawText(screen *ebiten.Image, text string, x, y, scale int, c color.Color) {
	drawTextRaw(screen, text, x+scale, y+scale, scale, color.NRGBA{0, 0, 0, 160})
	drawTextRaw(screen, text, x, y, scale, c)
}

func drawTextRaw(screen *ebiten.Image, text string, x, y, scale int, c color.Color) {
	text = strings.ToUpper(text)
	startX := float32(x)
	startY := float32(y)
	s := float32(scale)

	for _, char := range text {
		matrix, ok := pixelFont[char]
		if !ok {
			matrix = pixelFont[' ']
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 5; col++ {
				if matrix[row][col] == '#' {
					vector.FillRect(screen, startX+float32(col)*s, startY+float32(row)*s, s, s, c, false)
				}
			}
		}
		startX += 6 * s
	}
}

func MeasureText(text string, scale int) (width, height int) {
	if len(text) == 0 {
		return 0, 5 * scale
	}
	return (len(text)*6 - 1) * scale, 5 * scale
}

// DrawTextCentered centers text horizontally around cx.
func DrawTextCentered(screen *ebiten.Image, text string, cx, y, scale int, c color.Color) {
	w, _ := MeasureText(text, scale)
	DrawText(screen, text, cx-w/2, y, scale, c)
}

// DrawUI renders the current game state with zero per-frame image allocations.
func DrawUI(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, sounds *SoundSystem, op *ebiten.DrawImageOptions) {
	switch s.State {
	case sim.StateIntro:
		drawIntro(screen, s, sprites, op)
	case sim.StateTitle:
		drawTitle(screen, s, sprites, op)
	case sim.StateBuild, sim.StateAttack:
		drawGameEntities(screen, s, sprites, op)
		drawGridOverlay(screen, s)
		drawBossBar(screen, s)
		drawWaveBanner(screen, s)
		drawGameHUD(screen, s, sprites, sounds, op)
	case sim.StateWin:
		drawGameEntities(screen, s, sprites, op)
		drawWin(screen, s)
	case sim.StateOver:
		drawGameEntities(screen, s, sprites, op)
		drawGameOver(screen, s)
	}
}

func drawClip(screen *ebiten.Image, clip *assets.SpriteClip, frame *ebiten.Image, x, y float64, flipX bool, op *ebiten.DrawImageOptions) {
	if clip == nil || frame == nil {
		return
	}
	op.GeoM.Reset()
	if flipX {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(clip.FrameWidth), 0)
	}
	op.GeoM.Translate(x, y)
	screen.DrawImage(frame, op)
}

func drawIntro(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	drawGameEntities(screen, s, sprites, op)
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorOverlayDim, false)

	elapsed := float64(s.StateTicks) / float64(sim.TickRate)
	scrollY := 270 - int(elapsed*42)
	if scrollY < 130 {
		scrollY = 130
	}

	vector.FillRect(screen, 80, 95, 480, 260, colorPanel, false)
	vector.StrokeRect(screen, 80, 95, 480, 260, 2, colorHighlight, false)

	DrawTextCentered(screen, "DANICAT ARCADE", 320, scrollY, 2, colorGold)
	DrawTextCentered(screen, "SWARM DEFENSE", 320, scrollY+36, 4, colorHighlight)
	DrawTextCentered(screen, "HOLD THE VALLEY ROAD", 320, scrollY+96, 2, colorText)
	DrawTextCentered(screen, "SURVIVE 10 WAVES AND SLAY THE DRAGON", 320, scrollY+124, 1, colorTextMuted)
	DrawTextCentered(screen, "PRESS ENTER OR CLICK TO SKIP", 320, 400, 2, colorHighlight)
}

func drawTitle(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	drawGameEntities(screen, s, sprites, op)
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorOverlayDim, false)

	// Center arcade title card
	vector.FillRect(screen, 72, 64, 496, 336, colorPanel, false)
	vector.StrokeRect(screen, 72, 64, 496, 336, 2, colorHighlight, false)
	vector.StrokeRect(screen, 78, 70, 484, 324, 1, colorCardBorder, false)

	glow := uint8(170 + 85*math.Sin(float64(s.StateTicks)*0.08))
	titleColor := color.RGBA{0x30, glow, 0xff, 0xff}

	DrawTextCentered(screen, "DANICAT ARCADE", 320, 86, 2, colorGold)
	DrawTextCentered(screen, "SWARM DEFENSE", 320, 118, 4, titleColor)

	// Animated hero & boss sprite showcase
	if sprites != nil {
		op.ColorScale.Reset()
		drawClip(screen, sprites.Units[sim.UnitKnight], sprites.Units[sim.UnitKnight].FrameForTick(s.TotalTicks), 164, 186, false, op)
		drawClip(screen, sprites.Units[sim.UnitArcher], sprites.Units[sim.UnitArcher].FrameForTick(s.TotalTicks), 214, 186, false, op)
		drawClip(screen, sprites.Units[sim.UnitMage], sprites.Units[sim.UnitMage].FrameForTick(s.TotalTicks), 264, 186, false, op)
		drawClip(screen, sprites.Enemies[sim.EnemyDragonBoss], sprites.Enemies[sim.EnemyDragonBoss].FrameForTick(s.TotalTicks), 356, 168, true, op)
	}

	DrawTextCentered(screen, fmt.Sprintf("HIGH SCORE: %d", s.HighScore), 320, 256, 2, colorGold)
	DrawTextCentered(screen, "1-8: SELECT  CLICK: PLACE  SPACE: WAVE", 320, 294, 1, colorTextMuted)
	DrawTextCentered(screen, "RIGHT-CLICK: CANCEL  F: 2X SPEED  M: MUTE", 320, 310, 1, colorTextMuted)

	if s.StateTicks%60 < 38 {
		DrawTextCentered(screen, "PRESS ENTER OR CLICK TO PLAY", 320, 350, 2, colorGreen)
	}
}

func drawGameHUD(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, sounds *SoundSystem, op *ebiten.DrawImageOptions) {
	// Main bottom dock
	vector.FillRect(screen, 0, sim.PlayfieldHeight, sim.ScreenWidth, sim.ScreenHeight-sim.PlayfieldHeight, colorPanel, false)
	accent := colorHighlight
	phaseTitle := "BUILD"
	if s.State == sim.StateAttack {
		accent = colorRed
		phaseTitle = "ATTACK"
	}
	vector.FillRect(screen, 0, sim.PlayfieldHeight, sim.ScreenWidth, 2, accent, false)

	// Left status card: phase, gold, lives, base HP
	vector.FillRect(screen, 6, 392, 142, 82, colorCard, false)
	vector.StrokeRect(screen, 6, 392, 142, 82, 1, colorCardBorder, false)

	if s.State == sim.StateBuild {
		secs := (s.WaveTicks + sim.TickRate - 1) / sim.TickRate
		DrawText(screen, fmt.Sprintf("%s %02dS", phaseTitle, secs), 14, 398, 1, accent)
	} else {
		DrawText(screen, fmt.Sprintf("%s W%d/%d", phaseTitle, s.Wave, sim.MaxWaves), 14, 398, 1, accent)
	}

	DrawText(screen, fmt.Sprintf("GOLD: %d", s.Gold), 14, 412, 1, colorGold)
	DrawText(screen, fmt.Sprintf("LIVES: %d", s.Lives), 14, 426, 1, colorRed)
	DrawText(screen, fmt.Sprintf("WAVE: %d/%d", s.Wave, sim.MaxWaves), 14, 440, 1, colorText)

	// Compact Base HP bar inside left card
	hpPct := float32(s.BaseHealth) / float32(sim.InitialBaseHealth)
	if hpPct < 0 {
		hpPct = 0
	}
	if hpPct > 1 {
		hpPct = 1
	}
	DrawText(screen, "HP", 14, 456, 1, colorTextMuted)
	vector.FillRect(screen, 32, 456, 108, 8, color.RGBA{0x32, 0x10, 0x14, 0xff}, false)
	vector.FillRect(screen, 32, 456, 108*hpPct, 8, colorRed, false)
	vector.StrokeRect(screen, 32, 456, 108, 8, 1, colorCardBorder, false)

	// Center catalog slots (available in both Build and Attack phases)
	for i, item := range sim.Catalog {
		x := hudCatalogX + i*hudSlotStride
		y := hudCatalogY
		canAfford := s.Gold >= item.Cost

		vector.FillRect(screen, float32(x), float32(y), hudSlotSize, hudSlotSize, colorCard, false)
		borderCol := colorCardBorder
		if s.SelectedCatalog == i {
			borderCol = colorHighlight
		}
		vector.StrokeRect(screen, float32(x), float32(y), hudSlotSize, hudSlotSize, 1, borderCol, false)

		if sprites != nil {
			var clip *assets.SpriteClip
			if item.IsBuilding {
				clip = sprites.Buildings[sim.BuildingType(item.Type)]
			} else {
				clip = sprites.Units[sim.UnitType(item.Type)]
			}
			if clip != nil {
				op.ColorScale.Reset()
				if !canAfford {
					op.ColorScale.Scale(0.45, 0.45, 0.5, 0.85)
				}
				frame := clip.FrameAt(0)
				if s.SelectedCatalog == i {
					frame = clip.FrameForTick(s.TotalTicks)
				}
				drawClip(screen, clip, frame, float64(x+2), float64(y+2), false, op)
				op.ColorScale.Reset()
			}
		}

		if s.SelectedCatalog == i {
			vector.StrokeRect(screen, float32(x-2), float32(y-2), hudSlotSize+4, hudSlotSize+4, 2, colorHighlight, false)
		}

		// Key hotkey badge in top-left corner of slot
		DrawText(screen, fmt.Sprintf("%d", i+1), x+2, y+2, 1, colorTextMuted)

		// Name and cost below slot
		costColor := colorGold
		if !canAfford {
			costColor = colorRed
		}
		DrawTextCentered(screen, item.Name, x+hudSlotSize/2, y+hudSlotSize+4, 1, colorText)
		DrawTextCentered(screen, fmt.Sprintf("%d", item.Cost), x+hudSlotSize/2, y+hudSlotSize+14, 1, costColor)
	}

	// Right status card: score, wave progress / launch CTA, speed & audio toggles
	vector.FillRect(screen, 514, 392, 120, 82, colorCard, false)
	vector.StrokeRect(screen, 514, 392, 120, 82, 1, colorCardBorder, false)

	DrawText(screen, fmt.Sprintf("SCR %d", s.Score), 522, 398, 1, colorText)

	if s.State == sim.StateBuild {
		DrawText(screen, "SPACE: GO!", 522, 416, 1, colorGreen)
		DrawText(screen, "RMB: CLEAR", 522, 430, 1, colorTextMuted)
	} else {
		DrawText(screen, "WAVE PROG", 522, 414, 1, colorTextMuted)
		wavePct := float32(1)
		if s.WaveTotalCount > 0 {
			remaining := len(s.SpawnQueue) + len(s.Enemies)
			done := s.WaveTotalCount - remaining
			if done < 0 {
				done = 0
			}
			wavePct = float32(done) / float32(s.WaveTotalCount)
		}
		if wavePct < 0 {
			wavePct = 0
		}
		if wavePct > 1 {
			wavePct = 1
		}
		vector.FillRect(screen, 522, 426, 104, 10, color.RGBA{0x10, 0x2c, 0x1a, 0xff}, false)
		vector.FillRect(screen, 522, 426, 104*wavePct, 10, colorGreen, false)
		vector.StrokeRect(screen, 522, 426, 104, 10, 1, colorCardBorder, false)
	}

	speedLabel := "1X [F]"
	speedCol := colorTextMuted
	if s.GameSpeed == 2 {
		speedLabel = "2X [F]"
		speedCol = colorGold
	}
	DrawText(screen, speedLabel, 522, 446, 1, speedCol)

	muteLabel := "SND [M]"
	muteCol := colorGreen
	if sounds != nil && sounds.IsMuted() {
		muteLabel = "MUTE[M]"
		muteCol = colorRed
	}
	DrawText(screen, muteLabel, 522, 460, 1, muteCol)
}

func drawGridOverlay(screen *ebiten.Image, s *sim.Sim) {
	showGrid := s.State == sim.StateBuild || s.SelectedCatalog >= 0
	if !showGrid {
		return
	}

	for x := 0; x <= sim.GridWidth; x++ {
		vector.StrokeLine(screen, float32(x*sim.TileSize), 0, float32(x*sim.TileSize), sim.PlayfieldHeight, 1, colorGridLine, false)
	}
	for y := 0; y <= sim.GridHeight; y++ {
		vector.StrokeLine(screen, 0, float32(y*sim.TileSize), sim.PlayfieldWidth, float32(y*sim.TileSize), 1, colorGridLine, false)
	}

	if s.CursorX >= 0 && s.CursorX < sim.GridWidth && s.CursorY >= 0 && s.CursorY < sim.GridHeight {
		cx, cy := float32(s.CursorX*sim.TileSize), float32(s.CursorY*sim.TileSize)

		if s.SelectedCatalog >= 0 && s.SelectedCatalog < len(sim.Catalog) {
			valid := s.CanPlaceAt(s.CursorX, s.CursorY)
			fillCol := colorInvalidTint
			strokeCol := colorRed
			if valid {
				fillCol = colorValidTint
				strokeCol = colorGreen
			}
			vector.FillRect(screen, cx, cy, sim.TileSize, sim.TileSize, fillCol, false)
			vector.StrokeRect(screen, cx, cy, sim.TileSize, sim.TileSize, 2, strokeCol, false)

			item := sim.Catalog[s.SelectedCatalog]
			var r float32
			if item.IsBuilding {
				r = float32(sim.BuildingSpecs[sim.BuildingType(item.Type)].Range)
			} else {
				r = float32(sim.UnitSpecs[sim.UnitType(item.Type)].Range)
			}
			if r > 0 {
				vector.FillCircle(screen, cx+16, cy+16, r, colorRangeFill, true)
				vector.StrokeCircle(screen, cx+16, cy+16, r, 1, colorRangeHint, true)
			}
		} else {
			vector.StrokeRect(screen, cx, cy, sim.TileSize, sim.TileSize, 1, colorHighlight, false)
		}
	}
}

func drawBossBar(screen *ebiten.Image, s *sim.Sim) {
	for _, e := range s.Enemies {
		if e.Type == sim.EnemyDragonBoss {
			pct := float32(e.Health / e.MaxHealth)
			if pct < 0 {
				pct = 0
			}
			vector.FillRect(screen, 140, 8, 360, 22, colorBannerBg, false)
			vector.StrokeRect(screen, 140, 8, 360, 22, 1, colorRed, false)
			DrawText(screen, "DRAGON KING", 148, 12, 1, colorGold)
			vector.FillRect(screen, 226, 13, 266, 10, color.RGBA{0x38, 0x0a, 0x0e, 0xff}, false)
			vector.FillRect(screen, 226, 13, 266*pct, 10, colorRed, false)
			return
		}
	}
}

func drawWaveBanner(screen *ebiten.Image, s *sim.Sim) {
	if s.WaveBannerTicks <= 0 || s.WaveBannerText == "" {
		return
	}
	w, _ := MeasureText(s.WaveBannerText, 2)
	boxW := float32(w + 32)
	boxX := float32(sim.ScreenWidth)/2 - boxW/2
	boxY := float32(38)
	vector.FillRect(screen, boxX, boxY, boxW, 28, colorBannerBg, false)
	vector.StrokeRect(screen, boxX, boxY, boxW, 28, 2, colorGold, false)
	DrawTextCentered(screen, s.WaveBannerText, sim.ScreenWidth/2, int(boxY)+9, 2, colorGold)
}

func drawWin(screen *ebiten.Image, s *sim.Sim) {
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorOverlayDim, false)
	vector.FillRect(screen, 96, 74, 448, 326, colorPanel, false)
	vector.StrokeRect(screen, 96, 74, 448, 326, 2, colorGold, false)

	DrawTextCentered(screen, "VICTORY!", 320, 104, 5, colorGold)
	DrawTextCentered(screen, "THE VALLEY STANDS", 320, 162, 2, colorGreen)
	DrawTextCentered(screen, fmt.Sprintf("FINAL SCORE: %d", s.Score), 320, 210, 2, colorText)
	DrawTextCentered(screen, fmt.Sprintf("HIGH SCORE: %d", s.HighScore), 320, 240, 2, colorGold)
	DrawTextCentered(screen, fmt.Sprintf("GOLD REMAINING: %d", s.Gold), 320, 270, 2, colorTextMuted)

	if s.StateTicks%60 < 38 {
		DrawTextCentered(screen, "PRESS ENTER OR CLICK TO PLAY AGAIN", 320, 342, 2, colorHighlight)
	}
}

func drawGameOver(screen *ebiten.Image, s *sim.Sim) {
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.NRGBA{0x24, 0x06, 0x0a, 0xd4}, false)
	vector.FillRect(screen, 96, 74, 448, 326, colorPanel, false)
	vector.StrokeRect(screen, 96, 74, 448, 326, 2, colorRed, false)

	DrawTextCentered(screen, "GAME OVER", 320, 104, 5, colorRed)
	DrawTextCentered(screen, "THE CITADEL HAS FALLEN", 320, 162, 2, colorText)
	DrawTextCentered(screen, fmt.Sprintf("FINAL SCORE: %d", s.Score), 320, 210, 2, colorGold)
	DrawTextCentered(screen, fmt.Sprintf("WAVE REACHED: %d/%d", s.Wave, sim.MaxWaves), 320, 240, 2, colorText)
	DrawTextCentered(screen, fmt.Sprintf("HIGH SCORE: %d", s.HighScore), 320, 270, 2, colorTextMuted)

	if s.StateTicks%60 < 38 {
		DrawTextCentered(screen, "PRESS ENTER OR CLICK TO RETRY", 320, 342, 2, colorHighlight)
	}
}

func drawGameEntities(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	if sprites == nil {
		return
	}

	// Deterministic screen shake offset during impacts
	var shakeX, shakeY float64
	if s.ScreenShakeTicks > 0 && s.ScreenShakeMag > 0 {
		phase := float64(s.TotalTicks) * 1.9
		shakeX = math.Sin(phase) * s.ScreenShakeMag
		shakeY = math.Cos(phase*1.3) * s.ScreenShakeMag
	}

	// Layer 1: Terrain & road figure-ground layering
	op.ColorScale.Reset()
	for x := 0; x < sim.GridWidth; x++ {
		for y := 0; y < sim.GridHeight; y++ {
			px := float64(x*sim.TileSize) + shakeX
			py := float64(y*sim.TileSize) + shakeY

			// Always lay down grass underneath so alpha edges blend cleanly
			grassClip := sprites.GrassA
			if (x+y)%2 == 1 {
				grassClip = sprites.GrassB
			}
			drawClip(screen, grassClip, grassClip.FrameAt(0), px, py, false, op)

			switch s.Grid[x][y] {
			case sim.TilePath:
				drawClip(screen, sprites.Path, sprites.Path.FrameAt(0), px, py, false, op)
				// Subtle edge border where road meets grass
				if y > 0 && s.Grid[x][y-1] != sim.TilePath && s.Grid[x][y-1] != sim.TileEnemyBase && s.Grid[x][y-1] != sim.TilePlayerBase {
					vector.FillRect(screen, float32(px), float32(py), sim.TileSize, 2, colorRoadEdge, false)
				}
				if y < sim.GridHeight-1 && s.Grid[x][y+1] != sim.TilePath && s.Grid[x][y+1] != sim.TileEnemyBase && s.Grid[x][y+1] != sim.TilePlayerBase {
					vector.FillRect(screen, float32(px), float32(py+sim.TileSize-2), sim.TileSize, 2, colorRoadEdge, false)
				}
			case sim.TileObstacle:
				vector.FillRect(screen, float32(px+4), float32(py+24), 24, 6, colorShadow, false)
				drawClip(screen, sprites.Obstacle, sprites.Obstacle.FrameAt(0), px, py, false, op)
			case sim.TileBuilding:
				drawClip(screen, sprites.Foundation, sprites.Foundation.FrameAt(0), px, py, false, op)
			case sim.TileEnemyBase:
				drawClip(screen, sprites.Path, sprites.Path.FrameAt(0), px, py, false, op)
				drawClip(screen, sprites.EnemyBase, sprites.EnemyBase.FrameForTick(s.TotalTicks), px, py, false, op)
			case sim.TilePlayerBase:
				drawClip(screen, sprites.Path, sprites.Path.FrameAt(0), px, py, false, op)
				drawClip(screen, sprites.PlayerBase, sprites.PlayerBase.FrameForTick(s.TotalTicks), px, py, false, op)
			}
		}
	}

	// Layer 2: Buildings with recoil kick and health bars
	for _, b := range s.Buildings {
		clip := sprites.Buildings[b.Type]
		if clip == nil {
			continue
		}
		px := float64(b.GridX*sim.TileSize) + shakeX
		py := float64(b.GridY*sim.TileSize) + shakeY
		if b.RecoilTicks > 0 {
			py -= float64(b.RecoilTicks) * 0.35
		}
		op.ColorScale.Reset()
		if b.HitFlashTicks > 0 {
			op.ColorScale.Scale(1.8, 1.8, 1.8, 1.0)
		}
		drawClip(screen, clip, clip.FrameForTick(s.TotalTicks+b.GridX*7), px, py, false, op)
		op.ColorScale.Reset()

		if b.Health < b.MaxHealth {
			drawHealthBar(screen, px+4, py-5, 24, 3, b.Health/b.MaxHealth)
		}
	}

	// Layer 3: Units with drop shadows, directional flip, recoil, and hit flash
	for _, u := range s.Units {
		clip := sprites.Units[u.Type]
		if clip == nil {
			continue
		}
		px := u.X - float64(clip.FrameWidth)/2 + shakeX
		py := u.Y - float64(clip.FrameHeight)/2 + shakeY
		vector.FillRect(screen, float32(u.X-9+shakeX), float32(u.Y+10+shakeY), 18, 5, colorShadow, false)

		if u.RecoilTicks > 0 {
			py -= float64(u.RecoilTicks) * 0.35
		}
		op.ColorScale.Reset()
		if u.HitFlashTicks > 0 {
			op.ColorScale.Scale(1.9, 1.9, 1.9, 1.0)
		}
		drawClip(screen, clip, clip.FrameAt(u.AnimFrame), px, py, u.Direction == 2, op)
		op.ColorScale.Reset()

		if u.Health < u.MaxHealth {
			drawHealthBar(screen, u.X-12+shakeX, u.Y-18+shakeY, 24, 3, u.Health/u.MaxHealth)
		}
	}

	// Layer 4: Enemies with shadows, stealth alpha, slow frost tint, and hit flash
	for _, e := range s.Enemies {
		clip := sprites.Enemies[e.Type]
		if clip == nil {
			continue
		}
		halfW := float64(clip.FrameWidth) / 2
		halfH := float64(clip.FrameHeight) / 2
		px := e.X - halfW + shakeX
		py := e.Y - halfH + shakeY

		shadowW := float32(18)
		shadowY := float32(e.Y + 10 + shakeY)
		if e.Type == sim.EnemyDragonBoss {
			shadowW = 42
			shadowY = float32(e.Y + 24 + shakeY)
		}
		vector.FillRect(screen, float32(e.X+shakeX)-shadowW/2, shadowY, shadowW, 6, colorShadow, false)

		op.ColorScale.Reset()
		if e.IsStealth {
			op.ColorScale.ScaleAlpha(0.55)
		}
		if e.SlowDuration > 0 {
			op.ColorScale.Scale(0.65, 0.95, 1.4, 1.0)
		}
		if e.HitFlashTicks > 0 {
			op.ColorScale.Scale(2.0, 2.0, 2.0, 1.0)
		}
		drawClip(screen, clip, clip.FrameAt(e.AnimFrame), px, py, e.Direction == 2, op)
		op.ColorScale.Reset()

		if e.Health < e.MaxHealth && e.Type != sim.EnemyDragonBoss {
			drawHealthBar(screen, e.X-12+shakeX, e.Y-halfH-4+shakeY, 24, 3, e.Health/e.MaxHealth)
		}
	}

	// Layer 5: Rotated projectiles
	op.ColorScale.Reset()
	for _, p := range s.Projectiles {
		clip := sprites.Projectiles[p.Type]
		if clip == nil {
			continue
		}
		frame := clip.FrameForTick(s.TotalTicks)
		if frame == nil {
			continue
		}
		tx, ty := p.TargetX, p.TargetY
		if p.Target != nil {
			tx, ty = p.Target.X, p.Target.Y
		} else if p.TargetUnit != nil {
			tx, ty = p.TargetUnit.X, p.TargetUnit.Y
		}
		angle := math.Atan2(ty-p.Y, tx-p.X)
		halfW := float64(clip.FrameWidth) / 2
		halfH := float64(clip.FrameHeight) / 2

		op.GeoM.Reset()
		op.GeoM.Translate(-halfW, -halfH)
		op.GeoM.Rotate(angle)
		op.GeoM.Translate(p.X+shakeX, p.Y+shakeY)
		screen.DrawImage(frame, op)
	}

	// Layer 6: Particles with alpha fade
	for _, part := range s.Particles {
		alphaFrac := 1.0 - float64(part.Life)/float64(part.MaxLife)
		if alphaFrac < 0 {
			alphaFrac = 0
		}
		a := uint8(float64(part.Color&0xFF) * alphaFrac)
		c := color.NRGBA{
			R: uint8((part.Color >> 24) & 0xFF),
			G: uint8((part.Color >> 16) & 0xFF),
			B: uint8((part.Color >> 8) & 0xFF),
			A: a,
		}
		sz := part.Size
		if sz < 2 {
			sz = 2
		}
		vector.FillRect(screen, float32(part.X+shakeX)-sz/2, float32(part.Y+shakeY)-sz/2, sz, sz, c, false)
	}

	// Layer 7: Floating text popups
	for _, ft := range s.FloatingTexts {
		alphaFrac := 1.0 - float64(ft.Life)/float64(ft.MaxLife)
		if alphaFrac < 0 {
			alphaFrac = 0
		}
		a := uint8(float64(ft.Color&0xFF) * alphaFrac)
		c := color.NRGBA{
			R: uint8((ft.Color >> 24) & 0xFF),
			G: uint8((ft.Color >> 16) & 0xFF),
			B: uint8((ft.Color >> 8) & 0xFF),
			A: a,
		}
		DrawTextCentered(screen, ft.Text, int(ft.X+shakeX), int(ft.Y+shakeY), 1, c)
	}
}

func drawHealthBar(screen *ebiten.Image, x, y, w, h float64, percent float64) {
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}
	vector.FillRect(screen, float32(x-1), float32(y-1), float32(w+2), float32(h+2), color.RGBA{0x0c, 0x0e, 0x16, 0xff}, false)
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{0x44, 0x10, 0x14, 0xff}, false)
	barCol := colorGreen
	if percent < 0.35 {
		barCol = colorRed
	} else if percent < 0.65 {
		barCol = colorGold
	}
	vector.FillRect(screen, float32(x), float32(y), float32(w*percent), float32(h), barCol, false)
}
