package domain

import (
	"time"

	"github.com/google/uuid"
)

// ── Member Engagement & Gamification (Additional E Commerce.pdf Page 4) ──────

type DailyCheckIn struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_checkin_date" json:"userId"`
	CheckInDate   string    `gorm:"type:varchar(10);not null;uniqueIndex:idx_user_checkin_date" json:"checkInDate"` // YYYY-MM-DD
	StreakDay     int       `gorm:"not null;default:1" json:"streakDay"`                                           // 1..7
	PointsAwarded float64   `gorm:"type:numeric(10,2);not null;default:5" json:"pointsAwarded"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (DailyCheckIn) TableName() string { return "daily_check_ins" }

type ShareEarnLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	ProductID     string    `gorm:"type:varchar(64);default:''" json:"productId"`
	ProductName   string    `gorm:"type:varchar(200);default:''" json:"productName"`
	Platform      string    `gorm:"type:varchar(30);not null" json:"platform"` // facebook | instagram | tiktok | xhs | whatsapp
	ShareDate     string    `gorm:"type:varchar(10);not null;index" json:"shareDate"`
	PointsAwarded float64   `gorm:"type:numeric(10,2);not null;default:5" json:"pointsAwarded"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (ShareEarnLog) TableName() string { return "share_earn_logs" }

type GameSpinLog struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	SpinDate   string    `gorm:"type:varchar(10);not null;index" json:"spinDate"`
	PrizeLabel string    `gorm:"type:varchar(120);not null" json:"prizeLabel"`
	PrizeType  string    `gorm:"type:varchar(30);not null" json:"prizeType"` // points | voucher
	PrizeValue float64   `gorm:"type:numeric(10,2);not null;default:0" json:"prizeValue"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (GameSpinLog) TableName() string { return "game_spin_logs" }

type BirthdayClaimLog struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_bday_year" json:"userId"`
	ClaimYear   int       `gorm:"not null;uniqueIndex:idx_user_bday_year" json:"claimYear"`
	VoucherCode string    `gorm:"type:varchar(50);not null" json:"voucherCode"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (BirthdayClaimLog) TableName() string { return "birthday_claim_logs" }

// ── Marketing Content & AI/Step-by-Step Training Hub (Page 6 #3, #4, #5) ────

type MarketingAsset struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title       string    `gorm:"type:varchar(200);not null" json:"title"`
	Category    string    `gorm:"type:varchar(30);not null;index" json:"category"` // poster | video | script | testimonial | ai_class | training
	Description string    `gorm:"type:text;default:''" json:"description"`
	Content     string    `gorm:"type:text;default:''" json:"content"` // Copy-paste script or lesson steps
	MediaURL    string    `gorm:"type:text;default:''" json:"mediaUrl"`
	Tag         string    `gorm:"type:varchar(60);default:''" json:"tag"`
	IsActive    bool      `gorm:"not null;default:true" json:"isActive"`
	SortOrder   int       `gorm:"not null;default:0" json:"sortOrder"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (MarketingAsset) TableName() string { return "marketing_assets" }

// ── Multi-Merchant Mall & Fast Settlement (Page 3 Q3 & Page 5 #1–#11) ───────

type Merchant struct {
	ID                     uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID                 *uuid.UUID `gorm:"type:uuid;index" json:"userId,omitempty"`
	BusinessName           string     `gorm:"type:varchar(200);not null" json:"businessName"`
	BrandName              string     `gorm:"type:varchar(200);not null" json:"brandName"`
	ExclusiveCategory      string     `gorm:"type:varchar(100);not null;index" json:"exclusiveCategory"`
	ContactName            string     `gorm:"type:varchar(150);not null" json:"contactName"`
	ContactEmail           string     `gorm:"type:varchar(255);not null;index" json:"contactEmail"`
	ContactPhone           string     `gorm:"type:varchar(50);not null" json:"contactPhone"`
	BankName               string     `gorm:"type:varchar(100);default:''" json:"bankName"`
	BankAccountNo          string     `gorm:"type:varchar(100);default:''" json:"bankAccountNo"`
	CommissionRate         float64    `gorm:"type:numeric(5,2);not null;default:10" json:"commissionRate"` // Platform fee %
	Status                 string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`   // pending | approved | suspended
	FoundingPartner        bool       `gorm:"not null;default:false" json:"foundingPartner"`
	ComplimentaryBAGranted bool       `gorm:"not null;default:false" json:"complimentaryBaGranted"`
	LogoURL                string     `gorm:"type:text;default:''" json:"logoUrl"`
	BannerURL              string     `gorm:"type:text;default:''" json:"bannerUrl"`
	Description            string     `gorm:"type:text;default:''" json:"description"`
	CreatedAt              time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt              time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (Merchant) TableName() string { return "merchants" }

type MerchantSettlement struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchantId"`
	MerchantName string     `gorm:"type:varchar(200);default:''" json:"merchantName"`
	SettlementNo string     `gorm:"type:varchar(60);uniqueIndex;not null" json:"settlementNo"`
	PeriodLabel  string     `gorm:"type:varchar(60);not null" json:"periodLabel"`
	OrderCount   int        `gorm:"not null;default:0" json:"orderCount"`
	GrossSales   float64    `gorm:"type:numeric(14,2);not null;default:0" json:"grossSales"`
	PlatformFee  float64    `gorm:"type:numeric(14,2);not null;default:0" json:"platformFee"`
	NetPayout    float64    `gorm:"type:numeric(14,2);not null;default:0" json:"netPayout"`
	Status       string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending | paid
	PaidAt       *time.Time `gorm:"type:timestamptz" json:"paidAt,omitempty"`
	Remark       string     `gorm:"type:text;default:''" json:"remark"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"createdAt"`
}

func (MerchantSettlement) TableName() string { return "merchant_settlements" }

// ── DTOs ────────────────────────────────────────────────────────────────────

type EngagementStatusResponse struct {
	CheckedInToday   bool           `json:"checkedInToday"`
	CurrentStreak    int            `json:"currentStreak"`
	NextRewardPoints float64        `json:"nextRewardPoints"`
	SharesToday      int            `json:"sharesToday"`
	DailyShareCap    int            `json:"dailyShareCap"`
	SpinsLeftToday   int            `json:"spinsLeftToday"`
	BirthdayEligible bool           `json:"birthdayEligible"`
	BirthdayClaimed  bool           `json:"birthdayClaimed"`
	RecentCheckIns   []DailyCheckIn `json:"recentCheckIns"`
	RecentSpins      []GameSpinLog  `json:"recentSpins"`
}

type ShareEarnRequest struct {
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
	Platform    string `json:"platform" binding:"required"`
}

type ApplyMerchantRequest struct {
	BusinessName      string `json:"businessName" binding:"required"`
	BrandName         string `json:"brandName" binding:"required"`
	ExclusiveCategory string `json:"exclusiveCategory" binding:"required"`
	ContactName       string `json:"contactName" binding:"required"`
	ContactEmail      string `json:"contactEmail" binding:"required,email"`
	ContactPhone      string `json:"contactPhone" binding:"required"`
	BankName          string `json:"bankName"`
	BankAccountNo     string `json:"bankAccountNo"`
	Description       string `json:"description"`
}

type CreateSettlementRequest struct {
	PeriodLabel string  `json:"periodLabel" binding:"required"`
	GrossSales  float64 `json:"grossSales" binding:"required,gt=0"`
	OrderCount  int     `json:"orderCount"`
	Remark      string  `json:"remark"`
}
