package minitask1

import "math"

func CalcCircle(rad float32) (area, circumference float32) {
	area = float32(math.Pi * math.Pow(float64(rad), 2))
	circumference = float32(2.0 * math.Pi * rad)
	return area, circumference
}