package world

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"go-game/internal/assets"
	"go-game/internal/core"
	"go-game/internal/npc"
)

type TileID uint8

const (
	TileGrass TileID = iota
	TileFlowers
	TileDirt
	TileStoneFloor
	TileDarkFloor
	TileWoodFloor
	TileStoneWall
	TileBrickWall
	TileRedRoof
	TileWater
	TileTree
	TileStairsDown
	TileStairsUp
	TileBridge
)

func (t TileID) IsSolid() bool {
	switch t {
	case TileStoneWall, TileBrickWall, TileRedRoof, TileWater, TileTree:
		return true
	default:
		return false
	}
}

type PropKind int

const (
	PropChest PropKind = iota
	PropPot
	PropTorch
	PropShrine
)

type MapProp struct {
	TX, TY  int
	Kind    PropKind
	Opened  bool
	Gold    int
	Potion  bool
	Message string
}

type TileMap struct {
	Zone    core.MapZone
	Name    string
	Width   int
	Height  int
	Tiles   []TileID
	Props   []MapProp
	NPCs    []npc.NPC
	SpawnTX int
	SpawnTY int
}

func (m *TileMap) WidthTiles() int  { return m.Width }
func (m *TileMap) HeightTiles() int { return m.Height }

func (m *TileMap) TileAt(tx, ty int) TileID {
	if tx < 0 || ty < 0 || tx >= m.Width || ty >= m.Height {
		return TileStoneWall
	}
	return m.Tiles[ty*m.Width+tx]
}

func (m *TileMap) SetTile(tx, ty int, t TileID) {
	if tx < 0 || ty < 0 || tx >= m.Width || ty >= m.Height {
		return
	}
	m.Tiles[ty*m.Width+tx] = t
}

func (m *TileMap) PropAt(tx, ty int) *MapProp {
	for i := range m.Props {
		p := &m.Props[i]
		if p.TX == tx && p.TY == ty {
			return p
		}
	}
	return nil
}

func (m *TileMap) NPCAt(tx, ty int) *npc.NPC {
	for i := range m.NPCs {
		n := &m.NPCs[i]
		if n.TX == tx && n.TY == ty {
			return n
		}
	}
	return nil
}

func (m *TileMap) IsBlockedTile(tx, ty int) bool {
	if m.TileAt(tx, ty).IsSolid() {
		return true
	}
	if p := m.PropAt(tx, ty); p != nil {
		if p.Kind == PropPot && p.Opened {
			return false
		}
		return true
	}
	if m.NPCAt(tx, ty) != nil {
		return true
	}
	return false
}

func (m *TileMap) CollidesRect(box core.AABB) bool {
	minTX := int(math.Floor(box.X / core.TilePixels))
	maxTX := int(math.Floor((box.X + box.W - 0.001) / core.TilePixels))
	minTY := int(math.Floor(box.Y / core.TilePixels))
	maxTY := int(math.Floor((box.Y + box.H - 0.001) / core.TilePixels))

	for ty := minTY; ty <= maxTY; ty++ {
		for tx := minTX; tx <= maxTX; tx++ {
			if m.IsBlockedTile(tx, ty) {
				return true
			}
		}
	}
	return false
}

