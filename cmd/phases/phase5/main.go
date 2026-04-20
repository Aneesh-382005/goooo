package main

import "fmt"
import "strings"

func main() {
	var myString = "résumé"
	var indexed = myString[0]
	fmt.Printf("%v, %T\n", indexed, indexed)

	for i, v := range myString {
		fmt.Println(i, v)
	}

	var myString2 = []rune("résumé")
	var runeIndexed = myString2[1]
	fmt.Printf("%v, %T\n", runeIndexed, runeIndexed)

	for i, v := range myString2 {
		fmt.Println(i, v)
	}

	var myRune = 'a'
	fmt.Printf("My Rune: %v, %T\n", myRune, myRune)

	//Strings are UTF-8 Encoded in Go

	//By default, strings in GO are immutable

	//String concatenation
	var strScice = []string{"A", "N", "D", "R", "O", "I", "D"}
	var catStr string = ""
	for i := range strScice {
		catStr += strScice[i]
	}
	fmt.Printf("\n%v", catStr)

	//This is not the most efficient way to concatenate strings in Go. It is better to use the strings.Builder type for concatenation.

	var builder strings.Builder
	for i := range strScice {
		builder.WriteString(strScice[i])
	}
	catStr = builder.String()
	fmt.Printf("\n%v", catStr)

}