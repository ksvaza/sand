package particles

import (
	"fmt"
	"log"

	tsize "github.com/kopoli/go-terminal-size"
)

// defines
// --------------------------------

const Grid_Width = 24
const Grid_Height = 24

var Console_Width int = 0
var Console_Height int = 0

// structures
// --------------------------------

type Particle struct {
	exists bool
}

type Grid struct {
	Particles [Grid_Width][Grid_Height]Particle
}

type World struct {
	grid   Grid
	buffer []byte
}

// variables
// --------------------------------

// funkcijas
// --------------------------------
func (w *World) bufferUpdate() {
	for x, n := range w.grid.Particles {
		for y, p := range n {
			i := y*(Grid_Width*2+1) + x*2

			if p.exists {
				w.buffer[i] = '#'
				w.buffer[i+1] = '#'
			} else {
				w.buffer[i] = '.'
				w.buffer[i+1] = '.'
			}

			if x == Grid_Width-1 {
				w.buffer[i+2] = '\n'
			}
		}
	}
}

func (w *World) bufferDraw() {
	fmt.Println(string(w.buffer))
}

func (w *World) Init() {
	fmt.Printf("Sveikas, smiltis!\n")

	s, err := tsize.GetSize()
	if err != nil {
		log.Fatal(err)
	}

	Console_Height = s.Height
	Console_Width = s.Width

	w.buffer = make([]byte, Grid_Height*(Grid_Width*2+1)+1)
}

func (w *World) Update() {
	w.bufferUpdate()

	fmt.Println("Sveikas, smiltis!")
	for range Console_Height - Grid_Height - 3 {
		fmt.Println()
	}

	w.bufferDraw()
}
