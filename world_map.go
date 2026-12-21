package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type tileID uint8

const (
	tileGrass tileID = iota
	tileFlowers
	tileDirt
	tileStoneFloor
	tileDarkFloor
	tileWoodFloor
	tileStoneWall
	tileBrickWall
	tileRedRoof
	tileWater
	tileTree
	tileStairsDown
	tileStairsUp
	tileBridge
)

func (t tileID) isSolid() bool {
	switch t {
	case tileStoneWall, tileBrickWall, tileRedRoof, tileWater, tileTree:
		return true
	default:
		return false
	}
}

type propKind int

const (
	propChest propKind = iota
	propPot
	propTorch
	propShrine
)

type mapProp struct {
	tx, ty  int
	kind    propKind
	opened  bool
	gold    int
	potion  bool
	message string
}

type npcEntity struct {
	tx, ty     int
	spriteCol  int
	spriteRow  int
	facing     direction
	name       string
	dialogues  []string
	talkCursor int
}

type mapZone int

const (
	zoneOverworld mapZone = 0
	zoneDungeon   mapZone = 1
)

type tileMap struct {
	zone    mapZone
	name    string
	width   int
	height  int
	tiles   []tileID
	props   []mapProp
	npcs    []npcEntity
	spawnTX int
	spawnTY int
}

func (m *tileMap) tileAt(tx, ty int) tileID {
	if tx < 0 || ty < 0 || tx >= m.width || ty >= m.height {
		return tileStoneWall
	}
	return m.tiles[ty*m.width+tx]
}

func (m *tileMap) setTile(tx, ty int, t tileID) {
	if tx < 0 || ty < 0 || tx >= m.width || ty >= m.height {
		return
	}
	m.tiles[ty*m.width+tx] = t
}

func (m *tileMap) propAt(tx, ty int) *mapProp {
	for i := range m.props {
		p := &m.props[i]
		if p.tx == tx && p.ty == ty {
			return p
		}
	}
	return nil
}

func (m *tileMap) npcAt(tx, ty int) *npcEntity {
	for i := range m.npcs {
		n := &m.npcs[i]
		if n.tx == tx && n.ty == ty {
			return n
		}
	}
	return nil
}

func (m *tileMap) isBlockedTile(tx, ty int) bool {
	if m.tileAt(tx, ty).isSolid() {
		return true
	}
	if p := m.propAt(tx, ty); p != nil {
		if p.kind == propPot && p.opened {
			return false
		}
		return true
	}
	if m.npcAt(tx, ty) != nil {
		return true
	}
	return false
}

func (m *tileMap) collidesRect(box aabb) bool {
	minTX := int(math.Floor(box.x / tilePixels))
	maxTX := int(math.Floor((box.x + box.w - 0.001) / tilePixels))
	minTY := int(math.Floor(box.y / tilePixels))
	maxTY := int(math.Floor((box.y + box.h - 0.001) / tilePixels))

	for ty := minTY; ty <= maxTY; ty++ {
		for tx := minTX; tx <= maxTX; tx++ {
			if m.isBlockedTile(tx, ty) {
				return true
			}
		}
	}
	return false
}

func (m *tileMap) draw(screen *ebiten.Image, camX, camY float64, animTick int) {
	startTX := int(math.Max(0, math.Floor(camX/tilePixels)-1))
	endTX := int(math.Min(float64(m.width-1), math.Ceil((camX+screenWidth)/tilePixels)+1))
	startTY := int(math.Max(0, math.Floor(camY/tilePixels)-1))
	endTY := int(math.Min(float64(m.height-1), math.Ceil((camY+screenHeight)/tilePixels)+1))

	torchFrame := (animTick / 10) % 3

	for ty := startTY; ty <= endTY; ty++ {
		for tx := startTX; tx <= endTX; tx++ {
			sx := float64(tx*tilePixels) - camX
			sy := float64(ty*tilePixels) - camY
			t := m.tileAt(tx, ty)
			drawTileSprite(screen, t, sx, sy)
		}
	}

	for i := range m.props {
		p := &m.props[i]
		if p.tx < startTX || p.tx > endTX || p.ty < startTY || p.ty > endTY {
			continue
		}
		sx := float64(p.tx*tilePixels) - camX
		sy := float64(p.ty*tilePixels) - camY

		switch p.kind {
		case propChest:
			row := 0
			if p.opened {
				row = 3
			}
			drawCell(screen, sheets.props, 0, row, sx, sy, tileScale)
		case propPot:
			if !p.opened {
				drawCell(screen, sheets.props, 6, 0, sx, sy, tileScale)
			} else {
				drawCell(screen, sheets.props, 6, 3, sx, sy, tileScale)
			}
		case propTorch:
			drawCell(screen, sheets.props, torchFrame, 4, sx, sy, tileScale)
		case propShrine:
			drawCell(screen, sheets.tiles, 7, 3, sx, sy, tileScale)
		}
	}

	npcFrame := 1
	if (animTick/24)%2 == 0 {
		npcFrame = 0
	}
	for i := range m.npcs {
		n := &m.npcs[i]
		sx := float64(n.tx*tilePixels) - camX
		sy := float64(n.ty*tilePixels) - camY
		drawCell(screen, sheets.chars, n.spriteCol+npcFrame, n.spriteRow+int(n.facing), sx, sy, tileScale)
	}
}

