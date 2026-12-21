package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"go-game/internal/assets"
	"go-game/internal/audio"
	"go-game/internal/core"
	"go-game/internal/game"
)

func main() {
	ebiten.SetWindowSize(core.ScreenWidth, core.ScreenHeight)
	ebiten.SetWindowTitle("Chronicles of Oakvale - Go Pixel Action RPG")
	ebiten.SetTPS(core.TargetTicksPerSecond)
	ebiten.SetVsyncEnabled(true)

	if err := assets.Load(embeddedRPGAssets); err != nil {
		panic(err)
	}

	audio.Init()
	defer audio.Close()

	g := game.New()
	if err := ebiten.RunGame(g); err != nil {
		fmt.Println("game exited:", err)
	}
}
