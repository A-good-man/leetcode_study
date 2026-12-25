/*
给定两个已排序链表的头节点 list1 和 list2。
将这两个链表合并为一个 有序链表。合并后的链表必须包含原来两个链表的所有节点，并通过重新调整节点之间的链接，使节点值按照非递减顺序排列。
返回 合并后链表的头节点。
*/


/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
//先介绍一下整体思路
/*
首先分别判断list1 和 list2是否为空，如果list1是nil 那就返回list2 如果list2是nil 那就返回list1。是这样的 如果这里不分别判断，后续list1.Val 或 list2.Val就会导致panic了

然后创造两个指针（其实就是一个是新链表嘛 一个专门用来指向这个新链表的头）

然后比较list1 和list2 的val哪个小就放进新创建了list里面 直到其中一个list为nil就可以把另一个直接全部接到尾部就可以了



*/



func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    if list1 == nil {
        return list2
    }
    if list2 ==nil {
        return list1
    }
    var list3 *ListNode //初始化新链表 对新链表进行赋值
    var head *ListNode
    if list1.Val <= list2.Val {
        list3 = list1
        head = list1
        list1 = list1.Next
    }else{
        list3 = list2
        head = list2
        list2 = list2.Next
    }
    for list1 != nil && list2 != nil { //注意注意 这里一直都是循环进入条件哦 也就是必须两个list都不是空才可以相互比较 否则就会panic
        if list1.Val <= list2.Val{
            list3.Next = list1
            list1 = list1.Next
        }else{
            list3.Next = list2
            list2 = list2.Next
        }
         list3 = list3.Next //共同的操作可以在循环外部进行书写
    }

	//一直到其中一个链表空了 然后把另一个链表接入即可
    if list1 == nil {
        list3.Next = list2
        return head
    }
    if list2 == nil {
        list3.Next = list1
        return head
    }
    return head
    
}