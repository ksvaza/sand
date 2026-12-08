package main

import (
	"fmt"
	"sand/particles"
	"time"
)

func main() {
	fmt.Printf("Sveika, pasaule!\n")

	world := particles.World{}

	world.Init()

	for {
		world.Update()

		time.Sleep(time.Millisecond * 200)
	}
}
