package store

// migrate 建表迁移。所有表在打开数据库时创建，幂等可重入。
func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS cores (
			id             TEXT PRIMARY KEY,
			name           TEXT NOT NULL UNIQUE,
			site           TEXT NOT NULL,
			top_depth_cm   REAL NOT NULL,
			bottom_depth_cm REAL NOT NULL,
			status         TEXT NOT NULL DEFAULT 'registered',
			created_at     TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS slices (
			id             TEXT PRIMARY KEY,
			core_id        TEXT NOT NULL REFERENCES cores(id),
			seq            INTEGER NOT NULL,
			top_depth_cm   REAL NOT NULL,
			bottom_depth_cm REAL NOT NULL,
			thickness_cm   REAL NOT NULL,
			status         TEXT NOT NULL DEFAULT 'pending',
			received_at    TEXT,
			created_at     TEXT NOT NULL,
			UNIQUE(core_id, seq),
			UNIQUE(core_id, top_depth_cm, bottom_depth_cm)
		)`,

		`CREATE TABLE IF NOT EXISTS observations (
			id             TEXT PRIMARY KEY,
			slice_id       TEXT NOT NULL REFERENCES slices(id),
			bubble_count   INTEGER NOT NULL,
			density_g_cm3  REAL NOT NULL,
			gas_volume_ml  REAL NOT NULL,
			pressure_mbar  REAL NOT NULL,
			temp_c         REAL NOT NULL,
			fingerprint    TEXT NOT NULL UNIQUE,
			created_at     TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS age_markers (
			id             TEXT PRIMARY KEY,
			core_id        TEXT NOT NULL REFERENCES cores(id),
			depth_cm       REAL NOT NULL,
			age_ka         REAL NOT NULL,
			age_lower_ka   REAL NOT NULL,
			age_upper_ka   REAL NOT NULL,
			source         TEXT NOT NULL,
			status         TEXT NOT NULL DEFAULT 'candidate',
			created_at     TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS chronology_profiles (
			id            TEXT PRIMARY KEY,
			core_id       TEXT NOT NULL REFERENCES cores(id),
			version       INTEGER NOT NULL,
			status        TEXT NOT NULL DEFAULT 'pending',
			params        TEXT NOT NULL,
			created_at    TEXT NOT NULL,
			published_at  TEXT,
			UNIQUE(core_id, version)
		)`,

		`CREATE TABLE IF NOT EXISTS layer_estimates (
			id             TEXT PRIMARY KEY,
			profile_id     TEXT NOT NULL REFERENCES chronology_profiles(id),
			slice_id       TEXT NOT NULL,
			seq            INTEGER NOT NULL,
			depth_top_cm   REAL NOT NULL,
			depth_bottom_cm REAL NOT NULL,
			age_min_ka     REAL NOT NULL,
			age_max_ka     REAL NOT NULL,
			rate_cm_ka     REAL NOT NULL,
			uncertainty_ka REAL NOT NULL,
			monotonic_ok   INTEGER NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS conflicts (
			id             TEXT PRIMARY KEY,
			profile_id     TEXT NOT NULL REFERENCES chronology_profiles(id),
			conflict_type  TEXT NOT NULL,
			blocking       INTEGER NOT NULL,
			description    TEXT NOT NULL,
			slice_ids      TEXT NOT NULL,
			marker_ids     TEXT NOT NULL,
			detail_json    TEXT NOT NULL,
			created_at     TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS exclusion_entries (
			id             TEXT PRIMARY KEY,
			profile_id     TEXT NOT NULL REFERENCES chronology_profiles(id),
			slice_id       TEXT NOT NULL,
			reason         TEXT NOT NULL,
			frozen_at      TEXT NOT NULL,
			UNIQUE(profile_id, slice_id)
		)`,

		`CREATE TABLE IF NOT EXISTS inference_tasks (
			id             TEXT PRIMARY KEY,
			profile_id     TEXT NOT NULL REFERENCES chronology_profiles(id),
			status         TEXT NOT NULL DEFAULT 'queued',
			params         TEXT NOT NULL,
			resume_state   TEXT NOT NULL DEFAULT '{}',
			started_at     TEXT,
			finished_at    TEXT,
			error          TEXT
		)`,

		`CREATE INDEX IF NOT EXISTS idx_slices_core ON slices(core_id)`,
		`CREATE INDEX IF NOT EXISTS idx_obs_slice ON observations(slice_id)`,
		`CREATE INDEX IF NOT EXISTS idx_markers_core ON age_markers(core_id)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_core ON chronology_profiles(core_id)`,
		`CREATE INDEX IF NOT EXISTS idx_layers_profile ON layer_estimates(profile_id)`,
		`CREATE INDEX IF NOT EXISTS idx_conflicts_profile ON conflicts(profile_id)`,
		`CREATE INDEX IF NOT EXISTS idx_excl_profile ON exclusion_entries(profile_id)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_profile ON inference_tasks(profile_id)`,
	}

	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
