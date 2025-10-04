package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var waigroup sync.WaitGroup
	waigroup.Add(2)

	go func() {
		writing("Hello World...")
		waigroup.Done() //-1
	}()
	go func() {
		writing("writing in go")
		waigroup.Done() //-1
	}()

	waigroup.Wait() //0

}

func writing(text string) {

	for i := 0; i < 5; i++ {
		fmt.Println(text)
		time.Sleep(time.Second)
	}
}
