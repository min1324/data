package lists

// 双向链表
type Element[T any] struct {
	prev, next *Element[T] // 前一个和后一个元素
	list       *List[T]    // 元素所属的链表
	Value      T           // 元素的值
}

func (e *Element[T]) Next() *Element[T] {
	if p := e.next; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

func (e *Element[T]) Prev() *Element[T] {
	if p := e.prev; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

type List[T any] struct {
	root Element[T]
	len  int
}

func (l *List[T]) Init() *List[T] {
	l.root.next = &l.root
	l.root.prev = &l.root
	l.len = 0
	return l
}
func New[T any]() *List[T] {
	return new(List[T]).Init()
}

func (l *List[T]) lazyInit() {
	if l.root.next == nil {
		l.Init()
	}
}

func (l *List[T]) Len() int {
	return l.len
}

func (l *List[T]) Front() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}

func (l *List[T]) Back() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}

// 把e插入到at的后面,返回e
func (l *List[T]) insertAt(e, at *Element[T]) *Element[T] {
	e.prev = at
	e.next = at.next
	e.next.prev = e
	e.prev.next = e
	e.list = l
	l.len++
	return e
}

func (l *List[T]) insertValue(value T, at *Element[T]) *Element[T] {
	return l.insertAt(&Element[T]{Value: value}, at)
}

func (l *List[T]) remove(e *Element[T]) {
	e.prev.next = e.next
	e.next.prev = e.prev
	e.next = nil
	e.prev = nil
	e.list = nil
	l.len--
}

// 将e移动到at后面
func (l *List[T]) move(e, at *Element[T]) {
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
func (l *List[T]) Remove(e *Element[T]) any {
	if e.list == l {
		l.remove(e)
	}
	return e.Value
}
func (l *List[T]) PushFront(value T) *Element[T] {
	l.lazyInit()
	return l.insertValue(value, &l.root)
}

func (l *List[T]) PushBack(value T) *Element[T] {
	l.lazyInit()
	return l.insertValue(value, l.root.prev)
}

func (l *List[T]) InsertBefore(value T, mark *Element[T]) *Element[T] {
	if mark.list != l {
		return nil
	}
	return l.insertValue(value, mark.prev)
}

func (l *List[T]) InsertAfter(value T, mark *Element[T]) *Element[T] {
	if mark.list != l {
		return nil
	}
	return l.insertValue(value, mark)
}

func (l *List[T]) MoveToFront(e *Element[T]) {
	if e.list != l || l.root.next == e {
		return
	}
	l.move(e, &l.root)
}

func (l *List[T]) MoveToBack(e *Element[T]) {
	if e.list != l || l.root.prev == e {
		return
	}
	l.move(e, l.root.prev)
}
func (l *List[T]) MoveBefore(e, mark *Element[T]) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark.prev)
}

func (l *List[T]) MoveAfter(e, mark *Element[T]) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark)
}

// 将其他链表的所有元素移动到l的末尾
func (l *List[T]) PushBackList(other *List[T]) {
	l.lazyInit()
	for i, e := other.Len(), other.Front(); i > 0; i, e = i-1, e.Next() {
		l.insertValue(e.Value, l.root.prev)
	}
}

func (l *List[T]) PushFrontList(other *List[T]) {
	l.lazyInit()
	for i, e := other.Len(), other.Back(); i > 0; i, e = i-1, e.Prev() {
		l.insertValue(e.Value, &l.root)
	}
}

func (l *List[T]) Range(f func(e *Element[T]) bool) {
	for e := l.Front(); e != nil && f(e); e = e.Next() {
	}
}

func (l *List[T]) Values() []T {
	values := make([]T, 0, l.Len())
	l.Range(func(e *Element[T]) bool {
		values = append(values, e.Value)
		return true
	})
	return values
}
