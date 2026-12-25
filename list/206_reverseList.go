/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
 //迭代方法
func reverseList(head *ListNode) *ListNode {
    var prev *ListNode  //创建一个用来记录前一个节点东西 prev := &ListNode{}
    curr := head    //迭代的当前节点
    for curr != nil {   // 跳出循环条件 已经到最后一个节点的后面一个了 也就是nil
        next := curr.Next //第一个要改的就是当前头部的Next字所以就需要用一个字段来保存一下这个
        curr.Next = prev  //保存后直接赋值prev（前一个）
        //下一步是移动curr
        prev = curr     //这个赋值完了 那这个prev就可以变动了 因此就是可以改变这个值了
        curr = next     //然后再是将curr 移动到下一个
    }
    return prev //最后在尾节点的是prev不是curr哦
}

//递归方法
/*
一、递归的核心思想：信任函数本身
递归最反直觉的地方在于：你写递归函数时，必须假装这个函数已经能正确工作了，然后只关心"怎么用它的结果拼出我的结果"。这叫做递归的信任原则。
反转链表的递归定义：
反转 head 开头的链表 =
1.先让 reverseList(head.Next) 把后面那段反转好（我信任它能做好）
2.再把 head 接到反转后的那段末尾
3.返回新的头
你不去管"后面那段具体怎么反转的"——那是下一层递归的事。你只管当前这一层要做的步骤。
*/
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
 //迭代方法
func reverseList(head *ListNode) *ListNode {
    if head == nil || head.Next == nil {
        return head
    }

    newhead  := reverseList(head.Next) //翻转后续链表 并认为这个函数一定可以翻转成功

    head.Next.Next = head       //加上方向的指向
    head.Next = nil             //删除正向的指向

    return newhead				//返回这个链表
}