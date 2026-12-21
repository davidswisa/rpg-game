package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

// Embed RPG PNG sprite sheets so Desktop and WebAssembly builds are 100% self-contained.
//
//go:embed images/rpg/basictiles.png images/rpg/characters.png images/rpg/things.png images/rpg/dead.png
var embeddedRPGAssets embed.FS

const (
	srcTileSize = 16
	tileScale   = 3
	tilePixels  = srcTileSize * tileScale // 48x48 screen pixels per tile
)

type spriteSheets struct {
	tiles *ebiten.Image
	chars *ebiten.Image
	props *ebiten.Image
	dead  *ebiten.Image
}

var sheets spriteSheets

func decodeEmbeddedPNG(path string) (image.Image, error) {
	raw, err := embeddedRPGAssets.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decoding %s: %w", path, err)
	}
	return img, nil
}

func loadRPGSprites() error {
	tilesImg, err := decodeEmbeddedPNG("images/rpg/basictiles.png")
	if err != nil {
		return err
	}
	charsImg, err := decodeEmbeddedPNG("images/rpg/characters.png")
	if err != nil {
		return err
	}
	propsImg, err := decodeEmbeddedPNG("images/rpg/things.png")
	if err != nil {
		return err
	}
	deadImg, err := decodeEmbeddedPNG("images/rpg/dead.png")
	if err != nil {
		return err
	}

	sheets = spriteSheets{
		tiles: ebiten.NewImageFromImage(tilesImg),
		chars: ebiten.NewImageFromImage(charsImg),
		props: ebiten.NewImageFromImage(propsImg),
		dead:  ebiten.NewImageFromImage(deadImg),
	}
	return nil
}

func cellSubImage(sheet *ebiten.Image, col, row int) *ebiten.Image {
	if sheet == nil {
		return nil
	}
	x0 := col * srcTileSize
	y0 := row * srcTileSize
	return sheet.SubImage(image.Rect(x0, y0, x0+srcTileSize, y0+srcTileSize)).(*ebiten.Image)
}

func drawCell(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64) {
	sub := cellSubImage(sheet, col, row)
	if sub == nil {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(screenX, screenY)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(sub, &op)
}

func drawCellTinted(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64, r, g, b, a float32) {
	sub := cellSubImage(sheet, col, row)
	if sub == nil {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(screenX, screenY)
	op.ColorScale.Scale(r, g, b, a)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(sub, &op)
}
