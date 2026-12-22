# World Package — Creating a New Map Tutorial

This package (`internal/world`) defines `TileMap`, tile collision, interactive props, autotile sprite emission, and the procedural builders for each region ([overworld.go](./overworld.go) and [dungeon.go](./dungeon.go)).

Follow the steps below to add a new map (for example, a **Crystal Cave** zone) and connect it to the game.

---

## Step 1: Add a New `MapZone` Constant

In [types.go](../core/types.go), register a new zone ID under `MapZone`:

```go
type MapZone int

const (
	ZoneOverworld MapZone = 0
	ZoneDungeon   MapZone = 1
	ZoneCave      MapZone = 2 // New zone
)
```

> **Note:** Indoor/underground rendering (`Inside` stone tilesets vs. `Outside` grass borders) is controlled by `isDungeon := m.Zone == core.ZoneDungeon` inside `EmitSprites` in [tiles.go](./tiles.go). If your new map uses indoor/dungeon styling, update that check to:
> ```go
> isDungeon := m.Zone == core.ZoneDungeon || m.Zone == core.ZoneCave
> ```

---

## Step 2: Create the Map Builder in `internal/world/`

Create a new file such as `internal/world/cave.go` (modeled after [dungeon.go](./dungeon.go) or [overworld.go](./overworld.go)) returning a `*TileMap`:

1. Initialize `TileMap` with `Zone`, `Name`, `Width`, `Height`, `Tiles: make([]TileID, w*h)`, and default spawn coordinates (`SpawnTX`, `SpawnTY`).
2. Populate terrain and solid boundaries using `m.SetTile(tx, ty, tile)` with `TileID` values from [tiles.go](./tiles.go):
   - **Walkable tiles**: `TileGrass`, `TileFlowers`, `TileDirt`, `TileStoneFloor`, `TileDarkFloor`, `TileWoodFloor`, `TileBridge`, `TileStairsDown`, `TileStairsUp`
   - **Solid tiles** (`IsSolid() == true`): `TileStoneWall`, `TileBrickWall`, `TileRedRoof`, `TileWater`, `TileTree`
3. Add interactive `MapProp` entries (`PropChest`, `PropPot`, `PropTorch`, `PropShrine`) to `m.Props` and optional villagers to `m.NPCs`.
4. Place an exit stair tile (e.g., `TileStairsUp`) on the new map and a matching entrance stair tile (e.g., `TileStairsDown`) on the connecting map.

```go
package world

import "go-game/internal/core"

func BuildCaveMap() *TileMap {
	const w, h = 24, 18
	m := &TileMap{
		Zone:    core.ZoneCave,
		Name:    "CRYSTAL CAVE",
		Width:   w,
		Height:  h,
		Tiles:   make([]TileID, w*h),
		SpawnTX: 2,
		SpawnTY: 9,
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				m.SetTile(x, y, TileStoneWall)
			} else {
				m.SetTile(x, y, TileDarkFloor)
			}
		}
	}

	// Exit stairs back to Overworld
	m.SetTile(2, 9, TileStairsUp)

	m.Props = []MapProp{
		{TX: 12, TY: 5, Kind: PropChest, Gold: 75, Potion: true},
		{TX: 4, TY: 4, Kind: PropTorch},
	}

	return m
}
```

---

## Step 3: Add Monster & NPC Spawns (Optional)

In [spawns.go](../enemy/spawns.go) (and optionally [spawns.go](../npc/spawns.go) for NPCs), define a spawn table with unique monster IDs:

```go
func SpawnCaveMonsters() []Monster {
	return []Monster{
		NewMonster(201, Bat, 8, 6),
		NewMonster(202, Slime, 12, 10),
		NewMonster(203, Ghost, 17, 9),
	}
}
```

---

## Step 4: Wire the Map & Transitions in `internal/game/`

In [game.go](../game/game.go):

1. **Add fields to `Game`**:
   ```go
   CaveMap      *world.TileMap
   CaveMonsters []enemy.Monster
   ```
2. **Initialize in `Reset()`**:
   ```go
   g.CaveMap = world.BuildCaveMap()
   g.CaveMonsters = enemy.SpawnCaveMonsters()
   ```
3. **Handle the zone in `SwitchZone()`**:
   ```go
   switch target {
   case core.ZoneDungeon:
       g.ActiveMap = g.DungeonMap
       g.ActiveMonsters = &g.DungeonMonsters
       g.ShowBanner("", "ENTERED THE SHADOW CRYPT...")
   case core.ZoneCave:
       g.ActiveMap = g.CaveMap
       g.ActiveMonsters = &g.CaveMonsters
       g.ShowBanner("", "ENTERED THE CRYSTAL CAVE...")
   default:
       g.ActiveMap = g.OverworldMap
       g.ActiveMonsters = &g.OverworldMonsters
       g.ShowBanner("", "RETURNED TO OAKVALE VILLAGE")
   }
   ```
4. **Trigger stair transitions in `Update()`** (inside the `if g.StairCooldown == 0` block):
   ```go
   if tile == world.TileStairsDown && g.ActiveMap.Zone == core.ZoneOverworld && tx == 10 && ty == 4 {
       g.SwitchZone(core.ZoneCave, 2, 9)
       return nil
   } else if tile == world.TileStairsUp && g.ActiveMap.Zone == core.ZoneCave {
       g.SwitchZone(core.ZoneOverworld, 10, 5)
       return nil
   }
   ```

---

## Step 5: Audio & HUD Polish (Optional)

- **Zone Music ([audio.go](../audio/audio.go))**: Update `SetMusicZone(zone core.MapZone)` if your new map should play dungeon music (`dungeonMusic`) instead of overworld music.
- **HUD Quest Prompt ([hud.go](../ui/hud.go))**: `s.ActiveMap.Name` automatically renders in the top-right corner; update `questText` in `DrawHUD` if you want a custom objective string while in `core.ZoneCave`.

---

## Step 6: Test & Generate a PNG Map Preview

1. Add spawn walkability and wall collision assertions for `BuildCaveMap()` in [world_test.go](./world_test.go).
2. Append a preview test case in `TestGenerateMapPreview` inside [game_test.go](../game/game_test.go):
   ```go
   {
       filename: "cave_preview.png",
       world:    world.BuildCaveMap(),
       monsters: enemy.SpawnCaveMonsters(),
   },
   ```
3. Run `go test ./...` to validate the map and output `bin/cave_preview.png` for instant visual inspection.
