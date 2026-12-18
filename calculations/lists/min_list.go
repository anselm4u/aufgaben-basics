package lists

// Erwartet eine Liste von Zahlen und gibt das Minimum zurück.
// Wenn die Liste leer ist, wird 0 zurückgegeben.
func MinList(nums []int) int {
	var minimum int
	if len(nums) == 0 {
		return 0
	} else {

		minimum = nums[0]
		for i := 0; i < len(nums); i++ {
			if nums[i] < minimum {
				minimum = nums[i]
			}
		}
	}
	return minimum
}
