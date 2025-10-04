package main

import (
	"fmt"
	"time"
)

func writing(text string) {

	for {
		fmt.Println(text)
		time.Sleep(time.Second)
	}
}

func main() {
	go writing("Hello World...") //routine
	writing("writing in go")

}
