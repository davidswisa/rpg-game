package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth          = 800
	screenHeight         = 600
	targetTicksPerSecond = 60
)

type Game struct {
	overworldMap      *tileMap
	dungeonMap        *tileMap
	overworldMonsters []monster
	dungeonMonsters   []monster

	activeMap      *tileMap
	activeMonsters *[]monster
	bolts          []magicBolt
	drops          []lootDrop
	floatTexts     []floatingText

	player             *hero
	camX, camY         float64
	animTick           int
	stairCooldown      int
	dialogSpeaker      string
	dialogText         string
	dialogTimer        int
	victoryBannerTimer int
}

func newRPGGame() *Game {
	g := &Game{}
	g.reset()
	return g
}

func (g *Game) reset() {
	gameOver = false
	gamePaused = false
	gameWon = false

	g.overworldMap = buildOverworldMap()
	g.dungeonMap = buildDungeonMap()
	g.overworldMonsters = spawnOverworldMonsters()
	g.dungeonMonsters = spawnDungeonMonsters()

	g.activeMap = g.overworldMap
	g.activeMonsters = &g.overworldMonsters
	g.bolts = nil
	g.drops = nil
	g.floatTexts = nil
	g.player = newHero(g.overworldMap.spawnTX, g.overworldMap.spawnTY)
	g.stairCooldown = 25
	g.victoryBannerTimer = 0
	g.showBanner("ELDER MIRA", "SPEAK TO VILLAGERS WITH [E] OR EXPLORE EAST!")
	g.updateCamera()
	setMusicZone(zoneOverworld)
}

func (g *Game) showBanner(speaker, text string) {
	g.dialogSpeaker = speaker
	g.dialogText = text
	g.dialogTimer = 240
}

func (g *Game) spawnFloatingText(pos vector, text string, r, gr, b uint8) {
	g.floatTexts = append(g.floatTexts, floatingText{
		pos:   vector{x: pos.x, y: pos.y - 18},
		text:  text,
		r:     r,
		g:     gr,
		b:     b,
		timer: 48,
	})
}

func (g *Game) switchZone(target mapZone, destTX, destTY int) {
	g.bolts = nil
	g.drops = nil
	if target == zoneDungeon {
		g.activeMap = g.dungeonMap
		g.activeMonsters = &g.dungeonMonsters
		g.showBanner("", "ENTERED THE SHADOW CRYPT...")
	} else {
		g.activeMap = g.overworldMap
		g.activeMonsters = &g.overworldMonsters
		g.showBanner("", "RETURNED TO OAKVALE VILLAGE")
	}
	g.player.pos = vector{
		x: float64(destTX*tilePixels) + tilePixels/2.0,
		y: float64(destTY*tilePixels) + tilePixels/2.0,
	}
	g.stairCooldown = 35
	g.updateCamera()
	playSFX(sfxStairs)
	setMusicZone(target)
}

func (g *Game) interact() {
	// Check tile in front of hero (plus hero's own tile)
	dir := g.player.facing.unitVector()
	frontX := int((g.player.pos.x + dir.x*float64(tilePixels)*0.75) / tilePixels)
	frontY := int((g.player.pos.y + dir.y*float64(tilePixels)*0.75) / tilePixels)

	// Check NPCs within 1.5 tiles
	for i := range g.activeMap.npcs {
		n := &g.activeMap.npcs[i]
		npcPos := vector{
			x: float64(n.tx*tilePixels) + tilePixels/2.0,
			y: float64(n.ty*tilePixels) + tilePixels/2.0,
		}
		if g.player.pos.distanceTo(npcPos) <= tilePixels*1.45 {
			line := n.dialogues[n.talkCursor%len(n.dialogues)]
			n.talkCursor++
			g.showBanner(n.name, line)
			playSFX(sfxTalk)
			return
		}
	}

	// Check props at front tile or adjacent
	candidates := [][2]int{
		{frontX, frontY},
		{int(g.player.pos.x / tilePixels), int(g.player.pos.y / tilePixels)},
	}
	for _, c := range candidates {
		if p := g.activeMap.propAt(c[0], c[1]); p != nil {
			g.activateProp(p)
			return
		}
	}
}

