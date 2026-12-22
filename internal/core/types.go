package core

import "math"

const (
	ScreenWidth          = 800
	ScreenHeight         = 600
	TargetTicksPerSecond = 60

	SrcTileSize     = 16
	TileScale       = 3
	TilePixels      = SrcTileSize * TileScale // 48x48 screen pixels per tile
	HeroCellSize    = 96
	HeroSpriteScale = 2.0 / 3.0 // 64x64 screen pixels per hero cell
	CoinCellSize    = 132
	CoinFrames      = 10
	CoinSpriteScale = 24.0 / float64(CoinCellSize)
	ChestCellW      = 48
	ChestCellH      = 32
	ChestCols       = 5
	ChestOpenFrames = 10
	ChestFrameTicks = 5
	ChestStyleRows  = 8
)

type Vector struct {
	X float64
	Y float64
}

func (v Vector) DistanceTo(other Vector) float64 {
	return math.Hypot(v.X-other.X, v.Y-other.Y)
}

type Direction int

const (
	DirDown  Direction = 0
	DirLeft  Direction = 1
	DirRight Direction = 2
	DirUp    Direction = 3
)

func (d Direction) UnitVector() Vector {
	switch d {
	case DirLeft:
		return Vector{X: -1, Y: 0}
	case DirRight:
		return Vector{X: 1, Y: 0}
	case DirUp:
		return Vector{X: 0, Y: -1}
	default:
		return Vector{X: 0, Y: 1}
	}
}

type AABB struct {
	X, Y, W, H float64
}

func (a AABB) Overlaps(b AABB) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

type MapZone int

const (
	ZoneOverworld MapZone = 0
	ZoneDungeon   MapZone = 1
	ZoneCave      MapZone = 2
)

type Collider interface {
	CollidesRect(box AABB) bool
	WidthTiles() int
	HeightTiles() int
}

type MagicBolt struct {
	Pos        Vector
	Vel        Vector
	Damage     int
	FromPlayer bool
	TTL        int
}

type LootType int

const (
	LootGold LootType = iota
	LootHeart
	LootPotion
)

type LootDrop struct {
	Pos    Vector
	Kind   LootType
	Amount int
	Bob    float64
}

type FloatingText struct {
	Pos   Vector
	Text  string
	R, G  uint8
	B     uint8
	Timer int
}
