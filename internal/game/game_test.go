package game

import (
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"testing"

	"go-game/internal/assets"
	"go-game/internal/core"
	"go-game/internal/enemy"
	"go-game/internal/npc"
	"go-game/internal/player"
	"go-game/internal/world"
)

func TestSwordCombatXPAndLevelUp(t *testing.T) {
	g := New()
	slime := enemy.NewMonster(999, enemy.Slime, g.OverworldMap.SpawnTX+1, g.OverworldMap.SpawnTY)
	g.OverworldMonsters = []enemy.Monster{slime}
	g.ActiveMonsters = &g.OverworldMonsters

	g.Player.Facing = core.DirRight
	if !g.Player.StartSlash() {
		t.Fatalf("expected hero slash to start")
	}
	swordBox, ok := g.Player.SwordHitbox()
	if !ok {
		t.Fatalf("expected active sword hitbox")
	}
	if !swordBox.Overlaps(slime.HitboxAt(slime.Pos)) {
		t.Fatalf("expected sword hitbox to overlap adjacent monster")
	}

	killed := g.OverworldMonsters[0].TakeDamage(100, g.Player.Pos)
	if !killed || !g.OverworldMonsters[0].Dead {
		t.Fatalf("expected slime to die from 100 damage")
	}

	leveled := g.Player.GainXP(60)
	if !leveled || g.Player.Level != 2 {
		t.Fatalf("expected hero to reach level 2, got level=%d", g.Player.Level)
	}
}

func TestBossDefeatTriggersVictory(t *testing.T) {
	g := New()
	g.SwitchZone(core.ZoneDungeon, 3, 10)
	if g.ActiveMap.Zone != core.ZoneDungeon {
		t.Fatalf("expected active zone to be dungeon")
	}

	boss := enemy.NewMonster(500, enemy.Necromancer, 5, 10)
	boss.Dead = true
	g.OnMonsterKilled(&boss)
	if !g.GameWon {
		t.Fatalf("expected slaying Necromancer to set GameWon=true")
	}
}

func TestChestSwordOpenAndLootDrop(t *testing.T) {
	g := New()
	tx, ty := g.OverworldMap.SpawnTX+1, g.OverworldMap.SpawnTY
	g.ActiveMap.Props = []world.MapProp{
		{TX: tx, TY: ty, Kind: world.PropChest, Gold: 40, Potion: true},
	}
	g.Player.Facing = core.DirRight
	if !g.Player.StartSlash() {
		t.Fatalf("expected hero slash to start")
	}
	g.breakAdjacentPotsWithSword()

	chest := &g.ActiveMap.Props[0]
	if !chest.Opened || chest.OpenedAtTick <= 0 {
		t.Fatalf("expected sword swing to open chest and start animation, opened=%v tick=%d", chest.Opened, chest.OpenedAtTick)
	}
	if len(g.Drops) != 2 {
		t.Fatalf("expected gold and potion drops from chest, got %d drops", len(g.Drops))
	}
}

func blitSubRect(dst *image.RGBA, sheet image.Image, src image.Rectangle, dstX, dstY, dstW, dstH, tr, tg, tb, ta float64) {
	w := int(math.Round(dstW))
	h := int(math.Round(dstH))
	if w <= 0 || h <= 0 || src.Empty() {
		return
	}
	bounds := dst.Bounds()
	srcBounds := sheet.Bounds()
	scaleX := dstW / float64(src.Dx())
	scaleY := dstH / float64(src.Dy())

	for dy := 0; dy < h; dy++ {
		py := int(math.Round(dstY)) + dy
		if py < bounds.Min.Y || py >= bounds.Max.Y {
			continue
		}
		sy := src.Min.Y + int(float64(dy)/scaleY)
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y {
			continue
		}
		for dx := 0; dx < w; dx++ {
			px := int(math.Round(dstX)) + dx
			if px < bounds.Min.X || px >= bounds.Max.X {
				continue
			}
			sx := src.Min.X + int(float64(dx)/scaleX)
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X {
				continue
			}

			sr, sg, sb, sa := sheet.At(sx, sy).RGBA()
			if sa == 0 {
				continue
			}

			af := math.Min(1, (float64(sa)/65535.0)*ta)
			rf := math.Min(1, (float64(sr)/float64(sa))*tr)
			gf := math.Min(1, (float64(sg)/float64(sa))*tg)
			bf := math.Min(1, (float64(sb)/float64(sa))*tb)

			bg := dst.RGBAAt(px, py)
			invA := 1.0 - af
			dst.SetRGBA(px, py, color.RGBA{
				R: uint8(math.Min(255, rf*af*255.0+float64(bg.R)*invA+0.5)),
				G: uint8(math.Min(255, gf*af*255.0+float64(bg.G)*invA+0.5)),
				B: uint8(math.Min(255, bf*af*255.0+float64(bg.B)*invA+0.5)),
				A: uint8(math.Min(255, af*255.0+float64(bg.A)*invA+0.5)),
			})
		}
	}
}

