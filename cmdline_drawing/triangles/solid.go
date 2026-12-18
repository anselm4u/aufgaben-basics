package triangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Das Dreieck soll komplett mit `#`-Zeichen gefüllt sein.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
func DrawSolidTriangle(length int) {
	for row := 1; row <= length; row++ {
		for column := 1; column <= row; column++ {
			//noch zu zeichnen ?,
			if column <= row { //column == 1 || row == length
				fmt.Print("#")
			} else {
				fmt.Print(" ")
			}

		}
		fmt.Println()
	}
}
