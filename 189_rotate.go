//轮转数组

/* 
给定一个整数数组 nums，将数组中的元素向右轮转 k 个位置，其中 k 是非负数。
*/

//先取余再每次移动一位的方法时间复杂度太高了 会超时
//最常见的就是三次翻转
func rotate(nums []int, k int)  {
    //第一步： 取模 很好理解 k若>n 那就会导致又轮转变回原来去了
	n := len(nums)
    k = k % n
    if k == 0 {
        return 
    }

	//定义翻转函数，指定翻转区间左右边界 翻转
    reverse := func(l,r int){
        for l < r {
            nums[l] , nums[r] = nums[r] , nums[l]
            l++
            r--
        }
    }
	//执行三次翻转
    reverse(0  ,n-1)
    reverse(0, k-1)
    reverse(k,n-1)
}
//做这题的时候对slice的了解更多了
//nums[1:] = nums[: n-1]是不行的啊 原因：go语言中只能给索引表达式和变量赋值
//nums = nums[1 :]是可以的 ，就是绑定nums的ptr绑定了新的 “切片值”
//nums[0] ,nums[1] = nums[2] nums[3]是可以的，平行赋值
//切片在go语言中就是ptr len 和cap 然后赋值就是拷贝这三个值
//go语言中本质都是传递，只不过说传进去的新切片变量赋值后绑定的那个ptr和原来的切片是共享底层数组的。
//数组[3]int就不是这样子的了没有cap len ptr这种说法了 ，就赋值是直接把值创建一个副本了
