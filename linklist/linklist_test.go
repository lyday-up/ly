package linklist

import (
	"fmt"
	"testing"
)

// TestNewLinkList 测试创建新链表
func TestNewLinkList(t *testing.T) {
	list := NewLinkList()
	if list == nil {
		t.Fatal("NewLinkList() 返回 nil")
	}
	if list.Head != nil {
		t.Error("新链表的头节点应该为 nil")
	}
	if list.Size != 0 {
		t.Errorf("新链表的大小应该为 0，实际为 %d", list.Size)
	}
}

// TestAddAtHead 测试在头部添加元素
func TestAddAtHead(t *testing.T) {
	tests := []struct {
		name     string
		values   []int
		expected []int
	}{
		{
			name:     "添加单个元素",
			values:   []int{10},
			expected: []int{10},
		},
		{
			name:     "添加多个元素",
			values:   []int{10, 20, 30},
			expected: []int{30, 20, 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := NewLinkList()
			for _, val := range tt.values {
				list.AddAtHead(val)
			}

			if list.Size != len(tt.expected) {
				t.Errorf("链表大小错误: 期望 %d, 实际 %d", len(tt.expected), list.Size)
			}

			current := list.Head
			for i, expected := range tt.expected {
				if current == nil {
					t.Errorf("在位置 %d 处节点为 nil", i)
					break
				}
				if current.Val != expected {
					t.Errorf("位置 %d 的值错误: 期望 %d, 实际 %d", i, expected, current.Val)
				}
				current = current.Next
			}
		})
	}
}

// TestAddAtTail 测试在尾部添加元素
func TestAddAtTail(t *testing.T) {
	tests := []struct {
		name     string
		values   []int
		expected []int
	}{
		{
			name:     "空链表添加元素",
			values:   []int{10},
			expected: []int{10},
		},
		{
			name:     "添加多个元素",
			values:   []int{10, 20, 30},
			expected: []int{10, 20, 30},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := NewLinkList()
			for _, val := range tt.values {
				list.AddAtTail(val)
			}

			if list.Size != len(tt.expected) {
				t.Errorf("链表大小错误: 期望 %d, 实际 %d", len(tt.expected), list.Size)
			}

			current := list.Head
			for i, expected := range tt.expected {
				if current == nil {
					t.Errorf("在位置 %d 处节点为 nil", i)
					break
				}
				if current.Val != expected {
					t.Errorf("位置 %d 的值错误: 期望 %d, 实际 %d", i, expected, current.Val)
				}
				current = current.Next
			}
		})
	}
}

// TestAddAtIndex 测试在指定位置添加元素
func TestAddAtIndex(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() *LinkList
		index    int
		value    int
		expected []int
		wantOk   bool
	}{
		{
			name: "在头部添加",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				return list
			},
			index:    0,
			value:    5,
			expected: []int{5, 10, 20},
			wantOk:   true,
		},
		{
			name: "在中间添加",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				list.AddAtTail(30)
				return list
			},
			index:    1,
			value:    15,
			expected: []int{10, 15, 20, 30},
			wantOk:   true,
		},
		{
			name: "在尾部添加",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				return list
			},
			index:    2,
			value:    30,
			expected: []int{10, 20, 30},
			wantOk:   true,
		},
		{
			name: "无效索引（负数）",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			index:  -1,
			value:  15,
			wantOk: false,
		},
		{
			name: "无效索引（超出范围）",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			index:  2,
			value:  15,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := tt.setup()
			result := list.AddAtIndex(tt.index, tt.value)

			if result != tt.wantOk {
				t.Errorf("AddAtIndex() 返回值错误: 期望 %v, 实际 %v", tt.wantOk, result)
			}

			if tt.wantOk && result {
				current := list.Head
				for i, expected := range tt.expected {
					if current == nil {
						t.Errorf("在位置 %d 处节点为 nil", i)
						break
					}
					if current.Val != expected {
						t.Errorf("位置 %d 的值错误: 期望 %d, 实际 %d", i, expected, current.Val)
					}
					current = current.Next
				}
			}
		})
	}
}

