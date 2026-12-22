package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"

	"go-game/internal/assets"
	"go-game/internal/audio"
	"go-game/internal/core"
	"go-game/internal/enemy"
	"go-game/internal/player"
	"go-game/internal/ui"
	"go-game/internal/world"
)

type Game struct {
	OverworldMap      *world.TileMap
	OverworldMonsters []enemy.Monster

	DungeonMap      *world.TileMap
	DungeonMonsters []enemy.Monster

	CaveMap      *world.TileMap
	CaveMonsters []enemy.Monster

	ActiveMap      *world.TileMap
	ActiveMonsters *[]enemy.Monster
	Bolts          []core.MagicBolt
	Drops          []core.LootDrop
	FloatTexts     []core.FloatingText

	Player             *player.Hero
	CamX, CamY         float64
	AnimTick           int
	StairCooldown      int
	DialogSpeaker      string
	DialogText         string
	DialogTimer        int
	VictoryBannerTimer int

	Paused   bool
	GameOver bool
	GameWon  bool
}

func New() *Game {
	g := &Game{}
	g.Reset()
	return g
}

func (g *Game) Reset() {
	g.GameOver = false
	g.Paused = false
	g.GameWon = false
	audio.SetPlaybackState(false, false)

	g.OverworldMap = world.BuildOverworldMap()
	g.OverworldMonsters = enemy.SpawnOverworldMonsters()

	g.DungeonMap = world.BuildDungeonMap()
	g.DungeonMonsters = enemy.SpawnDungeonMonsters()

	g.CaveMap = world.BuildCaveMap()
	g.CaveMonsters = enemy.SpawnCaveMonsters()

	g.ActiveMap = g.OverworldMap
	g.ActiveMonsters = &g.OverworldMonsters
	g.Bolts = nil
	g.Drops = nil
	g.FloatTexts = nil
	g.Player = player.NewHero(g.OverworldMap.SpawnTX, g.OverworldMap.SpawnTY)
	g.StairCooldown = 25
	g.VictoryBannerTimer = 0
	g.ShowBanner("ELDER MIRA", "SPEAK TO VILLAGERS WITH [E] OR EXPLORE EAST!")
	g.updateCamera()
	audio.SetMusicZone(core.ZoneOverworld)
}

func (g *Game) ShowBanner(speaker, text string) {
	g.DialogSpeaker = speaker
	g.DialogText = text
	g.DialogTimer = 240
}

func (g *Game) SpawnFloatingText(pos core.Vector, text string, r, gr, b uint8) {
	g.FloatTexts = append(g.FloatTexts, core.FloatingText{
		Pos:   core.Vector{X: pos.X, Y: pos.Y - 18},
		Text:  text,
		R:     r,
		G:     gr,
		B:     b,
		Timer: 48,
	})
}

func (g *Game) SwitchZone(target core.MapZone, destTX, destTY int) {
	g.Bolts = nil
	g.Drops = nil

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
	g.Player.Pos = core.Vector{
		X: float64(destTX*core.TilePixels) + core.TilePixels/2.0,
		Y: float64(destTY*core.TilePixels) + core.TilePixels/2.0,
	}
	g.StairCooldown = 35
	g.updateCamera()
	audio.PlaySFX(audio.SfxStairs)
	audio.SetMusicZone(target)
}

