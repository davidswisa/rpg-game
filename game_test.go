package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"go-game/internal/assets"
	"go-game/internal/audio"
	"go-game/internal/core"
	"go-game/internal/enemy"
	"go-game/internal/game"
	"go-game/internal/npc"
	"go-game/internal/player"
	"go-game/internal/world"
)

func TestEmbeddedRPGAssetsDecode(t *testing.T) {
	paths := []string{
		"images/rpg/characters.png",
		assets.HeroSpritePath,
		assets.NPCBoySpritePath,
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

func TestHeroSpriteFramesAndLevelProgression(t *testing.T) {
	heroImg, err := assets.DecodePNG(embeddedRPGAssets, assets.HeroSpritePath)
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

	h := player.NewHero(6, 7)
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

		h.SlashTimer = player.SwordDurationTick
		col, row, _, _ = h.SpriteFrame()
		assertNonEmptyCell(col, row)
		h.SlashTimer = 2
		col, row, _, _ = h.SpriteFrame()
		assertNonEmptyCell(col, row)
	}
}

func TestNPCDialogueCycling(t *testing.T) {
	boyImg, err := assets.DecodePNG(embeddedRPGAssets, assets.NPCBoySpritePath)
	if err != nil {
		t.Fatalf("failed decoding npc boy sprite sheet: %v", err)
	}
	if boyImg.Bounds().Dx()/core.HeroCellSize != 3 || boyImg.Bounds().Dy()/core.HeroCellSize != 4 {
		t.Fatalf("expected 3x4 npc boy sheet, got bounds %v", boyImg.Bounds())
	}

	npcs := npc.SpawnOverworldNPCs()
	if len(npcs) < 3 {
		t.Fatalf("expected at least 3 overworld NPCs including village boy, got %d", len(npcs))
	}
	foundBoy := false
	for i := range npcs {
		if npcs[i].Sheet == npc.SheetNPCBoy {
			foundBoy = true
			if npcs[i].NextDialogue() == "" {
				t.Fatalf("expected non-empty dialogue for %s", npcs[i].Name)
			}
		}
	}
	if !foundBoy {
		t.Fatalf("expected overworld NPCs to include village boy with SheetNPCBoy")
	}

	elder := &npcs[0]
	first := elder.NextDialogue()
	if first == "" {
		t.Fatalf("expected non-empty dialogue for %s", elder.Name)
	}
	for i := 1; i < len(elder.Dialogues); i++ {
		_ = elder.NextDialogue()
	}
	if wrapped := elder.NextDialogue(); wrapped != first {
		t.Fatalf("expected dialogue cursor to wrap back to %q, got %q", first, wrapped)
	}
}

func TestWorldMapsAndCollision(t *testing.T) {
	over := world.BuildOverworldMap()
	dung := world.BuildDungeonMap()

	if over.TileAt(over.SpawnTX, over.SpawnTY).IsSolid() {
		t.Fatalf("expected overworld hero spawn tile (%d,%d) to be walkable", over.SpawnTX, over.SpawnTY)
	}
	if dung.TileAt(dung.SpawnTX, dung.SpawnTY) != world.TileStairsUp {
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

func TestSwordCombatXPAndLevelUp(t *testing.T) {
	g := game.New()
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

func TestMagicBoltAndPotions(t *testing.T) {
	h := player.NewHero(5, 5)
	var bolts []core.MagicBolt

	startMana := h.Mana
	if !h.CastFireBolt(&bolts) {
		t.Fatalf("expected firebolt cast to succeed")
	}
	if len(bolts) != 1 || h.Mana != startMana-player.MagicManaCost {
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

func TestBossDefeatTriggersVictory(t *testing.T) {
	g := game.New()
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

func TestAudioSynthAndZoneMusic(t *testing.T) {
	audio.BuildSoundBank()
	for _, sfx := range []audio.SoundEffect{
		audio.SfxSwordSwing, audio.SfxMagicCast, audio.SfxMonsterHit, audio.SfxMonsterDie,
		audio.SfxPlayerHurt, audio.SfxChestOpen, audio.SfxLevelUp, audio.SfxVictory,
	} {
		if len(audio.SFXSamples(sfx)) == 0 {
			t.Fatalf("expected synthesized samples for %s", sfx)
		}
	}

	audio.SetMusicZone(core.ZoneDungeon)
	if !audio.HasMusicLoop() {
		t.Fatalf("expected dungeon music loop to be populated")
	}
	audio.SetMusicZone(core.ZoneOverworld)

	audio.SetMuted(false)
	audio.SetPlaybackState(false, false)
	audio.PlaySFX(audio.SfxSwordSwing)

	buf := make([]byte, 512)
	audio.MixNextChunk(buf)
	nonZero := false
	for _, b := range buf {
		if b != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatalf("expected non-zero mixed audio output")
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

func renderMapPreviewImage(t *testing.T, m *world.TileMap, monsters []enemy.Monster) *image.RGBA {
	t.Helper()

	var tilesetImgs [assets.TilesetCount]image.Image
	for id := assets.TilesetID(0); id < assets.TilesetCount; id++ {
		img, err := assets.DecodePNG(embeddedRPGAssets, assets.TilesetPath(id))
		if err != nil {
			t.Fatalf("decode tileset %v: %v", id, err)
		}
		tilesetImgs[id] = img
	}
	charsImg, err := assets.DecodePNG(embeddedRPGAssets, "images/rpg/characters.png")
	if err != nil {
		t.Fatalf("decode chars: %v", err)
	}
	heroImg, err := assets.DecodePNG(embeddedRPGAssets, assets.HeroSpritePath)
	if err != nil {
		t.Fatalf("decode hero: %v", err)
	}
	npcBoyImg, err := assets.DecodePNG(embeddedRPGAssets, assets.NPCBoySpritePath)
	if err != nil {
		t.Fatalf("decode npc boy: %v", err)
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
		halfPx := (core.SrcTileSize * mon.Scale) / 2.0
		sx := mon.Pos.X - halfPx
		sy := mon.Pos.Y - halfPx
		col := mon.SpriteCol
		row := mon.SpriteRow + int(mon.Facing)
		tr, tg, tb, ta := 1.0, 1.0, 1.0, 1.0
		if mon.Kind == enemy.Necromancer {
			tr, tg, tb = 0.85, 0.45, 1.35
		} else if mon.Kind == enemy.Ghost {
			tr, tg, tb, ta = 0.85, 0.95, 1.2, 0.82
		}
		blitCellScaled(canvas, charsImg, core.SrcTileSize, col, row, sx, sy, mon.Scale, tr, tg, tb, ta)
	}

	h := player.NewHero(m.SpawnTX, m.SpawnTY)
	if m.Zone == core.ZoneDungeon {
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
	outDir := "bin"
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
	}

	for _, tc := range cases {
		img := renderMapPreviewImage(t, tc.world, tc.monsters)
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
