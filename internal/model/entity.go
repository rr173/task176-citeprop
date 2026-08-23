// Package model 定义学术引文更正传播影响证明服务的核心实体与状态机。
package model

import "time"

// LiteratureVersion 表示一篇文献的一个版本。同一篇文献的不同版本
// 共享 logical ID，但每个版本拥有独立的指纹与状态。
type LiteratureVersion struct {
	ID          int64     `json:"id"`
	LogicalID   string    `json:"logical_id"`   // 文献逻辑标识（学科前缀 + 编号）
	Fingerprint string    `json:"fingerprint"`  // 版本内容指纹（SHA-256 十六进制）
	Title       string    `json:"title"`        // 文献标题
	Venue       string    `json:"venue"`        // 发表载体
	Discipline  string    `json:"discipline"`   // 所属学科
	Status      VStatus   `json:"status"`       // 版本状态
	VersionNo   int       `json:"version_no"`   // 版本号，从 1 递增
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Assertion 表示文献内部的一个语义断言（可被其他文献引用的最小单元）。
// 每条断言保存声明文本与来源版本，是影响传播的起点与终点。
type Assertion struct {
	ID        int64     `json:"id"`
	VersionID int64     `json:"version_id"`
	ClaimKey  string    `json:"claim_key"` // 版本内唯一键，如 C1/C2
	Text      string    `json:"text"`      // 断言声明文本
	Status    AStatus   `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CitationEdge 表示一条从 source 断言指向 target 断言的引用边。
// Relation 决定该引用在更正传播中的影响等级。
type CitationEdge struct {
	ID               int64     `json:"id"`
	SourceAssertion  int64     `json:"source_assertion"`
	TargetAssertion  int64     `json:"target_assertion"`
	Relation         Relation  `json:"relation"`
	Miscited         bool      `json:"miscited"` // 被编辑标记为误连后不再参与传播
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Correction 表示对某个已登记文献版本发布的一条更正事件。
// 更正会触发一次影响传播运行。
type Correction struct {
	ID          int64     `json:"id"`
	VersionID   int64     `json:"version_id"`
	Reason      string    `json:"reason"`
	Status      CStatus   `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// PropagationRun 表示一次影响传播运行。运行以游标记录进度，
// 重启后可从未完成位置继续遍历引用图。
type PropagationRun struct {
	ID           int64     `json:"id"`
	CorrectionID int64     `json:"correction_id"`
	Status       RStatus   `json:"status"`
	CursorEdgeID int64     `json:"cursor_edge_id"` // 上次处理的引用边
	VisitedEdges int       `json:"visited_edges"`
	CreatedAt    time.Time `json:"created_at"`
	CompletedAt  time.Time `json:"completed_at,omitempty"`
}

// Impact 表示传播运行发现的一条影响：某个断言受到更正波及，
// 并被赋予一个影响等级与一条可审计的路径证据。
type Impact struct {
	ID          int64     `json:"id"`
	RunID       int64     `json:"run_id"`
	AssertionID int64     `json:"assertion_id"`
	Level       Level     `json:"level"`
	PathFinger  string    `json:"path_fingerprint"` // 路径证据指纹
	Status      IStatus   `json:"status"`           // open / resolved
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PathEdge 表示影响路径中的一步：一条被遍历的引用边。
type PathEdge struct {
	Seq    int64 `json:"seq"`
	EdgeID int64 `json:"edge_id"`
}

// EditorVerdict 表示编辑对某条影响作出的决定。
// 决定为 confirm（确认影响）、miscite（标记误连）或 contest（提出争议）。
type EditorVerdict struct {
	ID        int64     `json:"id"`
	ImpactID  int64     `json:"impact_id"`
	Editor    string    `json:"editor"`
	Decision  Decision  `json:"decision"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// Dispute 表示两位编辑对同一路径作出相反裁决时保留的争议。
type Dispute struct {
	ID        int64     `json:"id"`
	ImpactID  int64     `json:"impact_id"`
	EditorA   string    `json:"editor_a"`
	EditorB   string    `json:"editor_b"`
	CreatedAt time.Time `json:"created_at"`
	Status    DStatus   `json:"status"`
}

// ImpactNotice 表示一份影响通告。通告冻结生成时的边分类与影响清单，
// 已发布通告不会被后续新增引用改写，新引用只进入下一版通告。
type ImpactNotice struct {
	ID            int64     `json:"id"`
	CorrectionID  int64     `json:"correction_id"`
	Status        NStatus   `json:"status"`
	SnapshotJSON  string    `json:"snapshot_json"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
	PublishedAt   time.Time `json:"published_at,omitempty"`
}

// Subscription 表示一条影响订阅：订阅者关注某学科与文献集合，
// 更正发布后可生成摘要。
type Subscription struct {
	ID         int64     `json:"id"`
	Subscriber string    `json:"subscriber"`
	Discipline string    `json:"discipline"`
	CreatedAt  time.Time `json:"created_at"`
}

// Digest 表示一份订阅摘要：汇总某订阅者关注的通告与影响数量。
type Digest struct {
	ID             int64     `json:"id"`
	SubscriptionID int64     `json:"subscription_id"`
	NoticeID       int64     `json:"notice_id"`
	Summary        string    `json:"summary"`
	CreatedAt      time.Time `json:"created_at"`
}
