package store

import (
	"database/sql"

	"task176-citeprop/internal/model"
)

// InsertCitation 插入引用边并返回自增 ID。
func (s *Store) InsertCitation(c *model.CitationEdge) (int64, error) {
	miscited := 0
	if c.Miscited {
		miscited = 1
	}
	res, err := s.db.Exec(
		`INSERT INTO citations(source_assertion, target_assertion, relation, miscited, created_at, updated_at)
		 VALUES(?,?,?,?,?,?)`,
		c.SourceAssertion, c.TargetAssertion, string(c.Relation), miscited, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetCitation 按 ID 查询引用边。
func (s *Store) GetCitation(id int64) (*model.CitationEdge, error) {
	row := s.db.QueryRow(`SELECT id, source_assertion, target_assertion, relation, miscited, created_at, updated_at
		FROM citations WHERE id=?`, id)
	return scanCitation(row)
}

// UpdateCitation 更新引用边的分类（重分类或标记误连）。
func (s *Store) UpdateCitation(c *model.CitationEdge) error {
	miscited := 0
	if c.Miscited {
		miscited = 1
	}
	_, err := s.db.Exec(`UPDATE citations SET relation=?, miscited=?, updated_at=? WHERE id=?`,
		string(c.Relation), miscited, c.UpdatedAt, c.ID)
	return err
}

// ListCitations 分页列出引用边，可按目标断言过滤。
func (s *Store) ListCitations(targetAssertion int64, limit, offset int) ([]*model.CitationEdge, error) {
	q := `SELECT id, source_assertion, target_assertion, relation, miscited, created_at, updated_at FROM citations`
	var args []any
	if targetAssertion > 0 {
		q += ` WHERE target_assertion=?`
		args = append(args, targetAssertion)
	}
	q += ` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.CitationEdge
	for rows.Next() {
		c, err := scanCitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// IncomingCitations 返回指向某断言的全部未误连引用边（影响传播的入边）。
func (s *Store) IncomingCitations(targetAssertion int64) ([]*model.CitationEdge, error) {
	rows, err := s.db.Query(`SELECT id, source_assertion, target_assertion, relation, miscited, created_at, updated_at
		FROM citations WHERE target_assertion=? AND miscited=0 ORDER BY id`, targetAssertion)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.CitationEdge
	for rows.Next() {
		c, err := scanCitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountCitationsByTarget 统计指向某断言的引用边数量。
func (s *Store) CountCitationsByTarget(targetAssertion int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM citations WHERE target_assertion=?`, targetAssertion).Scan(&n)
	return n, err
}

func scanCitation(sc interface {
	Scan(dest ...any) error
}) (*model.CitationEdge, error) {
	var c model.CitationEdge
	var relation string
	var miscited int
	if err := sc.Scan(&c.ID, &c.SourceAssertion, &c.TargetAssertion, &relation, &miscited, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	c.Relation = model.Relation(relation)
	c.Miscited = miscited == 1
	return &c, nil
}
