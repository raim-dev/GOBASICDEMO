package main

import (
	"fmt"
	"time"
)

func main() {

	ch1, ch2 := make(chan string), make(chan string)

	go func() {
		for {
			time.Sleep(time.Millisecond * 500)
			ch1 <- "channel 1"
		}
	}()

	go func() {
		for {
			time.Sleep(time.Second * 2)
			ch2 <- "channel 2"
		}
	}()

	for {
		select {
		case message1 := <-ch1:
			fmt.Println(message1)
		case message2 := <-ch2:
			fmt.Println(message2)
		}

	}
}
