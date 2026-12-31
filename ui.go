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
	colorPanelGlass  = color.NRGBA{0x10, 0x15, 0x26, 0xd8}
	colorCard        = color.RGBA{0x1e, 0x26, 0x3b, 0xff}
	colorCardHover   = color.RGBA{0x28, 0x36, 0x56, 0xff}
	colorCardBorder  = color.RGBA{0x38, 0x46, 0x66, 0xff}
	colorText        = color.RGBA{0xe8, 0xee, 0xf8, 0xff}
	colorTextMuted   = color.RGBA{0x8c, 0x9b, 0xb8, 0xff}
	colorHighlight   = color.RGBA{0x48, 0xe5, 0xff, 0xff}
	colorPink        = color.RGBA{0xff, 0x9e, 0xc4, 0xff}
	colorRed         = color.RGBA{0xff, 0x52, 0x5c, 0xff}
	colorGreen       = color.RGBA{0x4c, 0xe6, 0x8a, 0xff}
	colorGold        = color.RGBA{0xff, 0xd4, 0x47, 0xff}
	colorShadow      = color.NRGBA{0x06, 0x08, 0x0e, 0x70}
	colorOverlayDim  = color.NRGBA{0x0a, 0x0e, 0x18, 0xb4}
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
	'<': {"...#.", "..#..", ".#...", "..#..", "...#."},
	'>': {".#...", "..#..", "...#.", "..#..", ".#..."},
	'&': {".##..", "#..#.", ".##..", "#..#.", ".##.#"},
}

