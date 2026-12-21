package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	heroMoveSpeed     = 3.2
	heroHitboxSize    = 28.0
	swordDurationTick = 14
	swordCooldownTick = 20
	magicManaCost     = 15
	magicCooldownTick = 22
)

type hero struct {
	pos            vector // center position in world pixels
	facing         direction
	moving         bool
	walkTick       int
	hp             int
	maxHP          int
	mana           int
	maxMana        int
	manaRegenAccum int
	level          int
	xp             int
	nextXP         int
	attackPower    int
	magicPower     int
	gold           int
	potions        int

	slashTimer    int
	slashCooldown int
	slashHitIDs   map[int]bool
	magicCooldown int
	invulnTimer   int
	knockbackVel  vector
}

func newHero(spawnTX, spawnTY int) *hero {
	return &hero{
		pos: vector{
			x: float64(spawnTX*tilePixels) + tilePixels/2.0,
			y: float64(spawnTY*tilePixels) + tilePixels/2.0,
		},
		facing:      dirDown,
		hp:          100,
		maxHP:       100,
		mana:        60,
		maxMana:     60,
		level:       1,
		xp:          0,
		nextXP:      50,
		attackPower: 22,
		magicPower:  28,
		gold:        10,
		potions:     2,
		slashHitIDs: make(map[int]bool),
	}
}

func (h *hero) hitboxAt(p vector) aabb {
	return aabb{
		x: p.x - heroHitboxSize/2.0,
		y: p.y - heroHitboxSize/2.0 + 6,
		w: heroHitboxSize,
		h: heroHitboxSize,
	}
}

func (h *hero) moveWithSlide(dx, dy float64, m *tileMap) {
	if dx == 0 && dy == 0 {
		h.moving = false
		return
	}

	if math.Abs(dx) >= math.Abs(dy) {
		if dx < 0 {
			h.facing = dirLeft
		} else {
			h.facing = dirRight
		}
	} else {
		if dy < 0 {
			h.facing = dirUp
		} else {
			h.facing = dirDown
		}
	}

	length := math.Hypot(dx, dy)
	vx := (dx / length) * heroMoveSpeed
	vy := (dy / length) * heroMoveSpeed

	// X axis slide
	nextX := vector{x: h.pos.x + vx, y: h.pos.y}
	if !m.collidesRect(h.hitboxAt(nextX)) {
		h.pos.x = nextX.x
	}
	// Y axis slide
	nextY := vector{x: h.pos.x, y: h.pos.y + vy}
	if !m.collidesRect(h.hitboxAt(nextY)) {
		h.pos.y = nextY.y
	}

	h.moving = true
	h.walkTick++
}

func (h *hero) applyKnockback(m *tileMap) {
	if math.Hypot(h.knockbackVel.x, h.knockbackVel.y) < 0.15 {
		h.knockbackVel = vector{}
		return
	}
	nx := vector{x: h.pos.x + h.knockbackVel.x, y: h.pos.y}
	if !m.collidesRect(h.hitboxAt(nx)) {
		h.pos.x = nx.x
	}
	ny := vector{x: h.pos.x, y: h.pos.y + h.knockbackVel.y}
	if !m.collidesRect(h.hitboxAt(ny)) {
		h.pos.y = ny.y
	}
	h.knockbackVel.x *= 0.78
	h.knockbackVel.y *= 0.78
}

func (h *hero) startSlash() bool {
	if h.slashCooldown > 0 || h.hp <= 0 {
		return false
	}
	h.slashTimer = swordDurationTick
	h.slashCooldown = swordCooldownTick
	for k := range h.slashHitIDs {
		delete(h.slashHitIDs, k)
	}
	playSFX(sfxSwordSwing)
	return true
}

func (h *hero) swordHitbox() (aabb, bool) {
	if h.slashTimer <= 0 {
		return aabb{}, false
	}
	dir := h.facing.unitVector()
	reach := 34.0
	cx := h.pos.x + dir.x*reach
	cy := h.pos.y + dir.y*reach

	if h.facing == dirLeft || h.facing == dirRight {
		return aabb{x: cx - 22, y: cy - 26, w: 44, h: 52}, true
	}
	return aabb{x: cx - 26, y: cy - 22, w: 52, h: 44}, true
}

func (h *hero) castFireBolt(bolts *[]magicBolt) bool {
	if h.magicCooldown > 0 || h.mana < magicManaCost || h.hp <= 0 {
		return false
	}
	h.mana -= magicManaCost
	h.magicCooldown = magicCooldownTick
	dir := h.facing.unitVector()
	*bolts = append(*bolts, magicBolt{
		pos:        vector{x: h.pos.x + dir.x*20, y: h.pos.y + dir.y*20},
		vel:        vector{x: dir.x * 6.5, y: dir.y * 6.5},
		damage:     h.magicPower,
		fromPlayer: true,
		ttl:        75,
	})
	playSFX(sfxMagicCast)
	return true
}

