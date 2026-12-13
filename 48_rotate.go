/*
48. 旋转图像
给定一个 n × n 的二维矩阵 matrix 表示一个图像。请你将图像顺时针旋转 90 度。

你必须在 原地 旋转图像，这意味着你需要直接修改输入的二维矩阵。请不要 使用另一个矩阵来旋转图像。
*/


//方法一：分层四点轮换。
func rotate(matrix [][]int)  {
    //第一个思路，分层四点轮换（一次到位，原地）
    n:= len(matrix) 

    for layer := 0  ;layer < n/2 ; layer++{		//一共有n/2层需要去旋转，对于偶数没啥说的，对于奇数 抓住中心点那层不需要旋转就行了。
        for j:= layer ; j < n-1-layer ; j++{   //注意因为是个倒三角 所以j=layer 并且 j< n-1-layer
            temp := matrix[layer][j]			//最重要就是这个咯 运用空间想象能力找到对应坐标点。 n-1-layer就是layer对应的对称点就可以了
            matrix[layer][j] = matrix[n-1-j][layer]
            matrix[n-1-j][layer] = matrix[n-1-layer][n-1-j]
            matrix[n-1-layer][n-1-j] = matrix[j][n-1-layer]
            matrix[j][n-1-layer] = temp
        }
       
    }
}

//方法二：顺时针旋转 90° = 先沿主对角线转置（ij ji= ji ij） + 再把每一行左右翻转 (ij  n-1-i j= n-1-i j ij)

//补充：如果是逆时针 90°，改成「转置 + 上下翻转」；如果是 180°，直接「左右翻转 + 上下翻转」。