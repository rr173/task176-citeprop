package citegraph

// CycleDetector 负责在遍历中检测引用环并以“已访问边集”截断，
// 避免自引用环导致的无限传播。截断行为会被记录并显式说明。
type CycleDetector struct {
	visited map[int64]bool // 已访问的边 ID 集合
	cycle   int            // 被截断的环数量
}

// NewCycleDetector 创建环检测器。
func NewCycleDetector() *CycleDetector {
	return &CycleDetector{visited: map[int64]bool{}}
}

// Visit 尝试访问一条边。若该边已在已访问集合中，返回 false 表示
// 构成环并被截断；否则标记访问并返回 true。
func (c *CycleDetector) Visit(edgeID int64) bool {
	if c.visited[edgeID] {
		c.cycle++
		return false
	}
	c.visited[edgeID] = true
	return true
}

// Visited 返回已访问边数量。
func (c *CycleDetector) Visited() int { return len(c.visited) }

// CycleCount 返回被截断的环数量。
func (c *CycleDetector) CycleCount() int { return c.cycle }

// Truncated 判断遍历是否发生过环截断。
func (c *CycleDetector) Truncated() bool { return c.cycle > 0 }

// Reset 清空状态（供复用）。
func (c *CycleDetector) Reset() {
	c.visited = map[int64]bool{}
	c.cycle = 0
}
