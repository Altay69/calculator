package main

import (
	"fmt"
)

func main() {
	// 1 Zadaniye
	//5 == 5 true
	fmt.Println(5 == 5)
	//10 != 3 fasle
	fmt.Println(10 != 3)
	//7 > 12 false
	fmt.Println(7 > 12)
	//15 < 20 true
	fmt.Println(15 < 20)
	//8 >= 8 true
	fmt.Println(8 >= 8)
	//6 <= 4 false
	fmt.Println(6 <= 4)
	//(10 > 5) && (3 < 1) false
	fmt.Println((10 > 5) && (3 < 1))
	//(10 > 5) || (3 < 1) true
	fmt.Println((10 > 5) || (3 < 1))
	//!(5 == 5) false
	fmt.Println(!(5 == 5))
	//!(7 < 3) false
	fmt.Println(!(7 < 3))
	//true && false   false
	fmt.Println(true && false)
	//false || false  false
	fmt.Println(false || false)
	//true || false  true
	fmt.Println(true || false)
	//(4 + 6 == 10) && (9 > 2) true
	fmt.Println((4+6 == 10) && (9 > 2))
	//(12 / 3 == 4) || (8 < 5) true
	fmt.Println((12/3 == 4) || (8 < 5))

	// 2 Zadaniye

	age := 24
	hasTicket := true
	canEnter := age >= 18 && hasTicket
	fmt.Println(canEnter)

	// 3 Zadaniye

	isLoggedIn := false
	isAdmin := true
	hasAccess := (isLoggedIn && isAdmin) || (isLoggedIn && !isAdmin)

	fmt.Println(hasAccess)
}
