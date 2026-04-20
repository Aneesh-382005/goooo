package main

import "fmt"

type gasEngine struct{
	milesPerGallon uint8
	gallons uint8
	ownerInfo owner
	int
}

type electricEngine struct{
	mpkwh uint8
	kwh uint8
}

type owner struct {
	name string
	age uint8
}

func (e gasEngine) milesLeft() uint8 {
	return e.gallons * e.milesPerGallon
}

type engine interface {
	milesLeft() uint8
}

func canMakeIt(e engine, milesToGo uint8) bool {
	if e.milesLeft() >= milesToGo {
		return true
	}
	return false
}

func main() {
	var myEngine = gasEngine{25, 15, owner{"John Doe", 30}, 100}
	fmt.Println(myEngine.milesPerGallon, myEngine.gallons)
	fmt.Println(myEngine.ownerInfo.name, myEngine.ownerInfo.age)
	fmt.Println(myEngine.int)

	fmt.Printf("The miles left in the gas tank is %v\n", myEngine.milesLeft())
}