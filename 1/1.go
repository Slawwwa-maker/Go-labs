package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Println("Текущее время и дата: ", time.Now())
	Intt := 32
	Floatt := 21.5
	Booll := true
	Stringg := "Hello"

	x := 5
	y := 2
	q := 4
	z := 15.21
	w := 11.11

	fmt.Println("ЗАДАНИЕ 1")
	fmt.Println("переменная инт: ", Intt)
	fmt.Println("переменная флоат: ", Floatt)
	fmt.Println("переменная bool: ", Booll)
	fmt.Println("переменная стринг: ", Stringg)

	fmt.Println("ЗАДАНИЕ 2")

	sum(x, y)
	difference(x, y)
	multiplication(x, y)
	div(x, y)

	sumflaot(z, w)
	differencefloat(z, w)

	fmt.Println("ЗАДАНИЕ 3")
	average(x, y, q)

}
func sum(a int, b int) {
	fmt.Println("результат суммы:", a+b)
}
func difference(a int, b int) {
	fmt.Println("результат разности:", a-b)
}

func multiplication(a int, b int) {
	fmt.Println("результат произведения:", a*b)
}

func div(a int, b int) {
	fmt.Println("резуьтат деления: ", a/b)
}
func sumflaot(a float64, b float64) {
	fmt.Printf("Результат сложения с плавающей точкой: %.3f\n", a+b)
}

func differencefloat(a float64, b float64) {
	fmt.Printf("Результат разности с плавающей точкой: %.3f\n", a-b)
}

func average(a int, b int, c int) {
	var d float64 = (float64(a) + float64(b) + float64(c)) / 3
	fmt.Println("Среднее трёх чисел:", d)
}
