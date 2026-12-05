//字串
//给定一个slice 和一个滑动窗口大小，然后从左到右滑动这个窗口 然后给出窗口每次移动时候的最大值


//这个是暴力解法，算法复杂度是O(kn)这就会导致出现 超时问题。
//因此我们就需要修改算法。
func maxSlidingWindow(nums []int, k int) []int {
    var result = make([]int,len(nums)-k+1)
    for i:=0 ; i <= len(nums)-k ; i++{
        max := nums[i]
        for j:=i ; j < i + k ; j++{
            if nums[j] > max{
                max = nums[j]
            }
        }
        result[i] = max 
    }
    return result
} 

//这里还涉及一个小语法问题哦，make()如果指定lens那么就会已经创建好很多个零了
//这时候如果append指挥在后面追加而不是赋值哦
//其实就死死记住 append就是追加





//该问题的暴力解法十分清晰 就是双重遍历 但是时间复杂度比较高是O(nk)，用例比较大 那就会导致比超时了

//所以下面就是该问题的正常解法 

//单调双端队列 用slice实现


func maxSlidingWindow(nums []int, k int) []int {
    var result = make([]int, 0)
    var deque  = make([]int ,0)//创建一个双端递减队列，头最大、尾最小
 

    //遍历一下整个数组，注意这个i是窗口右边界，不是左边界
    for i:= 0 ; i < len(nums) ; i++{
        //2.如果当前不是0 并且当前位置数值比队尾小的话 那么就
        for len(deque) > 0 && nums[deque[len(deque)-1]] <= nums[i]{  //nums[deque[len(deque)-1]]正确取到尾部位置的索引，主要也是应为每次用deque = dequ[: len(deque)-1]去弹出队尾的时候len会变化哦
            deque = deque[: len(deque)-1]//这个也值得学习 弹出队尾
        }
         //1. 如果对头对应索引在窗口之外 那就弹出去
        if len(deque) > 0 && deque[0] < i-k+1{
            deque = deque[1 :] //这个也值得学习 弹出队头
        }
        //3. 将当前索引append进去
        deque = append(deque, i)

        //4. 如果现在已经将滑动窗口填满了，将队头放入result中去
        if i >= k-1{
             result = append(result , nums[deque[0]]) 
        }
    } 
    return  result
}