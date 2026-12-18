package triangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawTriangle(length int, inner, outer string) {
	for row := 1; row <= length; row++ {
		for column := 1; column <= row; column++ {
			//noch zu zeichnen ?,
			if column == row || column == 1 || row == length { //
				fmt.Print(outer)
			} else {
				fmt.Print(inner)
			}

		}
		fmt.Println()
	}
}