// DrawText draws crisp retro pixel text at (x, y) with a subtle 1px drop shadow.
func DrawText(screen *ebiten.Image, text string, x, y, scale int, c color.Color) {
	drawTextRaw(screen, text, x+scale, y+scale, scale, color.NRGBA{0, 0, 0, 175})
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
func DrawUI(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, sounds *SoundSystem, intro *IntroPlayer, op *ebiten.DrawImageOptions) {
	switch s.State {
	case sim.StateIntro:
		drawIntro(screen, s, intro, op)
	case sim.StateTitle:
		drawTitle(screen, s, sprites, op)
	case sim.StateOptions:
		drawOptions(screen, s, sprites, sounds, op)
	case sim.StateBuild, sim.StateAttack:
		drawGameEntities(screen, s, sprites, op)
		drawGridOverlay(screen, s)
		drawBossBar(screen, s)
		drawWaveBanner(screen, s)
		drawGameHUD(screen, s, sprites, sounds, op)
	case sim.StateWin:
		drawWin(screen, s, sprites, op)
	case sim.StateOver:
		drawGameOver(screen, s, sprites, op)
	case sim.StateCredits:
		drawCredits(screen, s, sprites, op)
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

func drawFullscreenArt(screen, art *ebiten.Image, zoom float64, yOffset float64, op *ebiten.DrawImageOptions) {
	if art == nil {
		return
	}
	bw := float64(art.Bounds().Dx())
	bh := float64(art.Bounds().Dy())
	if bw <= 0 || bh <= 0 {
		return
	}
	scaleX := float64(sim.ScreenWidth) / bw * zoom
	scaleY := float64(sim.ScreenHeight) / bh * zoom
	scale := math.Max(scaleX, scaleY)
	drawW := bw * scale
	drawH := bh * scale
	tx := (float64(sim.ScreenWidth) - drawW) / 2
	ty := (float64(sim.ScreenHeight)-drawH)/2 + yOffset

	op.ColorScale.Reset()
	op.GeoM.Reset()
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(tx, ty)
	screen.DrawImage(art, op)
}

func colorWithAlpha(c color.RGBA, alpha float64) color.NRGBA {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(alpha * 255)}
}

// drawIntro renders Phase 1 (Opening Credits) and Phase 2 (25s Gemini Omni Anime FMV).
func drawIntro(screen *ebiten.Image, s *sim.Sim, intro *IntroPlayer, op *ebiten.DrawImageOptions) {
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.RGBA{0x06, 0x08, 0x10, 0xff}, false)

	// Phase 1: Cinematic Opening Credits (0..5s)
	if s.StateTicks < sim.IntroCreditsTicks {
		// Subtle drifting anime starfield
		for i := 0; i < 36; i++ {
			sx := float32((i*89 + s.StateTicks/2) % sim.ScreenWidth)
			sy := float32((i * 53) % sim.ScreenHeight)
			twinkle := uint8(90 + 110*math.Abs(math.Sin(float64(s.StateTicks)*0.05+float64(i))))
			vector.FillRect(screen, sx, sy, 2, 2, color.NRGBA{0xc0, 0xe8, 0xff, twinkle}, false)
		}

		// Cinematic letterbox bars
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, 44, color.RGBA{0x02, 0x03, 0x07, 0xff}, false)
		vector.FillRect(screen, 0, sim.ScreenHeight-44, sim.ScreenWidth, 44, color.RGBA{0x02, 0x03, 0x07, 0xff}, false)

		t := float64(s.StateTicks) / float64(sim.TickRate)
		switch {
		case t < 1.7:
			alpha := fadeEnvelope(t, 0.0, 1.7, 0.35)
			DrawTextCentered(screen, "DANICAT.DEV", 320, 200, 3, colorWithAlpha(colorGold, alpha))
			DrawTextCentered(screen, "PRESENTS", 320, 236, 2, colorWithAlpha(colorText, alpha))
		case t < 3.6:
			alpha := fadeEnvelope(t, 1.7, 3.6, 0.35)
			DrawTextCentered(screen, "A GAME BY", 320, 180, 2, colorWithAlpha(colorTextMuted, alpha))
			DrawTextCentered(screen, "DANIELA PETRUZALEK", 320, 210, 3, colorWithAlpha(colorHighlight, alpha))
			DrawTextCentered(screen, "BUILT WITH GEMINI 4 NEON ON ANTIGRAVITY", 320, 258, 1, colorWithAlpha(colorGold, alpha))
		default:
			alpha := fadeEnvelope(t, 3.6, 5.0, 0.25)
			DrawTextCentered(screen, "DANICAT ARCADE", 320, 186, 2, colorWithAlpha(colorGold, alpha))
			DrawTextCentered(screen, "SWARM DEFENSE", 320, 218, 4, colorWithAlpha(colorHighlight, alpha))
		}

		DrawTextCentered(screen, "PRESS ENTER OR CLICK TO SKIP", 320, 454, 1, colorTextMuted)
		return
	}

	// Phase 2: Full-Motion Video Anime Opening Sequence (25s letterboxed 640x360)
	if intro != nil {
		if frame := intro.CurrentFrame(); frame != nil {
			fw := float64(frame.Bounds().Dx())
			fh := float64(frame.Bounds().Dy())
			scaleX := float64(sim.ScreenWidth) / fw
			scaleY := 360.0 / fh
			op.ColorScale.Reset()
			op.GeoM.Reset()
			op.GeoM.Scale(scaleX, scaleY)
			op.GeoM.Translate(0, 60)
			screen.DrawImage(frame, op)
		}
	}

	// Top & bottom cinema bars with sleek anime opening HUD
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, 60, color.RGBA{0x04, 0x06, 0x0c, 0xff}, false)
	vector.FillRect(screen, 0, 420, sim.ScreenWidth, 60, color.RGBA{0x04, 0x06, 0x0c, 0xff}, false)
	vector.FillRect(screen, 0, 59, sim.ScreenWidth, 1, colorHighlight, false)
	vector.FillRect(screen, 0, 420, sim.ScreenWidth, 1, colorHighlight, false)

	DrawText(screen, "DANICAT ARCADE", 16, 24, 1, colorGold)
	DrawTextCentered(screen, "SWARM DEFENSE - OPENING", 320, 22, 2, colorText)

	// Progress bar across bottom cinema bar
	videoTicks := s.StateTicks - sim.IntroCreditsTicks
	pct := float32(videoTicks) / float32(sim.IntroVideoTicks)
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}
	vector.FillRect(screen, 40, 434, 560, 4, color.RGBA{0x1c, 0x24, 0x38, 0xff}, false)
	vector.FillRect(screen, 40, 434, 560*pct, 4, colorHighlight, false)

	DrawTextCentered(screen, "PRESS ENTER OR CLICK TO SKIP", 320, 452, 1, colorTextMuted)
}

