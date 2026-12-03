package day3

type Vec2 struct {
	X, Y int
}

func (v Vec2) Rotate90() Vec2 {
	return Vec2{
		X: -v.Y,
		Y: v.X,
	}
}

func AddVec2(v1, v2 Vec2) Vec2 {
	return Vec2{X: v1.X + v2.X, Y: v1.Y + v2.Y}
}
