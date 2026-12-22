package main

import "embed"

// Embed RPG & PixelFantasy PNG sprite sheets so Desktop and WebAssembly builds are 100% self-contained.
//
//go:embed images/rpg/characters.png images/rpg/dead.png images/rpg/hero_swordsman.png images/rpg/npc_boy.png images/rpg/mon_ghost.png images/rpg/mon_slime.png images/tilesets/PixelFantasy_*.png
var embeddedRPGAssets embed.FS
