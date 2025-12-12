package pro

/*
 * @lc app=leetcode.cn id=11 lang=golang
 *
 * [11] 盛最多水的容器
 */

// @lc code=start
func maxArea(height []int) int {

	maxSize := 0
	for left, right := 0, len(height)-1; left < right; {
		lHeight := height[left]
		rHeight := height[right]
		var size int
		if lHeight < rHeight {
			size = lHeight * (right - left)
			left++
		} else {
			size = rHeight * (right - left)
			right--
		}
		if size > maxSize {
			maxSize = size
		}
	}
	return maxSize
}

// @lc code=end
