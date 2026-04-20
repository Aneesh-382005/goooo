package main

import "fmt"
import "unicode/utf8"

func main() {
	var intNum int16 = 32766
	intNum = intNum + 1
	fmt.Println(intNum)

	var floatNum float32 = 12345678.91011121314
	fmt.Println(floatNum)

	var result float32 = floatNum + float32(intNum)
	fmt.Println(result)

	var myString string = "Hello World! Yay"
	fmt.Println(myString)

	fmt.Println(len("é"))

	fmt.Println(utf8.RuneCountInString("é"))

	var myRune rune = 'a'
	fmt.Println(myRune)

	var myBoolean bool  = false
	fmt.Println(myBoolean)

	var intDefault int
	var floatDefault float32
	var stringDefault string
	var runeDefault rune
	var boolDefault bool
	fmt.Println(intDefault)
	fmt.Println(floatDefault)
	fmt.Println(stringDefault)
	fmt.Println(runeDefault)
	fmt.Println(boolDefault)

	myVar1:= 10

	myVar2, myVar3 := 20, "Hello"
	fmt.Println(myVar1)
	fmt.Println(myVar2)
	fmt.Println(myVar3)

}