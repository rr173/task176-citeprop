package store

import (
	"database/sql"
	"time"

	"task176-citeprop/internal/model"
)

// InsertAssertion 插入断言并返回自增 ID。
func (s *Store) InsertAssertion(a *model.Assertion) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO assertions(version_id, claim_key, text, status, created_at, updated_at)
		 VALUES(?,?,?,?,?,?)`,
		a.VersionID, a.ClaimKey, a.Text, string(a.Status), a.CreatedAt, a.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetAssertion 按 ID 查询断言。
func (s *Store) GetAssertion(id int64) (*model.Assertion, error) {
	row := s.db.QueryRow(`SELECT id, version_id, claim_key, text, status, created_at, updated_at
		FROM assertions WHERE id=?`, id)
	return scanAssertion(row)
}

// GetAssertionsByVersion 列出某版本下的全部断言。
func (s *Store) GetAssertionsByVersion(versionID int64) ([]*model.Assertion, error) {
	rows, err := s.db.Query(`SELECT id, version_id, claim_key, text, status, created_at, updated_at
		FROM assertions WHERE version_id=? ORDER BY id`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Assertion
	for rows.Next() {
		a, err := scanAssertion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// UpdateAssertionStatus 更新断言状态。
func (s *Store) UpdateAssertionStatus(id int64, status model.AStatus, now time.Time) error {
	_, err := s.db.Exec(`UPDATE assertions SET status=?, updated_at=? WHERE id=?`, string(status), now, id)
	return err
}

// ListAssertions 分页列出断言，可按状态过滤。
func (s *Store) ListAssertions(status string, limit, offset int) ([]*model.Assertion, error) {
	q := `SELECT id, version_id, claim_key, text, status, created_at, updated_at FROM assertions`
	var args []any
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	q += ` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Assertion
	for rows.Next() {
		a, err := scanAssertion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountAssertionsByVersion 返回某版本下的断言数量。
func (s *Store) CountAssertionsByVersion(versionID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM assertions WHERE version_id=?`, versionID).Scan(&n)
	return n, err
}

func scanAssertion(sc interface {
	Scan(dest ...any) error
}) (*model.Assertion, error) {
	var a model.Assertion
	var status string
	if err := sc.Scan(&a.ID, &a.VersionID, &a.ClaimKey, &a.Text, &status, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	a.Status = model.AStatus(status)
	return &a, nil
}
