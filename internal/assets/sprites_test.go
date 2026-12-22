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
}