func blitCellScaled(dst *image.RGBA, sheet image.Image, cellSize, col, row int, dstX, dstY, scale, tr, tg, tb, ta float64) {
	src := image.Rect(col*cellSize, row*cellSize, (col+1)*cellSize, (row+1)*cellSize)
	sz := float64(cellSize) * scale
	blitSubRect(dst, sheet, src, dstX, dstY, sz, sz, tr, tg, tb, ta)
}

func renderMapPreviewImage(t *testing.T, fsys fs.FS, m *world.TileMap, monsters []enemy.Monster) *image.RGBA {
	t.Helper()

	var tilesetImgs [assets.TilesetCount]image.Image
	for id := assets.TilesetID(0); id < assets.TilesetCount; id++ {
		img, err := assets.DecodePNG(fsys, assets.TilesetPath(id))
		if err != nil {
			t.Fatalf("decode tileset %v: %v", id, err)
		}
		tilesetImgs[id] = img
	}
	charsImg, err := assets.DecodePNG(fsys, "images/rpg/characters.png")
	if err != nil {
		t.Fatalf("decode chars: %v", err)
	}
	heroImg, err := assets.DecodePNG(fsys, assets.HeroSpritePath)
	if err != nil {
		t.Fatalf("decode hero: %v", err)
	}
	npcBoyImg, err := assets.DecodePNG(fsys, assets.NPCBoySpritePath)
	if err != nil {
		t.Fatalf("decode npc boy: %v", err)
	}
	ghostImg, err := assets.DecodePNG(fsys, assets.GhostSpritePath)
	if err != nil {
		t.Fatalf("decode ghost: %v", err)
	}
	slimeImg, err := assets.DecodePNG(fsys, assets.SlimeSpritePath)
	if err != nil {
		t.Fatalf("decode slime: %v", err)
	}

	canvas := image.NewRGBA(image.Rect(0, 0, m.Width*core.TilePixels, m.Height*core.TilePixels))

	m.EmitSprites(0, m.Width-1, 0, m.Height-1, 0, func(sheet assets.TilesetID, src image.Rectangle, dstX, dstY, dstW, dstH float64, r, g, b, a float32) {
		blitSubRect(canvas, tilesetImgs[sheet], src, dstX, dstY, dstW, dstH, float64(r), float64(g), float64(b), float64(a))
	})

	drawCharTile := func(sheet image.Image, col, row int, sx, sy float64) {
		blitCellScaled(canvas, sheet, core.SrcTileSize, col, row, sx, sy, core.TileScale, 1, 1, 1, 1)
	}

	for i := range m.NPCs {
		n := &m.NPCs[i]
		if n.Sheet == npc.SheetNPCBoy {
			drawSize := float64(core.HeroCellSize) * core.HeroSpriteScale
			sx := float64(n.TX*core.TilePixels) + core.TilePixels/2.0 - drawSize/2.0
			sy := float64(n.TY*core.TilePixels) + core.TilePixels - drawSize
			blitCellScaled(canvas, npcBoyImg, core.HeroCellSize, 1, int(n.Facing), sx, sy, core.HeroSpriteScale, 1, 1, 1, 1)
			continue
		}
		sx := float64(n.TX * core.TilePixels)
		sy := float64(n.TY * core.TilePixels)
		drawCharTile(charsImg, n.SpriteCol, n.SpriteRow+int(n.Facing), sx, sy)
	}

	for i := range monsters {
		mon := &monsters[i]
		if mon.Dead {
			continue
		}
		if mon.Kind == enemy.Slime {
			drawSize := float64(core.HeroCellSize) * mon.Scale
			sx := mon.Pos.X - drawSize/2.0
			sy := mon.Pos.Y + core.TilePixels/2.0 - drawSize
			col := mon.SpriteCol + 1
			row := mon.SpriteRow + int(mon.Facing)
			blitCellScaled(canvas, slimeImg, core.HeroCellSize, col, row, sx, sy, mon.Scale, 1, 1, 1, 1.0)
			continue
		}
		if mon.Kind == enemy.Ghost {
			drawSize := float64(core.HeroCellSize) * mon.Scale
			sx := mon.Pos.X - drawSize/2.0
			sy := mon.Pos.Y + core.TilePixels/2.0 - drawSize
			col := mon.SpriteCol + 1
			row := mon.SpriteRow + int(mon.Facing)
			blitCellScaled(canvas, ghostImg, core.HeroCellSize, col, row, sx, sy, mon.Scale, 1, 1, 1, 0.88)
			continue
		}
		halfPx := (core.SrcTileSize * mon.Scale) / 2.0
		sx := mon.Pos.X - halfPx
		sy := mon.Pos.Y - halfPx
		col := mon.SpriteCol
		row := mon.SpriteRow + int(mon.Facing)
		tr, tg, tb, ta := 1.0, 1.0, 1.0, 1.0
		if mon.Kind == enemy.Necromancer {
			tr, tg, tb = 0.85, 0.45, 1.35
		}
		blitCellScaled(canvas, charsImg, core.SrcTileSize, col, row, sx, sy, mon.Scale, tr, tg, tb, ta)
	}

	h := player.NewHero(m.SpawnTX, m.SpawnTY)
	if m.Zone == core.ZoneDungeon || m.Zone == core.ZoneCave {
		h.Facing = core.DirRight
	}
	hCol, hRow, offX, offY := h.SpriteFrame()
	drawSize := float64(core.HeroCellSize) * core.HeroSpriteScale
	hx := h.Pos.X - drawSize/2.0 + offX
	hy := h.Pos.Y + core.TilePixels/2.0 - drawSize + offY
	blitCellScaled(canvas, heroImg, core.HeroCellSize, hCol, hRow, hx, hy, core.HeroSpriteScale, 1, 1, 1, 1)

	return canvas
}

