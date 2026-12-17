/*
160. 相交链表
给你两个单链表的头节点 headA 和 headB ，请你找出并返回两个单链表相交的起始节点。如果两个链表不存在相交节点，返回 null 。

这是我写的第一个链表题目。
首先，这个语法，链表主要都是通过结构体 以及结构体指针来实现的。
然后函数传参一般都是传的结构体指针
go语言中没有引用传递只有值传递，然后这种情况下 就相当于复制了一个结构体指针
但是在go语言中不论是传的结构体还是结构体指针，他都是去用.来对结构体中元素进行索引。
不同的是 结构体传递 改变的是这个结构体副本的值 不会改变原本结构体的值
但是结构体指针传递 他是使用对应地址去索引里面的值 所以改变其中元素的值还是会改变原结构体的值

特殊情况就是直接对结构体赋值 这时候不会改变原结构体
*/
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

 //这个是这题的思路
 //很清楚 创建一个map来记录第一个链表中存在的元素
 //然后遍历第二个链表，如果其中有对应的元素那就是连接点 如果没有 那就返回nil
 //时间复杂度：O(m+n) 空间复杂度O(m)
func getIntersectionNode(headA, headB *ListNode) *ListNode {
    var map1 = make(map[*ListNode]bool)
    for temp := headA ; temp != nil ; temp = temp.Next{
        map1[temp] = true   
    }
    for temp := headB ; temp != nil ;temp = temp.Next{
        if map1[temp]{
            return temp
        }
    }
    return nil
}
//思路二：双指针

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func getIntersectionNode(headA, headB *ListNode) *ListNode {
    if headA == nil || headB ==nil {
        return nil
    }
    qa ,qb := headA , headB
    for qa != qb {
        if qa == nil{
            qa = headB
    }else{
        qa= qa.Next
        }
        if qb == nil {
            qb = headA
        }else{
            qb = qb.Next
        }   
    }
    return qa//这个很巧妙哦如果有相交是一定会到相交点后返回哦 但是如果没有的话会在同时到达nil是放回。所以解答没错
}