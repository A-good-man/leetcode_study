//又来了一个新概念咯。 以当前位置为结尾的最大子数组和为多少？dp[i]

//那这样dp[i]该如何计算呢？ dp[i] = max(dp[i-1] + nums[i] , nums[i])，然后每次不断给max赋值 然后最后放回一下就好了

func maxSubArray(nums []int) int {
    var arr1 = make([]int , len(nums))//用来存储这个当前位置，以当前位置结尾的连续子数组的最大和

    arr1[0] = nums[0]

    var max1 int = arr1[0] 
    for i:=1 ; i < len(nums) ; i++{

        arr1[i] = max(arr1[i-1] + nums[i] , nums[i])
        if max1 < arr1[i]{
            max1 = arr1[i]
        }
        
    } 
    return max1
}
			

//好巧妙 这个就是上面函数的优化 如果以当前数组结尾的最大子数组和小于0 那以下一个位置为结尾的最大子数组和为下一个位置的值
func maxSubArray(nums []int) int {
    res:=nums[0]
    sum:=0
    for _,num:=range nums {
        if sum>0 {
            sum+=num
        }else{
            sum=num
        }
        res=max(res,sum)//不断更新res
    }
    return res
}
/*  ○ 如果当前子数组和 sum > 0：
    ■ 说明当前子数组对后续元素有增益效果
      ○ 如果当前子数组和 sum ≤ 0：
    ■ 说明当前子数组对后续元素没有增益（甚至有害）*/