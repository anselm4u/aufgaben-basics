package rectangles

import "fmt"

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Das Rechteck soll komplett mit `#`-Zeichen gefüllt sein.
func DrawSolidRectangle(height, width int) {
	for column := 1; column <= height; column++ {
		for row := 1; row <= width; row++ {
			fmt.Print("#")
		}
		fmt.Println()
	}
}
