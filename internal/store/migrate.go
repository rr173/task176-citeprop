package store

// migrate 建立全部数据表与索引。迁移是幂等的：每次启动执行，
// 已存在的表被跳过，因此重启后既有数据完整保留。
func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			logical_id TEXT NOT NULL,
			fingerprint TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL,
			venue TEXT NOT NULL DEFAULT '',
			discipline TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			version_no INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_versions_logical ON versions(logical_id, version_no)`,
		`CREATE INDEX IF NOT EXISTS idx_versions_status ON versions(status)`,

		`CREATE TABLE IF NOT EXISTS assertions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL REFERENCES versions(id),
			claim_key TEXT NOT NULL,
			text TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			UNIQUE(version_id, claim_key)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_assertions_version ON assertions(version_id)`,
		`CREATE INDEX IF NOT EXISTS idx_assertions_status ON assertions(status)`,

		`CREATE TABLE IF NOT EXISTS citations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_assertion INTEGER NOT NULL REFERENCES assertions(id),
			target_assertion INTEGER NOT NULL REFERENCES assertions(id),
			relation TEXT NOT NULL,
			miscited INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			UNIQUE(source_assertion, target_assertion)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_citations_target ON citations(target_assertion)`,

		`CREATE TABLE IF NOT EXISTS corrections (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL REFERENCES versions(id),
			reason TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'opened',
			created_at DATETIME NOT NULL,
			completed_at DATETIME
		)`,
		`CREATE INDEX IF NOT EXISTS idx_corrections_version ON corrections(version_id)`,

		`CREATE TABLE IF NOT EXISTS propagation_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			correction_id INTEGER NOT NULL REFERENCES corrections(id),
			status TEXT NOT NULL DEFAULT 'queued',
			cursor_edge_id INTEGER NOT NULL DEFAULT 0,
			visited_edges INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			completed_at DATETIME
		)`,
		`CREATE INDEX IF NOT EXISTS idx_runs_correction ON propagation_runs(correction_id)`,

		`CREATE TABLE IF NOT EXISTS impacts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id INTEGER NOT NULL REFERENCES propagation_runs(id),
			assertion_id INTEGER NOT NULL REFERENCES assertions(id),
			level TEXT NOT NULL,
			path_fingerprint TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'open',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			UNIQUE(run_id, assertion_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_impacts_run ON impacts(run_id)`,

		`CREATE TABLE IF NOT EXISTS impact_paths (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			impact_id INTEGER NOT NULL REFERENCES impacts(id),
			seq INTEGER NOT NULL,
			edge_id INTEGER NOT NULL REFERENCES citations(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_paths_impact ON impact_paths(impact_id)`,

		`CREATE TABLE IF NOT EXISTS verdicts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			impact_id INTEGER NOT NULL REFERENCES impacts(id),
			editor TEXT NOT NULL,
			decision TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_verdicts_impact ON verdicts(impact_id)`,

		`CREATE TABLE IF NOT EXISTS disputes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			impact_id INTEGER NOT NULL REFERENCES impacts(id),
			editor_a TEXT NOT NULL,
			editor_b TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'open',
			created_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_disputes_impact ON disputes(impact_id)`,

		`CREATE TABLE IF NOT EXISTS notices (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			correction_id INTEGER NOT NULL REFERENCES corrections(id),
			status TEXT NOT NULL DEFAULT 'computing',
			snapshot_json TEXT NOT NULL DEFAULT '{}',
			version INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL,
			published_at DATETIME
		)`,
		`CREATE INDEX IF NOT EXISTS idx_notices_correction ON notices(correction_id)`,

		`CREATE TABLE IF NOT EXISTS subscriptions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subscriber TEXT NOT NULL,
			discipline TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_subscriptions_disc ON subscriptions(discipline)`,

		`CREATE TABLE IF NOT EXISTS digests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subscription_id INTEGER NOT NULL REFERENCES subscriptions(id),
			notice_id INTEGER NOT NULL REFERENCES notices(id),
			summary TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_digests_sub ON digests(subscription_id)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