func (g *Game) activateProp(p *mapProp) {
	propWorld := vector{
		x: float64(p.tx*tilePixels) + tilePixels/2.0,
		y: float64(p.ty*tilePixels) + tilePixels/2.0,
	}
	switch p.kind {
	case propShrine:
		g.player.hp = g.player.maxHP
		g.player.mana = g.player.maxMana
		g.showBanner("", p.message)
		g.spawnFloatingText(g.player.pos, "FULL RESTORE!", 110, 245, 190)
		playSFX(sfxLevelUp)

	case propChest:
		if p.opened {
			g.showBanner("", "THE CHEST IS EMPTY.")
			return
		}
		p.opened = true
		playSFX(sfxChestOpen)
		msg := "OPENED CHEST:"
		if p.gold > 0 {
			g.player.gold += p.gold
			msg += fmt.Sprintf(" +%d GOLD", p.gold)
		}
		if p.potion {
			g.player.potions++
			msg += " +1 POTION"
		}
		g.showBanner("", msg)
		g.spawnFloatingText(propWorld, msg, 255, 225, 85)

	case propPot:
		if p.opened {
			return
		}
		p.opened = true
		playSFX(sfxMonsterHit)
		if p.potion {
			g.drops = append(g.drops, lootDrop{pos: propWorld, kind: lootPotion, amount: 1})
		} else if p.gold > 0 {
			g.drops = append(g.drops, lootDrop{pos: propWorld, kind: lootGold, amount: p.gold})
		} else {
			g.drops = append(g.drops, lootDrop{pos: propWorld, kind: lootHeart, amount: 20})
		}
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && runtime.GOOS != "js" {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) && !gameOver {
		gamePaused = !gamePaused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		toggleMute()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) && (gameOver || gameWon) {
		g.reset()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && gameOver {
		g.reset()
		return nil
	}

	if gamePaused {
		return nil
	}

	g.animTick++
	if g.dialogTimer > 0 {
		g.dialogTimer--
	}
	if g.victoryBannerTimer > 0 {
		g.victoryBannerTimer--
	}
	if g.stairCooldown > 0 {
		g.stairCooldown--
	}

	if gameOver {
		return nil
	}

	p := g.player
	p.tickTimers()
	p.applyKnockback(g.activeMap)

	// Movement input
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
	p.moveWithSlide(dx, dy, g.activeMap)

	// Actions: Sword, Firebolt, Interact, Potion
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyJ) {
		if p.startSlash() {
			g.breakAdjacentPotsWithSword()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyK) {
		if !p.castFireBolt(&g.bolts) && p.mana < magicManaCost {
			g.spawnFloatingText(p.pos, "LOW MANA", 120, 175, 255)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.interact()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		if msg, ok := p.usePotion(); ok {
			g.spawnFloatingText(p.pos, msg, 110, 245, 145)
		}
	}

	// Check stairs tile under hero's feet
	if g.stairCooldown == 0 {
		tx := int(p.pos.x / tilePixels)
		ty := int(p.pos.y / tilePixels)
		tile := g.activeMap.tileAt(tx, ty)
		if tile == tileStairsDown && g.activeMap.zone == zoneOverworld {
			g.switchZone(zoneDungeon, 3, 10)
			return nil
		} else if tile == tileStairsUp && g.activeMap.zone == zoneDungeon {
			g.switchZone(zoneOverworld, 23, 6)
			return nil
		}
	}

	// Sword hitbox vs Monsters
	if swordBox, active := p.swordHitbox(); active {
		monsters := *g.activeMonsters
		for i := range monsters {
			m := &monsters[i]
			if m.dead || p.slashHitIDs[m.id] {
				continue
			}
			if swordBox.overlaps(m.hitboxAt(m.pos)) {
				p.slashHitIDs[m.id] = true
				killed := m.takeDamage(p.attackPower, p.pos)
				g.spawnFloatingText(m.pos, fmt.Sprintf("-%d", p.attackPower), 255, 235, 110)
				if killed {
					g.onMonsterKilled(m)
				}
			}
		}
	}

	// Update Magic Bolts
	g.updateBolts()

	// Update Monsters & Contact Damage
	monsters := *g.activeMonsters
	heroBox := p.hitboxAt(p.pos)
	for i := range monsters {
		m := &monsters[i]
		if m.dead {
			continue
		}
		m.update(p, g.activeMap, &g.bolts)
		if heroBox.overlaps(m.hitboxAt(m.pos)) {
			if p.takeDamage(m.damage, m.pos) {
				g.spawnFloatingText(p.pos, fmt.Sprintf("-%d HP", m.damage), 255, 85, 95)
				if p.hp == 0 {
					gameOver = true
				}
			}
		}
	}

	// Collect Loot Drops
	g.updateLoot()

	// Update Floating Combat Texts
	keptText := g.floatTexts[:0]
	for _, ft := range g.floatTexts {
		ft.pos.y -= 0.65
		ft.timer--
		if ft.timer > 0 {
			keptText = append(keptText, ft)
		}
	}
	g.floatTexts = keptText

	g.updateCamera()
	return nil
}

func (g *Game) breakAdjacentPotsWithSword() {
	swordBox, ok := g.player.swordHitbox()
	if !ok {
		return
	}
	for i := range g.activeMap.props {
		prop := &g.activeMap.props[i]
		if prop.kind == propPot && !prop.opened {
			pBox := aabb{
				x: float64(prop.tx * tilePixels),
				y: float64(prop.ty * tilePixels),
				w: tilePixels,
				h: tilePixels,
			}
			if swordBox.overlaps(pBox) {
				g.activateProp(prop)
			}
		}
	}
}

func (g *Game) onMonsterKilled(m *monster) {
	if g.player.gainXP(m.xpValue) {
		g.spawnFloatingText(g.player.pos, fmt.Sprintf("LEVEL UP! LV %d", g.player.level), 255, 225, 75)
		g.showBanner("", fmt.Sprintf("LEVEL %d REACHED! STATS INCREASED & FULL HEAL!", g.player.level))
	} else {
		g.spawnFloatingText(m.pos, fmt.Sprintf("+%d XP", m.xpValue), 190, 145, 255)
	}

	// Spawn loot drop
	roll := rand.Float64()
	if m.kind == monsterNecromancer {
		gameWon = true
		g.victoryBannerTimer = 600
		playSFX(sfxVictory)
		g.drops = append(g.drops, lootDrop{pos: m.pos, kind: lootGold, amount: m.goldValue})
		return
	}
	if roll < 0.28 {
		g.drops = append(g.drops, lootDrop{pos: m.pos, kind: lootHeart, amount: 25})
	} else if roll < 0.42 {
		g.drops = append(g.drops, lootDrop{pos: m.pos, kind: lootPotion, amount: 1})
	} else {
		g.drops = append(g.drops, lootDrop{pos: m.pos, kind: lootGold, amount: m.goldValue})
	}
}

func (g *Game) updateBolts() {
	kept := g.bolts[:0]
	monsters := *g.activeMonsters
	heroBox := g.player.hitboxAt(g.player.pos)

	for _, b := range g.bolts {
		b.pos.x += b.vel.x
		b.pos.y += b.vel.y
		b.ttl--
		if b.ttl <= 0 {
			continue
		}
		tx := int(b.pos.x / tilePixels)
		ty := int(b.pos.y / tilePixels)
		if g.activeMap.tileAt(tx, ty).isSolid() {
			continue
		}

		boltBox := aabb{x: b.pos.x - 8, y: b.pos.y - 8, w: 16, h: 16}
		hit := false

		if b.fromPlayer {
			for i := range monsters {
				m := &monsters[i]
				if m.dead {
					continue
				}
				if boltBox.overlaps(m.hitboxAt(m.pos)) {
					killed := m.takeDamage(b.damage, b.pos)
					g.spawnFloatingText(m.pos, fmt.Sprintf("-%d", b.damage), 115, 215, 255)
					if killed {
						g.onMonsterKilled(m)
					}
					hit = true
					break
				}
			}
		} else {
			if boltBox.overlaps(heroBox) {
				if g.player.takeDamage(b.damage, b.pos) {
					g.spawnFloatingText(g.player.pos, fmt.Sprintf("-%d HP", b.damage), 255, 85, 95)
					if g.player.hp == 0 {
						gameOver = true
					}
				}
				hit = true
			}
		}

		if !hit {
			kept = append(kept, b)
		}
	}
	g.bolts = kept
}

func (g *Game) updateLoot() {
	kept := g.drops[:0]
	for _, d := range g.drops {
		d.bob += 0.1
		if g.player.pos.distanceTo(d.pos) <= 30 {
			playSFX(sfxPickup)
			switch d.kind {
			case lootGold:
				g.player.gold += d.amount
				g.spawnFloatingText(d.pos, fmt.Sprintf("+%d GOLD", d.amount), 255, 220, 75)
			case lootHeart:
				g.player.hp += d.amount
				if g.player.hp > g.player.maxHP {
					g.player.hp = g.player.maxHP
				}
				g.spawnFloatingText(d.pos, fmt.Sprintf("+%d HP", d.amount), 110, 245, 145)
			case lootPotion:
				g.player.potions += d.amount
				g.spawnFloatingText(d.pos, "+1 POTION", 120, 240, 195)
			}
			continue
		}
		kept = append(kept, d)
	}
	g.drops = kept
}

func (g *Game) updateCamera() {
	worldW := float64(g.activeMap.width * tilePixels)
	worldH := float64(g.activeMap.height * tilePixels)

	targetX := g.player.pos.x - screenWidth/2.0
	targetY := g.player.pos.y - screenHeight/2.0

	maxCamX := math.Max(0, worldW-screenWidth)
	maxCamY := math.Max(0, worldH-screenHeight)

	g.camX = math.Max(0, math.Min(maxCamX, targetX))
	g.camY = math.Max(0, math.Min(maxCamY, targetY))
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.NRGBA{R: 12, G: 10, B: 18, A: 255})

	g.activeMap.draw(screen, g.camX, g.camY, g.animTick)

	// Draw Loot Drops
	for _, d := range g.drops {
		sx := float32(d.pos.x - g.camX)
		sy := float32(d.pos.y - g.camY + math.Sin(d.bob)*3.0)
		switch d.kind {
		case lootGold:
			ebitvector.DrawFilledCircle(screen, sx, sy, 7, color.NRGBA{R: 255, G: 210, B: 50, A: 255}, false)
			ebitvector.StrokeCircle(screen, sx, sy, 7, 1.5, color.NRGBA{R: 165, G: 110, B: 20, A: 255}, false)
		case lootHeart:
			ebitvector.DrawFilledCircle(screen, sx, sy, 7, color.NRGBA{R: 240, G: 65, B: 90, A: 255}, false)
			ebitvector.DrawFilledCircle(screen, sx-2, sy-2, 2.5, color.NRGBA{R: 255, G: 190, B: 200, A: 255}, false)
		case lootPotion:
			ebitvector.DrawFilledRect(screen, sx-6, sy-6, 12, 14, color.NRGBA{R: 75, G: 230, B: 145, A: 255}, false)
			ebitvector.StrokeRect(screen, sx-6, sy-6, 12, 14, 1.5, color.NRGBA{R: 220, G: 255, B: 240, A: 255}, false)
		}
	}

	// Draw corpses first, then living monsters
	monsters := *g.activeMonsters
	for i := range monsters {
		if monsters[i].dead {
			monsters[i].draw(screen, g.camX, g.camY)
		}
	}
	for i := range monsters {
		if !monsters[i].dead {
			monsters[i].draw(screen, g.camX, g.camY)
		}
	}

	// Draw Hero
	g.player.draw(screen, g.camX, g.camY)

	// Draw Magic Bolts
	for _, b := range g.bolts {
		sx := float32(b.pos.x - g.camX)
		sy := float32(b.pos.y - g.camY)
		if b.fromPlayer {
			ebitvector.DrawFilledCircle(screen, sx, sy, 9, color.NRGBA{R: 255, G: 140, B: 40, A: 140}, false)
			ebitvector.DrawFilledCircle(screen, sx, sy, 5.5, color.NRGBA{R: 255, G: 235, B: 120, A: 255}, false)
		} else {
			ebitvector.DrawFilledCircle(screen, sx, sy, 9, color.NRGBA{R: 165, G: 55, B: 245, A: 150}, false)
			ebitvector.DrawFilledCircle(screen, sx, sy, 5.5, color.NRGBA{R: 235, G: 165, B: 255, A: 255}, false)
		}
	}

	// Draw Floating Damage / Loot Numbers
	for _, ft := range g.floatTexts {
		tx := int32(ft.pos.x-g.camX) - textPixelWidth(ft.text, 2)/2
		ty := int32(ft.pos.y - g.camY)
		drawPixelText(screen, ft.text, tx+2, ty+2, 2, 0, 0, 0, 210)
		drawPixelText(screen, ft.text, tx, ty, 2, ft.r, ft.g, ft.b, 255)
	}

	drawRPGHUD(screen, g)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Chronicles of Oakvale - Go Pixel Action RPG")
	ebiten.SetTPS(targetTicksPerSecond)
	ebiten.SetVsyncEnabled(true)

	if err := loadRPGSprites(); err != nil {
		panic(err)
	}

	initAudio()
	defer closeAudio()

	game := newRPGGame()
	if err := ebiten.RunGame(game); err != nil {
		fmt.Println("game exited:", err)
	}
}
