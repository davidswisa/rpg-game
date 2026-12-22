package world

import (
	"image"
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
	TX, TY       int
	Kind         PropKind
	Opened       bool
	OpenedAtTick int
	Gold         int
	Potion       bool
	Message      string
}

func (p *MapProp) ChestFrame(baseRow, animTick int) (col, row int) {
	if !p.Opened {
		return 0, baseRow
	}
	frameIdx := core.ChestOpenFrames - 1
	if p.OpenedAtTick > 0 {
		elapsed := animTick - p.OpenedAtTick
		if elapsed >= 0 && elapsed < core.ChestOpenFrames*core.ChestFrameTicks {
			frameIdx = elapsed / core.ChestFrameTicks
		}
	}
	col = frameIdx % core.ChestCols
	row = baseRow + frameIdx/core.ChestCols
	return col, row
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
		if (p.Kind == PropChest || p.Kind == PropPot) && p.Opened {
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

type SpriteEmitter func(sheet assets.TilesetID, src image.Rectangle, dstX, dstY, dstW, dstH float64, r, g, b, a float32)

func cellRect48(col, row int) image.Rectangle {
	const sz = core.TilePixels
	return image.Rect(col*sz, row*sz, (col+1)*sz, (row+1)*sz)
}

func emitAutotile96(emit SpriteEmitter, sheet assets.TilesetID, ox, oy int, dstX, dstY float64, sameL, sameR, sameU, sameD bool) {
	const half = core.TilePixels / 2
	if sameL && sameR && sameU && sameD {
		emit(sheet, image.Rect(ox+24, oy+24, ox+72, oy+72), dstX, dstY, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
		return
	}

	tlX, trX := ox, ox+72
	if sameL {
		tlX = ox + 24
	}
	if sameR {
		trX = ox + 48
	}
	tuY, tdY := oy, oy+72
	if sameU {
		tuY = oy + 24
	}
	if sameD {
		tdY = oy + 48
	}

	emit(sheet, image.Rect(tlX, tuY, tlX+half, tuY+half), dstX, dstY, half, half, 1, 1, 1, 1)
	emit(sheet, image.Rect(trX, tuY, trX+half, tuY+half), dstX+half, dstY, half, half, 1, 1, 1, 1)
	emit(sheet, image.Rect(tlX, tdY, tlX+half, tdY+half), dstX, dstY+half, half, half, 1, 1, 1, 1)
	emit(sheet, image.Rect(trX, tdY, trX+half, tdY+half), dstX+half, dstY+half, half, half, 1, 1, 1, 1)
}

func isWaterLike(t TileID) bool {
	return t == TileWater || t == TileBridge
}

func isRoadLike(t TileID) bool {
	return t == TileDirt || t == TileBridge || t == TileStoneFloor
}

func autotileInteriorRect(blockCol, blockRow int) image.Rectangle {
	ox := blockCol * core.TilePixels
	oy := (blockRow + 1) * core.TilePixels
	return image.Rect(ox+24, oy+24, ox+72, oy+72)
}

func (m *TileMap) EmitSprites(startTX, endTX, startTY, endTY, animTick int, emit SpriteEmitter) {
	if startTX < 0 {
		startTX = 0
	}
	if startTY < 0 {
		startTY = 0
	}
	if endTX >= m.Width {
		endTX = m.Width - 1
	}
	if endTY >= m.Height {
		endTY = m.Height - 1
	}

	waterCycle := [4]int{0, 2, 4, 2}
	waterBlockCol := waterCycle[(animTick/18)%4]

	grassSrc := autotileInteriorRect(0, 0)
	overworldStoneSrc := autotileInteriorRect(0, 9)
	woodFloorSrc := autotileInteriorRect(0, 0)
	dungeonLightFloorSrc := autotileInteriorRect(0, 3)
	dungeonDarkFloorSrc := autotileInteriorRect(2, 3)

	emitCell := func(sheet assets.TilesetID, col, row int, dx, dy float64) {
		emit(sheet, cellRect48(col, row), dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
	}
	emitGrass := func(dx, dy float64) {
		emit(assets.TilesetOutsideA2, grassSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
	}
	emitDungeonStone := func(dx, dy float64) {
		emit(assets.TilesetInsideA2, dungeonLightFloorSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
	}
	emitDungeonDark := func(dx, dy float64) {
		emit(assets.TilesetInsideA2, dungeonDarkFloorSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
	}

	emitWater := func(tx, ty int, dx, dy float64) {
		emitGrass(dx, dy)
		emitAutotile96(
			emit,
			assets.TilesetOutsideA1,
			waterBlockCol*core.TilePixels,
			1*core.TilePixels,
			dx, dy,
			isWaterLike(m.TileAt(tx-1, ty)),
			isWaterLike(m.TileAt(tx+1, ty)),
			isWaterLike(m.TileAt(tx, ty-1)),
			isWaterLike(m.TileAt(tx, ty+1)),
		)
	}

	isDungeon := m.Zone == core.ZoneDungeon || m.Zone == core.ZoneCave

	// Pass 1: Terrain, walls, roofs, stairs, and bridges
	for ty := startTY; ty <= endTY; ty++ {
		for tx := startTX; tx <= endTX; tx++ {
			dx := float64(tx * core.TilePixels)
			dy := float64(ty * core.TilePixels)
			t := m.TileAt(tx, ty)

			switch t {
			case TileGrass:
				emitGrass(dx, dy)
			case TileFlowers:
				emitGrass(dx, dy)
				flowerCol := 4 + (tx*3+ty*5)%4
				emitCell(assets.TilesetOutsideB, flowerCol, 14, dx, dy)
			case TileDirt:
				emitGrass(dx, dy)
				emitAutotile96(
					emit,
					assets.TilesetOutsideA2,
					2*core.TilePixels,
					4*core.TilePixels,
					dx, dy,
					isRoadLike(m.TileAt(tx-1, ty)),
					isRoadLike(m.TileAt(tx+1, ty)),
					isRoadLike(m.TileAt(tx, ty-1)),
					isRoadLike(m.TileAt(tx, ty+1)),
				)
			case TileStoneFloor:
				if isDungeon {
					emitDungeonStone(dx, dy)
				} else {
					emit(assets.TilesetOutsideA2, overworldStoneSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
				}
			case TileDarkFloor:
				emitDungeonDark(dx, dy)
			case TileWoodFloor:
				emit(assets.TilesetInsideA2, woodFloorSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
			case TileStoneWall:
				sameL := m.TileAt(tx-1, ty) == TileStoneWall
				sameR := m.TileAt(tx+1, ty) == TileStoneWall
				sameU := m.TileAt(tx, ty-1) == TileStoneWall
				sameD := m.TileAt(tx, ty+1) == TileStoneWall
				wallSheet := assets.TilesetOutsideA4
				if isDungeon {
					wallSheet = assets.TilesetInsideA4
				}
				if sameD {
					emitAutotile96(emit, wallSheet, 0, 1*core.TilePixels, dx, dy, sameL, sameR, sameU, m.TileAt(tx, ty+2) == TileStoneWall)
				} else {
					faceSameL := sameL && m.TileAt(tx-1, ty+1) != TileStoneWall
					faceSameR := sameR && m.TileAt(tx+1, ty+1) != TileStoneWall
					emitAutotile96(emit, wallSheet, 0, 3*core.TilePixels, dx, dy, faceSameL, faceSameR, false, false)
				}
			case TileBrickWall:
				if isDungeon {
					emitDungeonDark(dx, dy)
					emitAutotile96(emit, assets.TilesetInsideA4, 10*core.TilePixels, 3*core.TilePixels, dx, dy, false, false, false, false)
				} else {
					sameL := m.TileAt(tx-1, ty) == TileBrickWall
					sameR := m.TileAt(tx+1, ty) == TileBrickWall
					emitAutotile96(emit, assets.TilesetOutsideA3, 2*core.TilePixels, 4*core.TilePixels, dx, dy, sameL, sameR, false, false)
				}
			case TileRedRoof:
				sameL := m.TileAt(tx-1, ty) == TileRedRoof
				sameR := m.TileAt(tx+1, ty) == TileRedRoof
				sameU := m.TileAt(tx, ty-1) == TileRedRoof
				sameD := m.TileAt(tx, ty+1) == TileRedRoof
				emitAutotile96(emit, assets.TilesetOutsideA3, 2*core.TilePixels, 0, dx, dy, sameL, sameR, sameU, sameD)
			case TileWater:
				emitWater(tx, ty, dx, dy)
			case TileTree:
				emitGrass(dx, dy)
			case TileStairsDown:
				if isDungeon {
					emitDungeonStone(dx, dy)
				} else {
					emit(assets.TilesetOutsideA2, overworldStoneSrc, dx, dy, core.TilePixels, core.TilePixels, 1, 1, 1, 1)
				}
				emitCell(assets.TilesetInsideB, 3, 0, dx, dy)
			case TileStairsUp:
				emitDungeonDark(dx, dy)
				emitCell(assets.TilesetInsideB, 2, 1, dx, dy)
			case TileBridge:
				emitWater(tx, ty, dx, dy)
				emitCell(assets.TilesetOutsideB, 1, 0, dx, dy)
			}
		}
	}

	// Pass 2: Tree canopies
	for ty := startTY; ty <= endTY; ty++ {
		for tx := startTX; tx <= endTX; tx++ {
			if m.TileAt(tx, ty) != TileTree {
				continue
			}
			dx := float64(tx * core.TilePixels)
			dy := float64(ty * core.TilePixels)
			variantX := ((tx + ty) % 2) * 96
			src := image.Rect(variantX, 4*core.TilePixels, variantX+96, 6*core.TilePixels)
			const treeSize = 56.0
			emit(assets.TilesetOutsideDTrees, src, dx-(treeSize-core.TilePixels)/2, dy+core.TilePixels-treeSize, treeSize, treeSize, 1, 1, 1, 1)
		}
	}

	// Pass 3: Interactive props (chests, pots, braziers, shrines)
	flicker := [3]float32{1.0, 1.12, 0.94}[(animTick/10)%3]
	for i := range m.Props {
		p := &m.Props[i]
		if p.TX < startTX || p.TX > endTX || p.TY < startTY || p.TY > endTY {
			continue
		}
		dx := float64(p.TX * core.TilePixels)
		dy := float64(p.TY * core.TilePixels)

		switch p.Kind {
		case PropChest, PropPot:
			baseRow := 0
			if p.Kind == PropChest {
				switch m.Zone {
				case core.ZoneDungeon:
					baseRow = 6
				case core.ZoneCave:
					baseRow = 4
				default:
					if p.Gold >= 60 {
						baseRow = 2
					}
				}
			}
			col, row := p.ChestFrame(baseRow, animTick)
			src := image.Rect(col*core.ChestCellW, row*core.ChestCellH, (col+1)*core.ChestCellW, (row+1)*core.ChestCellH)
			emit(assets.TilesetChests, src, dx, dy-4, float64(core.ChestCellW)*1.5, float64(core.ChestCellH)*1.5, 1, 1, 1, 1)
		case PropTorch:
			src := image.Rect(8*core.TilePixels, 4*core.TilePixels, 9*core.TilePixels, 6*core.TilePixels)
			emit(assets.TilesetInsideC, src, dx, dy+core.TilePixels-60, core.TilePixels, 60, flicker, flicker*0.97, flicker*0.9, 1)
		case PropShrine:
			src := image.Rect(8*core.TilePixels, 3*core.TilePixels, 9*core.TilePixels, 5*core.TilePixels)
			emit(assets.TilesetOutsideC, src, dx, dy+core.TilePixels-72, core.TilePixels, 72, 1, 1, 1, 1)
		}
	}
}

func (m *TileMap) Draw(screen *ebiten.Image, camX, camY float64, animTick int) {
	startTX := int(math.Max(0, math.Floor(camX/core.TilePixels)-1))
	endTX := int(math.Min(float64(m.Width-1), math.Ceil((camX+core.ScreenWidth)/core.TilePixels)+1))
	startTY := int(math.Max(0, math.Floor(camY/core.TilePixels)-1))
	endTY := int(math.Min(float64(m.Height-1), math.Ceil((camY+core.ScreenHeight)/core.TilePixels)+1))

	m.EmitSprites(startTX, endTX, startTY, endTY, animTick, func(sheet assets.TilesetID, src image.Rectangle, dstX, dstY, dstW, dstH float64, r, g, b, a float32) {
		assets.DrawSubRect(screen, assets.Sheets.Tilesets[sheet], src, dstX-camX, dstY-camY, dstW, dstH, r, g, b, a)
	})

	for i := range m.NPCs {
		m.NPCs[i].Draw(screen, camX, camY, animTick)
	}
}
