/*
438. 找到字符串中所有字母异位词
给定两个字符串 s 和 p，找到 s 中所有 p 的 异位词 的子串，返回这些子串的起始索引。不考虑答案输出的顺序。
*/

func findAnagrams(s string, p string) []int {
    var index = make([]int,0)
    if len(s) <len(p){
        return index
    }
    n := len(p) 
    var map1 = make(map[byte]int , len(s))
    var map2 = make(map[byte]int , len(p))
    for i:=0 ; i < n ; i++{
        map2[p[i]]++
    }
    for j := 0 ; j < n ; j++{
        map1[s[j]]++
     }

    for i := 0 ; i < len(s)-n+1 ; i++{
        same := true
        if i >=1 {
            map1[s[i-1]]--
            map1[s[i+n-1]]++
        }
       
       for key , value := range map1{
            if value != map2[key]{
                same = false
            }
       }
       if same {
        index = append(index , i)
       }
    }
    return index
}


//这种思路要非常注意，两个string分别对于count的影响 就是我要说明p的影响是++ s中出现对应字符的影响是--就好了
func findAnagrams(s string, p string) []int {
    var result []int

    n := len(p)
    m := len(s)

    if m < n {
        return result
    }

    // 记录字符数量差异
    count := make([]int, 256)

    // diff 表示数量不相等的字符种类数
    diff := 0

    // 初始化字符数量差异
    for i := 0; i < n; i++ {
        count[p[i]]++
        count[s[i]]--
    }

    // 统计有多少种字符的数量不相等
    for i := 0; i < 256; i++ {
        if count[i] != 0 {
            diff++
        }
    }

    // 判断第一个窗口
    if diff == 0 {
        result = append(result, 0)
    }

    // 滑动窗口
    for right := n; right < m; right++ {

		 //判断diff的加减
        //去掉左边的diff该如何变化呢？
		//这里还需要注意的就是因为是窗口变化过程中去查看对应的diff变化 所以就不应该看count变化完了之后重新去统计一下对应的diff值
		//而是看这一位变化的位置之前的count是否为0 如果是0 那么就diff ++ 然后 变化后如果是connt变0 那diff--
        leftChar := s[right-n]

        if count[leftChar] == 0 {
            diff++
        }
        count[leftChar]++
        if count[leftChar] == 0 {
            diff--
        }

        // 去掉左边的diff该如何变化呢？
        rightChar := s[right]

        if count[rightChar] == 0 {
            diff++
        }
        count[rightChar]--
        if count[rightChar] == 0 {
            diff--
        }

        // 判断是否为字母异位词
        if diff == 0 {
            result = append(result, right-n+1)
        }
    }

    return result
}