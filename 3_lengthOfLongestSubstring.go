/*
无重复字符的最长字串---滑动窗口类型题目

用left和right两个位置点来标记这个滑动窗口的左右两边边界
一开始：
left := 0
right := 0

right 一直移动 移动到有重复字符时停止 left移动

left移动一直到滑动窗口内没有重复字符

right每次移动都计算 窗口大小maxlen = max(maxlen , right - left + 1)
*/

func lengthOfLongestSubstring(s string) int {
  var windowchar =  make(map[byte]bool ,len(s))

  left := 0 
  maxlen := 0
  for right := 0 ; right < len(s) ; right++{
    for windowchar[s[right]]{
        delete(windowchar, s[left])
        left++
    }
    windowchar[s[right]] = true

    maxlen = max(maxlen , right-left+1)
  }
  return maxlen
}

