package main

import (
	"fmt"
	"time"
)

func main() {
	ping := make(chan string)
	pong := make(chan string)

	go func() {
		for {
			msg := <-ping
			fmt.Println("Received:", msg)
			time.Sleep(1 * time.Second) // Simulate processing time
			pong <- "Pong!"
		}
	}()

	go func() {
		for {
			msg := <-pong
			fmt.Println("Received:", msg)
			time.Sleep(1 * time.Second) // Simulate processing time
			ping <- "Ping!"
		}
	}()

	// Start the ping-pong game
	ping <- "Ping!"

	// Keep the main function running
	select {}
}
