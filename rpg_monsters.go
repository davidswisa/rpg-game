package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	ebitvector "github.com/hajimehoshi/ebiten/v2/vector"
)

type monsterKind int

const (
	monsterSlime monsterKind = iota
	monsterBat
	monsterSkeleton
	monsterGhost
	monsterNecromancer // Dungeon Boss
)

type monster struct {
	id          int
	kind        monsterKind
	name        string
	pos         vector
	homePos     vector
	facing      direction
	hp          int
	maxHP       int
	damage      int
	speed       float64
	aggroRange  float64
	xpValue     int
	goldValue   int
	spriteCol   int
	spriteRow   int
	scale       float64
	phasesWalls bool
	ranged      bool
	shootTimer  int
	hurtTimer   int
	knockVel    vector
	animTick    int
	wanderDir   vector
	wanderTimer int
	dead        bool
}

type magicBolt struct {
	pos        vector
	vel        vector
	damage     int
	fromPlayer bool
	ttl        int
}

type lootType int

const (
	lootGold lootType = iota
	lootHeart
	lootPotion
)

type lootDrop struct {
	pos    vector
	kind   lootType
	amount int
	bob    float64
}

type floatingText struct {
	pos   vector
	text  string
	r, g  uint8
	b     uint8
	timer int
}

func newMonster(id int, kind monsterKind, tx, ty int) monster {
	p := vector{
		x: float64(tx*tilePixels) + tilePixels/2.0,
		y: float64(ty*tilePixels) + tilePixels/2.0,
	}
	m := monster{
		id:      id,
		kind:    kind,
		pos:     p,
		homePos: p,
		facing:  dirDown,
		scale:   tileScale,
	}

	switch kind {
	case monsterSlime:
		m.name = "SLIME"
		m.hp, m.maxHP = 38, 38
		m.damage = 10
		m.speed = 1.35
		m.aggroRange = 210
		m.xpValue = 20
		m.goldValue = 8
		m.spriteCol, m.spriteRow = 0, 4
	case monsterBat:
		m.name = "DUSK BAT"
		m.hp, m.maxHP = 30, 30
		m.damage = 12
		m.speed = 2.25
		m.aggroRange = 250
		m.xpValue = 24
		m.goldValue = 10
		m.spriteCol, m.spriteRow = 3, 4
	case monsterSkeleton:
		m.name = "SKELETON"
		m.hp, m.maxHP = 65, 65
		m.damage = 18
		m.speed = 1.65
		m.aggroRange = 260
		m.xpValue = 38
		m.goldValue = 18
		m.spriteCol, m.spriteRow = 9, 0
	case monsterGhost:
		m.name = "WRAITH"
		m.hp, m.maxHP = 55, 55
		m.damage = 16
		m.speed = 1.55
		m.aggroRange = 280
		m.xpValue = 42
		m.goldValue = 22
		m.phasesWalls = true
		m.spriteCol, m.spriteRow = 6, 4
	case monsterNecromancer:
		m.name = "DREAD NECROMANCER"
		m.hp, m.maxHP = 240, 240
		m.damage = 24
		m.speed = 1.4
		m.aggroRange = 360
		m.xpValue = 180
		m.goldValue = 150
		m.ranged = true
		m.shootTimer = 60
		m.scale = tileScale * 1.35
		m.spriteCol, m.spriteRow = 9, 0
	}
	return m
}

func spawnOverworldMonsters() []monster {
	return []monster{
		newMonster(1, monsterSlime, 11, 8),
		newMonster(2, monsterSlime, 12, 14),
		newMonster(3, monsterBat, 18, 9),
		newMonster(4, monsterSlime, 20, 12),
		newMonster(5, monsterSkeleton, 22, 8),
		newMonster(6, monsterBat, 21, 15),
		newMonster(7, monsterSkeleton, 23, 14),
	}
}

func spawnDungeonMonsters() []monster {
	return []monster{
		newMonster(101, monsterBat, 10, 6),
		newMonster(102, monsterSkeleton, 12, 9),
		newMonster(103, monsterGhost, 14, 13),
		newMonster(104, monsterSkeleton, 14, 6),
		newMonster(105, monsterGhost, 19, 7),
		newMonster(106, monsterNecromancer, 21, 10),
	}
}

func (m *monster) hitboxAt(p vector) aabb {
	sz := 28.0
	if m.kind == monsterNecromancer {
		sz = 38.0
	}
	return aabb{
		x: p.x - sz/2.0,
		y: p.y - sz/2.0,
		w: sz,
		h: sz,
	}
}

func (m *monster) takeDamage(dmg int, fromPos vector) bool {
	if m.dead {
		return false
	}
	m.hp -= dmg
	m.hurtTimer = 12
	dx := m.pos.x - fromPos.x
	dy := m.pos.y - fromPos.y
	dist := math.Hypot(dx, dy)
	if dist > 0.01 {
		push := 5.5
		if m.kind == monsterNecromancer {
			push = 2.5
		}
		m.knockVel = vector{x: (dx / dist) * push, y: (dy / dist) * push}
	}
	if m.hp <= 0 {
		m.hp = 0
		m.dead = true
		playSFX(sfxMonsterDie)
		return true
	}
	playSFX(sfxMonsterHit)
	return false
}

