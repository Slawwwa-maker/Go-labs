package main

import (
	"fmt"
	"math"
)

type Person struct {
	name string
	age  int
}

func (nam Person) watch() {
	fmt.Println("Имя: ", nam.name)
	fmt.Println("Возраст: ", nam.age)

}
func (r *Person) birthday() {
	r.age++
}

type Circle struct {
	radius float64
}
type Rectangle struct {
	a float64
	b float64
}
type Shape interface {
	Area() float64
}

func (r Circle) Area() float64 {
	return math.Pi * math.Pow(r.radius, 2)
}
func (r Rectangle) Area() float64 {
	return r.a * r.b
}

func printArea(a []Shape) {
	for i, s := range a {
		fmt.Println("фигура: ", i+1, "\n", "Параметры фигуры: ", s, "\n", "Площадь:", s.Area())
	}
}

type Stringer interface {
	String() string
}

type Book struct {
	title  string
	author string
	year   string
}

func (b Book) String() string {
	return fmt.Sprint(b.title, " Автор: ", b.author, " Год издания: ", b.year)
}

func main() {
	p := Person{
		name: "Ванек",
		age:  21,
	}
	p.watch()
	p.birthday()
	fmt.Println("после дня рождения: ")
	p.watch()

	c := Circle{
		radius: 14,
	}
	fmt.Println("Радиус круга: ", c.radius)
	fmt.Println("Площадь равна: ", c.Area())

	shapes := []Shape{
		Rectangle{a: 3, b: 4},
		Rectangle{a: 5, b: 6},
		Circle{radius: 34},
	}
	printArea(shapes)

	var s Stringer = Book{
		title:  "Война и мир",
		author: "Лев Толстой",
		year:   "1868",
	}

	fmt.Println(s.String())
}