func TestGenerateMapPreview(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	fsys := os.DirFS(repoRoot)
	outDir := filepath.Join(repoRoot, "bin")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", outDir, err)
	}

	cases := []struct {
		filename string
		world    *world.TileMap
		monsters []enemy.Monster
	}{
		{
			filename: "dungeon_preview.png",
			world:    world.BuildDungeonMap(),
			monsters: enemy.SpawnDungeonMonsters(),
		},
		{
			filename: "overworld_preview.png",
			world:    world.BuildOverworldMap(),
			monsters: enemy.SpawnOverworldMonsters(),
		},
		{
			filename: "cave_preview.png",
			world:    world.BuildCaveMap(),
			monsters: enemy.SpawnCaveMonsters(),
		},
	}

	for _, tc := range cases {
		img := renderMapPreviewImage(t, fsys, tc.world, tc.monsters)
		if img.Bounds().Dx() != tc.world.Width*core.TilePixels || img.Bounds().Dy() != tc.world.Height*core.TilePixels {
			t.Fatalf("%s: unexpected bounds %v", tc.filename, img.Bounds())
		}

		outPath := filepath.Join(outDir, tc.filename)
		f, err := os.Create(outPath)
		if err != nil {
			t.Fatalf("creating %s: %v", outPath, err)
		}
		encodeErr := png.Encode(f, img)
		closeErr := f.Close()
		if encodeErr != nil {
			t.Fatalf("encoding %s: %v", outPath, encodeErr)
		}
		if closeErr != nil {
			t.Fatalf("closing %s: %v", outPath, closeErr)
		}

		info, err := os.Stat(outPath)
		if err != nil || info.Size() == 0 {
			t.Fatalf("expected non-empty PNG at %s (err=%v)", outPath, err)
		}
		t.Logf("generated map preview: %s (%dx%d, %d bytes)", outPath, img.Bounds().Dx(), img.Bounds().Dy(), info.Size())
	}
}
