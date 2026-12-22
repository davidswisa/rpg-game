package enemy

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"

	"go-game/internal/assets"
	"go-game/internal/audio"
	"go-game/internal/core"
)

type Kind int

const (
	Slime Kind = iota
	Bat
	Skeleton
	Ghost
	Necromancer // Dungeon Boss
)

type Monster struct {
	ID          int
	Kind        Kind
	Name        string
	Pos         core.Vector
	HomePos     core.Vector
	Facing      core.Direction
	HP          int
	MaxHP       int
	Damage      int
	Speed       float64
	AggroRange  float64
	XPValue     int
	GoldValue   int
	SpriteCol   int
	SpriteRow   int
	Scale       float64
	PhasesWalls bool
	Ranged      bool
	ShootTimer  int
	HurtTimer   int
	KnockVel    core.Vector
	AnimTick    int
	WanderDir   core.Vector
	WanderTimer int
	Dead        bool
}

func NewMonster(id int, kind Kind, tx, ty int) Monster {
	p := core.Vector{
		X: float64(tx*core.TilePixels) + core.TilePixels/2.0,
		Y: float64(ty*core.TilePixels) + core.TilePixels/2.0,
	}
	m := Monster{
		ID:      id,
		Kind:    kind,
		Pos:     p,
		HomePos: p,
		Facing:  core.DirDown,
		Scale:   core.TileScale,
	}

	switch kind {
	case Slime:
		m.Name = "SLIME"
		m.HP, m.MaxHP = 38, 38
		m.Damage = 10
		m.Speed = 1.35
		m.AggroRange = 210
		m.XPValue = 20
		m.GoldValue = 8
		m.Scale = core.HeroSpriteScale
		m.SpriteCol, m.SpriteRow = 0, 0
	case Bat:
		m.Name = "DUSK BAT"
		m.HP, m.MaxHP = 30, 30
		m.Damage = 12
		m.Speed = 2.25
		m.AggroRange = 250
		m.XPValue = 24
		m.GoldValue = 10
		m.SpriteCol, m.SpriteRow = 3, 4
	case Skeleton:
		m.Name = "SKELETON"
		m.HP, m.MaxHP = 65, 65
		m.Damage = 18
		m.Speed = 1.65
		m.AggroRange = 260
		m.XPValue = 38
		m.GoldValue = 18
		m.SpriteCol, m.SpriteRow = 9, 0
	case Ghost:
		m.Name = "WRAITH"
		m.HP, m.MaxHP = 55, 55
		m.Damage = 16
		m.Speed = 1.55
		m.AggroRange = 280
		m.XPValue = 42
		m.GoldValue = 22
		m.PhasesWalls = true
		m.Scale = core.HeroSpriteScale
		m.SpriteCol, m.SpriteRow = 0, 0
	case Necromancer:
		m.Name = "DREAD NECROMANCER"
		m.HP, m.MaxHP = 240, 240
		m.Damage = 24
		m.Speed = 1.4
		m.AggroRange = 360
		m.XPValue = 180
		m.GoldValue = 150
		m.Ranged = true
		m.ShootTimer = 60
		m.Scale = core.TileScale * 1.35
		m.SpriteCol, m.SpriteRow = 9, 0
	}
	return m
}

func (m *Monster) HitboxAt(p core.Vector) core.AABB {
	sz := 28.0
	if m.Kind == Necromancer {
		sz = 38.0
	}
	return core.AABB{
		X: p.X - sz/2.0,
		Y: p.Y - sz/2.0,
		W: sz,
		H: sz,
	}
}

func (m *Monster) TakeDamage(dmg int, fromPos core.Vector) bool {
	if m.Dead {
		return false
	}
	m.HP -= dmg
	m.HurtTimer = 12
	dx := m.Pos.X - fromPos.X
	dy := m.Pos.Y - fromPos.Y
	dist := math.Hypot(dx, dy)
	if dist > 0.01 {
		push := 5.5
		if m.Kind == Necromancer {
			push = 2.5
		}
		m.KnockVel = core.Vector{X: (dx / dist) * push, Y: (dy / dist) * push}
	}
	if m.HP <= 0 {
		m.HP = 0
		m.Dead = true
		audio.PlaySFX(audio.SfxMonsterDie)
		return true
	}
	audio.PlaySFX(audio.SfxMonsterHit)
	return false
}

