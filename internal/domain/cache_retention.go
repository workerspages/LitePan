package domain

import (
	"context"
	"time"
)

const (
	RetentionStatusRunning = "running"
	RetentionStatusPaused  = "paused"
)

type CacheRetentionTask struct {
	ID                   int64
	AccountID            int64
	AccountName          string
	ParentID             string
	Path                 string
	ScanDepth            int `gorm:"default:0"`
	ApiInterval          int `gorm:"default:0"`
	RefreshInterval      int `gorm:"default:0"`
	Status               string
	PausedReason         string
	FileCount            int `gorm:"default:0"`
	LastRefresh          *time.Time
	LastRefreshStatus    string
	LastDurationMS       int `gorm:"default:0"`
	LastAPICalls         int `gorm:"default:0"`
	LastSkipCalls        int `gorm:"default:0"`
	LastScannedDirs      int `gorm:"default:0"`
	LastRunConfigFP      string
	ErrorMessage         string
	TimeWindowEnabled    bool
	TimeStart            string
	TimeEnd              string
	IgnoreLargeScopeWarn bool
	CreatedAt            time.Time `gorm:"type:datetime;default:CURRENT_TIMESTAMP"`
	UpdatedAt            time.Time `gorm:"type:datetime;default:CURRENT_TIMESTAMP"`
}

type CacheRetentionTaskRepository interface {
	Create(ctx context.Context, task *CacheRetentionTask) (int64, error)
	Update(ctx context.Context, task *CacheRetentionTask) error
	Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (*CacheRetentionTask, error)
	List(ctx context.Context) ([]*CacheRetentionTask, error)
	Count(ctx context.Context) (int, error)
	UpdateRunStats(ctx context.Context, id int64, stats RetentionRunStats) error
	SetIgnoreLargeScopeWarn(ctx context.Context, id int64, ignore bool) error
}

type RetentionRunStats struct {
	FileCount         int
	LastRefresh       time.Time
	LastRefreshStatus string
	LastDurationMS    int `gorm:"default:0"`
	LastAPICalls      int `gorm:"default:0"`
	LastSkipCalls     int `gorm:"default:0"`
	LastScannedDirs   int
	LastRunConfigFP   string
	ErrorMessage      string
}

func (CacheRetentionTask) TableName() string {
	return "cache_retention_tasks"
}

func (RetentionRunStats) TableName() string {
	return "retention_run_stats"
}
