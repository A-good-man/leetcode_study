/*
240. 搜索二维矩阵 II
编写一个高效的算法来搜索 m x n 矩阵 matrix 中的一个目标值 target 。该矩阵具有以下特性：
每行的元素从左到右升序排列。
每列的元素从上到下升序排列。
*/
//这个题目好巧妙，最巧妙的就在于他是得找一个点 他的两个方向数值的变化是相反的，这样才可以依据当前值和target的大小关系找出唯一的检索方向。
//注意举一反三哦，要依据不同的特征的二维数组要有方法设计算法哦！！！

func searchMatrix(matrix [][]int, target int) bool {
    //得从右上方开始哦，因为这个位置的两个方向的数值变化是不同的这样才可以通过对比当前值和target的大小关系找出唯一的检索方向。
    n := len(matrix)//行数
    m := len(matrix[0])//列数

    x := m-1 //最后一列
    y := 0 //第一行
    for x >= 0 && y < n { //一直遍历到数组的尽头哦
        if matrix[y][x] == target{//
            return true 
        }else if matrix[y][x] > target{//说明当前位置大了 要调小
            x--
        }else if matrix[y][x] < target{//说明当前位置笑了 要调大
            y++
        }
    } 
    //如果找不到那就毁了
    return false
}