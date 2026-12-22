package ui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"

	"go-game/internal/audio"
	"go-game/internal/core"
	"go-game/internal/player"
	"go-game/internal/world"
)

type State struct {
	Player             *player.Hero
	ActiveMap          *world.TileMap
	DialogSpeaker      string
	DialogText         string
	DialogTimer        int
	VictoryBannerTimer int
	Paused             bool
	GameOver           bool
	GameWon            bool
}

// 5x7 bitmap pixel font for retro RPG HUD & dialogue boxes
var pixelGlyphs = map[rune][7]uint8{
	' ': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	':': {0x00, 0x04, 0x04, 0x00, 0x04, 0x04, 0x00},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x04, 0x04},
	',': {0x00, 0x00, 0x00, 0x00, 0x04, 0x04, 0x08},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'/': {0x01, 0x02, 0x02, 0x04, 0x08, 0x08, 0x10},
	'!': {0x04, 0x04, 0x04, 0x04, 0x04, 0x00, 0x04},
	'&': {0x0C, 0x12, 0x14, 0x08, 0x15, 0x12, 0x0D},
	'(': {0x02, 0x04, 0x08, 0x08, 0x08, 0x04, 0x02},
	')': {0x08, 0x04, 0x02, 0x02, 0x02, 0x04, 0x08},
	'[': {0x0E, 0x08, 0x08, 0x08, 0x08, 0x08, 0x0E},
	']': {0x0E, 0x02, 0x02, 0x02, 0x02, 0x02, 0x0E},
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x06, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x12, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
}

func TextPixelWidth(text string, scale int32) int32 {
	n := int32(len([]rune(text)))
	if n == 0 {
		return 0
	}
	return n*6*scale - scale
}

func DrawPixelText(screen *ebiten.Image, text string, x, y, scale int32, r, g, b, a uint8) {
	col := color.NRGBA{R: r, G: g, B: b, A: a}
	upper := strings.ToUpper(text)

	cursorX := x
	for _, ch := range upper {
		glyph, ok := pixelGlyphs[ch]
		if !ok {
			cursorX += 6 * scale
			continue
		}
		for row := int32(0); row < 7; row++ {
			rowBits := glyph[row]
			for c := int32(0); c < 5; c++ {
				if (rowBits>>(4-c))&1 == 1 {
					ebitvector.DrawFilledRect(
						screen,
						float32(cursorX+c*scale),
						float32(y+row*scale),
						float32(scale),
						float32(scale),
						col,
						false,
					)
				}
			}
		}
		cursorX += 6 * scale
	}
}

func DrawPixelTextCentered(screen *ebiten.Image, text string, y, scale int32, r, g, b, a uint8) {
	w := TextPixelWidth(text, scale)
	x := (core.ScreenWidth - w) / 2
	DrawPixelText(screen, text, x+scale, y+scale, scale, 0, 0, 0, 195)
	DrawPixelText(screen, text, x, y, scale, r, g, b, a)
}

func drawBar(screen *ebiten.Image, x, y, w, h float32, cur, max int, fillCol color.NRGBA) {
	ebitvector.DrawFilledRect(screen, x, y, w, h, color.NRGBA{R: 22, G: 18, B: 30, A: 230}, false)
	if max > 0 && cur > 0 {
		ratio := float32(cur) / float32(max)
		if ratio > 1 {
			ratio = 1
		}
		ebitvector.DrawFilledRect(screen, x+1, y+1, (w-2)*ratio, h-2, fillCol, false)
	}
	ebitvector.StrokeRect(screen, x, y, w, h, 1, color.NRGBA{R: 150, G: 165, B: 195, A: 200}, false)
}

