package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListReverse(l *List) {
	var a *NodeL = nil
	swp := l.Head
	var b *NodeL = nil

	for swp != nil {
		b = swp.Next
		swp.Next = a
		a = swp
		swp = b
	}
	l.Head = a
}
