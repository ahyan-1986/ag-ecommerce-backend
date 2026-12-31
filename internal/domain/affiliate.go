package domain

import (
	"time"

	"github.com/google/uuid"
)

// Official Ascend Group (AG) Compensation Plan Incentive Types
const (
	BonusTypeIntroducer   = "INTRODUCER"    // 1. Introducer Incentive (5%/8%/10% differential, initial purchase only, +7d)
	BonusTypeRepurchase   = "REPURCHASE"    // 2. Personal Rebate / Repurchase Incentive (5%/8%/10% differential self+upline, +7d)
	BonusTypeTeamPerf     = "TEAM_PERF"     // 3. Team Performance Incentive (1st Gen 5%, 2nd Gen 10%, monthly, compress)
	BonusTypeBAIncentive  = "BA_INCENTIVE"  // 4. Brand Ambassador Incentive (3% monthly on BA breakaway group)
	BonusTypeBAMentorship = "BA_MENTORSHIP" // 5. Ambassador Mentorship Incentive (1% monthly on 1st-gen BA breakaway group)
)

// AffiliateCommission records every AG Compensation Plan incentive earned.
type AffiliateCommission struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferrerID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"referrerId"` // earner user ID
	RefereeID      *uuid.UUID `gorm:"type:uuid;index" json:"refereeId,omitempty"` // giver user ID
	OrderID        *uuid.UUID `gorm:"type:uuid;index" json:"orderId,omitempty"`   // nil for monthly aggregate incentives
	OrderNo        string     `gorm:"type:varchar(40);not null" json:"orderNo"`
	BonusType      string     `gorm:"type:varchar(20);not null;default:'INTRODUCER'" json:"bonusType"`
	GiverName      string     `gorm:"type:varchar(150);default:''" json:"giverName"`
	EarnerRank     MemberRank `gorm:"type:varchar(10);default:'M'" json:"earnerRank"`
	SaleAmount     float64    `gorm:"type:numeric(12,2);not null;default:0" json:"saleAmount"`
	OrderBV        float64    `gorm:"type:numeric(12,2);not null;default:0" json:"orderBv"` // PV basis for AG plan
	CommissionRate float64    `gorm:"type:numeric(5,2);not null" json:"commissionRate"`    // %
	CommissionAmt  float64    `gorm:"type:numeric(12,2);not null" json:"commissionAmt"`
	Currency       string     `gorm:"type:varchar(10);not null;default:'MYR'" json:"currency"`
	Status         string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending, approved, paid
	Level          int        `gorm:"not null;default:1" json:"level"`                           // 0=self, 1=L1/Gen1, 2=L2/Gen2
	Remark         string     `gorm:"type:varchar(255);default:''" json:"remark"`
	PayoutDueAt    *time.Time `gorm:"type:timestamptz" json:"payoutDueAt,omitempty"` // +7 days midnight or 5th of next month
	PaidAt         *time.Time `gorm:"type:timestamptz" json:"paidAt,omitempty"`
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"createdAt"`

	Referrer *User `gorm:"foreignKey:ReferrerID" json:"referrer,omitempty"`
	Referee  *User `gorm:"foreignKey:RefereeID" json:"referee,omitempty"`
}

func (AffiliateCommission) TableName() string { return "affiliate_commissions" }

// RankChangeLog audits every member rank promotion (M -> BP -> BA).
type RankChangeLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	FromRank   MemberRank `gorm:"type:varchar(10);not null" json:"fromRank"`
	ToRank     MemberRank `gorm:"type:varchar(10);not null" json:"toRank"`
	Source     string     `gorm:"type:varchar(40);not null" json:"source"` // SINGLE_ORDER_QUALIFICATION, ADMIN_MANUAL
	DoneBy     string     `gorm:"type:varchar(120);default:''" json:"doneBy"`
	AchievedAt time.Time  `gorm:"autoCreateTime" json:"achievedAt"`
}

func (RankChangeLog) TableName() string { return "rank_change_logs" }

