/*
 * @lc app=leetcode.cn id=15 lang=golang
 *
 * [15] 三数之和
 */

// @lc code=start
func threeSum(nums []int) [][]int {
	resp := [][]int{}
	for aK, aV := range nums {
		for bK, bV := range nums {
			for cK, cV := range nums {
				if aK != bK && bK != cK && cK != aK && aV+bV+cV == 0 {
					resp = append(resp, []int{aK, bK, cK})
				}
			}
		}
	}
	return resp
}

// @lc code=end