// TestDeleteAtIndex 测试删除指定位置元素
func TestDeleteAtIndex(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() *LinkList
		index    int
		expected []int
		wantOk   bool
	}{
		{
			name: "删除头部元素",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				list.AddAtTail(30)
				return list
			},
			index:    0,
			expected: []int{20, 30},
			wantOk:   true,
		},
		{
			name: "删除中间元素",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				list.AddAtTail(30)
				return list
			},
			index:    1,
			expected: []int{10, 30},
			wantOk:   true,
		},
		{
			name: "删除尾部元素",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				list.AddAtTail(30)
				return list
			},
			index:    2,
			expected: []int{10, 20},
			wantOk:   true,
		},
		{
			name: "删除唯一元素",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			index:    0,
			expected: []int{},
			wantOk:   true,
		},
		{
			name: "无效索引（负数）",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			index:  -1,
			wantOk: false,
		},
		{
			name: "无效索引（超出范围）",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			index:  1,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := tt.setup()
			result := list.DeleteAtIndex(tt.index)

			if result != tt.wantOk {
				t.Errorf("DeleteAtIndex() 返回值错误: 期望 %v, 实际 %v", tt.wantOk, result)
			}

			if tt.wantOk && result {
				current := list.Head
				for i, expected := range tt.expected {
					if current == nil {
						t.Errorf("在位置 %d 处节点为 nil", i)
						break
					}
					if current.Val != expected {
						t.Errorf("位置 %d 的值错误: 期望 %d, 实际 %d", i, expected, current.Val)
					}
					current = current.Next
				}
				if current != nil {
					t.Error("链表尾部应该为 nil")
				}
			}
		})
	}
}

// TestGetValueByIndex 测试通过索引获取值
func TestGetValueByIndex(t *testing.T) {
	setupList := func() *LinkList {
		list := NewLinkList()
		list.AddAtTail(10)
		list.AddAtTail(20)
		list.AddAtTail(30)
		return list
	}

	tests := []struct {
		name   string
		index  int
		want   int
		wantOk bool
	}{
		{
			name:   "获取头部元素",
			index:  0,
			want:   10,
			wantOk: true,
		},
		{
			name:   "获取中间元素",
			index:  1,
			want:   20,
			wantOk: true,
		},
		{
			name:   "获取尾部元素",
			index:  2,
			want:   30,
			wantOk: true,
		},
		{
			name:   "无效索引（负数）",
			index:  -1,
			want:   0,
			wantOk: false,
		},
		{
			name:   "无效索引（超出范围）",
			index:  3,
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := setupList()
			got, ok := list.GetValueByIndex(tt.index)

			if ok != tt.wantOk {
				t.Errorf("GetValueByIndex() 返回值错误: 期望 %v, 实际 %v", tt.wantOk, ok)
			}

			if ok && got != tt.want {
				t.Errorf("GetValueByIndex() 值错误: 期望 %d, 实际 %d", tt.want, got)
			}
		})
	}
}

// TestGetIndexByValue 测试通过值获取索引
func TestGetIndexByValue(t *testing.T) {
	setupList := func() *LinkList {
		list := NewLinkList()
		list.AddAtTail(10)
		list.AddAtTail(20)
		list.AddAtTail(30)
		list.AddAtTail(20)
		return list
	}

	tests := []struct {
		name  string
		value int
		want  int
	}{
		{
			name:  "查找存在的值（第一个）",
			value: 10,
			want:  0,
		},
		{
			name:  "查找存在的值（中间）",
			value: 20,
			want:  1,
		},
		{
			name:  "查找存在的值（尾部）",
			value: 30,
			want:  2,
		},
		{
			name:  "查找不存在的值",
			value: 100,
			want:  -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := setupList()
			got := list.GetIndexByValue(tt.value)

			if got != tt.want {
				t.Errorf("GetIndexByValue() 返回值错误: 期望 %d, 实际 %d", tt.want, got)
			}
		})
	}
}

// TestLen 测试获取链表长度
func TestLen(t *testing.T) {
	list := NewLinkList()

	if list.Len() != 0 {
		t.Errorf("空链表长度应该为 0，实际为 %d", list.Len())
	}

	list.AddAtTail(10)
	if list.Len() != 1 {
		t.Errorf("添加一个元素后长度应该为 1，实际为 %d", list.Len())
	}

	list.AddAtTail(20)
	list.AddAtTail(30)
	if list.Len() != 3 {
		t.Errorf("添加三个元素后长度应该为 3，实际为 %d", list.Len())
	}

	list.DeleteAtIndex(0)
	if list.Len() != 2 {
		t.Errorf("删除一个元素后长度应该为 2，实际为 %d", list.Len())
	}
}

