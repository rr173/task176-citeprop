package store

import (
	"database/sql"
	"time"

	"task176-citeprop/internal/model"
)

// InsertImpact 插入一条影响；同运行下同断言唯一。
func (s *Store) InsertImpact(im *model.Impact) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO impacts(run_id, assertion_id, level, path_fingerprint, status, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?)`,
		im.RunID, im.AssertionID, string(im.Level), im.PathFinger, string(im.Status), im.CreatedAt, im.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetImpact 按 ID 查询影响。
func (s *Store) GetImpact(id int64) (*model.Impact, error) {
	row := s.db.QueryRow(`SELECT id, run_id, assertion_id, level, path_fingerprint, status, created_at, updated_at
		FROM impacts WHERE id=?`, id)
	return scanImpact(row)
}

// GetImpactsByRun 列出某运行的全部影响。
func (s *Store) GetImpactsByRun(runID int64) ([]*model.Impact, error) {
	rows, err := s.db.Query(`SELECT id, run_id, assertion_id, level, path_fingerprint, status, created_at, updated_at
		FROM impacts WHERE run_id=? ORDER BY id`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Impact
	for rows.Next() {
		im, err := scanImpact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

// GetImpactByRunAndAssertion 查询运行内指定断言的影响。
func (s *Store) GetImpactByRunAndAssertion(runID, assertionID int64) (*model.Impact, error) {
	row := s.db.QueryRow(`SELECT id, run_id, assertion_id, level, path_fingerprint, status, created_at, updated_at
		FROM impacts WHERE run_id=? AND assertion_id=?`, runID, assertionID)
	return scanImpact(row)
}

// ResolveImpact 将影响标记为已裁决。
func (s *Store) ResolveImpact(id int64, now time.Time) error {
	_, err := s.db.Exec(`UPDATE impacts SET status='resolved', updated_at=? WHERE id=?`, now, id)
	return err
}

// UpdateImpactLevel 更新影响的等级与路径指纹（多路径取最严重等级时使用）。
func (s *Store) UpdateImpactLevel(id int64, level model.Level, fp string, now time.Time) error {
	_, err := s.db.Exec(`UPDATE impacts SET level=?, path_fingerprint=?, updated_at=? WHERE id=?`,
		string(level), fp, now, id)
	return err
}

// InsertPathEdges 批量写入影响路径的边序列。
func (s *Store) InsertPathEdges(impactID int64, edges []model.PathEdge) error {
	for _, e := range edges {
		if _, err := s.db.Exec(`INSERT INTO impact_paths(impact_id, seq, edge_id) VALUES(?,?,?)`,
			impactID, e.Seq, e.EdgeID); err != nil {
			return err
		}
	}
	return nil
}

// GetPathEdges 读取影响路径的边序列。
func (s *Store) GetPathEdges(impactID int64) ([]model.PathEdge, error) {
	rows, err := s.db.Query(`SELECT seq, edge_id FROM impact_paths WHERE impact_id=? ORDER BY seq`, impactID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.PathEdge
	for rows.Next() {
		var e model.PathEdge
		if err := rows.Scan(&e.Seq, &e.EdgeID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func scanImpact(sc interface {
	Scan(dest ...any) error
}) (*model.Impact, error) {
	var im model.Impact
	var level, status string
	if err := sc.Scan(&im.ID, &im.RunID, &im.AssertionID, &level, &im.PathFinger, &status, &im.CreatedAt, &im.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	im.Level = model.Level(level)
	im.Status = model.IStatus(status)
	return &im, nil
}
