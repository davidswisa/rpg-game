# Chronicles of Oakvale — Go Pixel Action RPG

2D Zelda-style top-down pixel Action RPG written in pure Go using [Ebitengine v2](https://ebitengine.org/) (zero CGO, zero external DLLs, cross-compiles to Desktop & WebAssembly).

## Build, Run & Test

```shell
# Run directly with standard Go
go run .

# Build standalone single-file executable (embeds all RPG tilesets & audio)
make build

# Build and launch
make run

# Build WebAssembly (browser / itch.io) bundle into web/
make wasm

# Run unit tests
make test
```

## Controls

| Key | Action |
| --- | --- |
| `WASD` / `Arrow Keys` | Move Hero (8-directional with wall sliding) |
| `Space` / `J` | Swing Sword (cleaves monsters & smashes pots) |
| `K` | Cast Firebolt (costs 15 MP; MP regenerates over time) |
| `E` | Interact (talk to NPCs, open treasure chests, pray at healing shrines) |
| `H` | Drink Healing Potion |
| `P` | Pause / Resume |
| `M` | Mute / Unmute audio |
| `R` / `Enter` | Start New Quest (after Victory or Game Over) |
| `Esc` | Quit game (Desktop) |

## RPG Features

- **Two Interconnected Regions:**
  - **Oakvale Village & Eastern Wilds:** Cottages, villagers with quest hints, healing shrine, river bridge, treasure chests, slimes, dusk bats, skeletons, and ancient stone ruins.
  - **The Shadow Crypt (Dungeon):** Descend the stone stairs into torch-lit chambers guarded by wall-phasing wraiths, skeletons, and the **Dread Necromancer** boss (fires 3-orb dark magic barrages).
- **Real-Time Combat & Progression:** Directional sword arc slashes with knockback, ranged firebolts, loot drops (gold, hearts, potions), XP leveling, and automatic stat growth.
- **Self-Contained Pure Go (`//go:embed`):** Embeds the native 48×48 `PixelFantasy` Outside & Inside tilesets (`images/tilesets/`), the 96×96 directional hero, village boy, slime, and wraith sprite sheets (`images/rpg/hero_swordsman.png`, `images/rpg/npc_boy.png`, `images/rpg/mon_slime.png`, `images/rpg/mon_ghost.png`), the animated chest and spinning gold coin sheets (`images/drops/Chests.png`, `images/drops/Gold_coin_plain_128px_sprite_sheet.png`), and procedurally synthesizes medieval overworld/dungeon music and retro chiptune SFX at runtime.

## Project Structure

```text
.
├── main.go                 # Window setup & Ebitengine entrypoint
├── assets_embed.go         # //go:embed declaration for embedded PNG sprite sheets
├── assets_embed_test.go    # Embedded asset verification test
└── internal/
    ├── core/               # Shared geometry (Vector, AABB, Collider), projectiles & loot types
    ├── assets/             # Sprite sheet decoding, cell rendering & sheet tests
    ├── audio/              # Procedural chiptune SFX, zone music synthesizer & audio tests
    ├── player/             # Hero movement, combat (sword & firebolt), XP/leveling & hero tests
    ├── enemy/              # Monster definitions, AI, boss patterns, spawns & monster tests
    ├── npc/                # Villager NPCs, dialogue cycling, spawns & NPC tests
    ├── world/              # TileMap, collision, props, overworld/dungeon builders & world tests
    ├── ui/                 # Bitmap pixel font, HUD bars, dialogue boxes & status overlays
    └── game/               # Main game loop, zone transitions, combat wiring & map preview tests
```
