package main

import (
	"fmt"
	"math"
)

func main() {
	// Задание 1

	bannerWidth := 12
	bannerHeight := 8
	bannerArea := bannerWidth * bannerHeight
	fmt.Println(bannerArea)
	halfBannerArea := bannerArea / 2
	fmt.Println(halfBannerArea)
	bannerBorderLength := (bannerWidth + bannerHeight) * 2
	fmt.Println(bannerBorderLength)

	// Задание 2

	boxCount := 29
	courier := 5
	leftoverBoxes := (boxCount % courier)
	fmt.Println(leftoverBoxes)

	// Задание 3

	tempMorning := 15.0
	tempAfternoon := 28.4
	tempEvening := 22.1
	totalTemp := tempMorning + tempAfternoon + tempEvening
	fmt.Println(totalTemp)
	averageTemp := totalTemp / 3
	fmt.Println(averageTemp)

	// Задание 4

	var knownWords = 47
	var wordsGoal = 120
	var progressPercent = (wordsGoal % knownWords)
	fmt.Println(progressPercent)

	// Задание 5

	var coins = 0
	fmt.Println(coins)
	coins += 500
	fmt.Println(coins)
	coins += 1200
	fmt.Println(coins)
	coins /= 2
	fmt.Println(coins)
	coins *= 2
	fmt.Println(coins)
	coins -= 300
	fmt.Println(coins)

	// Задание 6
	var participants = 42
	var groupCount = 8
	var participantsPerGroup = (participants / groupCount)
	fmt.Println(participantsPerGroup)

	// Задание 7
	fmt.Println(20 - 4*3)
	fmt.Println((20 - 4) * 3)

	// Задание 8

	var squareValue = 81
	result := math.Sqrt(float64(squareValue))
	fmt.Println(result)
	multiplier := 5
	exponent := 2
	result1 := math.Pow(float64(multiplier), float64(exponent))
	fmt.Println(result1)

}