// TestUpdateByIndex 测试通过索引更新值
func TestUpdateByIndex(t *testing.T) {
	setupList := func() *LinkList {
		list := NewLinkList()
		list.AddAtTail(10)
		list.AddAtTail(20)
		list.AddAtTail(30)
		return list
	}

	tests := []struct {
		name    string
		index   int
		newVal  int
		wantOk  bool
		check   bool
		wantVal int
	}{
		{
			name:    "更新头部元素",
			index:   0,
			newVal:  100,
			wantOk:  true,
			check:   true,
			wantVal: 100,
		},
		{
			name:    "更新中间元素",
			index:   1,
			newVal:  200,
			wantOk:  true,
			check:   true,
			wantVal: 200,
		},
		{
			name:    "更新尾部元素",
			index:   2,
			newVal:  300,
			wantOk:  true,
			check:   true,
			wantVal: 300,
		},
		{
			name:   "无效索引（负数）",
			index:  -1,
			newVal: 100,
			wantOk: false,
			check:  false,
		},
		{
			name:   "无效索引（超出范围）",
			index:  3,
			newVal: 100,
			wantOk: false,
			check:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := setupList()
			result := list.UpdateByIndex(tt.index, tt.newVal)

			if result != tt.wantOk {
				t.Errorf("UpdateByIndex() 返回值错误: 期望 %v, 实际 %v", tt.wantOk, result)
			}

			if tt.check && result {
				val, _ := list.GetValueByIndex(tt.index)
				if val != tt.wantVal {
					t.Errorf("更新后的值错误: 期望 %d, 实际 %d", tt.wantVal, val)
				}
			}
		})
	}
}

// TestClear 测试清空链表
func TestClear(t *testing.T) {
	list := NewLinkList()
	list.AddAtTail(10)
	list.AddAtTail(20)
	list.AddAtTail(30)

	list.Clear()

	if list.Head != nil {
		t.Error("清空后头节点应该为 nil")
	}
	if list.Size != 0 {
		t.Errorf("清空后大小应该为 0，实际为 %d", list.Size)
	}
	if !list.IsEmpty() {
		t.Error("清空后链表应该为空")
	}
}

// TestIsEmpty 测试链表是否为空
func TestIsEmpty(t *testing.T) {
	list := NewLinkList()

	if !list.IsEmpty() {
		t.Error("新创建的链表应该为空")
	}

	list.AddAtTail(10)
	if list.IsEmpty() {
		t.Error("添加元素后链表不应该为空")
	}

	list.Clear()
	if !list.IsEmpty() {
		t.Error("清空后链表应该为空")
	}
}

// TestReverse 测试链表反转
func TestReverse(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() *LinkList
		expected []int
	}{
		{
			name: "空链表反转",
			setup: func() *LinkList {
				return NewLinkList()
			},
			expected: []int{},
		},
		{
			name: "单元素链表反转",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				return list
			},
			expected: []int{10},
		},
		{
			name: "多元素链表反转",
			setup: func() *LinkList {
				list := NewLinkList()
				list.AddAtTail(10)
				list.AddAtTail(20)
				list.AddAtTail(30)
				list.AddAtTail(40)
				return list
			},
			expected: []int{40, 30, 20, 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := tt.setup()
			list.Reverse()

			current := list.Head
			for i, expected := range tt.expected {
				if current == nil {
					t.Errorf("在位置 %d 处节点为 nil", i)
					break
				}
				if current.Val != expected {
					t.Errorf("位置 %d 的值错误: 期望 %d, 实际 %d", i, expected, current.Val)
				}
				current = current.Next
			}
			if current != nil {
				t.Error("链表尾部应该为 nil")
			}
		})
	}
}

// TestLinkList 原始演示函数
func TestLinkList(t *testing.T) {
	fmt.Println("=== 链表基本操作演示 ===")

	// 创建链表
	list := NewLinkList()
	fmt.Println("创建空链表")
	list.Print()

	// 在头部添加元素
	fmt.Println("\n在头部添加元素: 10, 20, 30")
	list.AddAtHead(10)
	list.AddAtHead(20)
	list.AddAtHead(30)
	list.Print()

	// 在尾部添加元素
	fmt.Println("\n在尾部添加元素: 40, 50")
	list.AddAtTail(40)
	list.AddAtTail(50)
	list.Print()

	// 在指定位置添加元素
	fmt.Println("\n在位置2添加元素: 25")
	list.AddAtIndex(2, 25)
	list.Print()

	// 删除元素
	fmt.Println("\n删除位置2的元素:")
	list.DeleteAtIndex(2)
	list.Print()

	// 获取元素
	fmt.Println("\n获取位置3的元素:")
	if val, ok := list.GetValueByIndex(3); ok {
		fmt.Printf("位置3的元素是: %d\n", val)
	}

	// 查找元素
	fmt.Println("\n查找元素25的位置:")
	index := list.GetIndexByValue(25)
	if index != -1 {
		fmt.Printf("元素25在位置: %d\n", index)
	} else {
		fmt.Println("元素25不存在")
	}
}
