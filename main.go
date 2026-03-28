package main

import "fmt"

func main() {
	// 1 zadaniye

	var schooling = 9
	fmt.Println("Schooling:", schooling)
	schooling = schooling + 1
	fmt.Println("Update Schooling", schooling)

	// 2 zadaniye

	var name string
	name = "Altay"
	fmt.Println("Name:", name)

	// 3 zadaniye

	var steps = 0
	fmt.Println(steps)
	steps = 2000
	fmt.Println(steps)
	fmt.Println("Хорошая работа! Вы уже на пути к своей ежедневной цели")

	// 4 zadaniye

	var largeNumber = 6000000
	fmt.Println(largeNumber)

	// 5 zadaniye

	const breakTime = 15
	fmt.Println(breakTime)
	//breakTime = 20
	//fmt.Println(breakTime)
	// потому что константа не меняктся чтобы поменять нужно убрать константу.

}
