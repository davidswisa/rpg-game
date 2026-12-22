package world

import (
	"testing"

	"go-game/internal/core"
	"go-game/internal/player"
)

func TestWorldMapsAndCollision(t *testing.T) {
	over := BuildOverworldMap()
	dung := BuildDungeonMap()

	if over.TileAt(over.SpawnTX, over.SpawnTY).IsSolid() {
		t.Fatalf("expected overworld hero spawn tile (%d,%d) to be walkable", over.SpawnTX, over.SpawnTY)
	}
	if dung.TileAt(dung.SpawnTX, dung.SpawnTY) != TileStairsUp {
		t.Fatalf("expected dungeon spawn tile to be TileStairsUp")
	}
	if !over.TileAt(0, 0).IsSolid() {
		t.Fatalf("expected perimeter tree tile (0,0) to be solid")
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
}
