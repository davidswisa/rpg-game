package main

import (
	"testing"

	"go-game/internal/assets"
)

func TestEmbeddedRPGAssetsDecode(t *testing.T) {
	paths := []string{
		"images/rpg/characters.png",
		assets.HeroSpritePath,
		assets.NPCBoySpritePath,
		assets.GhostSpritePath,
		assets.SlimeSpritePath,
		assets.GoldCoinSpritePath,
		"images/rpg/dead.png",
	}
	for id := assets.TilesetID(0); id < assets.TilesetCount; id++ {
		paths = append(paths, assets.TilesetPath(id))
	}
	for _, p := range paths {
		img, err := assets.DecodePNG(embeddedRPGAssets, p)
		if err != nil {
			t.Fatalf("failed decoding %s: %v", p, err)
		}
		if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("unexpected zero bounds for %s", p)
		}
	}
}
