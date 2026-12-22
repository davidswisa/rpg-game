package world

import "go-game/internal/core"

func BuildCaveMap() *TileMap {

	const w, h = 26, 20
	m := &TileMap{
		Zone:    core.ZoneCave,
		Name:    "CRYSTAL CAVE",
		Width:   w,
		Height:  h,
		Tiles:   make([]TileID, w*h),
		SpawnTX: 2,
		SpawnTY: 9,
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				m.SetTile(x, y, TileStoneWall)
			} else {
				m.SetTile(x, y, TileDarkFloor)
			}
		}
	}
	m.SetTile(2, 9, TileStairsUp) // Exit back to Overworld

	m.Props = []MapProp{
		{TX: 12, TY: 5, Kind: PropChest, Gold: 75, Potion: true},
		{TX: 4, TY: 4, Kind: PropTorch},
	}

	return m

}