func fadeEnvelope(t, start, end, fade float64) float64 {
	if t < start || t > end {
		return 0
	}
	if t < start+fade {
		return (t - start) / fade
	}
	if t > end-fade {
		return (end - t) / fade
	}
	return 1
}

func drawTitle(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	if s.ArtStyle == sim.ArtStyleAnime && sprites != nil && sprites.TitleArt != nil {
		zoom := 1.03 + 0.02*math.Sin(float64(s.TotalTicks)*0.01)
		drawFullscreenArt(screen, sprites.TitleArt, zoom, 0, op)
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.NRGBA{0x08, 0x0c, 0x1a, 0x98}, false)
	} else {
		drawGameEntities(screen, s, sprites, op)
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorOverlayDim, false)
	}

	// Drifting golden anime light motes
	for i := 0; i < 18; i++ {
		mx := float32((i*73 + s.TotalTicks/2) % sim.ScreenWidth)
		my := float32((sim.ScreenHeight - (i*47+s.TotalTicks/2)%sim.ScreenHeight))
		vector.FillRect(screen, mx, my, 2, 2, color.NRGBA{0xff, 0xe8, 0x90, 0xb0}, false)
	}

	// Translucent center title card
	vector.FillRect(screen, 72, 34, 496, 412, colorPanelGlass, false)
	vector.StrokeRect(screen, 72, 34, 496, 412, 2, colorHighlight, false)
	vector.StrokeRect(screen, 78, 40, 484, 400, 1, colorCardBorder, false)

	glow := uint8(170 + 85*math.Sin(float64(s.StateTicks)*0.08))
	titleColor := color.RGBA{0x30, glow, 0xff, 0xff}

	DrawTextCentered(screen, "DANICAT ARCADE", 320, 54, 2, colorGold)
	DrawTextCentered(screen, "SWARM DEFENSE", 320, 84, 4, titleColor)
	DrawTextCentered(screen, fmt.Sprintf("STYLE: %s", s.ArtStyle.String()), 320, 128, 1, colorPink)

	// Animated hero & boss sprite showcase in the active art style
	if pack := sprites.Pack(s.ArtStyle); pack != nil {
		op.ColorScale.Reset()
		drawClip(screen, pack.Units[sim.UnitKnight], pack.Units[sim.UnitKnight].FrameForTick(s.TotalTicks), 138, 166, false, op)
		drawClip(screen, pack.Units[sim.UnitArcher], pack.Units[sim.UnitArcher].FrameForTick(s.TotalTicks), 184, 166, false, op)
		drawClip(screen, pack.Units[sim.UnitMage], pack.Units[sim.UnitMage].FrameForTick(s.TotalTicks), 230, 166, false, op)
		drawClip(screen, pack.Units[sim.UnitHealer], pack.Units[sim.UnitHealer].FrameForTick(s.TotalTicks), 276, 166, false, op)
		drawClip(screen, pack.Enemies[sim.EnemyDragonBoss], pack.Enemies[sim.EnemyDragonBoss].FrameForTick(s.TotalTicks), 390, 148, true, op)
	}

	DrawTextCentered(screen, fmt.Sprintf("HIGH SCORE: %d", s.HighScore), 320, 232, 2, colorGold)

	// Interactive Title Menu Buttons
	labels := [sim.TitleMenuCount]string{"START GAME", "OPTIONS", "CREDITS"}
	for i, lbl := range labels {
		by := titleBtnY + i*titleBtnStride
		selected := s.TitleCursor == i
		bg := colorCard
		border := colorCardBorder
		txtCol := colorText
		if selected {
			bg = colorCardHover
			border = colorHighlight
			txtCol = colorGold
		}
		vector.FillRect(screen, titleBtnX, float32(by), titleBtnW, titleBtnH, bg, false)
		vector.StrokeRect(screen, titleBtnX, float32(by), titleBtnW, titleBtnH, 2, border, false)
		if selected {
			DrawText(screen, ">", titleBtnX+12, by+10, 2, colorHighlight)
			DrawText(screen, "<", titleBtnX+titleBtnW-24, by+10, 2, colorHighlight)
		}
		DrawTextCentered(screen, lbl, 320, by+10, 2, txtCol)
	}

	DrawTextCentered(screen, "ARROWS/MOUSE: SELECT  ENTER/CLICK: CONFIRM", 320, 392, 1, colorTextMuted)
	DrawTextCentered(screen, "DANICAT.DEV  -  BUILT WITH GEMINI 4 NEON", 320, 412, 1, colorTextMuted)
}

