/*
2_两数相加

给你两个 非空 的链表，表示两个非负的整数。它们每位数字都是按照 逆序 的方式存储的，并且每个节点只能存储 一位 数字。

请你将两个数相加，并以相同形式返回一个表示和的链表。

你可以假设除了数字 0 之外，这两个数都不会以 0 开头。
*/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := &ListNode{}//相当于一个l3 ，注意哦 这个相当于是一个虚拟的
    cur := dummy		//不断移动的一个值
    carry := 0			//记录进位的大小

    for l1 != nil || l2 != nil || carry != 0 { //很重要哦，链表长度可能不一致 所以就需要用 l1 != nil / l2 != nil 分别判断，短的那条当作 0。最高位可能还有进位：比如 5 + 5 = 10，最后多出一位。循环条件要包含 carry != 0。
        //分三步计算这个当前位置的总和，也就是通过这个方法可以实现如果某个链表为0 了就把这个数字当作0
		sum := carry	//第一步，加进位
        if l1 != nil { //第二步，加l1的 
            sum += l1.Val
            l1 = l1.Next
        }
        if l2 != nil {//第三步，加l2的
            sum += l2.Val
            l2 = l2.Next
        }
        carry = sum / 10 //得到下一个carry
        cur.Next = &ListNode{Val: sum % 10} //赋值
        cur = cur.Next	//指针移位
    }

    return dummy.Next //返回值是下一个
}