package rectangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein Quadrat mit dieser Seitenlänge auf der Konsole.
// Das Quadrat soll komplett mit `#`-Zeichen gefüllt sein.
func DrawSolidSquare(length int) {
	for row := 0; row <= length; row++ {

		for width := 0; width <= length; width++ {
			fmt.Print("#")
		}
		fmt.Println()
	}
}