func (m *Monster) Update(targetPos core.Vector, targetAlive bool, world core.Collider, bolts *[]core.MagicBolt) {
	if m.Dead {
		return
	}
	m.AnimTick++
	if m.HurtTimer > 0 {
		m.HurtTimer--
	}

	if math.Hypot(m.KnockVel.X, m.KnockVel.Y) >= 0.15 {
		m.tryStep(m.KnockVel.X, m.KnockVel.Y, world)
		m.KnockVel.X *= 0.75
		m.KnockVel.Y *= 0.75
	}

	dist := m.Pos.DistanceTo(targetPos)
	var moveDir core.Vector

	if targetAlive && dist <= m.AggroRange {
		dx := targetPos.X - m.Pos.X
		dy := targetPos.Y - m.Pos.Y
		if dist > 0.01 {
			if m.Ranged && dist < 110 {
				moveDir = core.Vector{X: -dx / dist, Y: -dy / dist}
			} else if !m.Ranged || dist > 155 {
				moveDir = core.Vector{X: dx / dist, Y: dy / dist}
			}
		}

		if m.Ranged {
			m.ShootTimer--
			if m.ShootTimer <= 0 && dist > 1 {
				m.ShootTimer = 75
				ux, uy := dx/dist, dy/dist
				angles := []float64{-0.26, 0, 0.26}
				baseAng := math.Atan2(uy, ux)
				for _, off := range angles {
					ang := baseAng + off
					*bolts = append(*bolts, core.MagicBolt{
						Pos:        m.Pos,
						Vel:        core.Vector{X: math.Cos(ang) * 4.2, Y: math.Sin(ang) * 4.2},
						Damage:     16,
						FromPlayer: false,
						TTL:        110,
					})
				}
				audio.PlaySFX(audio.SfxBossCast)
			}
		}
	} else {
		m.WanderTimer--
		if m.WanderTimer <= 0 {
			m.WanderTimer = 45 + rand.Intn(60)
			if m.Pos.DistanceTo(m.HomePos) > 95 {
				dx := m.HomePos.X - m.Pos.X
				dy := m.HomePos.Y - m.Pos.Y
				d := math.Hypot(dx, dy)
				m.WanderDir = core.Vector{X: dx / d, Y: dy / d}
			} else if rand.Float64() < 0.45 {
				m.WanderDir = core.Vector{}
			} else {
				ang := rand.Float64() * 2 * math.Pi
				m.WanderDir = core.Vector{X: math.Cos(ang) * 0.55, Y: math.Sin(ang) * 0.55}
			}
		}
		moveDir = m.WanderDir
	}

	if moveDir.X != 0 || moveDir.Y != 0 {
		if math.Abs(moveDir.X) >= math.Abs(moveDir.Y) {
			if moveDir.X < 0 {
				m.Facing = core.DirLeft
			} else {
				m.Facing = core.DirRight
			}
		} else {
			if moveDir.Y < 0 {
				m.Facing = core.DirUp
			} else {
				m.Facing = core.DirDown
			}
		}
		m.tryStep(moveDir.X*m.Speed, moveDir.Y*m.Speed, world)
	}
}

func (m *Monster) tryStep(vx, vy float64, world core.Collider) {
	if m.PhasesWalls {
		nx := math.Max(core.TilePixels, math.Min(float64((world.WidthTiles()-1)*core.TilePixels), m.Pos.X+vx))
		ny := math.Max(core.TilePixels, math.Min(float64((world.HeightTiles()-1)*core.TilePixels), m.Pos.Y+vy))
		m.Pos = core.Vector{X: nx, Y: ny}
		return
	}
	nx := core.Vector{X: m.Pos.X + vx, Y: m.Pos.Y}
	if !world.CollidesRect(m.HitboxAt(nx)) {
		m.Pos.X = nx.X
	}
	ny := core.Vector{X: m.Pos.X, Y: m.Pos.Y + vy}
	if !world.CollidesRect(m.HitboxAt(ny)) {
		m.Pos.Y = ny.Y
	}
}

