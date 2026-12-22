# Assets Package — Adding a Sprite Sheet Tutorial (`GoldCoinSpritePath`)

This package (`internal/assets`) decodes embedded PNG sprite sheets into Ebitengine GPU images and provides cell/sub-rectangle helpers ([sprites.go](./sprites.go)).

Below is the step-by-step walkthrough of how `GoldCoinSpritePath` (`images/drops/Gold_coin_plain_128px_sprite_sheet.png`) was added—you can follow the exact same pattern to add other drop or item sprites (such as `Ruby_128px_sprite_sheet.png`, `Diamond_128px_sprite_sheet.png`, or `potion-crimson.png`).

---

## Step 1: Inspect the Sprite Sheet Dimensions

Always check the actual PNG pixel width and height rather than relying solely on the filename:

- `images/drops/Gold_coin_plain_128px_sprite_sheet.png` is **1320×132** pixels (a horizontal strip of **10 frames**, where each cell includes 2px padding for a **132×132** cell size).
- Dividing width by frame count (`1320 / 10 = 132`) prevents frames from drifting across cell boundaries during animation.

---

## Step 2: Define Cell & Scale Constants in `internal/core`

In [types.go](../core/types.go), define the source cell size, frame count, and target screen scale (for example, scaling a `132×132` cell down to `24×24` screen pixels on a `48×48` tile):

```go
const (
	CoinCellSize    = 132
	CoinFrames      = 10
	CoinSpriteScale = 24.0 / float64(CoinCellSize)
)
```

---

## Step 3: Embed the PNG in `assets_embed.go`

In [assets_embed.go](../../assets_embed.go) at the repository root, add the file path (using forward slashes `/`) to the `//go:embed` directive so Desktop and WebAssembly builds remain self-contained:

```go
//go:embed images/rpg/characters.png images/rpg/dead.png images/rpg/hero_swordsman.png images/rpg/npc_boy.png images/rpg/mon_ghost.png images/rpg/mon_slime.png images/drops/Gold_coin_plain_128px_sprite_sheet.png images/drops/Chests.png images/tilesets/PixelFantasy_*.png
var embeddedRPGAssets embed.FS
```

---

## Step 4: Register & Load the Sheet in `internal/assets/sprites.go`

In [sprites.go](./sprites.go):

1. **Add the path constant**:
   ```go
   const (
   	...
   	GoldCoinSpritePath = "images/drops/Gold_coin_plain_128px_sprite_sheet.png"
   )
   ```
2. **Add an `*ebiten.Image` field on `SpriteSheets`**:
   ```go
   type SpriteSheets struct {
   	...
   	GoldCoin *ebiten.Image
   }
   ```
3. **Decode the PNG and upload it in `Load(fsys fs.FS)`**:
   ```go
   goldCoinImg, err := DecodePNG(fsys, GoldCoinSpritePath)
   if err != nil {
   	return err
   }
   ...
   loaded.GoldCoin = ebiten.NewImageFromImage(goldCoinImg)
   ```

---

## Step 5: Render the Animated Frames in `internal/game/game.go`

In `Game.Draw` inside [game.go](../game/game.go), compute the current animation frame (`0..CoinFrames-1`) and draw the centered cell with `assets.DrawSizedCell`:

```go
case core.LootGold:
	coinSize := float64(core.CoinCellSize) * core.CoinSpriteScale
	frame := int(d.Bob*1.8) % core.CoinFrames
	assets.DrawSizedCell(
		screen,
		assets.Sheets.GoldCoin,
		core.CoinCellSize,
		frame, 0,
		float64(sx)-coinSize/2.0,
		float64(sy)-coinSize/2.0,
		core.CoinSpriteScale,
		false,
		1, 1, 1, 1,
	)
```

> **Note:** `DrawSizedCell` automatically switches to `ebiten.FilterLinear` when `scale < 1.0` (downscaling high-res `132px` art) and `ebiten.FilterNearest` when `scale >= 1.0` (upscaling pixel art).

---

## Step 6: Verify in Unit Tests

1. **[assets_embed_test.go](../../assets_embed_test.go)**: Append `assets.GoldCoinSpritePath` to `paths` in `TestEmbeddedRPGAssetsDecode` to ensure `//go:embed` includes the file.
2. **[sprites_test.go](./sprites_test.go)**: Append `GoldCoinSpritePath` to `paths` and assert its exact grid bounds in `TestSpriteSheetsDecode`:
   ```go
   coinImg, err := DecodePNG(fsys, GoldCoinSpritePath)
   if err != nil {
   	t.Fatalf("failed decoding %s: %v", GoldCoinSpritePath, err)
   }
   if coinImg.Bounds().Dx() != core.CoinCellSize*core.CoinFrames || coinImg.Bounds().Dy() != core.CoinCellSize {
   	t.Fatalf("expected %dx1 coin strip of %dx%d cells, got bounds %v", core.CoinFrames, core.CoinCellSize, core.CoinCellSize, coinImg.Bounds())
   }
   ```
3. Run `go test ./...` to validate both embedded asset loading and cell dimensions.