func drawOptions(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, sounds *SoundSystem, op *ebiten.DrawImageOptions) {
	if s.ArtStyle == sim.ArtStyleAnime && sprites != nil && sprites.TitleArt != nil {
		drawFullscreenArt(screen, sprites.TitleArt, 1.04, 0, op)
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.NRGBA{0x08, 0x0c, 0x1a, 0xb8}, false)
	} else {
		drawGameEntities(screen, s, sprites, op)
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorOverlayDim, false)
	}

	vector.FillRect(screen, 80, 46, 480, 392, colorPanelGlass, false)
	vector.StrokeRect(screen, 80, 46, 480, 392, 2, colorHighlight, false)

	DrawTextCentered(screen, "OPTIONS", 320, 66, 3, colorGold)
	DrawTextCentered(screen, "CUSTOMIZE ART STYLE, AUDIO, AND SPEED", 320, 100, 1, colorTextMuted)

	audioVal := "ON"
	if sounds != nil && sounds.IsMuted() {
		audioVal = "MUTED"
	}
	speedVal := "1X"
	if s.GameSpeed == 2 {
		speedVal = "2X"
	}

	rows := [sim.OptionsMenuCount][2]string{
		{"ART STYLE", fmt.Sprintf("< %s >", s.ArtStyle.String())},
		{"AUDIO", fmt.Sprintf("< %s >", audioVal)},
		{"GAME SPEED", fmt.Sprintf("< %s >", speedVal)},
		{"REPLAY OPENING INTRO", "WATCH FMV"},
		{"BACK TO TITLE", "ESC"},
	}

	for i, row := range rows {
		ry := optRowY + i*optRowStride
		selected := s.OptionsCursor == i
		bg := colorCard
		border := colorCardBorder
		labelCol := colorText
		valCol := colorHighlight
		if selected {
			bg = colorCardHover
			border = colorHighlight
			labelCol = colorGold
		}
		vector.FillRect(screen, optRowX, float32(ry), optRowW, optRowH, bg, false)
		vector.StrokeRect(screen, optRowX, float32(ry), optRowW, optRowH, 1, border, false)
		DrawText(screen, row[0], optRowX+14, ry+10, 1, labelCol)
		vw, _ := MeasureText(row[1], 1)
		DrawText(screen, row[1], optRowX+optRowW-vw-14, ry+10, 1, valCol)
	}

	// Live Art Style Preview Box
	vector.FillRect(screen, 116, 308, 408, 92, color.RGBA{0x12, 0x18, 0x28, 0xff}, false)
	vector.StrokeRect(screen, 116, 308, 408, 92, 1, colorCardBorder, false)
	DrawTextCentered(screen, fmt.Sprintf("LIVE PREVIEW: %s", s.ArtStyle.String()), 320, 316, 1, colorGold)

	if pack := sprites.Pack(s.ArtStyle); pack != nil {
		op.ColorScale.Reset()
		// Preview tiles under sprites
		for i := 0; i < 6; i++ {
			tx := float64(142 + i*58)
			grass := pack.GrassA
			if i%2 == 1 {
				grass = pack.GrassB
			}
			drawClip(screen, grass, grass.FrameAt(0), tx, 344, false, op)
		}
		drawClip(screen, pack.Units[sim.UnitKnight], pack.Units[sim.UnitKnight].FrameForTick(s.TotalTicks), 142, 344, false, op)
		drawClip(screen, pack.Units[sim.UnitArcher], pack.Units[sim.UnitArcher].FrameForTick(s.TotalTicks), 200, 344, false, op)
		drawClip(screen, pack.Units[sim.UnitMage], pack.Units[sim.UnitMage].FrameForTick(s.TotalTicks), 258, 344, false, op)
		drawClip(screen, pack.Units[sim.UnitHealer], pack.Units[sim.UnitHealer].FrameForTick(s.TotalTicks), 316, 344, false, op)
		drawClip(screen, pack.Buildings[sim.BldIce], pack.Buildings[sim.BldIce].FrameForTick(s.TotalTicks), 374, 344, false, op)
		drawClip(screen, pack.Enemies[sim.EnemyDragonBoss], pack.Enemies[sim.EnemyDragonBoss].FrameForTick(s.TotalTicks), 426, 326, true, op)
	}

	DrawTextCentered(screen, "LEFT/RIGHT OR CLICK TO TOGGLE  -  ESC: BACK", 320, 416, 1, colorTextMuted)
}

