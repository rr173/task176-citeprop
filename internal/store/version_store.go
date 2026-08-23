package store

import (
	"database/sql"
	"time"

	"task176-citeprop/internal/model"
)

// InsertVersion 插入一个新版本并返回自增 ID。
func (s *Store) InsertVersion(v *model.LiteratureVersion) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO versions(logical_id, fingerprint, title, venue, discipline, status, version_no, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		v.LogicalID, v.Fingerprint, v.Title, v.Venue, v.Discipline, string(v.Status), v.VersionNo, v.CreatedAt, v.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateVersionStatus 更新版本状态与时间戳。
func (s *Store) UpdateVersionStatus(id int64, status model.VStatus, now time.Time) error {
	_, err := s.db.Exec(`UPDATE versions SET status=?, updated_at=? WHERE id=?`, string(status), now, id)
	return err
}

// GetVersion 按 ID 查询版本；不存在返回 (nil, nil)。
func (s *Store) GetVersion(id int64) (*model.LiteratureVersion, error) {
	row := s.db.QueryRow(`SELECT id, logical_id, fingerprint, title, venue, discipline, status, version_no, created_at, updated_at
		FROM versions WHERE id=?`, id)
	return scanVersion(row)
}

// GetVersionByFingerprint 按内容指纹查询版本（用于重复登记收敛）。
func (s *Store) GetVersionByFingerprint(fp string) (*model.LiteratureVersion, error) {
	row := s.db.QueryRow(`SELECT id, logical_id, fingerprint, title, venue, discipline, status, version_no, created_at, updated_at
		FROM versions WHERE fingerprint=?`, fp)
	return scanVersion(row)
}

// ListVersions 分页列出版本，可按状态过滤。
func (s *Store) ListVersions(status string, limit, offset int) ([]*model.LiteratureVersion, error) {
	q := `SELECT id, logical_id, fingerprint, title, venue, discipline, status, version_no, created_at, updated_at
		FROM versions`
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
	var out []*model.LiteratureVersion
	for rows.Next() {
		v, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// NextVersionNo 返回同一逻辑文献下最大版本号 + 1。
func (s *Store) NextVersionNo(logicalID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COALESCE(MIN(version_no),0) FROM versions WHERE logical_id=?`, logicalID).Scan(&n)
	return n + 1, err
}

func scanVersion(sc interface {
	Scan(dest ...any) error
}) (*model.LiteratureVersion, error) {
	var v model.LiteratureVersion
	var status string
	if err := sc.Scan(&v.ID, &v.LogicalID, &v.Fingerprint, &v.Title, &v.Venue, &v.Discipline, &status,
		&v.VersionNo, &v.CreatedAt, &v.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	v.Status = model.VStatus(status)
	return &v, nil
}
