package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"litepan/internal/domain"
)

// ConfigModel 用于 AutoMigrate
type ConfigModel struct {
	Key       string `gorm:"primaryKey;column:key;size:191"`
	Value     string `gorm:"column:value"`
	UpdatedAt string `gorm:"column:updated_at"`
}

func (ConfigModel) TableName() string { return "configs" }

// 上游 StrmRun/StrmRunEntry 领域结构不含外键字段，迁移模型单独补齐。
type strmRunModel struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	TaskID     int64  `gorm:"not null;index:idx_strm_runs_task,priority:1"`
	Source     string `gorm:"not null"`
	Mode       string `gorm:"not null"`
	ScanMode   string `gorm:"not null"`
	Status     string `gorm:"type:varchar(32);not null;default:running"`
	StartedAt  string `gorm:"not null"`
	FinishedAt string `gorm:"type:varchar(191);not null;default:''"`
	Reason     string `gorm:"type:varchar(191);not null;default:''"`
	Scanned    int64  `gorm:"not null;default:0"`
}

func (strmRunModel) TableName() string { return "strm_runs" }

type strmRunEntryModel struct {
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	RunID        int64  `gorm:"not null;index:idx_strm_run_entries_action,priority:1;index:idx_strm_run_entries_run,priority:1"`
	Action       string `gorm:"type:varchar(64);not null;index:idx_strm_run_entries_action,priority:2"`
	Kind         string `gorm:"not null"`
	Path         string `gorm:"not null"`
	PreviousPath string `gorm:"not null"`
	Reason       string `gorm:"not null"`
}

func (strmRunEntryModel) TableName() string { return "strm_run_entries" }

type schemaMigrationModel struct {
	Version   int    `gorm:"primaryKey"`
	AppliedAt string `gorm:"column:applied_at"`
}

func (schemaMigrationModel) TableName() string { return "schema_migrations" }

// Migrate 以 GORM AutoMigrate 兼容 SQLite/MySQL，并补齐上游 SQL 迁移中的
// 一次性数据转换。schema_migrations 用于记录已完成的转换版本。
func (db *DB) Migrate(ctx context.Context) error {
	models := []interface{}{
		&domain.Account{},
		&domain.AuthState{},
		&ConfigModel{},
		&domain.Notification{},
		&domain.StrmTask{},
		&domain.StrmBranch{},
		&strmRunModel{},
		&strmRunEntryModel{},
		&domain.ApiKey{},
		&domain.UploadTaskRecord{},
		&domain.MediaOrganizeTask{},
		&domain.FuseMount{},
		&domain.CacheRetentionTask{},
		&domain.AutomationRule{},
		&domain.AutomationRun{},
		&domain.OfflineDownloadTaskRecord{},
		&domain.StrmDirCacheEntry{},
		&domain.QuarkTVBinding{},
		&schemaMigrationModel{},
	}
	if err := db.GormDB.WithContext(ctx).AutoMigrate(models...); err != nil {
		return err
	}

	// AutoMigrate 给旧表新增列时不一定带默认值，回填上游 SQL 迁移的默认语义。
	for _, stmt := range []string{
		`UPDATE cloud_accounts SET created_at = CURRENT_TIMESTAMP WHERE created_at IS NULL`,
		`UPDATE cloud_accounts SET updated_at = CURRENT_TIMESTAMP WHERE updated_at IS NULL`,
		`UPDATE notifications SET account_id = 0 WHERE account_id IS NULL`,
		`UPDATE notifications SET ref_id = 0 WHERE ref_id IS NULL`,
		`UPDATE notifications SET is_read = 0 WHERE is_read IS NULL`,
		`UPDATE account_auth_states SET active_attempts = 0 WHERE active_attempts IS NULL`,
		`UPDATE account_auth_states SET passive_attempts = 0 WHERE passive_attempts IS NULL`,
		`UPDATE account_auth_states SET denied_attempts = 0 WHERE denied_attempts IS NULL`,
		`UPDATE strm_tasks SET scanned_count = 0 WHERE scanned_count IS NULL`,
		`UPDATE strm_tasks SET generated_count = 0 WHERE generated_count IS NULL`,
		`UPDATE strm_tasks SET updated_count = 0 WHERE updated_count IS NULL`,
		`UPDATE strm_tasks SET removed_count = 0 WHERE removed_count IS NULL`,
		`UPDATE strm_tasks SET initial_scan_done = 0 WHERE initial_scan_done IS NULL`,
		`UPDATE strm_remote_dir_cache SET ancestor_ids = '[]' WHERE ancestor_ids IS NULL OR ancestor_ids = ''`,
		`UPDATE cache_retention_tasks SET file_count = 0 WHERE file_count IS NULL`,
		`UPDATE cache_retention_tasks SET last_duration_ms = 0 WHERE last_duration_ms IS NULL`,
		`UPDATE cache_retention_tasks SET last_api_calls = 0 WHERE last_api_calls IS NULL`,
		`UPDATE cache_retention_tasks SET last_skip_calls = 0 WHERE last_skip_calls IS NULL`,
		`UPDATE cache_retention_tasks SET last_scanned_dirs = 0 WHERE last_scanned_dirs IS NULL`,
		`UPDATE strm_branches SET created_at = CURRENT_TIMESTAMP WHERE created_at IS NULL`,
		`UPDATE strm_branches SET updated_at = CURRENT_TIMESTAMP WHERE updated_at IS NULL`,
		`UPDATE automation_runs SET result_json = '{}' WHERE result_json IS NULL`,
		`UPDATE cache_retention_tasks SET last_refresh_status = '' WHERE last_refresh_status IS NULL`,
		`UPDATE cache_retention_tasks SET last_run_config_fp = '' WHERE last_run_config_fp IS NULL`,
		`UPDATE cache_retention_tasks SET error_message = '' WHERE error_message IS NULL`,
		`UPDATE cache_retention_tasks SET ignore_large_scope_warn = 0 WHERE ignore_large_scope_warn IS NULL`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("backfill migrated defaults: %w", err)
		}
	}

	applied, err := db.appliedMigrationVersions(ctx)
	if err != nil {
		return err
	}
	// 0026：升级前已存在的 STRM 任务视为已完成首次扫描，避免升级后重复记账。
	if !applied[26] {
		if _, err := db.ExecContext(ctx, `UPDATE strm_tasks SET initial_scan_done = 1`); err != nil {
			return fmt.Errorf("apply migration 0026: %w", err)
		}
	}
	// 0027：清理冗余索引，并把旧 AI 单配置转换为 instances。
	if !applied[27] {
		if err := db.applyMigration0027(ctx); err != nil {
			return err
		}
	}
	for version := 1; version <= 27; version++ {
		if applied[version] {
			continue
		}
		query := `INSERT INTO schema_migrations(version, applied_at) VALUES (?, CURRENT_TIMESTAMP)
			 ON CONFLICT(version) DO NOTHING`
		if db.GormDB.Dialector.Name() == "mysql" {
			query = `INSERT IGNORE INTO schema_migrations(version, applied_at) VALUES (?, CURRENT_TIMESTAMP)`
		}
		if _, err := db.ExecContext(ctx, query, version); err != nil {
			return fmt.Errorf("record migration %04d: %w", version, err)
		}
	}
	return nil
}