func drawGameHUD(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, sounds *SoundSystem, op *ebiten.DrawImageOptions) {
	pack := sprites.Pack(s.ArtStyle)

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

	// Center catalog slots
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

		if pack != nil {
			var clip *assets.SpriteClip
			if item.IsBuilding {
				clip = pack.Buildings[sim.BuildingType(item.Type)]
			} else {
				clip = pack.Units[sim.UnitType(item.Type)]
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

		DrawText(screen, fmt.Sprintf("%d", i+1), x+2, y+2, 1, colorTextMuted)

		costColor := colorGold
		if !canAfford {
			costColor = colorRed
		}
		DrawTextCentered(screen, item.Name, x+hudSlotSize/2, y+hudSlotSize+4, 1, colorText)
		DrawTextCentered(screen, fmt.Sprintf("%d", item.Cost), x+hudSlotSize/2, y+hudSlotSize+14, 1, costColor)
	}

	// Right status card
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

// drawWin renders the animated 2D Anime Victory ("THE END") sequence.
func drawWin(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	zoom := 1.0 + math.Min(0.10, float64(s.StateTicks)*0.00018)
	if sprites != nil && sprites.WinArt != nil {
		drawFullscreenArt(screen, sprites.WinArt, zoom, -8, op)
	} else {
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, colorBg, false)
	}

	// Animated drifting anime sakura petals & golden celebration sparkles
	for i := 0; i < 28; i++ {
		px := float32((i*41 + s.StateTicks*2 + int(18*math.Sin(float64(s.StateTicks)*0.03+float64(i)))) % sim.ScreenWidth)
		py := float32((i*37 + s.StateTicks) % sim.ScreenHeight)
		col := color.NRGBA{0xff, 0xb8, 0xd8, 0xdc}
		if i%3 == 0 {
			col = color.NRGBA{0xff, 0xe8, 0x80, 0xe0}
		}
		vector.FillRect(screen, px, py, 4, 3, col, false)
	}

	// Top anime "VICTORY - THE END" banner with smooth slide-in
	slide := math.Min(1.0, float64(s.StateTicks)/36.0)
	topY := int(-60 + 80*slide)
	vector.FillRect(screen, 110, float32(topY), 420, 74, colorPanelGlass, false)
	vector.StrokeRect(screen, 110, float32(topY), 420, 74, 2, colorGold, false)
	DrawTextCentered(screen, "VICTORY!", 320, topY+10, 4, colorGold)
	DrawTextCentered(screen, "THE END  -  THE VALLEY STANDS", 320, topY+48, 2, colorPink)

	// Bottom score & prompt bar
	vector.FillRect(screen, 64, 386, 512, 74, colorPanelGlass, false)
	vector.StrokeRect(screen, 64, 386, 512, 74, 2, colorHighlight, false)
	DrawTextCentered(screen, fmt.Sprintf("FINAL SCORE: %d   HIGH SCORE: %d   GOLD: %d", s.Score, s.HighScore, s.Gold), 320, 402, 1, colorText)

	if s.StateTicks%60 < 40 {
		DrawTextCentered(screen, "PRESS ENTER OR CLICK FOR END CREDITS", 320, 428, 2, colorGreen)
	}
}

// drawGameOver renders the animated 2D Anime Game Over sequence.
func drawGameOver(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	zoom := 1.0 + math.Min(0.10, float64(s.StateTicks)*0.0002)
	if sprites != nil && sprites.GameOverArt != nil {
		drawFullscreenArt(screen, sprites.GameOverArt, zoom, 0, op)
	} else {
		vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.RGBA{0x18, 0x06, 0x0a, 0xff}, false)
	}

	// Crimson atmospheric vignette
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.NRGBA{0x1a, 0x04, 0x08, 0x60}, false)

	// Rising glowing embers
	for i := 0; i < 30; i++ {
		ex := float32((i*59 + int(12*math.Sin(float64(s.StateTicks)*0.04+float64(i)))) % sim.ScreenWidth)
		ey := float32(sim.ScreenHeight - ((i*43 + s.StateTicks*2) % sim.ScreenHeight))
		col := color.NRGBA{0xff, 0x70, 0x28, 0xd8}
		if i%2 == 0 {
			col = color.NRGBA{0xff, 0xd4, 0x47, 0xc0}
		}
		vector.FillRect(screen, ex, ey, 3, 3, col, false)
	}

	// Dramatic slam-in "GAME OVER" card
	slam := math.Min(1.0, float64(s.StateTicks)/22.0)
	cardY := int(28 - (1.0-slam)*40)
	vector.FillRect(screen, 108, float32(cardY), 424, 96, colorPanelGlass, false)
	vector.StrokeRect(screen, 108, float32(cardY), 424, 96, 2, colorRed, false)
	DrawTextCentered(screen, "GAME OVER", 320, cardY+14, 5, colorRed)
	DrawTextCentered(screen, "THE CITADEL HAS FALLEN", 320, cardY+68, 2, colorText)

	// Stats strip
	vector.FillRect(screen, 108, 344, 424, 38, colorPanelGlass, false)
	vector.StrokeRect(screen, 108, 344, 424, 38, 1, colorCardBorder, false)
	DrawTextCentered(screen, fmt.Sprintf("SCORE: %d   WAVE: %d/%d   HIGH: %d", s.Score, s.Wave, sim.MaxWaves, s.HighScore), 320, 358, 1, colorGold)

	// Interactive Retry / Title buttons
	overLabels := [sim.OverMenuCount]string{"RETRY", "TITLE SCREEN"}
	for i, lbl := range overLabels {
		selected := s.OverCursor == i
		bg := colorCard
		border := colorCardBorder
		txtCol := colorText
		if selected {
			bg = colorCardHover
			border = colorHighlight
			txtCol = colorGold
		}
		vector.FillRect(screen, float32(overBtnX[i]), overBtnY, overBtnW, overBtnH, bg, false)
		vector.StrokeRect(screen, float32(overBtnX[i]), overBtnY, overBtnW, overBtnH, 2, border, false)
		DrawTextCentered(screen, lbl, overBtnX[i]+overBtnW/2, overBtnY+10, 2, txtCol)
	}
}

