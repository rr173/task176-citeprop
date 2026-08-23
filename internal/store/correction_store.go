package store

import (
	"database/sql"
	"time"

	"task176-citeprop/internal/model"
)

// InsertCorrection 插入更正事件并返回自增 ID。
func (s *Store) InsertCorrection(c *model.Correction) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO corrections(version_id, reason, status, created_at, completed_at) VALUES(?,?,?,?,?)`,
		c.VersionID, c.Reason, string(c.Status), c.CreatedAt, c.CompletedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetCorrection 按 ID 查询更正。
func (s *Store) GetCorrection(id int64) (*model.Correction, error) {
	row := s.db.QueryRow(`SELECT id, version_id, reason, status, created_at, completed_at FROM corrections WHERE id=?`, id)
	var c model.Correction
	var status string
	var completed sql.NullTime
	if err := row.Scan(&c.ID, &c.VersionID, &c.Reason, &status, &c.CreatedAt, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	c.Status = model.CStatus(status)
	if completed.Valid {
		c.CompletedAt = completed.Time
	}
	return &c, nil
}

// UpdateCorrectionStatus 更新更正状态。
func (s *Store) UpdateCorrectionStatus(id int64, status model.CStatus, completedAt *time.Time) error {
	if completedAt == nil {
		_, err := s.db.Exec(`UPDATE corrections SET status=? WHERE id=?`, string(status), id)
		return err
	}
	_, err := s.db.Exec(`UPDATE corrections SET status=?, completed_at=? WHERE id=?`, string(status), *completedAt, id)
	return err
}

// ListCorrections 分页列出更正事件。
func (s *Store) ListCorrections(limit, offset int) ([]*model.Correction, error) {
	rows, err := s.db.Query(`SELECT id, version_id, reason, status, created_at, completed_at FROM corrections ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Correction
	for rows.Next() {
		var c model.Correction
		var status string
		var completed sql.NullTime
		if err := rows.Scan(&c.ID, &c.VersionID, &c.Reason, &status, &c.CreatedAt, &completed); err != nil {
			return nil, err
		}
		c.Status = model.CStatus(status)
		if completed.Valid {
			c.CompletedAt = completed.Time
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

// InsertRun 插入传播运行并返回自增 ID。
func (s *Store) InsertRun(r *model.PropagationRun) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO propagation_runs(correction_id, status, cursor_edge_id, visited_edges, created_at, completed_at)
		 VALUES(?,?,?,?,?,?)`,
		r.CorrectionID, string(r.Status), r.CursorEdgeID, r.VisitedEdges, r.CreatedAt, r.CompletedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetRun 按 ID 查询传播运行。
func (s *Store) GetRun(id int64) (*model.PropagationRun, error) {
	row := s.db.QueryRow(`SELECT id, correction_id, status, cursor_edge_id, visited_edges, created_at, completed_at FROM propagation_runs WHERE id=?`, id)
	var r model.PropagationRun
	var status string
	var completed sql.NullTime
	if err := row.Scan(&r.ID, &r.CorrectionID, &status, &r.CursorEdgeID, &r.VisitedEdges, &r.CreatedAt, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	r.Status = model.RStatus(status)
	if completed.Valid {
		r.CompletedAt = completed.Time
	}
	return &r, nil
}

// UpdateRunProgress 持久化传播游标：记录已处理到哪条边。
// 服务重启后从未完成位置继续，保证图遍历不丢不重。
func (s *Store) UpdateRunProgress(id int64, status model.RStatus, cursorEdgeID int64, visitedEdges int, completedAt *time.Time) error {
	if completedAt == nil {
		_, err := s.db.Exec(`UPDATE propagation_runs SET status=?, cursor_edge_id=?, visited_edges=? WHERE id=?`,
			string(status), cursorEdgeID, visitedEdges, id)
		return err
	}
	_, err := s.db.Exec(`UPDATE propagation_runs SET status=?, cursor_edge_id=?, visited_edges=?, completed_at=? WHERE id=?`,
		string(status), cursorEdgeID, visitedEdges, *completedAt, id)
	return err
}

// GetIncompleteRuns 返回所有尚未完成的传播运行（用于重启恢复）。
// “未完成”指状态不是 completed：包括 queued / computing / aborted，
// 重启后 ResumeIncomplete 必须能取到这些运行并续跑。
func (s *Store) GetIncompleteRuns() ([]*model.PropagationRun, error) {
	rows, err := s.db.Query(`SELECT id, correction_id, status, cursor_edge_id, visited_edges, created_at, completed_at
		FROM propagation_runs WHERE status != 'completed' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.PropagationRun
	for rows.Next() {
		var r model.PropagationRun
		var status string
		var completed sql.NullTime
		if err := rows.Scan(&r.ID, &r.CorrectionID, &status, &r.CursorEdgeID, &r.VisitedEdges, &r.CreatedAt, &completed); err != nil {
			return nil, err
		}
		r.Status = model.RStatus(status)
		if completed.Valid {
			r.CompletedAt = completed.Time
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}
