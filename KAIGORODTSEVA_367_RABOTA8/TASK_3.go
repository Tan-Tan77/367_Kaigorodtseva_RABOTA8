package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimetr() float64
}

type Rectangle struct {
	A float64
	B float64
}
type Circle struct {
	Diametr float64
}
type Triangle struct {
	A float64
	B float64
	C float64
}

func (r Rectangle) Area() float64 {

	var sqr float64
	sqr = r.A * r.B
	return sqr
}

func (r Circle) Area() float64 {

	var sqr float64
	sqr = math.Pi * r.Diametr
	return sqr
}

func (t Triangle) Perimetr() float64 {

	var p float64
	p = (t.A + t.B + t.C) / 2
	return p
}

func (t Triangle) Area() float64 {

	var sqr float64
	var p = t.Perimetr()
	sqr = math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
	return sqr
}

func main() {

	var r Rectangle
	r.A = 15
	r.B = 12.4

	var c Circle
	c.Diametr = 15.4

	var t Triangle
	t.A = 13.3
	t.B = 11.8
	t.C = 10

	fmt.Println("Площадь прямоугольника: ", r.Area())
	fmt.Println("Площадь треугольника: ", t.Area())
	fmt.Println("Площадь круга: ", c.Area())

}