func DrawHUD(screen *ebiten.Image, s State) {
	p := s.Player
	ebitvector.DrawFilledRect(screen, 0, 0, core.ScreenWidth, 56, color.NRGBA{R: 12, G: 14, B: 26, A: 215}, false)
	ebitvector.DrawFilledRect(screen, 0, 55, core.ScreenWidth, 2, color.NRGBA{R: 190, G: 155, B: 75, A: 200}, false)

	// HP Bar
	DrawPixelText(screen, "HP", 12, 9, 2, 255, 110, 120, 255)
	drawBar(screen, 42, 8, 150, 15, p.HP, p.MaxHP, color.NRGBA{R: 225, G: 55, B: 70, A: 255})
	DrawPixelText(screen, fmt.Sprintf("%d/%d", p.HP, p.MaxHP), 52, 11, 1, 255, 255, 255, 255)

	// MP Bar
	DrawPixelText(screen, "MP", 12, 31, 2, 100, 185, 255, 255)
	drawBar(screen, 42, 30, 150, 15, p.Mana, p.MaxMana, color.NRGBA{R: 65, G: 145, B: 245, A: 255})
	DrawPixelText(screen, fmt.Sprintf("%d/%d", p.Mana, p.MaxMana), 52, 33, 1, 255, 255, 255, 255)

	// Level & XP Bar
	DrawPixelText(screen, fmt.Sprintf("LV %d", p.Level), 210, 9, 2, 255, 225, 90, 255)
	drawBar(screen, 210, 30, 120, 15, p.XP, p.NextXP, color.NRGBA{R: 175, G: 105, B: 250, A: 255})
	DrawPixelText(screen, fmt.Sprintf("XP %d/%d", p.XP, p.NextXP), 218, 33, 1, 245, 240, 255, 255)

	// Gold & Potions
	DrawPixelText(screen, fmt.Sprintf("GOLD %d", p.Gold), 352, 9, 2, 255, 210, 65, 255)
	DrawPixelText(screen, fmt.Sprintf("POTION[H]:%d", p.Potions), 352, 31, 2, 110, 240, 150, 255)

	// Zone & Quest status (right)
	zoneX := core.ScreenWidth - TextPixelWidth(s.ActiveMap.Name, 2) - 14
	DrawPixelText(screen, s.ActiveMap.Name, zoneX, 9, 2, 210, 225, 255, 255)

	questText := "QUEST: FIND CRYPT EAST"
	switch s.ActiveMap.Zone {
	case core.ZoneDungeon:
		questText = "QUEST: SLAY NECROMANCER"
	case core.ZoneCave:
		questText = "QUEST: EXPLORE CRYSTAL CAVE"
	}
	if s.GameWon {
		questText = "QUEST COMPLETE!"
	}
	qx := core.ScreenWidth - TextPixelWidth(questText, 1) - 14
	DrawPixelText(screen, questText, qx, 34, 1, 255, 215, 130, 255)

	// Bottom controls bar
	ebitvector.DrawFilledRect(screen, 0, core.ScreenHeight-20, core.ScreenWidth, 20, color.NRGBA{R: 10, G: 12, B: 22, A: 195}, false)
	DrawPixelText(screen, "WASD/ARROWS:MOVE  SPACE/J:SWORD  K:FIREBOLT  E:INTERACT  H:POTION  P:PAUSE  M:MUTE", 10, core.ScreenHeight-14, 1, 175, 190, 215, 230)
	if audio.IsMuted() {
		DrawPixelText(screen, "MUTED", core.ScreenWidth-44, core.ScreenHeight-14, 1, 255, 110, 110, 255)
	}

	// Dialogue / Banner Box
	if s.DialogTimer > 0 && s.DialogText != "" {
		boxW := float32(core.ScreenWidth - 80)
		boxH := float32(68)
		bx := float32(40)
		by := float32(core.ScreenHeight - 102)
		ebitvector.DrawFilledRect(screen, bx, by, boxW, boxH, color.NRGBA{R: 14, G: 18, B: 36, A: 238}, false)
		ebitvector.StrokeRect(screen, bx, by, boxW, boxH, 2, color.NRGBA{R: 225, G: 185, B: 85, A: 255}, false)

		if s.DialogSpeaker != "" {
			DrawPixelText(screen, s.DialogSpeaker, int32(bx)+14, int32(by)+10, 2, 255, 215, 80, 255)
			DrawPixelText(screen, s.DialogText, int32(bx)+14, int32(by)+34, 2, 240, 245, 255, 255)
		} else {
			DrawPixelTextCentered(screen, s.DialogText, int32(by)+26, 2, 255, 240, 150, 255)
		}
	}

	if s.Paused && !s.GameOver {
		ebitvector.DrawFilledRect(screen, 0, 0, core.ScreenWidth, core.ScreenHeight, color.NRGBA{R: 0, G: 0, B: 0, A: 155}, false)
		DrawPixelTextCentered(screen, "PAUSED", core.ScreenHeight/2-35, 5, 255, 230, 90, 255)
		DrawPixelTextCentered(screen, "PRESS P TO RESUME", core.ScreenHeight/2+20, 2, 220, 230, 255, 255)
	}

	if s.GameWon && s.VictoryBannerTimer > 0 {
		ebitvector.DrawFilledRect(screen, 0, core.ScreenHeight/2-85, core.ScreenWidth, 155, color.NRGBA{R: 14, G: 22, B: 38, A: 220}, false)
		DrawPixelTextCentered(screen, "VICTORY!", core.ScreenHeight/2-65, 5, 255, 225, 75, 255)
		DrawPixelTextCentered(screen, "OAKVALE IS SAVED FROM THE NECROMANCER!", core.ScreenHeight/2-5, 2, 180, 255, 200, 255)
		DrawPixelTextCentered(screen, fmt.Sprintf("HERO LV %d  -  GOLD %d  (PRESS R FOR NEW QUEST)", p.Level, p.Gold), core.ScreenHeight/2+26, 2, 235, 235, 255, 255)
	}

	if s.GameOver {
		ebitvector.DrawFilledRect(screen, 0, 0, core.ScreenWidth, core.ScreenHeight, color.NRGBA{R: 16, G: 6, B: 18, A: 205}, false)
		DrawPixelTextCentered(screen, "YOU HAVE FALLEN", core.ScreenHeight/2-60, 4, 255, 75, 85, 255)
		DrawPixelTextCentered(screen, fmt.Sprintf("REACHED LEVEL %d  -  GOLD COLLECTED %d", p.Level, p.Gold), core.ScreenHeight/2-5, 2, 240, 240, 255, 255)
		DrawPixelTextCentered(screen, "PRESS R OR ENTER TO BEGIN ANEW", core.ScreenHeight/2+35, 2, 110, 245, 165, 255)
	}
}
