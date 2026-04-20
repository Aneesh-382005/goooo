package main

import "fmt"

func main() {
	var p *int32 = new(int32)
	var i int32

	fmt.Printf("The value p points to is %v\n", *p)
	fmt.Printf("The address of i is %v\n", &i)
	fmt.Printf("The address of p is %v\n", p)
	
	p = &i
	*p = 1

	fmt.Printf("The value p points to is %v\n", *p)
	fmt.Printf("The value of i is %v\n", i)

}
