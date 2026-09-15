package main

import "fmt"

type Rectangle struct {
	a int
	b int
}

func (r Rectangle) multi() {
	fmt.Println("Площадь прямоугольника: ", r.a*r.b)
}

func average(a int, b int) float64 {
	d := (float64(a) + float64(b)) / 2
	fmt.Println("Среднее арифметическое:", d)
	return d
}

func main() {
	rectangle := Rectangle{a: 5, b: 10}
	rectangle.multi()

	var a, b int
	fmt.Println("введите два числа для среднего арфим: ")
	fmt.Scan(&a, &b)
	average(a, b)

	var number int
	fmt.Println("Введите число:")
	fmt.Scan(&number)

	if number%2 != 0 {
		fmt.Println("Число ", number, "нечётное")

	} else {
		fmt.Println("Число ", number, "чётное")
	}

	var number1 int
	fmt.Println("Введите второе число:")
	fmt.Scan(&number1)
	if number1 > 0 {
		fmt.Println("Число ", number1, "Positive")
	} else if number1 < 0 {
		fmt.Println("Число ", number1, "Negative")
	} else {
		fmt.Println("Число ", number1, "Zero")
	}

	fmt.Println("Вывод чисел от 1 до 10:")
	for i := 1; i <= 10; i++ {
		fmt.Println("Число i:", i)
	}

	var stroka string
	fmt.Println("\nВведите строку: ")
	fmt.Scan(&stroka)
	fmt.Println("Длина этой строки: ", len(stroka))
}
