//回文链表
/*
给你一个单链表的头节点 head ，请你判断该链表是否为回文链表。如果是，返回 true ；否则，返回 false 。
*/


/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
 //这个思路还是蛮简单的，题目的节点数是在10的5次方，所以最好的算法的时间复杂度是在O(n)。
/*
整体思路：
1.创建一个数组来记录链表中的所有数据
2.利用双指针去判断这个数组是不是回文数组呢？
*/
func isPalindrome(head *ListNode) bool {
    var slice1 = make([]int,0)
    for curr := head ; curr != nil ; curr = curr.Next{//遍历链表,这是一个固定写法哦 可以记住      for curr := head ; curr ！= nil ; curr = curr.next{ slice1 = append(slice1 , curr.val)}
        slice1 = append(slice1 , curr.Val)
    }
	//创建左右指针
    l := 0
    r := len(slice1) - 1
    for l < r {//左右指针，遍历判断数组是否回环
        if slice1[l] == slice1[r]{
            l++
            r--
        }else{//但凡有一个不满足回环条件直接返回了
            return false
        }
    }
    return true//全都满足了返回true
}

//进阶：用O(N) 和O(1)的空间复杂度