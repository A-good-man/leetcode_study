func minWindow(s string, t string) string {
    if len(s) < len(t) {
        return ""
    }

    count := make([]int, 256) //用这个记录每个的字符出现的次数
    missing := len(t) //这个变量的含义是还差几个字符 当前窗口字符串能够覆盖t

    // 1. 初始化目标字符数量
    for i := 0; i < len(t); i++ {
        count[t[i]]++
    }

    left := 0

    // 记录最短窗口的起始下标和长度
    start := 0
    minLen := len(s) + 1//这个和长度也有考究的不能太短以防确实没有匹配到 然后无法区分无法匹配和就是整个s，所以必须大于len(s)
	//这边的总体思路就是：

	//首先移动右边界，不断加入窗口并且判断该字符的加入是否对当前的misssing和count值有影响
	//然后一直移动到当前窗口满足能够覆盖字串的要求，如果满足要求然后就移动左边界缩短窗口求最短字串
    for right := 0; right < len(s); right++ {
        // TODO：加入右侧字符
        // 更新 count 和 missing
        if count[s[right]] > 0 {
            missing--
        }
        count[s[right]]--
        for missing == 0 {
            // TODO：判断当前窗口是否比历史窗口更短
            // 更新 start 和 minLen
			//先用满足条件情况更新答案再去窗口的缩短
            if (right - left +1) < minLen{
                minLen = right - left +1
                start = left
            }
            // TODO：移除左侧字符
            // 更新 count 和 missing
            count[s[left]]++
            if count[s[left]] > 0{
                missing++
            }
            left++
        }
    }

    if minLen == len(s)+1 {
        return ""
    }

    return s[start : start+minLen]
}