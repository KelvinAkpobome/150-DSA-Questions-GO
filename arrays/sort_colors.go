package arrays

func SortColors(nums []int) {

	n := len(nums)
	pvt := 1
	lBd := 0
	rBd := n - 1
	i := 0

	for i <= rBd {
		if nums[i] < pvt {
			if i > lBd {
				nums[lBd], nums[i] = nums[i], nums[lBd]
			}
			lBd++
			i++
		} else if nums[i] > pvt {
			nums[rBd], nums[i] = nums[i], nums[rBd]
			rBd--
		} else {
			i++
		}

	}

}
