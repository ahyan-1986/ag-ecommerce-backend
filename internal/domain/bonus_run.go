package domain

import (
	"time"

	"github.com/google/uuid"
)

// BonusRun tracks both Daily (Introducer + Personal Rebate/Repurchase, +7 days)
// and Monthly (Team Performance 5%/10% + BA 3% + Ambassador Mentorship 1%, 5th of next month) bonus processes.
type BonusRun struct {
	ID                     uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RunType                string     `gorm:"type:varchar(20);not null;default:'daily';index" json:"runType"` // daily | monthly
	StmtDate               string     `gorm:"type:varchar(20);not null;index" json:"stmtDate"`                // YYYY-MM-DD (daily) or YYYY-MM (monthly)
	Status                 string     `gorm:"type:varchar(20);not null;default:'calculated'" json:"status"`   // calculated, confirmed, failed
	IsRerun                bool       `gorm:"not null;default:false" json:"isRerun"`
	OrderCount             int        `gorm:"not null;default:0" json:"orderCount"`
	GuestOrderCount        int        `gorm:"not null;default:0" json:"guestOrderCount"`
	EarnerCount            int        `gorm:"not null;default:0" json:"earnerCount"`
	TotalCompanySales      float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalCompanySales"`
	TotalPV                float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalPv"`
	TotalBV                float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBv"`
	TotalIntroducerBonus   float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalIntroducerBonus"`
	TotalRepurchaseBonus   float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalRepurchaseBonus"`
	TotalTeamPerfBonus     float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalTeamPerfBonus"`
	TotalBAIncentiveBonus  float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBaIncentiveBonus"`
	TotalBAMentorshipBonus float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBaMentorshipBonus"`
	TotalBonusPayout       float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBonusPayout"`
	OrderIDs               string     `gorm:"type:text;default:'[]'" json:"orderIds"`
	ProcessLogs            string     `gorm:"type:text;default:'[]'" json:"processLogs"`
	CalculatedBy           string     `gorm:"type:varchar(120);default:'SYSTEM'" json:"calculatedBy"`
	ConfirmedBy            string     `gorm:"type:varchar(120);default:''" json:"confirmedBy"`
	ConfirmedAt            *time.Time `gorm:"type:timestamptz" json:"confirmedAt,omitempty"`
	CreatedAt              time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt              time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (BonusRun) TableName() string { return "bonus_runs" }

// BonusDailyRecord stores per-member bonus statement for a Daily or Monthly BonusRun.
type BonusDailyRecord struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BonusRunID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"bonusRunId"`
	RunType           string     `gorm:"type:varchar(20);not null;default:'daily'" json:"runType"`
	StmtDate          string     `gorm:"type:varchar(20);not null;index" json:"stmtDate"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	MemberCode        string     `gorm:"type:varchar(30);default:''" json:"memberCode"`
	MemberName        string     `gorm:"type:varchar(150);default:''" json:"memberName"`
	MemberRank        MemberRank `gorm:"type:varchar(10);default:'M'" json:"memberRank"`
	HighestRank       MemberRank `gorm:"type:varchar(10);default:'M'" json:"highestRank"`
	PersonalPV        float64    `gorm:"type:numeric(14,2);not null;default:0" json:"personalPv"`
	GroupPV           float64    `gorm:"type:numeric(14,2);not null;default:0" json:"groupPv"`
	IntroducerBonus   float64    `gorm:"type:numeric(14,2);not null;default:0" json:"introducerBonus"`
	RepurchaseBonus   float64    `gorm:"type:numeric(14,2);not null;default:0" json:"repurchaseBonus"`
	TeamPerfBonus     float64    `gorm:"type:numeric(14,2);not null;default:0" json:"teamPerfBonus"`
	BAIncentiveBonus  float64    `gorm:"type:numeric(14,2);not null;default:0" json:"baIncentiveBonus"`
	BAMentorshipBonus float64    `gorm:"type:numeric(14,2);not null;default:0" json:"baMentorshipBonus"`
	TotalBonus        float64    `gorm:"type:numeric(14,2);not null;default:0" json:"totalBonus"`
	Status            string     `gorm:"type:varchar(20);not null;default:'calculated'" json:"status"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"createdAt"`
}

func (BonusDailyRecord) TableName() string { return "bonus_daily_records" }

// ── DTOs ─────────────────────────────────────────────────────────────────────

type CalculateBonusRunRequest struct {
	RunType             string `json:"runType"`                        // "daily" (default) or "monthly"
	StmtDate            string `json:"stmtDate" binding:"required"`    // YYYY-MM-DD (daily) or YYYY-MM (monthly)
	IsRerun             bool   `json:"isRerun"`
	IncludeAllUnbonused bool   `json:"includeAllUnbonused"`            // daily: include all unbonused paid orders (demo/catch-up)
	Ignore7DayHold      bool   `json:"ignore7DayHold"`                 // daily: allow immediate demo calc without waiting 7 days
}

type BonusRunDetailResponse struct {
	Run         BonusRun              `json:"run"`
	Logs        []string              `json:"logs"`
	Records     []BonusDailyRecord    `json:"records"`
	Commissions []AffiliateCommission `json:"commissions"`
}

type BonusCategorySummary struct {
	BonusType string  `json:"bonusType"`
	Label     string  `json:"label"`
	Count     int     `json:"count"`
	TotalPV   float64 `json:"totalPv"`
	TotalAmt  float64 `json:"totalAmt"`
}

type BonusStatementDetailResponse struct {
	Statement   BonusDailyRecord       `json:"statement"`
	Run         BonusRun               `json:"run"`
	Summary     []BonusCategorySummary `json:"summary"`
	Commissions []AffiliateCommission  `json:"commissions"`
}

type BonusRunService interface {
	CalculateDailyBonus(req CalculateBonusRunRequest, adminEmail string) (*BonusRunDetailResponse, error)
	ConfirmDailyBonus(runID uuid.UUID, adminEmail string) (*BonusRunDetailResponse, error)
	ListBonusRuns(page, pageSize int) ([]BonusRun, int64, error)
	GetBonusRunDetail(runID uuid.UUID) (*BonusRunDetailResponse, error)
	ListMyBonusStatements(userID uuid.UUID, page, pageSize int) ([]BonusDailyRecord, int64, error)
	GetBonusStatementDetail(recordID uuid.UUID, requesterID uuid.UUID, isAdmin bool) (*BonusStatementDetailResponse, error)
}
