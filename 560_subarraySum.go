//这题目说实话 如果之前么有接触过是真的难啊。
//首先总体思路就是前缀和 + map 

/*
前缀和： 意思就是从开始到当前位置所有数字的和叫做前缀和
map 用来记录某个前缀和出现的次数

prefix[right + 1] - prefix[left] = k 这就是其中一个满足要求的子数组
然后变换一下就成了
prefix[letf] = prefix[right -1] - k 
也就说如果遍历到当前位置了，如果之前出现的前缀和为prefix[right-1] - k 那么就是满足题目要求的子数组咯
*/ 


//题目默认长度是大于1的所以不要对num长度判断
func subarraySum(nums []int, k int) int {
    sum := 0 // 当前前缀和
    result := 0 //最终满足的子数组个数

    prefixMap := make(map[int]int)//用来记录“之前”前缀和出现的次数
    prefixMap[0] = 1 //如果第一次出现sum - k就等于0 的话 那就是说从0到当前位置就是一个数组 所以要初始化0

    for i := 0; i < len(nums); i++ {
        // 更新当前前缀和
        sum += nums[i]
        
        // 查找满足条件的历史前缀和
        result += prefixMap[sum-k]

        // 记录当前前缀和出现的次数
        prefixMap[sum]++
    }

    return result


}