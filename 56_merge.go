//合并区间
/*
以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。请你合并所有重叠的区间，并返回 一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间 。

*/

func merge(intervals [][]int) [][]int {
   //我之前都是什么垃圾思路 ，直接暴力
   //先按区间左端点进行区间排序 然后再看

    var res = make([][]int , 0)//这个可以理解为创建一个切片 切片的中的每个元素都是一个切片

    //对intervals的按其左区间大小进行升序排序
    sort.Slice(intervals , func(i , j int)bool {
        return intervals[i][0] <intervals[j][0]
    })
	//遍历时候需要比较，所以res需要赋初值
    res = append(res , intervals[0])

	//因为是排好序的了，所以每次看当前区间是否可以和结果中的最后一个区间合并 
    for i := 1 ; i < len(intervals) ; i++{
		//取最后一个区间
        last := res[len(res)-1]
		//如果又重叠部分，那么取这两个区间的右端点较大值
        if last[1] >= intervals[i][0]{
            if last[1] < intervals[i][1]{
                last[1] = intervals[i][1]
            }
		//没有重叠部分直接加入
        }else{
            res = append(res, intervals[i])
        }

    }
    return res
    
}