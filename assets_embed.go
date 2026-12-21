package main

import "embed"

// Embed RPG PNG sprite sheets so Desktop and WebAssembly builds are 100% self-contained.
//
//go:embed images/rpg/basictiles.png images/rpg/characters.png images/rpg/things.png images/rpg/dead.png images/a-platformer-in-the-forest/characters.png
var embeddedRPGAssets embed.FS
