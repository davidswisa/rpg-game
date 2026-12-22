package player

import (
	"os"
	"path/filepath"
	"testing"

	"go-game/internal/assets"
	"go-game/internal/core"
)

func TestHeroSpriteFramesAndLevelProgression(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", ".."))
	heroImg, err := assets.DecodePNG(fsys, assets.HeroSpritePath)
	if err != nil {
		t.Fatalf("failed decoding hero sprite sheet: %v", err)
	}
	bounds := heroImg.Bounds()
	cols := bounds.Dx() / core.HeroCellSize
	rows := bounds.Dy() / core.HeroCellSize
	if cols != 3 || rows != 4 {
		t.Fatalf("expected 3x4 hero sheet of %dx%d cells, got %dx%d", core.HeroCellSize, core.HeroCellSize, cols, rows)
	}

	assertNonEmptyCell := func(col, row int) {
		t.Helper()
		if col < 0 || col >= cols || row < 0 || row >= rows {
			t.Fatalf("cell (%d,%d) out of bounds (%dx%d)", col, row, cols, rows)
		}
		for y := 0; y < core.HeroCellSize; y++ {
			for x := 0; x < core.HeroCellSize; x++ {
				if _, _, _, a := heroImg.At(col*core.HeroCellSize+x, row*core.HeroCellSize+y).RGBA(); a > 0 {
					return
				}
			}
		}
		t.Fatalf("expected hero sprite cell (%d,%d) to contain visible pixels", col, row)
	}

	h := NewHero(6, 7)
	h.GainXP(h.NextXP)
	if h.Level != 2 {
		t.Fatalf("expected level 2 hero, got level=%d", h.Level)
	}
	h.GainXP(h.NextXP)
	if h.Level != 3 {
		t.Fatalf("expected level 3 hero, got level=%d", h.Level)
	}

	for _, dir := range []core.Direction{core.DirDown, core.DirLeft, core.DirRight, core.DirUp} {
		h.Facing = dir
		h.Moving = false
		h.SlashTimer = 0
		col, row, _, _ := h.SpriteFrame()
		if row != int(dir) || col != 1 {
			t.Fatalf("facing=%v idle: expected col=1 row=%d, got col=%d row=%d", dir, int(dir), col, row)
		}
		assertNonEmptyCell(col, row)

		h.Moving = true
		for step := 0; step < 28; step++ {
			h.WalkTick = step
			col, row, _, _ = h.SpriteFrame()
			assertNonEmptyCell(col, row)
		}

		h.SlashTimer = SwordDurationTick
		col, row, _, _ = h.SpriteFrame()
		assertNonEmptyCell(col, row)
		h.SlashTimer = 2
		col, row, _, _ = h.SpriteFrame()
		assertNonEmptyCell(col, row)
	}
}

func TestMagicBoltAndPotions(t *testing.T) {
	h := NewHero(5, 5)
	var bolts []core.MagicBolt

	startMana := h.Mana
	if !h.CastFireBolt(&bolts) {
		t.Fatalf("expected firebolt cast to succeed")
	}
	if len(bolts) != 1 || h.Mana != startMana-MagicManaCost {
		t.Fatalf("unexpected bolts=%d mana=%d", len(bolts), h.Mana)
	}

	h.HP = 35
	startPotions := h.Potions
	if _, ok := h.UsePotion(); !ok {
		t.Fatalf("expected potion use to succeed when injured")
	}
	if h.HP <= 35 || h.Potions != startPotions-1 {
		t.Fatalf("expected HP to increase and potions to decrement, hp=%d potions=%d", h.HP, h.Potions)
	}
}
