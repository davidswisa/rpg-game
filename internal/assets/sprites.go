package assets

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"

	"go-game/internal/core"
)

const (
	HeroSpritePath     = "images/rpg/hero_swordsman.png"
	NPCBoySpritePath   = "images/rpg/npc_boy.png"
	GhostSpritePath    = "images/rpg/mon_ghost.png"
	SlimeSpritePath    = "images/rpg/mon_slime.png"
	GoldCoinSpritePath = "images/drops/Gold_coin_plain_128px_sprite_sheet.png"
	ChestsSpritePath   = "images/drops/Chests.png"
)

type TilesetID int

const (
	TilesetOutsideA1 TilesetID = iota
	TilesetOutsideA2
	TilesetOutsideA3
	TilesetOutsideA4
	TilesetOutsideB
	TilesetOutsideC
	TilesetOutsideDTrees
	TilesetInsideA2
	TilesetInsideA4
	TilesetInsideB
	TilesetInsideC
	TilesetChests
	TilesetCount
)

func TilesetPath(id TilesetID) string {
	switch id {
	case TilesetOutsideA1:
		return "images/tilesets/PixelFantasy_Outside_A1.png"
	case TilesetOutsideA2:
		return "images/tilesets/PixelFantasy_Outside_A2.png"
	case TilesetOutsideA3:
		return "images/tilesets/PixelFantasy_Outside_A3.png"
	case TilesetOutsideA4:
		return "images/tilesets/PixelFantasy_Outside_A4.png"
	case TilesetOutsideB:
		return "images/tilesets/PixelFantasy_Outside_B.png"
	case TilesetOutsideC:
		return "images/tilesets/PixelFantasy_Outside_C.png"
	case TilesetOutsideDTrees:
		return "images/tilesets/PixelFantasy_Outside_D-Trees.png"
	case TilesetInsideA2:
		return "images/tilesets/PixelFantasy_Inside_A2.png"
	case TilesetInsideA4:
		return "images/tilesets/PixelFantasy_Inside_A4.png"
	case TilesetInsideB:
		return "images/tilesets/PixelFantasy_Inside_B.png"
	case TilesetInsideC:
		return "images/tilesets/PixelFantasy_Inside_C.png"
	case TilesetChests:
		return ChestsSpritePath
	default:
		return ""
	}
}

type SpriteSheets struct {
	Tilesets [TilesetCount]*ebiten.Image
	Chars    *ebiten.Image
	Hero     *ebiten.Image
	NPCBoy   *ebiten.Image
	Ghost    *ebiten.Image
	Slime    *ebiten.Image
	GoldCoin *ebiten.Image
	Dead     *ebiten.Image
}

var Sheets SpriteSheets

func DecodePNG(fsys fs.FS, path string) (image.Image, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decoding %s: %w", path, err)
	}
	return img, nil
}

func Load(fsys fs.FS) error {
	var loaded SpriteSheets
	for id := TilesetID(0); id < TilesetCount; id++ {
		img, err := DecodePNG(fsys, TilesetPath(id))
		if err != nil {
			return err
		}
		loaded.Tilesets[id] = ebiten.NewImageFromImage(img)
	}
	charsImg, err := DecodePNG(fsys, "images/rpg/characters.png")
	if err != nil {
		return err
	}
	heroImg, err := DecodePNG(fsys, HeroSpritePath)
	if err != nil {
		return err
	}
	npcBoyImg, err := DecodePNG(fsys, NPCBoySpritePath)
	if err != nil {
		return err
	}
	ghostImg, err := DecodePNG(fsys, GhostSpritePath)
	if err != nil {
		return err
	}
	slimeImg, err := DecodePNG(fsys, SlimeSpritePath)
	if err != nil {
		return err
	}
	goldCoinImg, err := DecodePNG(fsys, GoldCoinSpritePath)
	if err != nil {
		return err
	}
	deadImg, err := DecodePNG(fsys, "images/rpg/dead.png")
	if err != nil {
		return err
	}

	loaded.Chars = ebiten.NewImageFromImage(charsImg)
	loaded.Hero = ebiten.NewImageFromImage(heroImg)
	loaded.NPCBoy = ebiten.NewImageFromImage(npcBoyImg)
	loaded.Ghost = ebiten.NewImageFromImage(ghostImg)
	loaded.Slime = ebiten.NewImageFromImage(slimeImg)
	loaded.GoldCoin = ebiten.NewImageFromImage(goldCoinImg)
	loaded.Dead = ebiten.NewImageFromImage(deadImg)
	Sheets = loaded
	return nil
}

func CellSubImageSized(sheet *ebiten.Image, cellSize, col, row int) *ebiten.Image {
	if sheet == nil {
		return nil
	}
	x0 := col * cellSize
	y0 := row * cellSize
	return sheet.SubImage(image.Rect(x0, y0, x0+cellSize, y0+cellSize)).(*ebiten.Image)
}

func CellSubImage(sheet *ebiten.Image, col, row int) *ebiten.Image {
	return CellSubImageSized(sheet, core.SrcTileSize, col, row)
}

func DrawSizedCell(screen, sheet *ebiten.Image, cellSize, col, row int, screenX, screenY, scale float64, flipX bool, r, g, b, a float32) {
	sub := CellSubImageSized(sheet, cellSize, col, row)
	if sub == nil {
		return
	}
	var op ebiten.DrawImageOptions
	if flipX {
		op.GeoM.Scale(-scale, scale)
		op.GeoM.Translate(screenX+float64(cellSize)*scale, screenY)
	} else {
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(screenX, screenY)
	}
	if r != 1 || g != 1 || b != 1 || a != 1 {
		op.ColorScale.Scale(r, g, b, a)
	}
	if scale < 1.0 {
		op.Filter = ebiten.FilterLinear
	} else {
		op.Filter = ebiten.FilterNearest
	}
	screen.DrawImage(sub, &op)
}

func DrawCell(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64) {
	DrawSizedCell(screen, sheet, core.SrcTileSize, col, row, screenX, screenY, scale, false, 1, 1, 1, 1)
}

func DrawCellTinted(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64, r, g, b, a float32) {
	DrawSizedCell(screen, sheet, core.SrcTileSize, col, row, screenX, screenY, scale, false, r, g, b, a)
}

func DrawSubRect(screen, sheet *ebiten.Image, src image.Rectangle, dstX, dstY, dstW, dstH float64, r, g, b, a float32) {
	if sheet == nil || src.Empty() {
		return
	}
	sub := sheet.SubImage(src).(*ebiten.Image)
	scaleX := dstW / float64(src.Dx())
	scaleY := dstH / float64(src.Dy())

	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Translate(dstX, dstY)
	if r != 1 || g != 1 || b != 1 || a != 1 {
		op.ColorScale.Scale(r, g, b, a)
	}
	if scaleX < 0.999 || scaleY < 0.999 {
		op.Filter = ebiten.FilterLinear
	} else {
		op.Filter = ebiten.FilterNearest
	}
	screen.DrawImage(sub, &op)
}
