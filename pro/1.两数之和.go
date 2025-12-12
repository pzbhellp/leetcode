/*
 * @lc app=leetcode.cn id=1 lang=golang
 *
 * [1] 两数之和
 */

// @lc code=start
func twoSum(nums []int, target int) []int {
	sourceMap := make(map[int]int)
	for i, n := range nums {
		if leftNumPos, ok := sourceMap[target-n]; ok && leftNumPos != i {
			return []int{i, leftNumPos}
		}
		sourceMap[n] = i
	}
	return []int{0, 0}
}

// @lc code=end