func (m *Monster) Draw(screen *ebiten.Image, camX, camY float64) {
	if m.Dead {
		assets.DrawCell(screen, assets.Sheets.Dead, 1, 0, m.Pos.X-core.TilePixels/2.0-camX, m.Pos.Y-core.TilePixels/2.0-camY, core.TileScale)
		return
	}

	cycle := [4]int{0, 1, 2, 1}
	col := m.SpriteCol + cycle[(m.AnimTick/9)%4]
	row := m.SpriteRow + int(m.Facing)

	var sx, sy, barAnchorY float64
	switch m.Kind {
	case Slime:
		drawSize := float64(core.HeroCellSize) * m.Scale
		sx = m.Pos.X - drawSize/2.0 - camX
		sy = m.Pos.Y + core.TilePixels/2.0 - drawSize - camY
		barAnchorY = sy + 20
		if m.HurtTimer > 0 {
			assets.DrawSizedCell(screen, assets.Sheets.Slime, core.HeroCellSize, col, row, sx, sy, m.Scale, false, 2.2, 0.5, 0.5, 1.0)
		} else {
			assets.DrawSizedCell(screen, assets.Sheets.Slime, core.HeroCellSize, col, row, sx, sy, m.Scale, false, 1, 1, 1, 1.0)
		}
	case Ghost:
		drawSize := float64(core.HeroCellSize) * m.Scale
		sx = m.Pos.X - drawSize/2.0 - camX
		sy = m.Pos.Y + core.TilePixels/2.0 - drawSize - camY
		barAnchorY = sy + 8
		if m.HurtTimer > 0 {
			assets.DrawSizedCell(screen, assets.Sheets.Ghost, core.HeroCellSize, col, row, sx, sy, m.Scale, false, 2.2, 0.5, 0.5, 1.0)
		} else {
			assets.DrawSizedCell(screen, assets.Sheets.Ghost, core.HeroCellSize, col, row, sx, sy, m.Scale, false, 1, 1, 1, 0.88)
		}
	default:
		halfPx := (core.SrcTileSize * m.Scale) / 2.0
		sx = m.Pos.X - halfPx - camX
		sy = m.Pos.Y - halfPx - camY
		barAnchorY = sy
		if m.HurtTimer > 0 {
			assets.DrawCellTinted(screen, assets.Sheets.Chars, col, row, sx, sy, m.Scale, 2.2, 0.5, 0.5, 1.0)
		} else if m.Kind == Necromancer {
			assets.DrawCellTinted(screen, assets.Sheets.Chars, col, row, sx, sy, m.Scale, 0.85, 0.45, 1.35, 1.0)
		} else {
			assets.DrawCell(screen, assets.Sheets.Chars, col, row, sx, sy, m.Scale)
		}
	}

	if m.HP < m.MaxHP || m.Kind == Necromancer {
		barW := float32(36)
		if m.Kind == Necromancer {
			barW = 64
		}
		bx := float32(m.Pos.X-camX) - barW/2
		by := float32(barAnchorY) - 8
		ebitvector.DrawFilledRect(screen, bx-1, by-1, barW+2, 6, color.NRGBA{R: 15, G: 10, B: 20, A: 220}, false)
		fill := barW * float32(m.HP) / float32(m.MaxHP)
		barCol := color.NRGBA{R: 230, G: 65, B: 75, A: 255}
		if m.Kind == Necromancer {
			barCol = color.NRGBA{R: 195, G: 75, B: 255, A: 255}
		}
		ebitvector.DrawFilledRect(screen, bx, by, fill, 4, barCol, false)
	}
}
