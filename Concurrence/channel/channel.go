package main

import (
	"fmt"
	"time"
)

func main() {
	channel := make(chan string)
	go write("Hello go", channel)

	for message := range channel {
		// message, isOpen := <-channel
		// if !isOpen {
		// 	break
		// }
		fmt.Println(message)
	}

	fmt.Println("End of program...")
}

func write(text string, channal chan string) {
	for i := 0; i < 5; i++ {
		channal <- text
		time.Sleep(time.Second)
	}

	close(channal)
}
