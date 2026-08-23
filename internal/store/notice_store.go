package store

import (
	"database/sql"
	"time"

	"task176-citeprop/internal/model"
)

// InsertNotice 插入一份通告。
func (s *Store) InsertNotice(n *model.ImpactNotice) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO notices(correction_id, status, snapshot_json, version, created_at, published_at) VALUES(?,?,?,?,?,?)`,
		n.CorrectionID, string(n.Status), n.SnapshotJSON, n.Version, n.CreatedAt, n.PublishedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetNotice 按 ID 查询通告。
func (s *Store) GetNotice(id int64) (*model.ImpactNotice, error) {
	row := s.db.QueryRow(`SELECT id, correction_id, status, snapshot_json, version, created_at, published_at FROM notices WHERE id=?`, id)
	return scanNotice(row)
}

// GetNoticesByCorrection 列出某更正的全部通告版本（新版本不改写旧版本）。
func (s *Store) GetNoticesByCorrection(correctionID int64) ([]*model.ImpactNotice, error) {
	rows, err := s.db.Query(`SELECT id, correction_id, status, snapshot_json, version, created_at, published_at
		FROM notices WHERE correction_id=? ORDER BY version`, correctionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ImpactNotice
	for rows.Next() {
		n, err := scanNotice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// LatestNotice 返回某更正最新一版通告。
func (s *Store) LatestNotice(correctionID int64) (*model.ImpactNotice, error) {
	row := s.db.QueryRow(`SELECT id, correction_id, status, snapshot_json, version, created_at, published_at
		FROM notices WHERE correction_id=? ORDER BY version DESC LIMIT 1`, correctionID)
	return scanNotice(row)
}

// UpdateNoticeStatus 更新通告状态（待确认 → 已发布 / 已替代）。
func (s *Store) UpdateNoticeStatus(id int64, status model.NStatus, publishedAt *time.Time) error {
	if publishedAt == nil {
		_, err := s.db.Exec(`UPDATE notices SET status=? WHERE id=?`, string(status), id)
		return err
	}
	_, err := s.db.Exec(`UPDATE notices SET status=?, published_at=? WHERE id=?`, string(status), *publishedAt, id)
	return err
}

// SupersedeNotice 将指定通告标记为已替代。
// 快照内容保持不变；只是让最新版本通告接替旧版本的状态角色。
func (s *Store) SupersedeNotice(id int64) error {
	_, err := s.db.Exec(`UPDATE notices SET status=? WHERE id=?`, string(model.NSuperseded), id)
	return err
}

func scanNotice(sc interface {
	Scan(dest ...any) error
}) (*model.ImpactNotice, error) {
	var n model.ImpactNotice
	var status string
	var published sql.NullTime
	if err := sc.Scan(&n.ID, &n.CorrectionID, &status, &n.SnapshotJSON, &n.Version, &n.CreatedAt, &published); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	n.Status = model.NStatus(status)
	if published.Valid {
		n.PublishedAt = published.Time
	}
	return &n, nil
}

// InsertSubscription 创建订阅并返回自增 ID。
func (s *Store) InsertSubscription(sub *model.Subscription) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO subscriptions(subscriber, discipline, created_at) VALUES(?,?,?)`,
		sub.Subscriber, sub.Discipline, sub.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetSubscription 按 ID 查询订阅。
func (s *Store) GetSubscription(id int64) (*model.Subscription, error) {
	row := s.db.QueryRow(`SELECT id, subscriber, discipline, created_at FROM subscriptions WHERE id=?`, id)
	var sub model.Subscription
	if err := row.Scan(&sub.ID, &sub.Subscriber, &sub.Discipline, &sub.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionsByDiscipline 按学科列出订阅。
func (s *Store) GetSubscriptionsByDiscipline(discipline string) ([]*model.Subscription, error) {
	rows, err := s.db.Query(`SELECT id, subscriber, discipline, created_at FROM subscriptions WHERE discipline=? ORDER BY id`, discipline)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(&sub.ID, &sub.Subscriber, &sub.Discipline, &sub.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &sub)
	}
	return out, rows.Err()
}

// InsertDigest 写入一份摘要。
func (s *Store) InsertDigest(d *model.Digest) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO digests(subscription_id, notice_id, summary, created_at) VALUES(?,?,?,?)`,
		d.SubscriptionID, d.NoticeID, d.Summary, d.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetDigestsBySubscription 列出某订阅的摘要。
func (s *Store) GetDigestsBySubscription(subscriptionID int64) ([]*model.Digest, error) {
	rows, err := s.db.Query(`SELECT id, subscription_id, notice_id, summary, created_at FROM digests WHERE subscription_id=? ORDER BY id DESC`, subscriptionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Digest
	for rows.Next() {
		var d model.Digest
		if err := rows.Scan(&d.ID, &d.SubscriptionID, &d.NoticeID, &d.Summary, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &d)
	}
	return out, rows.Err()
}

// CountImpactsByLevel 统计某运行下各影响等级数量（用于摘要与统计）。
func (s *Store) CountImpactsByLevel(runID int64) (map[model.Level]int, error) {
	rows, err := s.db.Query(`SELECT level, COUNT(*) FROM impacts WHERE run_id=? GROUP BY level`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.Level]int{}
	for rows.Next() {
		var level string
		var n int
		if err := rows.Scan(&level, &n); err != nil {
			return nil, err
		}
		out[model.Level(level)] = n
	}
	return out, rows.Err()
}
