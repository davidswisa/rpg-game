package main

import "math"

type vector struct {
	x float64
	y float64
}

func (v vector) distanceTo(other vector) float64 {
	return math.Hypot(v.x-other.x, v.y-other.y)
}

type direction int

const (
	dirDown  direction = 0
	dirLeft  direction = 1
	dirRight direction = 2
	dirUp    direction = 3
)

func (d direction) unitVector() vector {
	switch d {
	case dirLeft:
		return vector{x: -1, y: 0}
	case dirRight:
		return vector{x: 1, y: 0}
	case dirUp:
		return vector{x: 0, y: -1}
	default:
		return vector{x: 0, y: 1}
	}
}

type aabb struct {
	x, y, w, h float64
}

func (a aabb) overlaps(b aabb) bool {
	return a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y
}
