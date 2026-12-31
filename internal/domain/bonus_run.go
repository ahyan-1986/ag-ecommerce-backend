package domain

import (
	"time"

	"github.com/google/uuid"
)

// BonusRun mirrors Aameba's ProcessBonusDailyCalcHandler + ProcessBonusDailyConfirmedHandler execution record.
type BonusRun struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	StmtDate             string     `gorm:"type:varchar(20);not null;index" json:"stmtDate"` // YYYY-MM-DD
	Status               string     `gorm:"type:varchar(20);not null;default:'calculated'" json:"status"` // calculated, confirmed, failed
	IsRerun              bool       `gorm:"not null;default:false" json:"isRerun"`
	OrderCount           int        `gorm:"not null;default:0" json:"orderCount"`
	GuestOrderCount      int        `gorm:"not null;default:0" json:"guestOrderCount"`
	EarnerCount          int        `gorm:"not null;default:0" json:"earnerCount"`
	TotalCompanySales    float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalCompanySales"`
	TotalBV              float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBv"`
	TotalRebateBonus     float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalRebateBonus"`
	TotalLeadershipBonus float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalLeadershipBonus"`
	TotalBonusPayout     float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBonusPayout"`
	OrderIDs             string     `gorm:"type:text;default:'[]'" json:"orderIds"`     // JSON []string of processed order UUIDs
	ProcessLogs          string     `gorm:"type:text;default:'[]'" json:"processLogs"`  // JSON []string
	CalculatedBy         string     `gorm:"type:varchar(120);default:'SYSTEM'" json:"calculatedBy"`
	ConfirmedBy          string     `gorm:"type:varchar(120);default:''" json:"confirmedBy"`
	ConfirmedAt          *time.Time `gorm:"type:timestamptz" json:"confirmedAt,omitempty"`
	CreatedAt            time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt            time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (BonusRun) TableName() string { return "bonus_runs" }

// BonusDailyRecord stores per-member daily bonus snapshot (matching Aameba bonus_daily_<year>).
type BonusDailyRecord struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BonusRunID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"bonusRunId"`
	StmtDate        string     `gorm:"type:varchar(20);not null;index" json:"stmtDate"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	MemberCode      string     `gorm:"type:varchar(30);default:''" json:"memberCode"`
	MemberName      string     `gorm:"type:varchar(150);default:''" json:"memberName"`
	MemberRank      MemberRank `gorm:"type:varchar(10);default:'M'" json:"memberRank"`
	HighestRank     MemberRank `gorm:"type:varchar(10);default:'M'" json:"highestRank"`
	PBV             float64    `gorm:"type:numeric(14,2);not null;default:0" json:"pbv"`
	GBV             float64    `gorm:"type:numeric(14,2);not null;default:0" json:"gbv"`
	RebateBonus     float64    `gorm:"type:numeric(14,2);not null;default:0" json:"rebateBonus"`
	LeadershipBonus float64    `gorm:"type:numeric(14,2);not null;default:0" json:"leadershipBonus"`
	TotalBonus      float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBonus"`
	Status          string     `gorm:"type:varchar(20);not null;default:'calculated'" json:"status"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"createdAt"`
}

func (BonusDailyRecord) TableName() string { return "bonus_daily_records" }

// ── DTOs ─────────────────────────────────────────────────────────────────────

type CalculateBonusRunRequest struct {
	StmtDate             string `json:"stmtDate" binding:"required"` // YYYY-MM-DD
	IsRerun              bool   `json:"isRerun"`
	IncludeAllUnbonused  bool   `json:"includeAllUnbonused"` // helpful for demo/catch-up runs
}

type BonusRunDetailResponse struct {
	Run         BonusRun              `json:"run"`
	Logs        []string              `json:"logs"`
	Records     []BonusDailyRecord    `json:"records"`
	Commissions []AffiliateCommission `json:"commissions"`
}

type BonusRunService interface {
	CalculateDailyBonus(req CalculateBonusRunRequest, adminEmail string) (*BonusRunDetailResponse, error)
	ConfirmDailyBonus(runID uuid.UUID, adminEmail string) (*BonusRunDetailResponse, error)
	ListBonusRuns(page, pageSize int) ([]BonusRun, int64, error)
	GetBonusRunDetail(runID uuid.UUID) (*BonusRunDetailResponse, error)
	ListMyBonusStatements(userID uuid.UUID, page, pageSize int) ([]BonusDailyRecord, int64, error)
}
