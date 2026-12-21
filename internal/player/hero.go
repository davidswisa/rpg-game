package player

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"

	"go-game/internal/assets"
	"go-game/internal/audio"
	"go-game/internal/core"
)

const (
	HeroMoveSpeed     = 3.2
	HeroHitboxSize    = 28.0
	SwordDurationTick = 14
	SwordCooldownTick = 20
	MagicManaCost     = 15
	MagicCooldownTick = 22
)

type Hero struct {
	Pos            core.Vector
	Facing         core.Direction
	Moving         bool
	WalkTick       int
	IdleTick       int
	HP             int
	MaxHP          int
	Mana           int
	MaxMana        int
	ManaRegenAccum int
	Level          int
	XP             int
	NextXP         int
	AttackPower    int
	MagicPower     int
	Gold           int
	Potions        int

	SlashTimer    int
	SlashCooldown int
	SlashHitIDs   map[int]bool
	MagicCooldown int
	InvulnTimer   int
	KnockbackVel  core.Vector
}

func NewHero(spawnTX, spawnTY int) *Hero {
	return &Hero{
		Pos: core.Vector{
			X: float64(spawnTX*core.TilePixels) + core.TilePixels/2.0,
			Y: float64(spawnTY*core.TilePixels) + core.TilePixels/2.0,
		},
		Facing:      core.DirDown,
		HP:          100,
		MaxHP:       100,
		Mana:        60,
		MaxMana:     60,
		Level:       1,
		XP:          0,
		NextXP:      50,
		AttackPower: 22,
		MagicPower:  28,
		Gold:        10,
		Potions:     2,
		SlashHitIDs: make(map[int]bool),
	}
}

func (h *Hero) HitboxAt(p core.Vector) core.AABB {
	return core.AABB{
		X: p.X - HeroHitboxSize/2.0,
		Y: p.Y - HeroHitboxSize/2.0 + 6,
		W: HeroHitboxSize,
		H: HeroHitboxSize,
	}
}

func (h *Hero) MoveWithSlide(dx, dy float64, world core.Collider) {
	if dx == 0 && dy == 0 {
		h.Moving = false
		return
	}

	if math.Abs(dx) >= math.Abs(dy) {
		if dx < 0 {
			h.Facing = core.DirLeft
		} else {
			h.Facing = core.DirRight
		}
	} else {
		if dy < 0 {
			h.Facing = core.DirUp
		} else {
			h.Facing = core.DirDown
		}
	}

	length := math.Hypot(dx, dy)
	vx := (dx / length) * HeroMoveSpeed
	vy := (dy / length) * HeroMoveSpeed

	nextX := core.Vector{X: h.Pos.X + vx, Y: h.Pos.Y}
	if !world.CollidesRect(h.HitboxAt(nextX)) {
		h.Pos.X = nextX.X
	}
	nextY := core.Vector{X: h.Pos.X, Y: h.Pos.Y + vy}
	if !world.CollidesRect(h.HitboxAt(nextY)) {
		h.Pos.Y = nextY.Y
	}

	h.Moving = true
	h.WalkTick++
	h.IdleTick = 0
}

func (h *Hero) ApplyKnockback(world core.Collider) {
	if math.Hypot(h.KnockbackVel.X, h.KnockbackVel.Y) < 0.15 {
		h.KnockbackVel = core.Vector{}
		return
	}
	nx := core.Vector{X: h.Pos.X + h.KnockbackVel.X, Y: h.Pos.Y}
	if !world.CollidesRect(h.HitboxAt(nx)) {
		h.Pos.X = nx.X
	}
	ny := core.Vector{X: h.Pos.X, Y: h.Pos.Y + h.KnockbackVel.Y}
	if !world.CollidesRect(h.HitboxAt(ny)) {
		h.Pos.Y = ny.Y
	}
	h.KnockbackVel.X *= 0.78
	h.KnockbackVel.Y *= 0.78
}

func (h *Hero) StartSlash() bool {
	if h.SlashCooldown > 0 || h.HP <= 0 {
		return false
	}
	h.SlashTimer = SwordDurationTick
	h.SlashCooldown = SwordCooldownTick
	for k := range h.SlashHitIDs {
		delete(h.SlashHitIDs, k)
	}
	audio.PlaySFX(audio.SfxSwordSwing)
	return true
}

