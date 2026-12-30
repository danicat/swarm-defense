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

	"swarm-defense/internal/sim"
)

var (
	colorBg        = color.RGBA{0x10, 0x10, 0x18, 0xff}
	colorText      = color.RGBA{0xe0, 0xe0, 0xe0, 0xff}
	colorHighlight = color.RGBA{0x00, 0xff, 0xff, 0xff}
	colorRed       = color.RGBA{0xff, 0x40, 0x40, 0xff}
	colorGreen     = color.RGBA{0x40, 0xff, 0x40, 0xff}
	colorGold      = color.RGBA{0xff, 0xd7, 0x00, 0xff}
	colorPanel     = color.RGBA{0x20, 0x20, 0x30, 0xff}
	colorGrid      = color.RGBA{0x40, 0x40, 0x50, 0x80}
	colorRangeHint = color.NRGBA{0x00, 0xff, 0xff, 0x64}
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
}

// DrawText draws retro pixel text at (x, y). scale is the pixel size multiplier.
func DrawText(screen *ebiten.Image, text string, x, y, scale int, c color.Color) {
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
	return len(text) * 6 * scale, 5 * scale
}

// DrawTextCentered centers text horizontally around cx.
func DrawTextCentered(screen *ebiten.Image, text string, cx, y, scale int, c color.Color) {
	w, _ := MeasureText(text, scale)
	DrawText(screen, text, cx-w/2, y, scale, c)
}

func DrawUI(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem) {
	switch s.State {
	case sim.StateIntro:
		drawIntro(screen, s)
	case sim.StateTitle:
		drawTitle(screen, s)
	case sim.StateBuild:
		drawGameEntities(screen, s, sprites)
		drawBuildHUD(screen, s, sprites)
		drawGridOverlay(screen, s)
	case sim.StateAttack:
		drawGameEntities(screen, s, sprites)
		drawAttackHUD(screen, s)
		drawGridOverlay(screen, s)
	case sim.StateWin:
		drawWin(screen, s)
	case sim.StateOver:
		drawGameOver(screen, s)
	}
}

func drawIntro(screen *ebiten.Image, s *sim.Sim) {
	screen.Fill(colorBg)
	elapsed := float64(s.StateTicks) / float64(sim.TickRate)
	scrollY := 480 - int(elapsed*80)

	DrawTextCentered(screen, "EPIC TOWER DEFENSE", 320, scrollY, 3, colorHighlight)
	DrawTextCentered(screen, "A SWARM OF ENEMIES APPROACHES", 320, scrollY+60, 2, colorText)
	DrawTextCentered(screen, "DEFEND YOUR BASE", 320, scrollY+100, 2, colorText)
	DrawTextCentered(screen, "BUILD TOWERS TO SURVIVE", 320, scrollY+140, 2, colorText)
	DrawTextCentered(screen, "PRESS ENTER TO SKIP", 320, 420, 2, colorHighlight)
}

func drawTitle(screen *ebiten.Image, s *sim.Sim) {
	screen.Fill(colorBg)

	glow := uint8(160 + 95*math.Sin(float64(s.StateTicks)*0.08))
	titleColor := color.RGBA{0, glow, 255, 255}

	DrawTextCentered(screen, "SWARM DEFENSE", 320, 100, 4, titleColor)
	DrawTextCentered(screen, fmt.Sprintf("HIGH SCORE: %d", s.HighScore), 320, 250, 2, colorGold)

	if s.StateTicks%60 < 30 {
		DrawTextCentered(screen, "PRESS ENTER TO START", 320, 350, 2, colorHighlight)
	}
}

func drawHUDPanel(screen *ebiten.Image, title string, accent color.Color, s *sim.Sim) {
	vector.FillRect(screen, 0, sim.PlayfieldHeight, sim.ScreenWidth, sim.ScreenHeight-sim.PlayfieldHeight, colorPanel, false)
	vector.StrokeRect(screen, 0, sim.PlayfieldHeight, sim.ScreenWidth, sim.ScreenHeight-sim.PlayfieldHeight, 2, accent, false)

	DrawText(screen, title, 10, 394, 2, accent)
	DrawText(screen, fmt.Sprintf("GOLD: %d", s.Gold), 10, 420, 2, colorGold)
	DrawText(screen, fmt.Sprintf("LIVES: %d", s.Lives), 10, 440, 2, colorRed)
	DrawText(screen, fmt.Sprintf("WAVE: %d", s.Wave), 10, 460, 2, colorText)
}