func drawTileSprite(screen *ebiten.Image, t tileID, sx, sy float64) {
	switch t {
	case tileGrass:
		drawCell(screen, sheets.tiles, 0, 8, sx, sy, tileScale)
	case tileFlowers:
		drawCell(screen, sheets.tiles, 0, 8, sx, sy, tileScale)
		drawCell(screen, sheets.tiles, 3, 11, sx, sy, tileScale)
	case tileDirt:
		drawCell(screen, sheets.tiles, 6, 1, sx, sy, tileScale)
	case tileStoneFloor:
		drawCell(screen, sheets.tiles, 1, 7, sx, sy, tileScale)
	case tileDarkFloor:
		drawCell(screen, sheets.tiles, 1, 6, sx, sy, tileScale)
	case tileWoodFloor:
		drawCell(screen, sheets.tiles, 3, 7, sx, sy, tileScale)
	case tileStoneWall:
		drawCell(screen, sheets.tiles, 0, 0, sx, sy, tileScale)
	case tileBrickWall:
		drawCell(screen, sheets.tiles, 3, 0, sx, sy, tileScale)
	case tileRedRoof:
		drawCell(screen, sheets.tiles, 4, 0, sx, sy, tileScale)
	case tileWater:
		drawCell(screen, sheets.tiles, 5, 1, sx, sy, tileScale)
	case tileTree:
		drawCell(screen, sheets.tiles, 0, 8, sx, sy, tileScale)
		drawCell(screen, sheets.tiles, 4, 2, sx, sy, tileScale)
	case tileStairsDown:
		drawCell(screen, sheets.tiles, 1, 7, sx, sy, tileScale)
		drawCell(screen, sheets.props, 9, 2, sx, sy, tileScale)
	case tileStairsUp:
		drawCell(screen, sheets.tiles, 1, 6, sx, sy, tileScale)
		drawCell(screen, sheets.props, 10, 2, sx, sy, tileScale)
	case tileBridge:
		drawCell(screen, sheets.tiles, 5, 1, sx, sy, tileScale)
		drawCell(screen, sheets.tiles, 3, 7, sx, sy, tileScale)
	}
}

