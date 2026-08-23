package citegraph

import (
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// EdgeManager 负责引用边的登记、重分类与误连标记。
type EdgeManager struct {
	st *store.Store
}

// NewEdgeManager 创建引用边管理器。
func NewEdgeManager(st *store.Store) *EdgeManager { return &EdgeManager{st: st} }

// Create 登记一条引用边。关系分类决定传播等级：
//
//	direct_support     → 结论待复核
//	method_dependency  → 复现实验待确认
//	background         → 仅提示
//	miscited           → 记录但不传播
func (m *EdgeManager) Create(sourceID, targetID int64, relation model.Relation) (*model.CitationEdge, error) {
	if !model.ValidRelation(relation) {
		return nil, model.ErrInvalid("非法引用关系分类")
	}
	now := time.Now()
	e := &model.CitationEdge{
		SourceAssertion: sourceID,
		TargetAssertion: targetID,
		Relation:        relation,
		Miscited:        relation == model.RMiscited,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	id, err := m.st.InsertCitation(e)
	if err != nil {
		return nil, model.AsDomain(err)
	}
	e.ID = id
	return e, nil
}

// Reclassify 重分类一条引用边。重分类不会改写已发布通告中的边分类快照。
func (m *EdgeManager) Reclassify(edgeID int64, relation model.Relation) (*model.CitationEdge, error) {
	if !model.ValidRelation(relation) {
		return nil, model.ErrInvalid("非法引用关系分类")
	}
	e, err := m.st.GetCitation(edgeID)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, model.ErrNotFound("引用边")
	}
	e.Relation = relation
	e.UpdatedAt = time.Now()
	if err := m.st.UpdateCitation(e); err != nil {
		return nil, err
	}
	return e, nil
}

// MarkMiscited 将引用边标记为误连。误连边从图快照中排除，
// 重算传播后受影响结论减少。
func (m *EdgeManager) MarkMiscited(edgeID int64, _ string) (*model.CitationEdge, error) {
	e, err := m.st.GetCitation(edgeID)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, model.ErrNotFound("引用边")
	}
	if e.Miscited {
		return e, nil // 幂等
	}
	e.Miscited = true
	e.Relation = model.RMiscited
	e.UpdatedAt = time.Now()
	if err := m.st.UpdateCitation(e); err != nil {
		return nil, err
	}
	return e, nil
}

// Get 查询引用边。
func (m *EdgeManager) Get(edgeID int64) (*model.CitationEdge, error) {
	e, err := m.st.GetCitation(edgeID)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, model.ErrNotFound("引用边")
	}
	return e, nil
}

// List 分页列出引用边，可按目标断言过滤。
func (m *EdgeManager) List(targetAssertion int64, limit, offset int) ([]*model.CitationEdge, error) {
	if limit <= 0 {
		limit = 50
	}
	return m.st.ListCitations(targetAssertion, limit, offset)
}
