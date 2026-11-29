//暴力解法
//思路就是找到每个位置的左右两边的最高墙体， 然后该位置的储水量就是min(左最高，右最高) - height，注意 只有min(左最高，右最高) > height才算数哦

func trap(height []int) int {
  
    var water int 
    for i := 1 ; i< len(height)-1 ;i++ {
    var left_max int 
    var right_max int 
      for j := 0 ;j < i ;j++{
        //如果当前位置值比left_max大,将left_max的值替换为当前位置的值
        if left_max < height[j]{
            left_max = height[j]
        }
      }
      for j := i ; j < len(height) ; j++{
        if right_max < height[j]{
            right_max = height[j]
        }
      }
        if left_max <right_max && left_max > height[i]{
            water = water + (left_max - height[i])
        }else if right_max <= left_max && right_max > height[i]{
            water = water + (right_max - height[i])
        }
    }
    return  water
}


//动态规划 很厉害哦
//暴力解法的问题就在于其存在很多重复计算，计算的时间复杂度是n的平方。

//所以这里的思路很巧妙哦，创建两个存储每个位置的左右最高墙体的数组
//左边最高墙体需要从左往右遍历 ，第一个直接赋值为height[0], 因为前面没有对应的数字了 
//然后依次遍历，单前位置的leftmax就是当前位置高度和前一个leftmax的最小值。右边的同理哦


func trap(height []int) int {
    var letf_max = make([]int,len(height))
    var right_max = make([]int,len(height))
    var water int
    n := len(height)
    letf_max[0] = height[0]
    for i:=1 ;i < len(height) ; i++{
        letf_max[i] = max(letf_max[i-1], height[i])
    }
    right_max[n-1] = height[n-1]
    for i:= n-2 ; i >= 0 ; i--{
        right_max[i] = max(right_max[i+1], height[i])
    }

    for i:= 1 ; i<n ;i++ {
        max_height := min(right_max[i],letf_max[i])
        water = water + (max_height - height[i])
    }
    return water
    
}