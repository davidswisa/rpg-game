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

type SpriteSheets struct {
	Tiles *ebiten.Image
	Chars *ebiten.Image
	Hero  *ebiten.Image
	Props *ebiten.Image
	Dead  *ebiten.Image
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
	tilesImg, err := DecodePNG(fsys, "images/rpg/basictiles.png")
	if err != nil {
		return err
	}
	charsImg, err := DecodePNG(fsys, "images/rpg/characters.png")
	if err != nil {
		return err
	}
	heroImg, err := DecodePNG(fsys, "images/a-platformer-in-the-forest/characters.png")
	if err != nil {
		return err
	}
	propsImg, err := DecodePNG(fsys, "images/rpg/things.png")
	if err != nil {
		return err
	}
	deadImg, err := DecodePNG(fsys, "images/rpg/dead.png")
	if err != nil {
		return err
	}

	Sheets = SpriteSheets{
		Tiles: ebiten.NewImageFromImage(tilesImg),
		Chars: ebiten.NewImageFromImage(charsImg),
		Hero:  ebiten.NewImageFromImage(heroImg),
		Props: ebiten.NewImageFromImage(propsImg),
		Dead:  ebiten.NewImageFromImage(deadImg),
	}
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
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(sub, &op)
}

func DrawCell(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64) {
	DrawSizedCell(screen, sheet, core.SrcTileSize, col, row, screenX, screenY, scale, false, 1, 1, 1, 1)
}

func DrawCellTinted(screen, sheet *ebiten.Image, col, row int, screenX, screenY, scale float64, r, g, b, a float32) {
	DrawSizedCell(screen, sheet, core.SrcTileSize, col, row, screenX, screenY, scale, false, r, g, b, a)
}