func (m *monster) update(player *hero, world *tileMap, bolts *[]magicBolt) {
	if m.dead {
		return
	}
	m.animTick++
	if m.hurtTimer > 0 {
		m.hurtTimer--
	}

	// Knockback decay
	if math.Hypot(m.knockVel.x, m.knockVel.y) >= 0.15 {
		m.tryStep(m.knockVel.x, m.knockVel.y, world)
		m.knockVel.x *= 0.75
		m.knockVel.y *= 0.75
	}

	dist := m.pos.distanceTo(player.pos)
	var moveDir vector

	if player.hp > 0 && dist <= m.aggroRange {
		dx := player.pos.x - m.pos.x
		dy := player.pos.y - m.pos.y
		if dist > 0.01 {
			// Boss keeps moderate casting distance when close
			if m.ranged && dist < 110 {
				moveDir = vector{x: -dx / dist, y: -dy / dist}
			} else if !m.ranged || dist > 155 {
				moveDir = vector{x: dx / dist, y: dy / dist}
			}
		}

		if m.ranged {
			m.shootTimer--
			if m.shootTimer <= 0 && dist > 1 {
				m.shootTimer = 75
				ux, uy := dx/dist, dy/dist
				// Boss fires a 3-orb dark magic fan
				angles := []float64{-0.26, 0, 0.26}
				baseAng := math.Atan2(uy, ux)
				for _, off := range angles {
					ang := baseAng + off
					*bolts = append(*bolts, magicBolt{
						pos:        m.pos,
						vel:        vector{x: math.Cos(ang) * 4.2, y: math.Sin(ang) * 4.2},
						damage:     16,
						fromPlayer: false,
						ttl:        110,
					})
				}
				playSFX(sfxBossCast)
			}
		}
	} else {
		// Idle patrol around home tile
		m.wanderTimer--
		if m.wanderTimer <= 0 {
			m.wanderTimer = 45 + rand.Intn(60)
			if m.pos.distanceTo(m.homePos) > 95 {
				dx := m.homePos.x - m.pos.x
				dy := m.homePos.y - m.pos.y
				d := math.Hypot(dx, dy)
				m.wanderDir = vector{x: dx / d, y: dy / d}
			} else if rand.Float64() < 0.45 {
				m.wanderDir = vector{}
			} else {
				ang := rand.Float64() * 2 * math.Pi
				m.wanderDir = vector{x: math.Cos(ang) * 0.55, y: math.Sin(ang) * 0.55}
			}
		}
		moveDir = m.wanderDir
	}

	if moveDir.x != 0 || moveDir.y != 0 {
		if math.Abs(moveDir.x) >= math.Abs(moveDir.y) {
			if moveDir.x < 0 {
				m.facing = dirLeft
			} else {
				m.facing = dirRight
			}
		} else {
			if moveDir.y < 0 {
				m.facing = dirUp
			} else {
				m.facing = dirDown
			}
		}
		m.tryStep(moveDir.x*m.speed, moveDir.y*m.speed, world)
	}
}

func (m *monster) tryStep(vx, vy float64, world *tileMap) {
	if m.phasesWalls {
		nx := math.Max(tilePixels, math.Min(float64((world.width-1)*tilePixels), m.pos.x+vx))
		ny := math.Max(tilePixels, math.Min(float64((world.height-1)*tilePixels), m.pos.y+vy))
		m.pos = vector{x: nx, y: ny}
		return
	}
	nx := vector{x: m.pos.x + vx, y: m.pos.y}
	if !world.collidesRect(m.hitboxAt(nx)) {
		m.pos.x = nx.x
	}
	ny := vector{x: m.pos.x, y: m.pos.y + vy}
	if !world.collidesRect(m.hitboxAt(ny)) {
		m.pos.y = ny.y
	}
}

func (m *monster) draw(screen *ebiten.Image, camX, camY float64) {
	halfPx := (srcTileSize * m.scale) / 2.0
	sx := m.pos.x - halfPx - camX
	sy := m.pos.y - halfPx - camY

	if m.dead {
		drawCell(screen, sheets.dead, 1, 0, m.pos.x-tilePixels/2.0-camX, m.pos.y-tilePixels/2.0-camY, tileScale)
		return
	}

	cycle := [4]int{0, 1, 2, 1}
	col := m.spriteCol + cycle[(m.animTick/9)%4]
	row := m.spriteRow + int(m.facing)

	if m.hurtTimer > 0 {
		drawCellTinted(screen, sheets.chars, col, row, sx, sy, m.scale, 2.2, 0.5, 0.5, 1.0)
	} else if m.kind == monsterNecromancer {
		drawCellTinted(screen, sheets.chars, col, row, sx, sy, m.scale, 0.85, 0.45, 1.35, 1.0)
	} else if m.kind == monsterGhost {
		drawCellTinted(screen, sheets.chars, col, row, sx, sy, m.scale, 0.85, 0.95, 1.2, 0.82)
	} else {
		drawCell(screen, sheets.chars, col, row, sx, sy, m.scale)
	}

	// Floating mini HP bar above injured monsters (or always for Boss)
	if m.hp < m.maxHP || m.kind == monsterNecromancer {
		barW := float32(36)
		if m.kind == monsterNecromancer {
			barW = 64
		}
		bx := float32(m.pos.x-camX) - barW/2
		by := float32(sy) - 8
		ebitvector.DrawFilledRect(screen, bx-1, by-1, barW+2, 6, color.NRGBA{R: 15, G: 10, B: 20, A: 220}, false)
		fill := barW * float32(m.hp) / float32(m.maxHP)
		barCol := color.NRGBA{R: 230, G: 65, B: 75, A: 255}
		if m.kind == monsterNecromancer {
			barCol = color.NRGBA{R: 195, G: 75, B: 255, A: 255}
		}
		ebitvector.DrawFilledRect(screen, bx, by, fill, 4, barCol, false)
	}
}
