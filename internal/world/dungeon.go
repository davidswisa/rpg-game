package world

import "go-game/internal/core"

func BuildDungeonMap() *TileMap {
	const w, h = 26, 20
	m := &TileMap{
		Zone:    core.ZoneDungeon,
		Name:    "SHADOW CRYPT",
		Width:   w,
		Height:  h,
		Tiles:   make([]TileID, w*h),
		SpawnTX: 3,
		SpawnTY: 10,
	}

	// Fill solid stone walls first
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.SetTile(x, y, TileStoneWall)
		}
	}

	carveRoom := func(x0, y0, x1, y1 int, floor TileID) {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				m.SetTile(x, y, floor)
			}
		}
	}

	// Entrance chamber (west)
	carveRoom(2, 7, 6, 13, TileDarkFloor)
	// Central hall
	carveRoom(9, 4, 15, 15, TileDarkFloor)
	// Corridor entrance -> central hall
	carveRoom(6, 9, 9, 11, TileStoneFloor)
	// Northern treasure alcove
	carveRoom(11, 2, 13, 4, TileStoneFloor)
	// Throne / Boss sanctum (east)
	carveRoom(18, 5, 23, 14, TileStoneFloor)
	// Corridor central hall -> boss sanctum
	carveRoom(15, 9, 18, 10, TileStoneFloor)

	// Pillars in central hall
	m.SetTile(11, 7, TileBrickWall)
	m.SetTile(13, 7, TileBrickWall)
	m.SetTile(11, 12, TileBrickWall)
	m.SetTile(13, 12, TileBrickWall)

	// Stairs back up to Overworld
	m.SetTile(3, 10, TileStairsUp)

	m.Props = []MapProp{
		{TX: 2, TY: 7, Kind: PropTorch},
		{TX: 6, TY: 7, Kind: PropTorch},
		{TX: 9, TY: 4, Kind: PropTorch},
		{TX: 15, TY: 4, Kind: PropTorch},
		{TX: 18, TY: 5, Kind: PropTorch},
		{TX: 23, TY: 5, Kind: PropTorch},
		{TX: 18, TY: 14, Kind: PropTorch},
		{TX: 23, TY: 14, Kind: PropTorch},
		{TX: 12, TY: 2, Kind: PropChest, Gold: 100, Potion: true},
		{TX: 9, TY: 15, Kind: PropChest, Potion: true},
		{TX: 14, TY: 15, Kind: PropChest, Gold: 35},
		{TX: 5, TY: 13, Kind: PropShrine, Message: "ANCIENT FONT: VITALITY RESTORED!"},
	}

	return m
}
