package utils

func Percentage(total int, percent int) int {
	if percent <= 0 {
		return 0
	}
	if percent >= 100 {
		return total
	}
	return total * percent / 100
}
