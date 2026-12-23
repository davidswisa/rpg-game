package world

import (
	"go-game/internal/core"
	"go-game/internal/npc"
)

func BuildOverworldMap() *TileMap {
	const w, h = 28, 22
	m := &TileMap{
		Zone:    core.ZoneOverworld,
		Name:    "OAKVALE VILLAGE",
		Width:   w,
		Height:  h,
		Tiles:   make([]TileID, w*h),
		SpawnTX: 6,
		SpawnTY: 7,
	}

	// Fill grass + perimeter forest
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				m.SetTile(x, y, TileTree)
			} else if (x*7+y*13)%11 == 0 {
				m.SetTile(x, y, TileFlowers)
			} else {
				m.SetTile(x, y, TileGrass)
			}
		}
	}

	// River running north-to-south at x = 15..16
	for y := 1; y < h-1; y++ {
		m.SetTile(15, y, TileWater)
		m.SetTile(16, y, TileWater)
	}

	// TODO: fix bridge sprite
	// Wooden bridge at y = 10..11
	for y := 10; y <= 11; y++ {
		m.SetTile(15, y, TileBridge)
		m.SetTile(16, y, TileBridge)
	}

	// Dirt roads connecting village -> bridge -> dungeon ruins
	for x := 4; x <= 23; x++ {
		if m.TileAt(x, 10) != TileBridge {
			m.SetTile(x, 10, TileDirt)
		}
		if m.TileAt(x, 11) != TileBridge {
			m.SetTile(x, 11, TileDirt)
		}
	}
	for y := 6; y <= 16; y++ {
		m.SetTile(6, y, TileDirt)
		m.SetTile(7, y, TileDirt)
	}

	// Village cottage (top-left x=3..6, y=2..5)
	for x := 3; x <= 6; x++ {
		m.SetTile(x, 2, TileRedRoof)
		m.SetTile(x, 3, TileRedRoof)
		m.SetTile(x, 4, TileBrickWall)
	}
	m.SetTile(4, 4, TileWoodFloor) // doorway

	// Southern cottage (x=3..6, y=14..16)
	for x := 3; x <= 6; x++ {
		m.SetTile(x, 14, TileRedRoof)
		m.SetTile(x, 15, TileBrickWall)
	}
	m.SetTile(5, 15, TileWoodFloor)

	// Forest clusters in eastern wilds
	forestSpots := [][2]int{
		{18, 3}, {19, 3}, {18, 4}, {24, 15}, {25, 15}, {25, 16},
		{19, 17}, {20, 17}, {11, 3}, {12, 3}, {11, 17}, {12, 18},
	}
	for _, pt := range forestSpots {
		m.SetTile(pt[0], pt[1], TileTree)
	}

	// Ancient Stone Ruins & Dungeon Entrance in north-east (x=21..25, y=3..7)
	for y := 3; y <= 7; y++ {
		for x := 21; x <= 25; x++ {
			if y == 3 || x == 21 || x == 25 || (y == 7 && x != 23) {
				m.SetTile(x, y, TileStoneWall)
			} else {
				m.SetTile(x, y, TileStoneFloor)
			}
		}
	}
	for y := 7; y <= 10; y++ {
		m.SetTile(23, y, TileDirt)
		m.SetTile(24, y, TileDirt)
	}
	m.SetTile(23, 5, TileStairsDown)
	// Crystal Cave entrance north of village
	m.SetTile(10, 4, TileStairsDown)

	m.Props = []MapProp{
		{TX: 8, TY: 4, Kind: PropShrine, Message: "HEALING SHRINE: HP & MANA RESTORED!"},
		{TX: 3, TY: 5, Kind: PropChest, Potion: true},
		{TX: 6, TY: 5, Kind: PropChest, Gold: 15},
		{TX: 13, TY: 6, Kind: PropChest, Gold: 40, Potion: true},
		{TX: 22, TY: 4, Kind: PropTorch},
		{TX: 24, TY: 4, Kind: PropTorch},
		{TX: 24, TY: 18, Kind: PropChest, Gold: 65, Potion: true},
	}

	m.NPCs = npc.SpawnOverworldNPCs()

	return m
}
