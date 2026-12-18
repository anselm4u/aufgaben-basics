package rectangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein Quadrat mit dieser Seitenlänge auf der Konsole.
// Das Quadrat soll komplett mit `#`-Zeichen gefüllt sein.
func DrawSolidSquare(length int) {
	for row := 1; row <= length; row++ {
		for column := 1; column <= length; column++ {
			fmt.Print("#")
		}
		fmt.Println()
	}
}
