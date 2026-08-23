package propagate

import "task176-citeprop/internal/model"

// workItem 是传播队列中的一个工作单元：一个待扩展的断言，
// 携带到达它的路径证据与传播根断言（被更正断言）。
type workItem struct {
	assertionID int64
	rootID      int64
	path        []model.PathEdge
}

// workQueue 是影响传播的 BFS 队列。
type workQueue struct {
	items []workItem
}

func newWorkQueue() *workQueue { return &workQueue{} }

// push 入队。
func (q *workQueue) push(assertionID, rootID int64, path []model.PathEdge) {
	q.items = append(q.items, workItem{assertionID: assertionID, rootID: rootID, path: path})
}

// pop 出队；空队列返回 ok=false。
func (q *workQueue) pop() (workItem, bool) {
	if len(q.items) == 0 {
		return workItem{}, false
	}
	it := q.items[0]
	q.items = q.items[1:]
	return it, true
}

// empty 判断队列是否为空。
func (q *workQueue) empty() bool { return len(q.items) == 0 }

// size 返回队列长度。
func (q *workQueue) size() int { return len(q.items) }
