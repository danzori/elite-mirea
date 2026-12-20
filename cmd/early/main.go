package main

import "fmt"

func main() {
	release := make(chan struct{})

	go func() {
		<-release

		fmt.Println("worker: this line cannot run")
	}()

	fmt.Println("main: exits without a worker result")
}