func (h *Hero) SwordHitbox() (core.AABB, bool) {
	if h.SlashTimer <= 0 {
		return core.AABB{}, false
	}
	dir := h.Facing.UnitVector()
	reach := 34.0
	cx := h.Pos.X + dir.X*reach
	cy := h.Pos.Y + dir.Y*reach

	if h.Facing == core.DirLeft || h.Facing == core.DirRight {
		return core.AABB{X: cx - 22, Y: cy - 26, W: 44, H: 52}, true
	}
	return core.AABB{X: cx - 26, Y: cy - 22, W: 52, H: 44}, true
}

func (h *Hero) CastFireBolt(bolts *[]core.MagicBolt) bool {
	if h.MagicCooldown > 0 || h.Mana < MagicManaCost || h.HP <= 0 {
		return false
	}
	h.Mana -= MagicManaCost
	h.MagicCooldown = MagicCooldownTick
	dir := h.Facing.UnitVector()
	*bolts = append(*bolts, core.MagicBolt{
		Pos:        core.Vector{X: h.Pos.X + dir.X*20, Y: h.Pos.Y + dir.Y*20},
		Vel:        core.Vector{X: dir.X * 6.5, Y: dir.Y * 6.5},
		Damage:     h.MagicPower,
		FromPlayer: true,
		TTL:        75,
	})
	audio.PlaySFX(audio.SfxMagicCast)
	return true
}

func (h *Hero) UsePotion() (string, bool) {
	if h.Potions <= 0 || h.HP <= 0 || h.HP >= h.MaxHP {
		return "", false
	}
	h.Potions--
	heal := h.MaxHP / 2
	if heal < 40 {
		heal = 40
	}
	h.HP += heal
	if h.HP > h.MaxHP {
		h.HP = h.MaxHP
	}
	audio.PlaySFX(audio.SfxPickup)
	return fmt.Sprintf("DRANK POTION (+%d HP)", heal), true
}

func (h *Hero) GainXP(amount int) (leveledUp bool) {
	h.XP += amount
	for h.XP >= h.NextXP {
		h.XP -= h.NextXP
		h.Level++
		h.NextXP = int(float64(h.NextXP)*1.45) + 20
		h.MaxHP += 25
		h.HP = h.MaxHP
		h.MaxMana += 12
		h.Mana = h.MaxMana
		h.AttackPower += 7
		h.MagicPower += 9
		leveledUp = true
	}
	if leveledUp {
		audio.PlaySFX(audio.SfxLevelUp)
	}
	return leveledUp
}

func (h *Hero) TakeDamage(dmg int, fromPos core.Vector) bool {
	if h.InvulnTimer > 0 || h.HP <= 0 {
		return false
	}
	h.HP -= dmg
	if h.HP < 0 {
		h.HP = 0
	}
	h.InvulnTimer = 45

	dx := h.Pos.X - fromPos.X
	dy := h.Pos.Y - fromPos.Y
	dist := math.Hypot(dx, dy)
	if dist > 0.01 {
		h.KnockbackVel = core.Vector{X: (dx / dist) * 6.0, Y: (dy / dist) * 6.0}
	}

	if h.HP == 0 {
		audio.PlaySFX(audio.SfxGameOver)
	} else {
		audio.PlaySFX(audio.SfxPlayerHurt)
	}
	return true
}

func (h *Hero) TickTimers() {
	if h.SlashTimer > 0 {
		h.SlashTimer--
	}
	if h.SlashCooldown > 0 {
		h.SlashCooldown--
	}
	if h.MagicCooldown > 0 {
		h.MagicCooldown--
	}
	if h.InvulnTimer > 0 {
		h.InvulnTimer--
	}
	if !h.Moving {
		h.IdleTick++
	}
	if h.HP > 0 && h.Mana < h.MaxMana {
		h.ManaRegenAccum++
		if h.ManaRegenAccum >= 30 {
			h.ManaRegenAccum = 0
			h.Mana++
		}
	}
}

func (h *Hero) SpriteRow() int {
	switch {
	case h.Level >= 3:
		return 2
	case h.Level == 2:
		return 1
	default:
		return 0
	}
}

