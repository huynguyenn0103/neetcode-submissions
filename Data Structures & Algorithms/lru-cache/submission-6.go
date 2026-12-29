type Node struct {
	key int
	val int
	next *Node
	prev *Node
}

type LinkedList struct {
	head *Node
	tail *Node
}

func NewList() LinkedList{
	return LinkedList{}
}

func (l *LinkedList) Append(newNode *Node){
	if l.head == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.next = newNode
		newNode.prev = l.tail
		l.tail = newNode
	}
}

func (l *LinkedList) RemoveHead() *Node{
	tmp := l.head
	if l.head.next == nil {
		l.head = nil
		l.tail = nil
	} else {
		l.head = l.head.next
		l.head.prev = nil
		tmp.next = nil
	}
	return tmp
}

func (l *LinkedList) RemoveNode(target *Node) {
	if l.head == target{
		l.RemoveHead()
	} else if l.tail == target{
		l.tail = l.tail.prev
		l.tail.next = nil
		target.prev = nil
	} else {
		target.prev.next = target.next
		target.next.prev = target.prev
		target.next = nil
		target.prev = nil
	}
}

type LRUCache struct {
    linkedList LinkedList
	mapNodeByKey map[int]*Node
	capacity int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		linkedList: NewList(),
		mapNodeByKey: make(map[int]*Node),
		capacity: capacity,
	}
}

func (this *LRUCache) Get(key int) int {
    if node, existed := this.mapNodeByKey[key]; existed {
		this.linkedList.RemoveNode(node)
		this.linkedList.Append(node)
		return node.val
	} else {
		return -1
	}
}

func (this *LRUCache) Put(key int, value int) {	
	if node, existed := this.mapNodeByKey[key]; existed{
		node.val = value
		this.linkedList.RemoveNode(node)
		this.linkedList.Append(node)
	} else {
    	size := len(this.mapNodeByKey)
		newNode := &Node{key: key, val: value}
		
		if size == this.capacity{
			removeNode := this.linkedList.RemoveHead()
			delete(this.mapNodeByKey, removeNode.key)
		}
		this.mapNodeByKey[key] = newNode
		this.linkedList.Append(newNode)
	}
}
