package main

import "fmt"

func main() {
	var intArr [3]int32
	var intArr2 [3] int32 = [3]int32{1, 2, 3} 
	intArr3 := [...]int32{1, 2, 3}

	intArr[2] = 100
	fmt.Println(intArr[0])
	fmt.Println(intArr[1:3])

	fmt.Println(&intArr[0])
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])

	fmt.Println(intArr2)
	fmt.Println(intArr3)

	var intSlice []int32 = []int32{4, 5, 6}
	fmt.Println(intSlice)
	fmt.Printf("The length is %v and the capacity is %v\n", len(intSlice), cap(intSlice))
	intSlice = append(intSlice, 7)
	fmt.Printf("The length is %v and the capacity is %v\n", len(intSlice), cap(intSlice))


	intSlice2 := []int32{8, 9, 10}
	intSlice = append(intSlice, intSlice2...)
	fmt.Println(intSlice)
	
	var intSlice3 []int32 = make([]int32, 5, 10)
	fmt.Printf("The length is %v and the capacity is %v\n", len(intSlice3), cap(intSlice3))

	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

	var myMap2 = map[string]uint8{
		"one": 1,
		"two": 2,
		"three": 3,
	}
	fmt.Println(myMap2["Four"])

	var number, exists = myMap2["one"]
	fmt.Println(number, exists)

	if exists {
		fmt.Printf("The value of the key 'one' is %v\n", number)
	} else {
		fmt.Println("The key 'one' does not exist in the map")
	}

	myMap2["four"] = 4
	fmt.Println(myMap2["four"])

	delete(myMap2, "four")
	fmt.Println(myMap2["four"])

	for name := range myMap2 {
		fmt.Printf("Number: %v\n", name)
	}

	for key, value := range myMap2 {
		fmt.Printf("Key: %v, Value: %v\n", key, value)
	}
}