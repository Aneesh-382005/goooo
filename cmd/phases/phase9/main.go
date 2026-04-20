package main

import (
	"fmt"
	"math/rand"
	"time"
)

var MAX_YOGURT_PRICE float32 = 5

func main() {
	var yogurtChannel = make(chan string)
	var tofuChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "kroger.com"}

	for i := range websites {
		go checkYogurtPrices(websites[i], yogurtChannel)
		go checkTofuPrices(websites[i], tofuChannel)
	}
	sendMessage(yogurtChannel, tofuChannel)
}


func checkYogurtPrices(website string, yogurtChannel chan string) {
	// Simulate checking yogurt prices
	for {
		time.Sleep(time.Second * 1)
		var YogurtPrice = rand.Float32() * 20
		if YogurtPrice < MAX_YOGURT_PRICE {
			yogurtChannel <- website
			break
		}
	}
}

func checkTofuPrices(website string, tofuChannel chan string) {
	// Simulate checking tofu prices
	for {
		time.Sleep(time.Second * 1)
		var TofuPrice = rand.Float32() * 20
		if TofuPrice < MAX_YOGURT_PRICE {
			tofuChannel <- website
			break
		}
	}
}

func sendMessage(yogurtChannel chan string, tofuChannel chan string) {
	select {
	case website := <-yogurtChannel:
		fmt.Printf("\nText message sent: Yogurt is on sale at %v\n", website)
	case website := <-tofuChannel:
		fmt.Printf("\nEmail sent: Tofu is on sale at %v\n", website)
	}

}