type creditLine struct {
	text  string
	scale int
	col   color.RGBA
	gap   int
}

var endCreditLines = []creditLine{
	{"SWARM DEFENSE", 4, colorHighlight, 48},
	{"DANICAT ARCADE", 2, colorGold, 56},
	{"CREATED BY", 1, colorTextMuted, 22},
	{"DANIELA PETRUZALEK", 3, colorText, 48},
	{"OFFICIAL SITE", 1, colorTextMuted, 22},
	{"DANICAT.DEV", 3, colorGold, 56},
	{"BUILT WITH", 1, colorTextMuted, 22},
	{"GEMINI 4 NEON ON ANTIGRAVITY", 2, colorPink, 56},
	{"ANIME OPENING SEQUENCE", 1, colorTextMuted, 22},
	{"GEMINI OMNI", 2, colorHighlight, 48},
	{"ART STYLES", 1, colorTextMuted, 22},
	{"ANIME PIXEL & CLASSIC RETRO", 2, colorText, 56},
	{"SPECIAL THANKS", 1, colorTextMuted, 22},
	{"THE GO & EBITENGINE COMMUNITY", 2, colorText, 56},
	{"THE END", 4, colorGold, 48},
	{"THANK YOU FOR PLAYING!", 2, colorGreen, 64},
}

