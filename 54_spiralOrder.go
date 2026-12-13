/*
54. 螺旋矩阵
给你一个 m 行 n 列的矩阵 matrix ，请按照 顺时针螺旋顺序 ，返回矩阵中的所有元素。
*/

//思路还是蛮清晰的 最最最难理解的对我来说的就是那个第三四个循环需要判断边界哦。
func spiralOrder(matrix [][]int) []int {
    //维护四个边界 上下左右
    right := len(matrix[0]) -1
    left := 0
    top := 0
    bottom := len(matrix) - 1

    res := make([]int , 0 ,len(matrix)*len(matrix[0])) //这个也有

    for left <= right && top <= bottom{// 循环终止条件
        //1.从左到右的这个循环
        for i := left ; i <= right ; i++{
            res = append(res , matrix[top][i])
        }
        //做完这个循环从左到右 上边界加1
        top++
        //2.从上到下的这个循环
        for i := top ; i <= bottom ; i++{
            res = append(res ,matrix[i][right])
        }
        //做完这个循环，右边界减1
        right--
        //3.从右到左的这个循环（需要做边界判断）
        if top <= bottom{
            for i := right ; i >= left ; i--{
                res = append(res , matrix[bottom][i])
            }
        }
        //做完这个循环，上边界加1
        bottom--
         //4.从下到上的这个循环（需要做边界判断）
        if left <= right {
            for i:= bottom ; i >= top ;i--{
                res = append(res , matrix[i][left])
            }
        }
        left++
        
    }
    return res
    

}