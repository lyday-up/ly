package linklist

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

type LinkList struct {
	Head *ListNode
	Size int
}

func NewLinkList() *LinkList {
	return &LinkList{}
}

func (l *LinkList) AddAtHead(val int) {
	newNode := &ListNode{Val: val}
	newNode.Next = l.Head
	l.Head = newNode
	l.Size++
}

func (l *LinkList) AddAtTail(val int) {
	newNode := &ListNode{Val: val}
	if l.Head == nil {
		l.Head = newNode
		l.Size++
		return
	}
	cur := l.Head
	for cur.Next != nil {
		cur = cur.Next
	}
	cur.Next = newNode
	l.Size++
}

func (l *LinkList) AddAtIndex(index int, val int) bool {
	if index < 0 || index > l.Size {
		return false
	}

	if index == 0 {
		l.AddAtHead(val)
		return true
	}
	cur := l.Head

	for i := 0; i < index-1; i++ {
		cur = cur.Next
	}
	newNode := &ListNode{Val: val}
	newNode.Next = cur.Next
	cur.Next = newNode
	l.Size++
	return true
}

func (l *LinkList) DeleteAtIndex(index int) bool {
	if index < 0 || index >= l.Size {
		return false
	}
	if index == 0 {
		l.Head = l.Head.Next
		l.Size--
		return true
	}
	cur := l.Head
	for i := 0; i < index-1; i++ {
		cur = cur.Next
	}
	cur.Next = cur.Next.Next
	l.Size--

	return true
}

func (l *LinkList) Print() {
	if l.Head == nil {
		fmt.Println("链表为空")
		return
	}

	current := l.Head
	fmt.Print("链表: ")
	for current != nil {
		fmt.Printf("%d -> ", current.Val)
		current = current.Next
	}
	fmt.Println("nil")
}

func (l *LinkList) GetValueByIndex(index int) (int, bool) {
	if index < 0 || index >= l.Size {
		return 0, false
	}
	cur := l.Head
	for i := 0; i < index; i++ {
		cur = cur.Next
	}
	return cur.Val, true
}

func (l *LinkList) GetIndexByValue(val int) int {
	if l.Head == nil {
		return -1
	}
	cur := l.Head
	for i := 0; i < l.Size; i++ {
		if cur.Val == val {
			return i
		}
		cur = cur.Next
	}
	return -1
}

func (l *LinkList) Len() int {
	return l.Size
}

func (l *LinkList) UpdateByIndex(index int, newVal int) bool {
	if index < 0 || index >= l.Size {
		return false
	}
	cur := l.Head
	for i := 0; i < index; i++ {
		cur = cur.Next
	}
	cur.Val = newVal
	return true
}

func (l *LinkList) Clear() {
	l.Head = nil
	l.Size = 0
}

func (l *LinkList) IsEmpty() bool {
	return l.Size == 0
}

func (l *LinkList) Reverse() {
	if l.Head == nil || l.Size == 1 {
		return
	}
	var prev *ListNode
	cur := l.Head
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	l.Head = prev
}
