package tests

import (
	"reflect"
	"testing"

	"github.com/KelvinAkpobome/150-DSA-Questions-GO/arrays"
)

func TestSortColors(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "mixed values",
			nums: []int{2, 0, 2, 1, 1, 0},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "already sorted",
			nums: []int{0, 0, 1, 1, 2, 2},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "reverse sorted",
			nums: []int{2, 2, 1, 1, 0, 0},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "all zeros",
			nums: []int{0, 0, 0},
			want: []int{0, 0, 0},
		},
		{
			name: "all ones",
			nums: []int{1, 1, 1},
			want: []int{1, 1, 1},
		},
		{
			name: "all twos",
			nums: []int{2, 2, 2},
			want: []int{2, 2, 2},
		},
		{
			name: "only zeros and twos",
			nums: []int{2, 0, 2, 0, 2, 0},
			want: []int{0, 0, 0, 2, 2, 2},
		},
		{
			name: "single zero",
			nums: []int{0},
			want: []int{0},
		},
		{
			name: "single one",
			nums: []int{1},
			want: []int{1},
		},
		{
			name: "single two",
			nums: []int{2},
			want: []int{2},
		},
		{
			name: "empty array",
			nums: []int{},
			want: []int{},
		},
		{
			name: "two elements",
			nums: []int{2, 0},
			want: []int{0, 2},
		},
		{
			name: "zero followed by two",
			nums: []int{0, 2},
			want: []int{0, 2},
		},
		{
			name: "two followed by one",
			nums: []int{2, 1},
			want: []int{1, 2},
		},
		{
			name: "one followed by zero",
			nums: []int{1, 0},
			want: []int{0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nums := append([]int{}, tt.nums...)

			arrays.SortColors(nums)

			if !reflect.DeepEqual(nums, tt.want) {
				t.Errorf("SortColors() = %v, want %v", nums, tt.want)
			}
		})
	}
}