func drawBuildHUD(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem) {
	drawHUDPanel(screen, "BUILD PHASE", colorHighlight, s)

	for i, item := range sim.Catalog {
		x := hudCatalogX + i*hudSlotStride
		y := hudCatalogY

		vector.FillRect(screen, float32(x), float32(y), hudSlotSize, hudSlotSize, color.RGBA{30, 30, 45, 255}, false)
		vector.StrokeRect(screen, float32(x), float32(y), hudSlotSize, hudSlotSize, 1, color.RGBA{60, 60, 80, 255}, false)

		var spriteImg *ebiten.Image
		if item.IsBuilding {
			spriteImg = sprites.Buildings[sim.BuildingType(item.Type)]
		} else {
			spriteImg = sprites.Units[sim.UnitType(item.Type)][0][0]
		}
		if spriteImg != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x), float64(y))
			screen.DrawImage(spriteImg, op)
		}

		if s.SelectedCatalog == i {
			vector.StrokeRect(screen, float32(x-2), float32(y-2), hudSlotSize+4, hudSlotSize+4, 2, colorHighlight, false)
		}

		DrawTextCentered(screen, item.Name, x+hudSlotSize/2, y+hudSlotSize+4, 1, colorText)
		DrawTextCentered(screen, fmt.Sprintf("%d", item.Cost), x+hudSlotSize/2, y+hudSlotSize+13, 1, colorGold)
	}

	DrawText(screen, "SPACE: START", 545, 400, 1, colorGreen)
	DrawText(screen, "1-8: SELECT", 545, 415, 1, colorText)
	DrawText(screen, "CLICK HUD SLOT", 545, 435, 1, colorHighlight)
	DrawText(screen, "CLICK MAP GRD", 545, 450, 1, colorHighlight)
}

func drawAttackHUD(screen *ebiten.Image, s *sim.Sim) {
	drawHUDPanel(screen, "ATTACK PHASE", colorRed, s)
	DrawText(screen, fmt.Sprintf("SCORE: %d", s.Score), 200, 394, 2, colorText)

	DrawText(screen, "BASE HP", 200, 420, 2, colorText)
	hpPercent := float32(s.BaseHealth) / float32(sim.InitialBaseHealth)
	if hpPercent < 0 {
		hpPercent = 0
	}
	vector.FillRect(screen, 200, 440, 150, 15, color.RGBA{50, 0, 0, 255}, false)
	vector.FillRect(screen, 200, 440, 150*hpPercent, 15, colorRed, false)

	DrawText(screen, "WAVE PROG", 400, 420, 2, colorText)
	wavePercent := float32(1)
	if s.WaveTotalCount > 0 {
		wavePercent = 1.0 - float32(len(s.SpawnQueue))/float32(s.WaveTotalCount)
	}
	if wavePercent < 0 {
		wavePercent = 0
	}
	if wavePercent > 1 {
		wavePercent = 1
	}
	vector.FillRect(screen, 400, 440, 150, 15, color.RGBA{0, 50, 0, 255}, false)
	vector.FillRect(screen, 400, 440, 150*wavePercent, 15, colorGreen, false)
}

func drawGridOverlay(screen *ebiten.Image, s *sim.Sim) {
	for x := 0; x <= sim.GridWidth; x++ {
		vector.StrokeLine(screen, float32(x*sim.TileSize), 0, float32(x*sim.TileSize), sim.PlayfieldHeight, 1, colorGrid, false)
	}
	for y := 0; y <= sim.GridHeight; y++ {
		vector.StrokeLine(screen, 0, float32(y*sim.TileSize), sim.PlayfieldWidth, float32(y*sim.TileSize), 1, colorGrid, false)
	}

	if s.State == sim.StateBuild && s.CursorX >= 0 && s.CursorX < sim.GridWidth && s.CursorY >= 0 && s.CursorY < sim.GridHeight {
		cx, cy := float32(s.CursorX*sim.TileSize), float32(s.CursorY*sim.TileSize)
		vector.StrokeRect(screen, cx, cy, sim.TileSize, sim.TileSize, 2, colorHighlight, false)

		if s.SelectedCatalog >= 0 && s.SelectedCatalog < len(sim.Catalog) {
			item := sim.Catalog[s.SelectedCatalog]
			if item.IsBuilding {
				r := float32(sim.BuildingSpecs[sim.BuildingType(item.Type)].Range)
				if r > 0 {
					vector.StrokeCircle(screen, cx+16, cy+16, r, 1, colorRangeHint, true)
				}
			}
		}
	}
}

