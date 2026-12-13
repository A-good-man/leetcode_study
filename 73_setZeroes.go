/*
73. 矩阵置零
给定一个 m x n 的矩阵，如果一个元素为 0 ，则将其所在行和列的所有元素都设为 0 。请使用 原地 算法。
*/

func setZeroes(matrix [][]int) {
  //该题思路就是首先用第一行和第一列来标记哪些行和哪些列需要置为0
  //第一步判断第一行和第一列是否有0
  //因为要用到第一行和第一列记录 所有后续如果第一行第一列有0 就无法分辨是第一行原有的0 还是后来加的 所以要记录

//步骤：
//1.判断第一行第一列是否有0
//2.遍历除第一行第一列以外的所有元素，如果有0 那么将对应第一行和列置为0
//3.利用第一行和第一列的0 将对应行和列置为0
//4.最后利用第一步的判断将第一行和第一列置为0

//矩阵题目 遍历注意边界 和行列之间的关系

  firstrow := false
  firstcol := false 
  m := len(matrix) //行数
  n := len(matrix[0]) //列数
    //判断第一行和第一列是否有0
  for i := 0 ; i < n ; i++ {
    if matrix[0][i] == 0{
        firstrow = true
    }
  }

  for i:=0; i < m ;i++{
    if matrix[i][0] == 0{
        firstcol = true
    }
  }
    //遍历数组找寻0 并把对应的第一行和第一列置为0
  for i := 1 ; i < m ; i++{
    for j := 1 ; j < n ;j++{
        if matrix[i][j] == 0{
            matrix[0][j] = 0
            matrix[i][0] = 0
        }
    }
  } 
  //利用第一列和第一行记录的0 去把置0 
  for i := 1 ; i < n ; i++{
   if matrix[0][i] == 0{
    for j := 1 ; j < m ;j++{
        matrix[j][i] = 0
    }
   }
  }
   for i := 1 ; i < m ; i++{
   if matrix[i][0] == 0{
    for j := 1 ; j <n  ;j++{
        matrix[i][j] = 0
    }
   }
  }

  if firstrow == true {
    for i := 0 ; i < n ;i++{
     matrix[0][i] = 0
    } 
  }
   if firstcol == true {
    for i := 0 ; i < m ;i++{
     matrix[i][0] = 0
    } 
  }
}