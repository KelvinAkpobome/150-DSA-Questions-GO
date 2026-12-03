package arrays

func SortColors(nums []int) {

	n := len(nums)
	pvt := 1
	lBd := 0
	rBd := n - 1
	i := 0

	for i <= rBd {
		val := nums[i]

		if val < pvt {
			if i > lBd {
				nums[lBd], nums[i] = nums[i], nums[lBd]
			}
			lBd++
			i++
		} else if val > pvt {
			temp := nums[rBd]
			nums[rBd] = val
			nums[i] = temp
			rBd--
		} else {
			i++
		}

	}

}