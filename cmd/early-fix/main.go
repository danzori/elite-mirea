package main

import "fmt"

func main() {
	done := make(chan struct{})

	go func() {
		fmt.Println("worker: finished")

		close(done)
	}()

	<-done
	fmt.Println("main: exits after the worker finishes")
}
