package nodelist

type NodeList[T any] struct {
	data T
	next *NodeList[T]
}