func (h *hero) usePotion() (string, bool) {
	if h.potions <= 0 || h.hp <= 0 || h.hp >= h.maxHP {
		return "", false
	}
	h.potions--
	heal := h.maxHP / 2
	if heal < 40 {
		heal = 40
	}
	h.hp += heal
	if h.hp > h.maxHP {
		h.hp = h.maxHP
	}
	playSFX(sfxPickup)
	return fmt.Sprintf("DRANK POTION (+%d HP)", heal), true
}

func (h *hero) gainXP(amount int) (leveledUp bool) {
	h.xp += amount
	for h.xp >= h.nextXP {
		h.xp -= h.nextXP
		h.level++
		h.nextXP = int(float64(h.nextXP)*1.45) + 20
		h.maxHP += 25
		h.hp = h.maxHP
		h.maxMana += 12
		h.mana = h.maxMana
		h.attackPower += 7
		h.magicPower += 9
		leveledUp = true
	}
	if leveledUp {
		playSFX(sfxLevelUp)
	}
	return leveledUp
}

func (h *hero) takeDamage(dmg int, fromPos vector) bool {
	if h.invulnTimer > 0 || h.hp <= 0 {
		return false
	}
	h.hp -= dmg
	if h.hp < 0 {
		h.hp = 0
	}
	h.invulnTimer = 45

	dx := h.pos.x - fromPos.x
	dy := h.pos.y - fromPos.y
	dist := math.Hypot(dx, dy)
	if dist > 0.01 {
		h.knockbackVel = vector{x: (dx / dist) * 6.0, y: (dy / dist) * 6.0}
	}

	if h.hp == 0 {
		playSFX(sfxGameOver)
	} else {
		playSFX(sfxPlayerHurt)
	}
	return true
}

func (h *hero) tickTimers() {
	if h.slashTimer > 0 {
		h.slashTimer--
	}
	if h.slashCooldown > 0 {
		h.slashCooldown--
	}
	if h.magicCooldown > 0 {
		h.magicCooldown--
	}
	if h.invulnTimer > 0 {
		h.invulnTimer--
	}
	if h.hp > 0 && h.mana < h.maxMana {
		h.manaRegenAccum++
		if h.manaRegenAccum >= 30 {
			h.manaRegenAccum = 0
			h.mana++
		}
	}
}

func (h *hero) draw(screen *ebiten.Image, camX, camY float64) {
	sx := h.pos.x - tilePixels/2.0 - camX
	sy := h.pos.y - tilePixels/2.0 - camY

	if h.hp <= 0 {
		drawCell(screen, sheets.dead, 0, 0, sx, sy, tileScale)
		return
	}

	// Blink during invulnerability frames
	if h.invulnTimer > 0 && (h.invulnTimer/4)%2 == 1 {
		drawCellTinted(screen, sheets.chars, 1, int(h.facing), sx, sy, tileScale, 1.8, 0.6, 0.6, 0.75)
	} else {
		frameCol := 1
		if h.moving {
			cycle := [4]int{0, 1, 2, 1}
			frameCol = cycle[(h.walkTick/7)%4]
		}
		drawCell(screen, sheets.chars, frameCol, int(h.facing), sx, sy, tileScale)
	}

	// Draw glowing pixel sword arc when slashing
	if h.slashTimer > 0 {
		h.drawSwordSlash(screen, camX, camY)
	}
}

func (h *hero) drawSwordSlash(screen *ebiten.Image, camX, camY float64) {
	progress := 1.0 - float64(h.slashTimer)/float64(swordDurationTick)
	baseAngle := 0.0
	switch h.facing {
	case dirRight:
		baseAngle = 0
	case dirDown:
		baseAngle = math.Pi / 2
	case dirLeft:
		baseAngle = math.Pi
	case dirUp:
		baseAngle = -math.Pi / 2
	}

	cx := float32(h.pos.x - camX)
	cy := float32(h.pos.y - camY)

	// Sweep blade from -65 deg to +65 deg across facing direction
	sweep := (progress - 0.5) * (math.Pi * 0.75)
	bladeAngle := baseAngle + sweep

	tipX := cx + float32(math.Cos(bladeAngle)*38)
	tipY := cy + float32(math.Sin(bladeAngle)*38)
	hiltX := cx + float32(math.Cos(bladeAngle)*12)
	hiltY := cy + float32(math.Sin(bladeAngle)*12)

	// Trail arc segments
	for step := -2; step <= 0; step++ {
		trailAngle := bladeAngle + float64(step)*0.22
		tx := cx + float32(math.Cos(trailAngle)*36)
		ty := cy + float32(math.Sin(trailAngle)*36)
		alpha := uint8(90 + (2+step)*45)
		ebitvector.StrokeLine(screen, cx+float32(math.Cos(trailAngle)*16), cy+float32(math.Sin(trailAngle)*16), tx, ty, 4, color.NRGBA{R: 180, G: 235, B: 255, A: alpha}, false)
	}

	// Crisp steel & gold sword blade
	ebitvector.StrokeLine(screen, hiltX, hiltY, tipX, tipY, 5, color.NRGBA{R: 245, G: 250, B: 255, A: 255}, false)
	ebitvector.DrawFilledCircle(screen, hiltX, hiltY, 4, color.NRGBA{R: 245, G: 200, B: 65, A: 255}, false)
}