func (m *TileMap) Draw(screen *ebiten.Image, camX, camY float64, animTick int) {
	startTX := int(math.Max(0, math.Floor(camX/core.TilePixels)-1))
	endTX := int(math.Min(float64(m.Width-1), math.Ceil((camX+core.ScreenWidth)/core.TilePixels)+1))
	startTY := int(math.Max(0, math.Floor(camY/core.TilePixels)-1))
	endTY := int(math.Min(float64(m.Height-1), math.Ceil((camY+core.ScreenHeight)/core.TilePixels)+1))

	torchFrame := (animTick / 10) % 3

	for ty := startTY; ty <= endTY; ty++ {
		for tx := startTX; tx <= endTX; tx++ {
			sx := float64(tx*core.TilePixels) - camX
			sy := float64(ty*core.TilePixels) - camY
			DrawTileSprite(screen, m.TileAt(tx, ty), sx, sy)
		}
	}

	for i := range m.Props {
		p := &m.Props[i]
		if p.TX < startTX || p.TX > endTX || p.TY < startTY || p.TY > endTY {
			continue
		}
		sx := float64(p.TX*core.TilePixels) - camX
		sy := float64(p.TY*core.TilePixels) - camY

		switch p.Kind {
		case PropChest:
			row := 0
			if p.Opened {
				row = 3
			}
			assets.DrawCell(screen, assets.Sheets.Props, 0, row, sx, sy, core.TileScale)
		case PropPot:
			row := 0
			if p.Opened {
				row = 3
			}
			assets.DrawCell(screen, assets.Sheets.Props, 6, row, sx, sy, core.TileScale)
		case PropTorch:
			assets.DrawCell(screen, assets.Sheets.Props, torchFrame, 4, sx, sy, core.TileScale)
		case PropShrine:
			assets.DrawCell(screen, assets.Sheets.Tiles, 7, 3, sx, sy, core.TileScale)
		}
	}

	for i := range m.NPCs {
		m.NPCs[i].Draw(screen, camX, camY, animTick)
	}
}

func DrawTileSprite(screen *ebiten.Image, t TileID, sx, sy float64) {
	switch t {
	case TileGrass:
		assets.DrawCell(screen, assets.Sheets.Tiles, 0, 8, sx, sy, core.TileScale)
	case TileFlowers:
		assets.DrawCell(screen, assets.Sheets.Tiles, 0, 8, sx, sy, core.TileScale)
		assets.DrawCell(screen, assets.Sheets.Tiles, 3, 11, sx, sy, core.TileScale)
	case TileDirt:
		assets.DrawCell(screen, assets.Sheets.Tiles, 6, 1, sx, sy, core.TileScale)
	case TileStoneFloor:
		assets.DrawCell(screen, assets.Sheets.Tiles, 1, 7, sx, sy, core.TileScale)
	case TileDarkFloor:
		assets.DrawCell(screen, assets.Sheets.Tiles, 1, 6, sx, sy, core.TileScale)
	case TileWoodFloor:
		assets.DrawCell(screen, assets.Sheets.Tiles, 3, 7, sx, sy, core.TileScale)
	case TileStoneWall:
		assets.DrawCell(screen, assets.Sheets.Tiles, 0, 0, sx, sy, core.TileScale)
	case TileBrickWall:
		assets.DrawCell(screen, assets.Sheets.Tiles, 3, 0, sx, sy, core.TileScale)
	case TileRedRoof:
		assets.DrawCell(screen, assets.Sheets.Tiles, 4, 0, sx, sy, core.TileScale)
	case TileWater:
		assets.DrawCell(screen, assets.Sheets.Tiles, 5, 1, sx, sy, core.TileScale)
	case TileTree:
		assets.DrawCell(screen, assets.Sheets.Tiles, 0, 8, sx, sy, core.TileScale)
		assets.DrawCell(screen, assets.Sheets.Tiles, 4, 2, sx, sy, core.TileScale)
	case TileStairsDown:
		assets.DrawCell(screen, assets.Sheets.Tiles, 1, 7, sx, sy, core.TileScale)
		assets.DrawCell(screen, assets.Sheets.Props, 9, 2, sx, sy, core.TileScale)
	case TileStairsUp:
		assets.DrawCell(screen, assets.Sheets.Tiles, 1, 6, sx, sy, core.TileScale)
		assets.DrawCell(screen, assets.Sheets.Props, 10, 2, sx, sy, core.TileScale)
	case TileBridge:
		assets.DrawCell(screen, assets.Sheets.Tiles, 5, 1, sx, sy, core.TileScale)
		assets.DrawCell(screen, assets.Sheets.Tiles, 3, 7, sx, sy, core.TileScale)
	}
}
