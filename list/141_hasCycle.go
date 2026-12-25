/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
 //环形链表
 /*
 给你一个链表的头节点 head ，判断链表中是否有环。
如果链表中有某个节点，可以通过连续跟踪 next 指针再次到达，则链表中存在环。 为了表示给定链表中的环，评测系统内部使用整数 pos 来表示链表尾连接到链表中的位置（索引从 0 开始）。注意：pos 不作为参数进行传递 。仅仅是为了标识链表的实际情况。
如果链表中存在环 ，则返回 true 。 否则，返回 false 。
 */
func hasCycle(head *ListNode) bool {
    var map1 = make(map[*ListNode]bool)
    for curr := head ; curr != nil ; curr = curr.Next {
        if map1[curr] {
            return true 
        }else{
            map1[curr] = true 
        }
    }
    return false
}


//floyd 判圈算法，这个就是利用快慢指针来对判断链表中是否存在圈

/*
假想「乌龟」和「兔子」在链表上移动，「兔子」跑得快，「乌龟」跑得慢。当「乌龟」和「兔子」从链表上的同一个节点开始移动时，如果该链表中没有环，那么「兔子」将一直处于「乌龟」的前方；如果该链表中有环，那么「兔子」会先于「乌龟」进入环，并且一直在环内移动。等到「乌龟」进入环时，由于「兔子」的速度快，它一定会在某个时刻与乌龟相遇，即套了「乌龟」若干圈。
我们可以根据上述思路来解决本题。具体地，我们定义两个指针，一快一慢。慢指针每次只移动一步，而快指针每次移动两步。初始时，慢指针在位置 head，而快指针在位置 head.next。这样一来，如果在移动的过程中，快指针反过来追上慢指针，就说明该链表为环形链表。否则快指针将到达链表尾部，该链表不为环形链表。
*/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

 //一 先创建快慢指针，然后循环判断条件是  快 ！= 慢 那就继续，循环里面就做指针移动 加上判断是否到链表的nil了 （也就是结尾了）
func hasCycle(head *ListNode) bool {
    if head ==nil {//题目并没有说这个链表一定有东西哦
        return false
    }
    slow := head
    fast := head.Next//创造两个快慢指针。这两个一个是指向第一个节点 一个是指向第二个节点 主要是因为后续的循环判断条件比循环来的快所以为了能够正确进入循环 
    for slow != fast {
        if fast == nil || fast.Next == nil {
            return false
        }
        slow = slow.Next
        fast = fast.Next.Next//还有这个 跳两步必须要保证这个fast.Next不是nil才可以做这个操作呢
    }
    return true
}

//二 还有一种就是 fast ！= nil && fast.Next != nil （没有到链表的尾部，链表没有短路）就继续循环下去好吗，然后再循环体里面先移动指针然后再判断快指针是否追上慢指针了 如果追上 那就有圈否则没圈




//还有一个就是要返回进入圈的那个初始节点是什么 