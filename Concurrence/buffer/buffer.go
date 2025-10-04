package main

import "fmt"

func main() {
	ch := make(chan string, 2)
	ch <- "Hello channel 1"
	ch <- "Hello channel 2"

	message := <-ch
	message2 := <-ch
	fmt.Println(message)
	fmt.Println(message2)

}
