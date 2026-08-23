package store

import (
	"database/sql"

	"task176-citeprop/internal/model"
)

// InsertVerdictWithPrev 写入一条编辑决定，并返回写入前最近一条决定
// （供争议检测：两位编辑相反裁决时该值为非空）。读-写在写锁内原子完成，
// 既避免把刚写入的本条当作“上一条”，也避免并发提交间的竞态。
func (s *Store) InsertVerdictWithPrev(v *model.EditorVerdict) (int64, *model.EditorVerdict, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, err := s.LatestVerdict(v.ImpactID)
	if err != nil {
		return 0, nil, err
	}
	res, err := s.db.Exec(
		`INSERT INTO verdicts(impact_id, editor, decision, note, created_at) VALUES(?,?,?,?,?)`,
		v.ImpactID, v.Editor, string(v.Decision), v.Note, v.CreatedAt)
	if err != nil {
		return 0, nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, nil, err
	}
	return id, prev, nil
}

// GetVerdictsByImpact 列出某影响的全部决定（可能有多条，含争议）。
func (s *Store) GetVerdictsByImpact(impactID int64) ([]*model.EditorVerdict, error) {
	rows, err := s.db.Query(`SELECT id, impact_id, editor, decision, note, created_at FROM verdicts WHERE impact_id=? ORDER BY id`, impactID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.EditorVerdict
	for rows.Next() {
		v, err := scanVerdict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// LatestVerdict 返回某影响最近一条决定（裁决基准）。
func (s *Store) LatestVerdict(impactID int64) (*model.EditorVerdict, error) {
	row := s.db.QueryRow(`SELECT id, impact_id, editor, decision, note, created_at FROM verdicts WHERE impact_id=? ORDER BY id DESC LIMIT 1`, impactID)
	return scanVerdict(row)
}

// HasContestedVerdict 判断某影响是否已被提出争议。
func (s *Store) HasContestedVerdict(impactID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM verdicts WHERE impact_id=? AND decision='contest'`, impactID).Scan(&n)
	return n > 0, err
}

// InsertDispute 保留争议：两位编辑对同一路径相反裁决时创建。
func (s *Store) InsertDispute(d *model.Dispute) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO disputes(impact_id, editor_a, editor_b, status, created_at) VALUES(?,?,?,?,?)`,
		d.ImpactID, d.EditorA, d.EditorB, string(d.Status), d.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ResolveDispute 关闭争议。
func (s *Store) ResolveDispute(id int64) error {
	_, err := s.db.Exec(`UPDATE disputes SET status='resolved' WHERE id=?`, id)
	return err
}

// GetOpenDisputes 列出全部未决争议。
func (s *Store) GetOpenDisputes() ([]*model.Dispute, error) {
	rows, err := s.db.Query(`SELECT id, impact_id, editor_a, editor_b, status, created_at FROM disputes WHERE status='open' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Dispute
	for rows.Next() {
		var d model.Dispute
		var status string
		if err := rows.Scan(&d.ID, &d.ImpactID, &d.EditorA, &d.EditorB, &status, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Status = model.DStatus(status)
		out = append(out, &d)
	}
	return out, rows.Err()
}

func scanVerdict(sc interface {
	Scan(dest ...any) error
}) (*model.EditorVerdict, error) {
	var v model.EditorVerdict
	var decision string
	if err := sc.Scan(&v.ID, &v.ImpactID, &v.Editor, &decision, &v.Note, &v.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	v.Decision = model.Decision(decision)
	return &v, nil
}
