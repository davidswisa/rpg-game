package assets

import (
	"os"
	"path/filepath"
	"testing"

	"go-game/internal/core"
)

func TestSpriteSheetsDecode(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", ".."))

	paths := []string{
		"images/rpg/characters.png",
		HeroSpritePath,
		NPCBoySpritePath,
		GhostSpritePath,
		SlimeSpritePath,
		GoldCoinSpritePath,
		"images/rpg/dead.png",
	}
	for id := TilesetID(0); id < TilesetCount; id++ {
		paths = append(paths, TilesetPath(id))
	}
	for _, p := range paths {
		img, err := DecodePNG(fsys, p)
		if err != nil {
			t.Fatalf("failed decoding %s: %v", p, err)
		}
		if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("unexpected zero bounds for %s", p)
		}
	}

	for _, p := range []string{HeroSpritePath, NPCBoySpritePath, GhostSpritePath, SlimeSpritePath} {
		img, err := DecodePNG(fsys, p)
		if err != nil {
			t.Fatalf("failed decoding %s: %v", p, err)
		}
		if img.Bounds().Dx()/core.HeroCellSize != 3 || img.Bounds().Dy()/core.HeroCellSize != 4 {
			t.Fatalf("%s: expected 3x4 sheet of %dx%d cells, got bounds %v", p, core.HeroCellSize, core.HeroCellSize, img.Bounds())
		}
	}

	coinImg, err := DecodePNG(fsys, GoldCoinSpritePath)
	if err != nil {
		t.Fatalf("failed decoding %s: %v", GoldCoinSpritePath, err)
	}
	if coinImg.Bounds().Dx() != core.CoinCellSize*core.CoinFrames || coinImg.Bounds().Dy() != core.CoinCellSize {
		t.Fatalf("expected %dx1 coin strip of %dx%d cells, got bounds %v", core.CoinFrames, core.CoinCellSize, core.CoinCellSize, coinImg.Bounds())
	}

	chestsImg, err := DecodePNG(fsys, ChestsSpritePath)
	if err != nil {
		t.Fatalf("failed decoding %s: %v", ChestsSpritePath, err)
	}
	if chestsImg.Bounds().Dx() != core.ChestCellW*core.ChestCols || chestsImg.Bounds().Dy() != core.ChestCellH*core.ChestStyleRows {
		t.Fatalf("expected %dx%d chest sheet of %dx%d cells, got bounds %v", core.ChestCols, core.ChestStyleRows, core.ChestCellW, core.ChestCellH, chestsImg.Bounds())
	}
}
