package main

import (
	"fmt"
)

func main() {

	const BaseRate = 5.50
	const TaxRate = 0.12
	const DistanceRate = 2.0
	const FragileFee = 0.2

	var name string
	var weight float64
	var distance float64
	var fragileCount int

	fmt.Print("Введите ваше имя: ")
	fmt.Scan(&name)

	fmt.Print("Напишите вес груза: ")
	fmt.Scan(&weight)

	fmt.Print("Сколько км до точки ?: ")
	fmt.Scan(&distance)

	fmt.Print("Количество хрупкости вещей?: ")
	fmt.Scan(&fragileCount)

	baseCost := (weight*BaseRate)*(1+FragileFee*float64(fragileCount)) + (distance * DistanceRate)

	result := baseCost * (1 + TaxRate)

	fmt.Println("\n     Отчет о доставке ")
	fmt.Printf("Отправитель: %s\n", name)
	fmt.Printf("Итоговая сумма: %.2f\n", result)

}
