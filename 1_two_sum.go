package main

func twoSum(nums []int, target int) []int {
	complements := make(map [int]int)
	for i, num := range nums {
		if previousIndex, ok := complements[target - num]; ok {
			return []int{i, previousIndex}
		}

		complements[num] = i
	}


	return nil
}
