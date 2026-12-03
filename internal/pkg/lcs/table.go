package lcs

func CreateTable(left []string, right []string) [][]int {

	table := make([][]int, len(left)+1)
	for index := range table {
		table[index] = make([]int, len(right)+1)
	}

	for leftIndex := len(left) - 1; leftIndex >= 0; leftIndex-- {
		for rightIndex := len(right) - 1; rightIndex >= 0; rightIndex-- {
			if left[leftIndex] == right[rightIndex] {
				table[leftIndex][rightIndex] = table[leftIndex+1][rightIndex+1] + 1
				continue
			}

			if table[leftIndex+1][rightIndex] >= table[leftIndex][rightIndex+1] {
				table[leftIndex][rightIndex] = table[leftIndex+1][rightIndex]
			} else {
				table[leftIndex][rightIndex] = table[leftIndex][rightIndex+1]
			}
		}
	}

	return table
}
