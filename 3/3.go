package main

import (
	"GOY/3/mathutilis"
	"GOY/3/stringutils"
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Введите число для факториала")
	var a int
	fmt.Scanln(&a)
	factorial := mathutilis.Sum(uint(a))

	fmt.Println("Факториал числа равен: ", factorial)

	fmt.Println("Введите строку: ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	stroka := scanner.Text()

	reverseStroka := stringutils.Reverse(stroka)

	fmt.Println("Ревёрснутая строка: ", reverseStroka)

	fiveMassiv := [5]int{}

	fmt.Println("Введите числа для массива: ")
	for i := 0; i < 5; i++ {
		fmt.Scan(&fiveMassiv[i])
	}
	fmt.Println("Массив после ввода: ", fiveMassiv)

	fmt.Println("Какое число добавить в срез: ")
	var apend int
	fmt.Scan(&apend)
	fiveMassiv1 := fiveMassiv[:5]
	fiveMassiv1 = append(fiveMassiv1, apend)
	fmt.Println("Массив после добавления: ", fiveMassiv1)
	fmt.Println("Какое число по индексу удалить:")
	var n int
	fmt.Scan(&n)
	fiveMassiv1 = append(fiveMassiv1[:n], fiveMassiv1[n+1:]...)
	fmt.Println("Массив после удаления:", fiveMassiv1)

	strings := []string{
		"Привет",
		"При-41",
		"Малиновский",
	}
	longest := strings[0]

	for _, str := range strings {
		if len(str) > len(longest) {
			longest = str
		}
	}
	fmt.Println("Самая длина строка:", longest)

}