func (g *Game) interact() {
	dir := g.Player.Facing.UnitVector()
	frontX := int((g.Player.Pos.X + dir.X*float64(core.TilePixels)*0.75) / core.TilePixels)
	frontY := int((g.Player.Pos.Y + dir.Y*float64(core.TilePixels)*0.75) / core.TilePixels)

	for i := range g.ActiveMap.NPCs {
		n := &g.ActiveMap.NPCs[i]
		if g.Player.Pos.DistanceTo(n.WorldPos()) <= core.TilePixels*1.45 {
			n.FaceToward(g.Player.Pos)
			g.ShowBanner(n.Name, n.NextDialogue())
			audio.PlaySFX(audio.SfxTalk)
			return
		}
	}

	candidates := [][2]int{
		{frontX, frontY},
		{int(g.Player.Pos.X / core.TilePixels), int(g.Player.Pos.Y / core.TilePixels)},
	}
	for _, c := range candidates {
		if p := g.ActiveMap.PropAt(c[0], c[1]); p != nil {
			g.activateProp(p)
			return
		}
	}

	reachPos := core.Vector{
		X: g.Player.Pos.X + dir.X*float64(core.TilePixels)*0.6,
		Y: g.Player.Pos.Y + dir.Y*float64(core.TilePixels)*0.6,
	}
	for i := range g.ActiveMap.Props {
		p := &g.ActiveMap.Props[i]
		if p.Kind == world.PropTorch {
			continue
		}
		pCenter := core.Vector{
			X: float64(p.TX*core.TilePixels) + core.TilePixels/2.0,
			Y: float64(p.TY*core.TilePixels) + core.TilePixels/2.0,
		}
		if reachPos.DistanceTo(pCenter) <= core.TilePixels*0.95 {
			g.activateProp(p)
			return
		}
	}
}

