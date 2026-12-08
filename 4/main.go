package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var read = bufio.NewReader(os.Stdin)

func readstring(s string) string {
	fmt.Println(s)
	line, _ := read.ReadString('\n')
	return strings.TrimSpace(line)
}

func print(a map[string]int) {
	if len(a) == 0 {
		fmt.Println("Ничего нет")
		return
	}
	names := make([]string, 0, len(a))
	for name := range a {
		names = append(names, name)
	}

	for _, name := range names {
		fmt.Println(name, a[name])
	}
}

func average(a map[string]int) float64 {
	if len(a) == 0 {
		fmt.Println("Ничего нет")
		return 0
	}
	sum := 0

	for _, age := range a {
		sum += age
	}

	return float64(sum) / float64(len(a))
}

func deletename(a map[string]int, name string) bool {
	if _, ok := a[name]; !ok {
		return false
	}
	delete(a, name)
	return true
}

func Verhregister() {
	s := readstring("Введите строку: ")
	fmt.Println("Верхний регистр: ", strings.ToUpper(s))
}

func sumchisl() {
	fields := strings.Fields(readstring("Введите числа:"))
	sum := 0.0

	for _, f := range fields {
		n, err := strconv.ParseFloat(strings.ReplaceAll(f, ",", "."), 64)
		if err != nil {
			fmt.Println(f, " - не число")
			continue
		}
		sum += n
	}
	fmt.Println("Сумма:", sum)

}

func massivreverse() {
	fields := strings.Fields(readstring("Введите целые числа через пробел: "))
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			fmt.Println("  '%s' — не целое число, пропускаю\n", f)
			continue
		}
		nums = append(nums, n)
	}
	fmt.Print("В обратном порядке:")
	for i := len(nums) - 1; i >= 0; i-- {
		fmt.Print(" ", nums[i])
	}
	fmt.Println()
}

func main() {
	a := map[string]int{
		"Слава": 20,
		"Сёмен": 20,
		"Ваня":  41,
	}

	fmt.Println("Мапа всех людей")
	print(a)

	name := readstring("\nВведите имя нового челика:")
	age, err := strconv.Atoi(readstring("Введите возраст"))
	if name == "" || err != nil {
		fmt.Println("неправильный ввод")
	} else {
		a[name] = age
	}

	fmt.Println("Все имена: ")
	print(a)

	fmt.Println("Средний возраст: ", average(a))

	del := readstring("Введите имя чтобы удалить: ")
	if deletename(a, del) {
		fmt.Println("имя удалено")
	} else {
		fmt.Println("такого имени нет")
	}

	print(a)

	Verhregister()

	sumchisl()

	massivreverse()
}