// AffiliateSettings stores the official Ascend Group (AG) Compensation Plan configuration.
type AffiliateSettings struct {
	ID                    uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CommissionRate        float64   `gorm:"type:numeric(5,2);not null;default:5" json:"commissionRate"`
	MLMLevelRates         string    `gorm:"type:text;not null;default:'[5,8,10]'" json:"mlmLevelRates"`
	IntroducerRates       string    `gorm:"type:text;not null;default:'{\"M\":5,\"BP\":8,\"BA\":10}'" json:"introducerRates"`
	RepurchaseRates       string    `gorm:"type:text;not null;default:'{\"M\":5,\"BP\":8,\"BA\":10}'" json:"repurchaseRates"`
	LeadershipRates       string    `gorm:"type:text;not null;default:'{\"M\":5,\"BP\":8,\"BA\":10}'" json:"leadershipRates"`
	TeamPerfGen1Rate      float64   `gorm:"type:numeric(5,2);not null;default:5" json:"teamPerfGen1Rate"`
	TeamPerfGen2Rate      float64   `gorm:"type:numeric(5,2);not null;default:10" json:"teamPerfGen2Rate"`
	BAIncentiveRate       float64   `gorm:"type:numeric(5,2);not null;default:3" json:"baIncentiveRate"`
	BAMentorshipRate      float64   `gorm:"type:numeric(5,2);not null;default:1" json:"baMentorshipRate"`
	BrandPartnerMinPV     float64   `gorm:"type:numeric(12,2);not null;default:2500" json:"brandPartnerMinPv"`
	BrandAmbassadorMinPV  float64   `gorm:"type:numeric(12,2);not null;default:10000" json:"brandAmbassadorMinPv"`
	MonthlyMinPersonalPV  float64   `gorm:"type:numeric(12,2);not null;default:1" json:"monthlyMinPersonalPv"`
	DailySettlementDays   int       `gorm:"not null;default:7" json:"dailySettlementDays"`
	MLMDepth              int       `gorm:"not null;default:2" json:"mlmDepth"`
	MinPayoutAmt          float64   `gorm:"type:numeric(10,2);not null;default:100" json:"minPayoutAmt"`           // Standard RM100 (0 fee)
	WithdrawalBelowMinFee float64   `gorm:"type:numeric(10,2);not null;default:2.50" json:"withdrawalBelowMinFee"` // RM2.50 admin fee below RM100
	WithdrawalFeeRate     float64   `gorm:"type:numeric(5,2);not null;default:0" json:"withdrawalFeeRate"`
	IsActive              bool      `gorm:"not null;default:true" json:"isActive"`
	UpdatedBy             uuid.UUID `gorm:"type:uuid" json:"updatedBy"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (AffiliateSettings) TableName() string { return "affiliate_settings" }

// ── Request / Response DTOs ───────────────────────────────────────────────────

type AffiliateStats struct {
	TotalEarned    float64 `json:"totalEarned"`
	PendingEarned  float64 `json:"pendingEarned"`
	TotalReferrals int64   `json:"totalReferrals"`
	MyReferralCode string  `json:"myReferralCode"`
}

type MLMNetworkStats struct {
	TotalDownline    int64              `json:"totalDownline"`
	DirectReferrals  int64              `json:"directReferrals"`
	TotalEarned      float64            `json:"totalEarned"`
	PendingEarned    float64            `json:"pendingEarned"`
	EarnedByLevel    map[int]float64    `json:"earnedByLevel"`
	DownlineByLevel  map[int]int64      `json:"downlineByLevel"`
	MyReferralCode   string             `json:"myReferralCode"`
	ReferralLink     string             `json:"referralLink"`
	LevelRates       []float64          `json:"levelRates"`
	LeadershipRates  map[string]float64 `json:"leadershipRates"`
	TotalConversions int64              `json:"totalConversions"`
}

type UplineBreadcrumb struct {
	UserID     uuid.UUID  `json:"userId"`
	MemberCode string     `json:"memberCode"`
	FirstName  string     `json:"firstName"`
	LastName   string     `json:"lastName"`
	MemberRank MemberRank `json:"memberRank"`
}

type MLMTreeNode struct {
	UserID       uuid.UUID          `json:"userId"`
	ParentID     *uuid.UUID         `json:"parentId,omitempty"`
	MemberCode   string             `json:"memberCode"`
	FirstName    string             `json:"firstName"`
	LastName     string             `json:"lastName"`
	Email        string             `json:"email"`
	ReferralCode string             `json:"referralCode"`
	MemberRank   MemberRank         `json:"memberRank"`
	Level        int                `json:"level"`
	JoinedAt     time.Time          `json:"joinedAt"`
	Children     []*MLMTreeNode     `json:"children"`
	TotalOrders  int64              `json:"totalOrders"`
	TotalSpend   float64            `json:"totalSpend"`
	TotalEarned  float64            `json:"totalEarned"`
	UplineChain  []UplineBreadcrumb `json:"uplineChain,omitempty"` // Admin-only: root -> ... -> direct sponsor
}

type SponsorInfo struct {
	HasSponsor   bool       `json:"hasSponsor"`
	SponsorID    uuid.UUID  `json:"sponsorId,omitempty"`
	MemberCode   string     `json:"memberCode,omitempty"`
	FirstName    string     `json:"firstName,omitempty"`
	LastName     string     `json:"lastName,omitempty"`
	Email        string     `json:"email,omitempty"`
	Phone        string     `json:"phone,omitempty"`
	ReferralCode string     `json:"referralCode,omitempty"`
	MemberRank   MemberRank `json:"memberRank,omitempty"`
	JoinedAt     time.Time  `json:"joinedAt,omitempty"`
}

type MLMFlatNode struct {
	UserID       uuid.UUID
	MemberCode   string
	FirstName    string
	LastName     string
	Email        string
	ReferralCode string
	MemberRank   MemberRank
	Level        int
	ParentID     *uuid.UUID
	JoinedAt     time.Time
}

// RankProgress mirrors the official 3-tier AG Rank Ladder (M -> BP -> BA, single-order PV).
type RankRung struct {
	Code    MemberRank `json:"code"`
	Label   string     `json:"label"`
	Earned  bool       `json:"earned"`
	Current bool       `json:"current"`
}

type RankRequirement struct {
	Metric  string  `json:"metric"` // SINGLE_ORDER_PV
	Label   string  `json:"label"`
	Kind    string  `json:"kind"` // pv | count | money
	Current float64 `json:"current"`
	Target  float64 `json:"target"`
	Percent int     `json:"percent"`
}

type RankProgressResponse struct {
	CurrentRank       MemberRank        `json:"currentRank"`
	CurrentRankLabel  string            `json:"currentRankLabel"`
	NextRank          *MemberRank       `json:"nextRank,omitempty"`
	NextRankLabel     string            `json:"nextRankLabel,omitempty"`
	HighestSinglePV   float64           `json:"highestSinglePv"`
	MonthlyPersonalPV float64           `json:"monthlyPersonalPv"`
	MonthlyQualified  bool              `json:"monthlyQualified"` // >= 1 PV personal repurchase this month
	Rungs             []RankRung        `json:"rungs"`
	Requirements      []RankRequirement `json:"requirements"`
	PendingSettlement bool              `json:"pendingSettlement"`
}

type MemberDashboardResponse struct {
	MemberCode      string               `json:"memberCode"`
	ReferralCode    string               `json:"referralCode"`
	MemberRank      MemberRank           `json:"memberRank"`
	MemberRankLabel string               `json:"memberRankLabel"`
	TotalReferrals  int64                `json:"totalReferrals"`
	TotalDownline   int64                `json:"totalDownline"`
	AvailablePoints float64              `json:"availablePoints"`
	LifetimePoints  float64              `json:"lifetimePoints"`
	RankProgress    RankProgressResponse `json:"rankProgress"`
}

type DirectDownlinePurchase struct {
	UserID     uuid.UUID  `json:"userId"`
	MemberCode string     `json:"memberCode"`
	Name       string     `json:"name"`
	MemberRank MemberRank `json:"memberRank"`
	TotalSpend float64    `json:"totalSpend"`
	OrderCount int64      `json:"orderCount"`
}

type MemberRankTraceResponse struct {
	UserID          uuid.UUID                `json:"userId"`
	MemberCode      string                   `json:"memberCode"`
	CurrentRank     MemberRank               `json:"currentRank"`
	HighestSinglePV float64                  `json:"highestSinglePv"`
	RankChanges     []RankChangeLog          `json:"rankChanges"`
	DirectDownlines []DirectDownlinePurchase `json:"directDownlines"`
	QualifiedCount  int                      `json:"qualifiedCount"`
	CombinedSpend   float64                  `json:"combinedSpend"`
}

type UpdateAffiliateSettingsRequest struct {
	IntroducerRates       map[string]float64 `json:"introducerRates"`
	RepurchaseRates       map[string]float64 `json:"repurchaseRates"`
	TeamPerfGen1Rate      float64            `json:"teamPerfGen1Rate"`
	TeamPerfGen2Rate      float64            `json:"teamPerfGen2Rate"`
	BAIncentiveRate       float64            `json:"baIncentiveRate"`
	BAMentorshipRate      float64            `json:"baMentorshipRate"`
	BrandPartnerMinPV     float64            `json:"brandPartnerMinPv"`
	BrandAmbassadorMinPV  float64            `json:"brandAmbassadorMinPv"`
	MonthlyMinPersonalPV  float64            `json:"monthlyMinPersonalPv"`
	DailySettlementDays   int                `json:"dailySettlementDays"`
	MinPayoutAmt          float64            `json:"minPayoutAmt"`
	WithdrawalBelowMinFee float64            `json:"withdrawalBelowMinFee"`
	IsActive              bool               `json:"isActive"`
}

// ── Interfaces ────────────────────────────────────────────────────────────────

type AffiliateRepository interface {
	GetSettings() (*AffiliateSettings, error)
	UpdateSettings(s *AffiliateSettings) error
	CreateCommission(c *AffiliateCommission) error
	FindCommissionByOrder(orderID uuid.UUID) (*AffiliateCommission, error)
	GetCommissionByID(id uuid.UUID) (*AffiliateCommission, error)
	ListCommissions(referrerID *uuid.UUID, status string, page, pageSize int) ([]AffiliateCommission, int64, error)
	SumCommissions(referrerID uuid.UUID, status string) (float64, error)
	SumCommissionsByLevel(referrerID uuid.UUID) (map[int]float64, error)
	ApproveCommission(id uuid.UUID) error
	MarkPaid(id uuid.UUID) error
	GetDownlineFlat(rootID uuid.UUID, maxDepth int) ([]MLMFlatNode, error)
	GetUplineChain(userID uuid.UUID, maxDepth int) ([]User, error)
	CountDownline(userID uuid.UUID, level int) (int64, error)
	GetDirectDownlinePurchases(sponsorID uuid.UUID) ([]DirectDownlinePurchase, error)
	CountDirectDownlineConversions(sponsorID uuid.UUID) (int64, error)
	CountLegsWithMinRank(sponsorID uuid.UUID, minRank MemberRank) (int, error)
	CreateRankChangeLog(log *RankChangeLog) error
	ListRankChangeLogs(userID uuid.UUID) ([]RankChangeLog, error)
}

type AffiliateService interface {
	GetSettings() (*AffiliateSettings, error)
	UpdateSettings(adminID uuid.UUID, req UpdateAffiliateSettingsRequest) (*AffiliateSettings, error)
	ProcessOrderCommission(order *Order) error
	ReleaseGuestHeldPoints(user *User) error
	EvaluateSingleOrderRankUpgrade(userID uuid.UUID, orderPV float64, source string) error
	EvaluateAndPromoteRanks(userID uuid.UUID, source string) error
	GetMyStats(userID uuid.UUID, referralCode string) (*AffiliateStats, error)
	GetMemberDashboard(userID uuid.UUID) (*MemberDashboardResponse, error)
	GetRankProgress(userID uuid.UUID) (*RankProgressResponse, error)
	GetRankTrace(userID uuid.UUID) (*MemberRankTraceResponse, error)
	SetMemberRankManual(userID uuid.UUID, newRank MemberRank, adminEmail string) error
	ListMyCommissions(userID uuid.UUID, page, pageSize int) ([]AffiliateCommission, int64, error)
	ListAllCommissions(status string, page, pageSize int) ([]AffiliateCommission, int64, error)
	ApproveCommission(id uuid.UUID) error
	MarkCommissionPaid(id uuid.UUID) error
	GetMyNetworkStats(userID uuid.UUID, referralCode string) (*MLMNetworkStats, error)
	GetMySponsor(userID uuid.UUID) (*SponsorInfo, error)
	GetMyNetworkTree(userID uuid.UUID) (*MLMTreeNode, error)
	GetAdminNetworkTree(rootUserID uuid.UUID) (*MLMTreeNode, error)
}
