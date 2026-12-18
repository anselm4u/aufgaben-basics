package count

// Erwartet eine Liste von Strings sowie einen String, der gezählt werden soll.
// Liefer die Anzahl der Vorkommen des gesuchten Strings in der Liste.
func Count(strings []string, search string) int {
	var count int
	count = 0
	for i := range len(strings) {
		if strings[i] == search {
			count++
		}
	}
	return count
}