func buildOverworldMap() *tileMap {
	const w, h = 28, 22
	m := &tileMap{
		zone:    zoneOverworld,
		name:    "OAKVALE VILLAGE",
		width:   w,
		height:  h,
		tiles:   make([]tileID, w*h),
		spawnTX: 6,
		spawnTY: 7,
	}

	// Fill grass + perimeter forest
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				m.setTile(x, y, tileTree)
			} else if (x*7+y*13)%11 == 0 {
				m.setTile(x, y, tileFlowers)
			} else {
				m.setTile(x, y, tileGrass)
			}
		}
	}

	// River running north-to-south at x = 15..16
	for y := 1; y < h-1; y++ {
		m.setTile(15, y, tileWater)
		m.setTile(16, y, tileWater)
	}
	// Wooden bridge at y = 10..11
	for y := 10; y <= 11; y++ {
		m.setTile(15, y, tileBridge)
		m.setTile(16, y, tileBridge)
	}

	// Dirt roads connecting village -> bridge -> dungeon ruins
	for x := 4; x <= 23; x++ {
		if m.tileAt(x, 10) != tileBridge {
			m.setTile(x, 10, tileDirt)
		}
		if m.tileAt(x, 11) != tileBridge {
			m.setTile(x, 11, tileDirt)
		}
	}
	for y := 6; y <= 16; y++ {
		m.setTile(7, y, tileDirt)
	}

	// Village cottage (top-left x=3..6, y=2..5)
	for x := 3; x <= 6; x++ {
		m.setTile(x, 2, tileRedRoof)
		m.setTile(x, 3, tileRedRoof)
		m.setTile(x, 4, tileBrickWall)
	}
	m.setTile(4, 4, tileWoodFloor) // doorway

	// Southern cottage (x=3..6, y=14..16)
	for x := 3; x <= 6; x++ {
		m.setTile(x, 14, tileRedRoof)
		m.setTile(x, 15, tileBrickWall)
	}
	m.setTile(5, 15, tileWoodFloor)

	// Forest clusters in eastern wilds
	forestSpots := [][2]int{
		{18, 3}, {19, 3}, {18, 4}, {24, 15}, {25, 15}, {25, 16},
		{19, 17}, {20, 17}, {11, 3}, {12, 3}, {11, 17}, {12, 18},
	}
	for _, pt := range forestSpots {
		m.setTile(pt[0], pt[1], tileTree)
	}

	// Ancient Stone Ruins & Dungeon Entrance in north-east (x=21..25, y=3..7)
	for y := 3; y <= 7; y++ {
		for x := 21; x <= 25; x++ {
			if y == 3 || x == 21 || x == 25 || (y == 7 && x != 23) {
				m.setTile(x, y, tileStoneWall)
			} else {
				m.setTile(x, y, tileStoneFloor)
			}
		}
	}
	for y := 7; y <= 10; y++ {
		m.setTile(23, y, tileDirt)
	}
	m.setTile(23, 5, tileStairsDown)

	m.props = []mapProp{
		{tx: 8, ty: 4, kind: propShrine, message: "HEALING SHRINE: HP & MANA RESTORED!"},
		{tx: 3, ty: 5, kind: propPot, potion: true},
		{tx: 6, ty: 5, kind: propPot, gold: 15},
		{tx: 13, ty: 6, kind: propChest, gold: 40, potion: true},
		{tx: 22, ty: 4, kind: propTorch},
		{tx: 24, ty: 4, kind: propTorch},
		{tx: 24, ty: 18, kind: propChest, gold: 65, potion: true},
	}

	m.npcs = []npcEntity{
		{
			tx: 8, ty: 8,
			spriteCol: 3, spriteRow: 0, facing: dirDown,
			name: "ELDER MIRA",
			dialogues: []string{
				"WELCOME HERO! SHADOWS STIR EAST BEYOND THE BRIDGE.",
				"SLAY THE DREAD NECROMANCER IN THE CRYPT BELOW!",
				"TOUCH THE BLUE SHRINE NORTH OF ME TO HEAL ANYTIME.",
			},
		},
		{
			tx: 13, ty: 12,
			spriteCol: 6, spriteRow: 0, facing: dirUp,
			name: "GUARD ROWAN",
			dialogues: []string{
				"SPACE OR J SWINGS YOUR BLADE. K CASTS FIRE MAGIC!",
				"SMASH POTS & CHESTS WITH E OR SPACE FOR POTIONS.",
				"PRESS H ANYTIME TO DRINK A HEALING POTION.",
			},
		},
	}

	return m
}

func buildDungeonMap() *tileMap {
	const w, h = 26, 20
	m := &tileMap{
		zone:    zoneDungeon,
		name:    "SHADOW CRYPT",
		width:   w,
		height:  h,
		tiles:   make([]tileID, w*h),
		spawnTX: 3,
		spawnTY: 10,
	}

	// Fill solid stone walls first
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.setTile(x, y, tileStoneWall)
		}
	}

	carveRoom := func(x0, y0, x1, y1 int, floor tileID) {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				m.setTile(x, y, floor)
			}
		}
	}

	// Entrance chamber (west)
	carveRoom(2, 7, 6, 13, tileDarkFloor)
	// Central hall
	carveRoom(9, 4, 15, 15, tileDarkFloor)
	// Corridor entrance -> central hall
	carveRoom(6, 9, 9, 11, tileStoneFloor)
	// Northern treasure alcove
	carveRoom(11, 2, 13, 4, tileStoneFloor)
	// Throne / Boss sanctum (east)
	carveRoom(18, 5, 23, 14, tileStoneFloor)
	// Corridor central hall -> boss sanctum
	carveRoom(15, 9, 18, 10, tileStoneFloor)

	// Pillars in central hall
	m.setTile(11, 7, tileBrickWall)
	m.setTile(13, 7, tileBrickWall)
	m.setTile(11, 12, tileBrickWall)
	m.setTile(13, 12, tileBrickWall)

	// Stairs back up to Overworld
	m.setTile(3, 10, tileStairsUp)

	m.props = []mapProp{
		{tx: 2, ty: 7, kind: propTorch},
		{tx: 6, ty: 7, kind: propTorch},
		{tx: 9, ty: 4, kind: propTorch},
		{tx: 15, ty: 4, kind: propTorch},
		{tx: 18, ty: 5, kind: propTorch},
		{tx: 23, ty: 5, kind: propTorch},
		{tx: 18, ty: 14, kind: propTorch},
		{tx: 23, ty: 14, kind: propTorch},
		{tx: 12, ty: 2, kind: propChest, gold: 100, potion: true},
		{tx: 9, ty: 15, kind: propPot, potion: true},
		{tx: 15, ty: 15, kind: propPot, gold: 35},
		{tx: 5, ty: 13, kind: propShrine, message: "ANCIENT FONT: VITALITY RESTORED!"},
	}

	return m
}