func (h *Hero) SpriteFrame() (col, row int, flipX bool, bobY float64) {
	row = h.SpriteRow()
	switch h.Facing {
	case core.DirLeft, core.DirRight:
		flipX = h.Facing == core.DirLeft
		if h.SlashTimer > 0 {
			if h.SlashTimer > SwordDurationTick-4 {
				col = 8
			} else {
				col = 9
			}
		} else if h.Moving {
			cycle := [4]int{0, 1, 2, 3}
			col = cycle[(h.WalkTick/6)%4]
		} else {
			col = 10
			if h.IdleTick%180 >= 172 {
				col = 11
			}
		}
	case core.DirUp:
		if h.SlashTimer > 0 {
			col = 16
		} else if h.Moving {
			cycle := [4]int{14, 15, 16, 17}
			col = cycle[(h.WalkTick/6)%4]
		} else {
			col = 15
		}
	default:
		if h.SlashTimer > 0 {
			col = 22
		} else if h.Moving {
			col = 13
			if (h.WalkTick/6)%2 == 1 {
				bobY = -core.HeroSpriteScale
			}
		} else {
			col = 13
		}
	}
	return col, row, flipX, bobY
}

func (h *Hero) Draw(screen *ebiten.Image, camX, camY float64) {
	if h.HP <= 0 {
		assets.DrawCell(screen, assets.Sheets.Dead, 0, 0, h.Pos.X-core.TilePixels/2.0-camX, h.Pos.Y-core.TilePixels/2.0-camY, core.TileScale)
		return
	}

	col, row, flipX, bobY := h.SpriteFrame()
	drawSize := float64(core.HeroCellSize) * core.HeroSpriteScale
	sx := h.Pos.X - drawSize/2.0 - camX
	sy := h.Pos.Y + core.TilePixels/2.0 - drawSize - camY + bobY

	if h.InvulnTimer > 0 && (h.InvulnTimer/4)%2 == 1 {
		assets.DrawSizedCell(screen, assets.Sheets.Hero, core.HeroCellSize, col, row, sx, sy, core.HeroSpriteScale, flipX, 1.8, 0.6, 0.6, 0.75)
	} else {
		assets.DrawSizedCell(screen, assets.Sheets.Hero, core.HeroCellSize, col, row, sx, sy, core.HeroSpriteScale, flipX, 1, 1, 1, 1)
	}

	if h.SlashTimer > 0 {
		h.drawSwordSlash(screen, camX, camY)
	}
}

func (h *Hero) drawSwordSlash(screen *ebiten.Image, camX, camY float64) {
	progress := 1.0 - float64(h.SlashTimer)/float64(SwordDurationTick)
	baseAngle := 0.0
	switch h.Facing {
	case core.DirRight:
		baseAngle = 0
	case core.DirDown:
		baseAngle = math.Pi / 2
	case core.DirLeft:
		baseAngle = math.Pi
	case core.DirUp:
		baseAngle = -math.Pi / 2
	}

	cx := float32(h.Pos.X - camX)
	cy := float32(h.Pos.Y - camY)

	sweep := (progress - 0.5) * (math.Pi * 0.75)
	bladeAngle := baseAngle + sweep

	tipX := cx + float32(math.Cos(bladeAngle)*38)
	tipY := cy + float32(math.Sin(bladeAngle)*38)
	hiltX := cx + float32(math.Cos(bladeAngle)*12)
	hiltY := cy + float32(math.Sin(bladeAngle)*12)

	for step := -2; step <= 0; step++ {
		trailAngle := bladeAngle + float64(step)*0.22
		tx := cx + float32(math.Cos(trailAngle)*36)
		ty := cy + float32(math.Sin(trailAngle)*36)
		alpha := uint8(90 + (2+step)*45)
		ebitvector.StrokeLine(screen, cx+float32(math.Cos(trailAngle)*16), cy+float32(math.Sin(trailAngle)*16), tx, ty, 4, color.NRGBA{R: 180, G: 235, B: 255, A: alpha}, false)
	}

	ebitvector.StrokeLine(screen, hiltX, hiltY, tipX, tipY, 5, color.NRGBA{R: 245, G: 250, B: 255, A: 255}, false)
	ebitvector.DrawFilledCircle(screen, hiltX, hiltY, 4, color.NRGBA{R: 245, G: 200, B: 65, A: 255}, false)
}
