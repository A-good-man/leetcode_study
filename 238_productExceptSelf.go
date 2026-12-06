//除了自身以外数组的乘积
//这个就是answer[i] = 数组左边元素乘积 * 数组右边元素乘积
//但是目前这个解法的空间复杂度比较大 因为独立创建了两个slice来存乘积 但是实际不需要这么多

func productExceptSelf(nums []int) []int {

    n := len(nums)
    var answer = make([]int , n)

    var left = make([]int, n) 

    var right = make([]int,n)

    left[0] = nums[0]
    right[n-1] = nums[n-1]
    for i := 1 ; i < n ; i++{
        left[i] = left[i-1] * nums[i]
    } 
    for i := n-2 ; i >=0 ; i--{
        right[i] = right[i+1] * nums[i]
    }

    for i := 0 ; i < n ;i++{
        if i == 0 {
            answer[i] = right[i+1]
        }else if i == n-1{
            answer[i] = left[i-1]
        }else{
            answer[i] = left[i-1] * right[i+1]
        }
    }
    return answer
}

//空间复杂度为1的解法思路：
/*
1.创建结果数组 answer。
2.从左往右遍历，令 answer[i] 表示 nums[i] 左侧所有元素的乘积。
3.初始化 right = 1，表示当前位置右侧所有元素的乘积。
4.从右往左遍历：
5.answer[i] = answer[i] * right
6.然后更新 right *= nums[i]
7.返回 answer。
*/

func productExceptSelf(nums []int) []int {
	n := len[nums]
	var answer = make([]int, n)

	answer[0] = 1
	for i:=1 ; i < n ; i++{
		answer[i] = answer[i-1] * nums[i-1]
	}
	right := nums[n-1] //用来存储当前位置的右边元素乘积
	
	for i := n-2; i >= 0; i-- {	
		answer[i] = answer[i] * right	//之前的answer只存了当前位置的左边乘积所以现在只需要乘以右边乘积就好了
		right = right * nums[i]		//更新一下下一个位置的右边元素乘积哦。
	}
	return answer
}