func (db *DB) appliedMigrationVersions(ctx context.Context) (map[int]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()
	applied := make(map[int]bool)
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}

func (db *DB) applyMigration0027(ctx context.Context) error {
	for _, index := range []string{
		"idx_strm_branches_task",
		"idx_cache_retention_account",
		"idx_strm_remote_dir_cache_account",
	} {
		if err := db.dropIndexIfExists(ctx, index); err != nil {
			return fmt.Errorf("apply migration 0027 drop %s: %w", index, err)
		}
	}

	values, err := db.configValues(ctx,
		"ai_organize_base_url", "ai_organize_api_key", "ai_organize_model", "ai_organize_instances")
	if err != nil {
		return fmt.Errorf("apply migration 0027 read configs: %w", err)
	}
	apiKey := strings.TrimSpace(values["ai_organize_api_key"])
	instances := strings.TrimSpace(values["ai_organize_instances"])
	needInstance := apiKey != "" && !hasAIInstances(instances)
	if needInstance {
		baseURL := strings.TrimSpace(values["ai_organize_base_url"])
		if baseURL == "" {
			baseURL = "https://api.deepseek.com"
		}
		model := strings.TrimSpace(values["ai_organize_model"])
		if model == "" {
			model = "deepseek-chat"
		}
		idBytes := make([]byte, 16)
		if _, err := rand.Read(idBytes); err != nil {
			return fmt.Errorf("apply migration 0027 generate id: %w", err)
		}
		payload, err := json.Marshal([]map[string]any{{
			"id":       hex.EncodeToString(idBytes),
			"name":     "默认",
			"base_url": baseURL,
			"api_key":  apiKey,
			"model":    model,
			"default":  true,
		}})
		if err != nil {
			return err
		}
		if err := db.ReplaceConfigs(ctx, nil, map[string]string{
			"ai_organize_instances": string(payload),
		}); err != nil {
			return fmt.Errorf("apply migration 0027 write instances: %w", err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`DELETE FROM configs WHERE key IN ('ai_organize_base_url','ai_organize_api_key','ai_organize_model')`); err != nil {
		return fmt.Errorf("apply migration 0027 delete legacy configs: %w", err)
	}
	return nil
}

func hasAIInstances(raw string) bool {
	if raw == "" || raw == "[]" {
		return false
	}
	var items []json.RawMessage
	return json.Unmarshal([]byte(raw), &items) == nil && len(items) > 0
}

func (db *DB) configValues(ctx context.Context, keys ...string) (map[string]string, error) {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(keys)), ",")
	args := make([]any, len(keys))
	for i, key := range keys {
		args[i] = key
	}
	rows, err := db.QueryContext(ctx,
		`SELECT key, value FROM configs WHERE key IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make(map[string]string, len(keys))
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		values[key] = value
	}
	return values, rows.Err()
}

func (db *DB) dropIndexIfExists(ctx context.Context, index string) error {
	if db.GormDB.Dialector.Name() != "mysql" {
		_, err := db.ExecContext(ctx, `DROP INDEX IF EXISTS `+index)
		return err
	}
	tables := map[string]string{
		"idx_strm_branches_task":            "strm_branches",
		"idx_cache_retention_account":       "cache_retention_tasks",
		"idx_strm_remote_dir_cache_account": "strm_remote_dir_cache",
	}
	table := tables[index]
	var count int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM information_schema.statistics
		 WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?`,
		table, index).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if count == 0 {
		return nil
	}
	_, err = db.ExecContext(ctx, `DROP INDEX `+index+` ON `+table)
	return err
}

func (db *DB) EnsureUploadTaskCrossColumns(ctx context.Context) error {
	// GORM AutoMigrate 会自动处理新增列
	return nil
}
