//缺失的第一个正数
//给你一个未排序的整数数组 nums ，请你找出其中没有出现的最小的正整数。
//请你实现时间复杂度为 O(n) 并且只使用常数级别额外空间的解决方案。
//第一个思路：很直接 就是直接创建一个map 然后把出现的数字存入
//因为只有n个数字 所以只需要遍历1到n+1找到第一个在map里面没有出现的数字即可
func firstMissingPositive(nums []int) int {
    n := len(nums)
    var map1 = make(map[int]bool , n)
    for i:=0 ; i < n ; i++{
        map1[nums[i]] = true
    }
    for i:=1 ; i <= n+1 ; i++{
       if !map1[i] {
            return i
       }
    }
    return 1
}

//思路很对，对于一个长度只有n的数组这个我们要找的缺失的第一个正数一定是在[1 , n+1]出现的

//对上面最大的改进就是要原地哈希 用nums[x-1] = x 就是用nums的 x-1的位置去存x

func firstMissingPositive(nums []int) int {
    n := len(nums)
   
    for i:=0 ; i < n ; i++{
		//第一步 只取[1 , n]的数值 然后原地hash
       if nums[i] <= 0 || nums[i] >= n+1{
			continue
	   }else{//一定要是while循环 不然如果把后面的数移到已经遍历过的之前那就毁了，就会出现某些数字一直归不了位置，所以要把换回来的数值一直归位一直归位才可以
			 for nums[i] >= 1 && nums[i] <= n && nums[nums[i]-1] != nums[i] {
            nums[i], nums[nums[i]-1] = nums[nums[i]-1], nums[i]
        }
	   }
    }
     for i:=0 ; i<n ; i++{
			if nums[i] != i+1{
				return i+1
			}
	   }
	return n+1 //因为之前判断都是判断的如果这个数组里面这个位置不是存的对应这个值 那么这个位置本应该的值就是缺失的值
	// 所以这个表示正好都是[1] [1,2]这种 那缺的就是n+1 了
    
}