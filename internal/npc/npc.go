package npc

import (
	"github.com/hajimehoshi/ebiten/v2"

	"go-game/internal/assets"
	"go-game/internal/core"
)

type SheetKind int

const (
	SheetChars SheetKind = iota
	SheetNPCBoy
)

type NPC struct {
	TX, TY     int
	Sheet      SheetKind
	SpriteCol  int
	SpriteRow  int
	Facing     core.Direction
	Name       string
	Dialogues  []string
	TalkCursor int
}

func (n *NPC) WorldPos() core.Vector {
	return core.Vector{
		X: float64(n.TX*core.TilePixels) + core.TilePixels/2.0,
		Y: float64(n.TY*core.TilePixels) + core.TilePixels/2.0,
	}
}

func (n *NPC) FaceToward(target core.Vector) {
	pos := n.WorldPos()
	dx := target.X - pos.X
	dy := target.Y - pos.Y
	if dx*dx >= dy*dy {
		if dx < 0 {
			n.Facing = core.DirLeft
		} else {
			n.Facing = core.DirRight
		}
	} else {
		if dy < 0 {
			n.Facing = core.DirUp
		} else {
			n.Facing = core.DirDown
		}
	}
}

func (n *NPC) NextDialogue() string {
	if len(n.Dialogues) == 0 {
		return ""
	}
	line := n.Dialogues[n.TalkCursor%len(n.Dialogues)]
	n.TalkCursor++
	return line
}

func (n *NPC) Draw(screen *ebiten.Image, camX, camY float64, animTick int) {
	if n.Sheet == SheetNPCBoy {
		drawSize := float64(core.HeroCellSize) * core.HeroSpriteScale
		bobY := 0.0
		if (animTick/45)%2 == 1 {
			bobY = -1.0
		}
		sx := float64(n.TX*core.TilePixels) + core.TilePixels/2.0 - drawSize/2.0 - camX
		sy := float64(n.TY*core.TilePixels) + core.TilePixels - drawSize - camY + bobY
		assets.DrawSizedCell(screen, assets.Sheets.NPCBoy, core.HeroCellSize, 1, int(n.Facing), sx, sy, core.HeroSpriteScale, false, 1, 1, 1, 1)
		return
	}

	npcFrame := 1
	if (animTick/24)%2 == 0 {
		npcFrame = 0
	}
	sx := float64(n.TX*core.TilePixels) - camX
	sy := float64(n.TY*core.TilePixels) - camY
	assets.DrawCell(screen, assets.Sheets.Chars, n.SpriteCol+npcFrame, n.SpriteRow+int(n.Facing), sx, sy, core.TileScale)
}
