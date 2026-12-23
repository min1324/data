package lists

type Element struct {
	prev, next *Element // 前一个和后一个元素
	list       *List    // 元素所属的链表
	Value      any      // 元素的值
}

func (e *Element) Next() *Element {
	if p := e.next; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

func (e *Element) Prev() *Element {
	if p := e.prev; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

type List struct {
	root Element
	len  int
}

func (l *List) Init() *List {
	l.root.next = &l.root
	l.root.prev = &l.root
	l.len = 0
	return l
}
func New() *List {
	return new(List).Init()
}

func (l *List) lazyInit() {
	if l.root.next == nil {
		l.Init()
	}
}

func (l *List) Len() int {
	return l.len
}

func (l *List) Front() *Element {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}

func (l *List) Back() *Element {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}

// 把e插入到at的后面,返回e
func (l *List) insertAt(e, at *Element) *Element {
	e.prev = at
	e.next = at.next
	e.next.prev = e
	e.prev.next = e
	e.list = l
	l.len++
	return e
}

func (l *List) insertValue(value any, at *Element) *Element {
	return l.insertAt(&Element{Value: value}, at)
}

func (l *List) remove(e *Element) {
	e.prev.next = e.next
	e.next.prev = e.prev
	e.next = nil
	e.prev = nil
	e.list = nil
	l.len--
}

// 将e移动到at后面
func (l *List) move(e, at *Element) {
	if e == at {
		return
	}
	// 先从e原来的位置移除
	e.prev.next = e.next
	e.next.prev = e.prev

	// 再插入到at后面
	e.prev = at
	e.next = at.next
	e.next.prev = e
	e.prev.next = e
}

// 删除e,返回e的值，e不能是空值
func (l *List) Remove(e *Element) any {
	if e.list == l {
		l.remove(e)
	}
	return e.Value
}
func (l *List) PushFront(value any) *Element {
	l.lazyInit()
	return l.insertValue(value, &l.root)
}

func (l *List) PushBack(value any) *Element {
	l.lazyInit()
	return l.insertValue(value, l.root.prev)
}

func (l *List) InsertBefore(value any, mark *Element) *Element {
	if mark.list != l {
		return nil
	}
	return l.insertValue(value, mark.prev)
}

func (l *List) InsertAfter(value any, mark *Element) *Element {
	if mark.list != l {
		return nil
	}
	return l.insertValue(value, mark)
}

func (l *List) MoveToFront(e *Element) {
	if e.list != l || l.root.next == e {
		return
	}
	l.move(e, &l.root)
}

func (l *List) MoveToBack(e *Element) {
	if e.list != l || l.root.prev == e {
		return
	}
	l.move(e, l.root.prev)
}
func (l *List) MoveBefore(e, mark *Element) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark.prev)
}

func (l *List) MoveAfter(e, mark *Element) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark)
}

// 将其他链表的所有元素移动到l的末尾
func (l *List) PushBackList(other *List) {
	l.lazyInit()
	for i, e := other.Len(), other.Front(); i > 0; i, e = i-1, e.Next() {
		l.insertValue(e.Value, l.root.prev)
	}
}

func (l *List) PushFrontList(other *List) {
	l.lazyInit()
	for i, e := other.Len(), other.Back(); i > 0; i, e = i-1, e.Prev() {
		l.insertValue(e.Value, &l.root)
	}
}

func (l *List) Range(f func(e *Element) bool) {
	for e := l.Front(); e != nil && f(e); e = e.Next() {
	}
}

func (l *List) Values() []any {
	values := make([]any, 0, l.Len())
	l.Range(func(e *Element) bool {
		values = append(values, e.Value)
		return true
	})
	return values
}
