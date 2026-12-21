package npc

import (
	"github.com/hajimehoshi/ebiten/v2"

	"go-game/internal/assets"
	"go-game/internal/core"
)

type NPC struct {
	TX, TY     int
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

func (n *NPC) NextDialogue() string {
	if len(n.Dialogues) == 0 {
		return ""
	}
	line := n.Dialogues[n.TalkCursor%len(n.Dialogues)]
	n.TalkCursor++
	return line
}

func (n *NPC) Draw(screen *ebiten.Image, camX, camY float64, animTick int) {
	npcFrame := 1
	if (animTick/24)%2 == 0 {
		npcFrame = 0
	}
	sx := float64(n.TX*core.TilePixels) - camX
	sy := float64(n.TY*core.TilePixels) - camY
	assets.DrawCell(screen, assets.Sheets.Chars, n.SpriteCol+npcFrame, n.SpriteRow+int(n.Facing), sx, sy, core.TileScale)
}