func drawWin(screen *ebiten.Image, s *sim.Sim) {
	screen.Fill(colorBg)
	DrawTextCentered(screen, "VICTORY", 320, 100, 6, colorGold)
	DrawTextCentered(screen, fmt.Sprintf("FINAL SCORE: %d", s.Score), 320, 200, 3, colorText)
	DrawTextCentered(screen, fmt.Sprintf("WAVE REACHED: %d", s.Wave), 320, 250, 2, colorText)
	DrawTextCentered(screen, fmt.Sprintf("GOLD EARNED: %d", s.Gold), 320, 300, 2, colorText)

	if s.StateTicks%60 < 30 {
		DrawTextCentered(screen, "PRESS ENTER TO RETURN", 320, 400, 2, colorHighlight)
	}
}

func drawGameOver(screen *ebiten.Image, s *sim.Sim) {
	screen.Fill(color.RGBA{50, 0, 0, 255})
	DrawTextCentered(screen, "GAME OVER", 320, 100, 6, colorRed)
	DrawTextCentered(screen, "THE BASE WAS DESTROYED", 320, 180, 2, colorText)
	DrawTextCentered(screen, fmt.Sprintf("FINAL SCORE: %d", s.Score), 320, 250, 3, colorText)
	DrawTextCentered(screen, fmt.Sprintf("WAVE REACHED: %d", s.Wave), 320, 300, 2, colorText)

	if s.StateTicks%60 < 30 {
		DrawTextCentered(screen, "PRESS ENTER TO RETRY", 320, 400, 2, colorHighlight)
	}
}

func drawGameEntities(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem) {
	for x := 0; x < sim.GridWidth; x++ {
		for y := 0; y < sim.GridHeight; y++ {
			tileIdx := int(s.Grid[x][y])
			if tileIdx >= 0 && tileIdx < len(sprites.Tiles) {
				if img := sprites.Tiles[tileIdx]; img != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(float64(x*sim.TileSize), float64(y*sim.TileSize))
					screen.DrawImage(img, op)
				}
			}
		}
	}

	for _, b := range s.Buildings {
		if img := sprites.Buildings[b.Type]; img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(b.GridX*sim.TileSize), float64(b.GridY*sim.TileSize))
			screen.DrawImage(img, op)
		}
		if b.Health < b.MaxHealth {
			drawHealthBar(screen, float64(b.GridX*sim.TileSize+4), float64(b.GridY*sim.TileSize-6), 24, 3, b.Health/b.MaxHealth)
		}
	}

	for _, u := range s.Units {
		frame := u.AnimFrame % 4
		if img := sprites.Units[u.Type][u.Direction][frame]; img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(u.X-16, u.Y-16)
			screen.DrawImage(img, op)
		}
		if u.Health < u.MaxHealth {
			drawHealthBar(screen, u.X-12, u.Y-18, 24, 3, u.Health/u.MaxHealth)
		}
	}

	for _, e := range s.Enemies {
		frame := e.AnimFrame % 4
		if img := sprites.Enemies[e.Type][e.Direction][frame]; img != nil {
			op := &ebiten.DrawImageOptions{}
			if e.Type == sim.EnemyDragonBoss {
				op.GeoM.Translate(e.X-32, e.Y-32)
			} else {
				op.GeoM.Translate(e.X-16, e.Y-16)
			}
			screen.DrawImage(img, op)
		}
		if e.Health < e.MaxHealth {
			hY := e.Y - 18
			if e.Type == sim.EnemyDragonBoss {
				hY = e.Y - 36
			}
			drawHealthBar(screen, e.X-12, hY, 24, 3, e.Health/e.MaxHealth)
		}
	}

	for _, p := range s.Projectiles {
		if img := sprites.Projectiles[p.Type]; img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(p.X-16, p.Y-16)
			screen.DrawImage(img, op)
		}
	}

	for _, part := range s.Particles {
		c := color.NRGBA{
			R: uint8((part.Color >> 24) & 0xFF),
			G: uint8((part.Color >> 16) & 0xFF),
			B: uint8((part.Color >> 8) & 0xFF),
			A: uint8(part.Color & 0xFF),
		}
		vector.FillRect(screen, float32(part.X-1), float32(part.Y-1), 2, 2, c, false)
	}
}

func drawHealthBar(screen *ebiten.Image, x, y, w, h float64, percent float64) {
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{50, 0, 0, 255}, false)
	vector.FillRect(screen, float32(x), float32(y), float32(w*percent), float32(h), color.RGBA{40, 220, 40, 255}, false)
}
