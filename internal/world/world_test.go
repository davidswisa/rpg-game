package world

import (
	"testing"

	"go-game/internal/core"
	"go-game/internal/player"
)

func TestWorldMapsAndCollision(t *testing.T) {
	over := BuildOverworldMap()
	dung := BuildDungeonMap()
	cave := BuildCaveMap()

	if over.TileAt(over.SpawnTX, over.SpawnTY).IsSolid() {
		t.Fatalf("expected overworld hero spawn tile (%d,%d) to be walkable", over.SpawnTX, over.SpawnTY)
	}
	if over.TileAt(10, 4) != TileStairsDown {
		t.Fatalf("expected overworld cave entrance at (10,4) to be TileStairsDown")
	}
	if dung.TileAt(dung.SpawnTX, dung.SpawnTY) != TileStairsUp {
		t.Fatalf("expected dungeon spawn tile to be TileStairsUp")
	}
	if cave.TileAt(cave.SpawnTX, cave.SpawnTY) != TileStairsUp {
		t.Fatalf("expected cave spawn tile (%d,%d) to be TileStairsUp", cave.SpawnTX, cave.SpawnTY)
	}
	if !over.TileAt(0, 0).IsSolid() {
		t.Fatalf("expected perimeter tree tile (0,0) to be solid")
	}
	if !cave.TileAt(0, 0).IsSolid() {
		t.Fatalf("expected perimeter cave wall tile (0,0) to be solid")
	}

	h := player.NewHero(over.SpawnTX, over.SpawnTY)
	startX := h.Pos.X
	h.MoveWithSlide(1, 0, over)
	if h.Pos.X <= startX {
		t.Fatalf("expected hero to move east on open village turf")
	}

	h.Pos = core.Vector{X: core.TilePixels + player.HeroHitboxSize/2.0, Y: float64(over.SpawnTY*core.TilePixels) + core.TilePixels/2.0}
	beforeX := h.Pos.X
	h.MoveWithSlide(-1, 0, over)
	if h.Pos.X < beforeX-0.01 {
		t.Fatalf("expected solid tree border to block westward movement, before=%v after=%v", beforeX, h.Pos.X)
	}

	caveHero := player.NewHero(cave.SpawnTX, cave.SpawnTY)
	caveStartX := caveHero.Pos.X
	caveHero.MoveWithSlide(1, 0, cave)
	if caveHero.Pos.X <= caveStartX {
		t.Fatalf("expected hero to move east on open cave floor")
	}
	caveHero.Pos = core.Vector{X: core.TilePixels + player.HeroHitboxSize/2.0, Y: float64(cave.SpawnTY*core.TilePixels) + core.TilePixels/2.0}
	caveBeforeX := caveHero.Pos.X
	caveHero.MoveWithSlide(-1, 0, cave)
	if caveHero.Pos.X < caveBeforeX-0.01 {
		t.Fatalf("expected solid cave wall border to block westward movement, before=%v after=%v", caveBeforeX, caveHero.Pos.X)
	}
}

func TestChestOpeningAnimationFrames(t *testing.T) {
	chest := MapProp{TX: 13, TY: 6, Kind: PropChest, Gold: 40}
	baseRow := 2

	for _, tick := range []int{0, 7, 25, 120} {
		col, row := chest.ChestFrame(baseRow, tick)
		if col != 0 || row != baseRow {
			t.Fatalf("closed chest at tick %d: expected (0,%d), got (%d,%d)", tick, baseRow, col, row)
		}
	}

	chest.Opened = true
	chest.OpenedAtTick = 10
	for frame := 0; frame < core.ChestOpenFrames; frame++ {
		tick := chest.OpenedAtTick + frame*core.ChestFrameTicks
		col, row := chest.ChestFrame(baseRow, tick)
		wantCol := frame % core.ChestCols
		wantRow := baseRow + frame/core.ChestCols
		if col != wantCol || row != wantRow {
			t.Fatalf("opening frame %d (tick %d): expected (%d,%d), got (%d,%d)", frame, tick, wantCol, wantRow, col, row)
		}
	}

	for _, lateTick := range []int{10 + core.ChestOpenFrames*core.ChestFrameTicks, 500} {
		col, row := chest.ChestFrame(baseRow, lateTick)
		if col != core.ChestCols-1 || row != baseRow+1 {
			t.Fatalf("finished chest at tick %d: expected (%d,%d), got (%d,%d)", lateTick, core.ChestCols-1, baseRow+1, col, row)
		}
	}
}