func (g *Game) activateProp(p *world.MapProp) {
	propWorld := core.Vector{
		X: float64(p.TX*core.TilePixels) + core.TilePixels/2.0,
		Y: float64(p.TY*core.TilePixels) + core.TilePixels/2.0,
	}
	switch p.Kind {
	case world.PropShrine:
		g.Player.HP = g.Player.MaxHP
		g.Player.Mana = g.Player.MaxMana
		g.ShowBanner("", p.Message)
		g.SpawnFloatingText(g.Player.Pos, "FULL RESTORE!", 110, 245, 190)
		audio.PlaySFX(audio.SfxLevelUp)

	case world.PropChest, world.PropPot:
		if p.Opened {
			if p.Kind == world.PropChest {
				g.ShowBanner("", "THE CHEST IS EMPTY.")
			}
			return
		}
		p.Opened = true
		if g.AnimTick > 0 {
			p.OpenedAtTick = g.AnimTick
		} else {
			p.OpenedAtTick = 1
		}
		audio.PlaySFX(audio.SfxChestOpen)
		switch {
		case p.Gold > 0 && p.Potion:
			g.Drops = append(g.Drops,
				core.LootDrop{Pos: core.Vector{X: propWorld.X - 10, Y: propWorld.Y + 4}, Kind: core.LootGold, Amount: p.Gold},
				core.LootDrop{Pos: core.Vector{X: propWorld.X + 10, Y: propWorld.Y + 4}, Kind: core.LootPotion, Amount: 1},
			)
		case p.Gold > 0:
			g.Drops = append(g.Drops, core.LootDrop{Pos: core.Vector{X: propWorld.X, Y: propWorld.Y + 4}, Kind: core.LootGold, Amount: p.Gold})
		case p.Potion:
			g.Drops = append(g.Drops, core.LootDrop{Pos: core.Vector{X: propWorld.X, Y: propWorld.Y + 4}, Kind: core.LootPotion, Amount: 1})
		default:
			g.Drops = append(g.Drops, core.LootDrop{Pos: core.Vector{X: propWorld.X, Y: propWorld.Y + 4}, Kind: core.LootHeart, Amount: 20})
		}
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && runtime.GOOS != "js" {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) && !g.GameOver {
		g.Paused = !g.Paused
		audio.SetPlaybackState(g.Paused, g.GameOver)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		audio.ToggleMute()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) && (g.GameOver || g.GameWon) {
		g.Reset()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && g.GameOver {
		g.Reset()
		return nil
	}

	if g.Paused {
		return nil
	}

	g.AnimTick++
	if g.DialogTimer > 0 {
		g.DialogTimer--
	}
	if g.VictoryBannerTimer > 0 {
		g.VictoryBannerTimer--
	}
	if g.StairCooldown > 0 {
		g.StairCooldown--
	}

	if g.GameOver {
		return nil
	}

	p := g.Player
	p.TickTimers()
	p.ApplyKnockback(g.ActiveMap)

	var dx, dy float64
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		dx -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		dx += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW) {
		dy -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS) {
		dy += 1
	}
	p.MoveWithSlide(dx, dy, g.ActiveMap)

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyJ) {
		if p.StartSlash() {
			g.breakAdjacentPotsWithSword()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyK) {
		if !p.CastFireBolt(&g.Bolts) && p.Mana < player.MagicManaCost {
			g.SpawnFloatingText(p.Pos, "LOW MANA", 120, 175, 255)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.interact()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		if msg, ok := p.UsePotion(); ok {
			g.SpawnFloatingText(p.Pos, msg, 110, 245, 145)
		}
	}

	if g.StairCooldown == 0 {
		tx := int(p.Pos.X / core.TilePixels)
		ty := int(p.Pos.Y / core.TilePixels)
		tile := g.ActiveMap.TileAt(tx, ty)
		if tile == world.TileStairsDown && g.ActiveMap.Zone == core.ZoneOverworld {
			if tx == 10 && ty == 4 {
				g.SwitchZone(core.ZoneCave, 2, 9)
			} else {
				g.SwitchZone(core.ZoneDungeon, 3, 10)
			}
			return nil
		} else if tile == world.TileStairsUp && g.ActiveMap.Zone == core.ZoneDungeon {
			g.SwitchZone(core.ZoneOverworld, 23, 6)
			return nil
		} else if tile == world.TileStairsUp && g.ActiveMap.Zone == core.ZoneCave {
			g.SwitchZone(core.ZoneOverworld, 10, 5)
			return nil
		}
	}

	if swordBox, active := p.SwordHitbox(); active {
		monsters := *g.ActiveMonsters
		for i := range monsters {
			m := &monsters[i]
			if m.Dead || p.SlashHitIDs[m.ID] {
				continue
			}
			if swordBox.Overlaps(m.HitboxAt(m.Pos)) {
				p.SlashHitIDs[m.ID] = true
				killed := m.TakeDamage(p.AttackPower, p.Pos)
				g.SpawnFloatingText(m.Pos, fmt.Sprintf("-%d", p.AttackPower), 255, 235, 110)
				if killed {
					g.OnMonsterKilled(m)
				}
			}
		}
	}

	g.updateBolts()

	monsters := *g.ActiveMonsters
	heroBox := p.HitboxAt(p.Pos)
	for i := range monsters {
		m := &monsters[i]
		if m.Dead {
			continue
		}
		m.Update(p.Pos, p.HP > 0, g.ActiveMap, &g.Bolts)
		if heroBox.Overlaps(m.HitboxAt(m.Pos)) {
			if p.TakeDamage(m.Damage, m.Pos) {
				g.SpawnFloatingText(p.Pos, fmt.Sprintf("-%d HP", m.Damage), 255, 85, 95)
				if p.HP == 0 {
					g.GameOver = true
					audio.SetPlaybackState(g.Paused, true)
				}
			}
		}
	}

	g.updateLoot()

	keptText := g.FloatTexts[:0]
	for _, ft := range g.FloatTexts {
		ft.Pos.Y -= 0.65
		ft.Timer--
		if ft.Timer > 0 {
			keptText = append(keptText, ft)
		}
	}
	g.FloatTexts = keptText

	g.updateCamera()
	return nil
}

func (g *Game) breakAdjacentPotsWithSword() {
	swordBox, ok := g.Player.SwordHitbox()
	if !ok {
		return
	}
	for i := range g.ActiveMap.Props {
		prop := &g.ActiveMap.Props[i]
		if (prop.Kind == world.PropChest || prop.Kind == world.PropPot) && !prop.Opened {
			pBox := core.AABB{
				X: float64(prop.TX * core.TilePixels),
				Y: float64(prop.TY * core.TilePixels),
				W: core.TilePixels,
				H: core.TilePixels,
			}
			if swordBox.Overlaps(pBox) {
				g.activateProp(prop)
			}
		}
	}
}

func (g *Game) OnMonsterKilled(m *enemy.Monster) {
	if g.Player.GainXP(m.XPValue) {
		g.SpawnFloatingText(g.Player.Pos, fmt.Sprintf("LEVEL UP! LV %d", g.Player.Level), 255, 225, 75)
		g.ShowBanner("", fmt.Sprintf("LEVEL %d REACHED! STATS INCREASED & FULL HEAL!", g.Player.Level))
	} else {
		g.SpawnFloatingText(m.Pos, fmt.Sprintf("+%d XP", m.XPValue), 190, 145, 255)
	}

	roll := rand.Float64()
	if m.Kind == enemy.Necromancer {
		g.GameWon = true
		g.VictoryBannerTimer = 600
		audio.PlaySFX(audio.SfxVictory)
		g.Drops = append(g.Drops, core.LootDrop{Pos: m.Pos, Kind: core.LootGold, Amount: m.GoldValue})
		return
	}
	if roll < 0.28 {
		g.Drops = append(g.Drops, core.LootDrop{Pos: m.Pos, Kind: core.LootHeart, Amount: 25})
	} else if roll < 0.42 {
		g.Drops = append(g.Drops, core.LootDrop{Pos: m.Pos, Kind: core.LootPotion, Amount: 1})
	} else {
		g.Drops = append(g.Drops, core.LootDrop{Pos: m.Pos, Kind: core.LootGold, Amount: m.GoldValue})
	}
}

func (g *Game) updateBolts() {
	kept := g.Bolts[:0]
	monsters := *g.ActiveMonsters
	heroBox := g.Player.HitboxAt(g.Player.Pos)

	for _, b := range g.Bolts {
		b.Pos.X += b.Vel.X
		b.Pos.Y += b.Vel.Y
		b.TTL--
		if b.TTL <= 0 {
			continue
		}
		tx := int(b.Pos.X / core.TilePixels)
		ty := int(b.Pos.Y / core.TilePixels)
		if g.ActiveMap.TileAt(tx, ty).IsSolid() {
			continue
		}

		boltBox := core.AABB{X: b.Pos.X - 8, Y: b.Pos.Y - 8, W: 16, H: 16}
		hit := false

		if b.FromPlayer {
			for i := range monsters {
				m := &monsters[i]
				if m.Dead {
					continue
				}
				if boltBox.Overlaps(m.HitboxAt(m.Pos)) {
					killed := m.TakeDamage(b.Damage, b.Pos)
					g.SpawnFloatingText(m.Pos, fmt.Sprintf("-%d", b.Damage), 115, 215, 255)
					if killed {
						g.OnMonsterKilled(m)
					}
					hit = true
					break
				}
			}
		} else {
			if boltBox.Overlaps(heroBox) {
				if g.Player.TakeDamage(b.Damage, b.Pos) {
					g.SpawnFloatingText(g.Player.Pos, fmt.Sprintf("-%d HP", b.Damage), 255, 85, 95)
					if g.Player.HP == 0 {
						g.GameOver = true
						audio.SetPlaybackState(g.Paused, true)
					}
				}
				hit = true
			}
		}

		if !hit {
			kept = append(kept, b)
		}
	}
	g.Bolts = kept
}

func (g *Game) updateLoot() {
	kept := g.Drops[:0]
	for _, d := range g.Drops {
		d.Bob += 0.1
		if g.Player.Pos.DistanceTo(d.Pos) <= 30 {
			audio.PlaySFX(audio.SfxPickup)
			switch d.Kind {
			case core.LootGold:
				g.Player.Gold += d.Amount
				g.SpawnFloatingText(d.Pos, fmt.Sprintf("+%d GOLD", d.Amount), 255, 220, 75)
			case core.LootHeart:
				g.Player.HP += d.Amount
				if g.Player.HP > g.Player.MaxHP {
					g.Player.HP = g.Player.MaxHP
				}
				g.SpawnFloatingText(d.Pos, fmt.Sprintf("+%d HP", d.Amount), 110, 245, 145)
			case core.LootPotion:
				g.Player.Potions += d.Amount
				g.SpawnFloatingText(d.Pos, "+1 POTION", 120, 240, 195)
			}
			continue
		}
		kept = append(kept, d)
	}
	g.Drops = kept
}

func (g *Game) updateCamera() {
	worldW := float64(g.ActiveMap.Width * core.TilePixels)
	worldH := float64(g.ActiveMap.Height * core.TilePixels)

	targetX := g.Player.Pos.X - core.ScreenWidth/2.0
	targetY := g.Player.Pos.Y - core.ScreenHeight/2.0

	maxCamX := math.Max(0, worldW-core.ScreenWidth)
	maxCamY := math.Max(0, worldH-core.ScreenHeight)

	g.CamX = math.Max(0, math.Min(maxCamX, targetX))
	g.CamY = math.Max(0, math.Min(maxCamY, targetY))
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.NRGBA{R: 12, G: 10, B: 18, A: 255})

	g.ActiveMap.Draw(screen, g.CamX, g.CamY, g.AnimTick)

	for _, d := range g.Drops {
		sx := float32(d.Pos.X - g.CamX)
		sy := float32(d.Pos.Y - g.CamY + math.Sin(d.Bob)*3.0)
		switch d.Kind {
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
		case core.LootHeart:
			ebitvector.DrawFilledCircle(screen, sx, sy, 7, color.NRGBA{R: 240, G: 65, B: 90, A: 255}, false)
			ebitvector.DrawFilledCircle(screen, sx-2, sy-2, 2.5, color.NRGBA{R: 255, G: 190, B: 200, A: 255}, false)
		case core.LootPotion:
			ebitvector.DrawFilledRect(screen, sx-6, sy-6, 12, 14, color.NRGBA{R: 75, G: 230, B: 145, A: 255}, false)
			ebitvector.StrokeRect(screen, sx-6, sy-6, 12, 14, 1.5, color.NRGBA{R: 220, G: 255, B: 240, A: 255}, false)
		}
	}

	monsters := *g.ActiveMonsters
	for i := range monsters {
		if monsters[i].Dead {
			monsters[i].Draw(screen, g.CamX, g.CamY)
		}
	}
	for i := range monsters {
		if !monsters[i].Dead {
			monsters[i].Draw(screen, g.CamX, g.CamY)
		}
	}

	g.Player.Draw(screen, g.CamX, g.CamY)

	for _, b := range g.Bolts {
		sx := float32(b.Pos.X - g.CamX)
		sy := float32(b.Pos.Y - g.CamY)
		if b.FromPlayer {
			ebitvector.DrawFilledCircle(screen, sx, sy, 9, color.NRGBA{R: 255, G: 140, B: 40, A: 140}, false)
			ebitvector.DrawFilledCircle(screen, sx, sy, 5.5, color.NRGBA{R: 255, G: 235, B: 120, A: 255}, false)
		} else {
			ebitvector.DrawFilledCircle(screen, sx, sy, 9, color.NRGBA{R: 165, G: 55, B: 245, A: 150}, false)
			ebitvector.DrawFilledCircle(screen, sx, sy, 5.5, color.NRGBA{R: 235, G: 165, B: 255, A: 255}, false)
		}
	}

	for _, ft := range g.FloatTexts {
		tx := int32(ft.Pos.X-g.CamX) - ui.TextPixelWidth(ft.Text, 2)/2
		ty := int32(ft.Pos.Y - g.CamY)
		ui.DrawPixelText(screen, ft.Text, tx+2, ty+2, 2, 0, 0, 0, 210)
		ui.DrawPixelText(screen, ft.Text, tx, ty, 2, ft.R, ft.G, ft.B, 255)
	}

	ui.DrawHUD(screen, ui.State{
		Player:             g.Player,
		ActiveMap:          g.ActiveMap,
		DialogSpeaker:      g.DialogSpeaker,
		DialogText:         g.DialogText,
		DialogTimer:        g.DialogTimer,
		VictoryBannerTimer: g.VictoryBannerTimer,
		Paused:             g.Paused,
		GameOver:           g.GameOver,
		GameWon:            g.GameWon,
	})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return core.ScreenWidth, core.ScreenHeight
}