// drawCredits renders the smooth rolling End Credits with marching hero sprites.
func drawCredits(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	vector.FillRect(screen, 0, 0, sim.ScreenWidth, sim.ScreenHeight, color.RGBA{0x08, 0x0b, 0x16, 0xff}, false)

	// Starlit sky
	for i := 0; i < 45; i++ {
		sx := float32((i*97 + s.StateTicks/3) % sim.ScreenWidth)
		sy := float32((i * 41) % (sim.ScreenHeight - 72))
		twinkle := uint8(100 + 120*math.Abs(math.Sin(float64(s.StateTicks)*0.04+float64(i))))
		vector.FillRect(screen, sx, sy, 2, 2, color.NRGBA{0xd0, 0xe8, 0xff, twinkle}, false)
	}

	// Scrolling credits text
	y := 460 - int(float64(s.StateTicks)*0.72)
	for _, line := range endCreditLines {
		if y > -40 && y < sim.ScreenHeight-70 {
			DrawTextCentered(screen, line.text, 320, y, line.scale, line.col)
		}
		y += line.gap
	}

	// Bottom animated hero parade strip
	vector.FillRect(screen, 0, 412, sim.ScreenWidth, 68, colorPanel, false)
	vector.FillRect(screen, 0, 412, sim.ScreenWidth, 2, colorGold, false)

	if pack := sprites.Pack(s.ArtStyle); pack != nil {
		op.ColorScale.Reset()
		baseX := float64((s.StateTicks * 2) % (sim.ScreenWidth + 240)) - 200
		drawClip(screen, pack.Units[sim.UnitKnight], pack.Units[sim.UnitKnight].FrameForTick(s.TotalTicks), baseX, 420, false, op)
		drawClip(screen, pack.Units[sim.UnitArcher], pack.Units[sim.UnitArcher].FrameForTick(s.TotalTicks), baseX+46, 420, false, op)
		drawClip(screen, pack.Units[sim.UnitMage], pack.Units[sim.UnitMage].FrameForTick(s.TotalTicks), baseX+92, 420, false, op)
		drawClip(screen, pack.Units[sim.UnitHealer], pack.Units[sim.UnitHealer].FrameForTick(s.TotalTicks), baseX+138, 420, false, op)
	}

	DrawTextCentered(screen, "PRESS ENTER OR CLICK TO RETURN TO TITLE", 320, 460, 1, colorTextMuted)
}

func drawGameEntities(screen *ebiten.Image, s *sim.Sim, sprites *SpriteSystem, op *ebiten.DrawImageOptions) {
	pack := sprites.Pack(s.ArtStyle)
	if pack == nil {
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

			grassClip := pack.GrassA
			if (x+y)%2 == 1 {
				grassClip = pack.GrassB
			}
			drawClip(screen, grassClip, grassClip.FrameAt(0), px, py, false, op)

			switch s.Grid[x][y] {
			case sim.TilePath:
				drawClip(screen, pack.Path, pack.Path.FrameAt(0), px, py, false, op)
				if y > 0 && s.Grid[x][y-1] != sim.TilePath && s.Grid[x][y-1] != sim.TileEnemyBase && s.Grid[x][y-1] != sim.TilePlayerBase {
					vector.FillRect(screen, float32(px), float32(py), sim.TileSize, 2, colorRoadEdge, false)
				}
				if y < sim.GridHeight-1 && s.Grid[x][y+1] != sim.TilePath && s.Grid[x][y+1] != sim.TileEnemyBase && s.Grid[x][y+1] != sim.TilePlayerBase {
					vector.FillRect(screen, float32(px), float32(py+sim.TileSize-2), sim.TileSize, 2, colorRoadEdge, false)
				}
			case sim.TileObstacle:
				vector.FillRect(screen, float32(px+4), float32(py+24), 24, 6, colorShadow, false)
				drawClip(screen, pack.Obstacle, pack.Obstacle.FrameAt(0), px, py, false, op)
			case sim.TileBuilding:
				drawClip(screen, pack.Foundation, pack.Foundation.FrameAt(0), px, py, false, op)
			case sim.TileEnemyBase:
				drawClip(screen, pack.Path, pack.Path.FrameAt(0), px, py, false, op)
				drawClip(screen, pack.EnemyBase, pack.EnemyBase.FrameForTick(s.TotalTicks), px, py, false, op)
			case sim.TilePlayerBase:
				drawClip(screen, pack.Path, pack.Path.FrameAt(0), px, py, false, op)
				drawClip(screen, pack.PlayerBase, pack.PlayerBase.FrameForTick(s.TotalTicks), px, py, false, op)
			}
		}
	}

	// Layer 2: Buildings with recoil kick and health bars
	for _, b := range s.Buildings {
		clip := pack.Buildings[b.Type]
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
		clip := pack.Units[u.Type]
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
		clip := pack.Enemies[e.Type]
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
		clip := pack.Projectiles[p.Type]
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
