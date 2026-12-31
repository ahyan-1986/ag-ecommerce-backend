package service

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoadmapService struct {
	db          *gorm.DB
	walletSvc   domain.WalletService
	voucherRepo domain.VoucherRepository
	userRepo    domain.UserRepository
}

func NewRoadmapService(
	db *gorm.DB,
	walletSvc domain.WalletService,
	voucherRepo domain.VoucherRepository,
	userRepo domain.UserRepository,
) *RoadmapService {
	return &RoadmapService{
		db:          db,
		walletSvc:   walletSvc,
		voucherRepo: voucherRepo,
		userRepo:    userRepo,
	}
}

// ── 1. SHARE, REGISTER & GET Auto-Vouchers (Page 2 #3, Page 4 #1 & #7) ──────

// GrantRegistrationPromoVouchers automatically issues:
// - RM10 Welcome Voucher (WELCOME10) to the newly registered member
// - RM10 Referrer Cash Voucher (REFER10, min spend RM30) to the referrer (if any)
func (s *RoadmapService) GrantRegistrationPromoVouchers(newUserID uuid.UUID, referrerID *uuid.UUID) {
	if s.voucherRepo == nil {
		return
	}
	now := time.Now()
	// 1. Grant WELCOME10 to new member
	if v, err := s.voucherRepo.FindByCode("WELCOME10"); err == nil && v != nil && v.Active {
		exp := now.AddDate(0, 0, 60)
		if v.ValidDaysFromClaim > 0 {
			exp = now.AddDate(0, 0, v.ValidDaysFromClaim)
		}
		_ = s.db.Create(&domain.UserVoucher{
			VoucherID: v.ID,
			UserID:    newUserID,
			ClaimedAt: now,
			ExpiresAt: &exp,
		}).Error
	}
	// 2. Grant REFER10 to referrer (RM10 cash voucher, min spend RM30)
	if referrerID != nil {
		if v, err := s.voucherRepo.FindByCode("REFER10"); err == nil && v != nil && v.Active {
			exp := now.AddDate(0, 0, 60)
			if v.ValidDaysFromClaim > 0 {
				exp = now.AddDate(0, 0, v.ValidDaysFromClaim)
			}
			_ = s.db.Create(&domain.UserVoucher{
				VoucherID: v.ID,
				UserID:    *referrerID,
				ClaimedAt: now,
				ExpiresAt: &exp,
			}).Error
		}
	}
}

// ── 2. Member Engagement: Daily Check-in, Share & Earn, Play & Redeem, Birthday

var streakRewards = []float64{5, 5, 10, 10, 15, 15, 25}

func (s *RoadmapService) GetEngagementStatus(userID uuid.UUID) (*domain.EngagementStatusResponse, error) {
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	var recent []domain.DailyCheckIn
	s.db.Where("user_id = ?", userID).Order("check_in_date DESC").Limit(7).Find(&recent)

	checkedInToday := false
	streak := 0
	if len(recent) > 0 {
		if recent[0].CheckInDate == today {
			checkedInToday = true
			streak = recent[0].StreakDay
		} else if recent[0].CheckInDate == yesterday {
			streak = recent[0].StreakDay
		}
	}
	nextDayIdx := streak % 7
	if checkedInToday {
		nextDayIdx = streak % 7
	}
	nextPts := streakRewards[nextDayIdx]

	var sharesToday int64
	s.db.Model(&domain.ShareEarnLog{}).Where("user_id = ? AND share_date = ?", userID, today).Count(&sharesToday)

	var spinsToday int64
	s.db.Model(&domain.GameSpinLog{}).Where("user_id = ? AND spin_date = ?", userID, today).Count(&spinsToday)
	spinsLeft := 1 - int(spinsToday)
	if spinsLeft < 0 {
		spinsLeft = 0
	}

	var recentSpins []domain.GameSpinLog
	s.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(5).Find(&recentSpins)

	// Birthday check
	birthdayEligible := false
	birthdayClaimed := false
	year := time.Now().Year()
	var bCount int64
	s.db.Model(&domain.BirthdayClaimLog{}).Where("user_id = ? AND claim_year = ?", userID, year).Count(&bCount)
	if bCount > 0 {
		birthdayClaimed = true
	} else if u, err := s.userRepo.FindByID(userID); err == nil && u != nil {
		if u.DateOfBirth == nil {
			// Allow demo members without DOB set to also test Birthday Treat
			birthdayEligible = true
		} else {
			birthdayEligible = u.DateOfBirth.Month() == time.Now().Month()
		}
	}

	return &domain.EngagementStatusResponse{
		CheckedInToday:   checkedInToday,
		CurrentStreak:    streak,
		NextRewardPoints: nextPts,
		SharesToday:      int(sharesToday),
		DailyShareCap:    3,
		SpinsLeftToday:   spinsLeft,
		BirthdayEligible: birthdayEligible,
		BirthdayClaimed:  birthdayClaimed,
		RecentCheckIns:   recent,
		RecentSpins:      recentSpins,
	}, nil
}

func (s *RoadmapService) PerformDailyCheckIn(userID uuid.UUID) (*domain.DailyCheckIn, error) {
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	var existing domain.DailyCheckIn
	if err := s.db.Where("user_id = ? AND check_in_date = ?", userID, today).First(&existing).Error; err == nil {
		return nil, errors.New("you have already checked in today")
	}

	streak := 1
	var prev domain.DailyCheckIn
	if err := s.db.Where("user_id = ? AND check_in_date = ?", userID, yesterday).First(&prev).Error; err == nil {
		streak = (prev.StreakDay % 7) + 1
	}
	pts := streakRewards[streak-1]

	rec := &domain.DailyCheckIn{
		UserID:        userID,
		CheckInDate:   today,
		StreakDay:     streak,
		PointsAwarded: pts,
	}
	if err := s.db.Create(rec).Error; err != nil {
		return nil, err
	}
	if s.walletSvc != nil {
		_, _ = s.walletSvc.CreditPoints(userID, pts, "daily_checkin", "CHECKIN-"+today,
			fmt.Sprintf("Daily Check-in Reward (Day %d Streak)", streak))
	}
	return rec, nil
}

func (s *RoadmapService) RecordShareAndEarn(userID uuid.UUID, req domain.ShareEarnRequest) (*domain.ShareEarnLog, error) {
	today := time.Now().Format("2006-01-02")
	var count int64
	s.db.Model(&domain.ShareEarnLog{}).Where("user_id = ? AND share_date = ?", userID, today).Count(&count)
	if count >= 3 {
		return nil, errors.New("daily Share & Earn limit reached (3/3 today). Come back tomorrow!")
	}
	pts := 5.0
	entry := &domain.ShareEarnLog{
		UserID:        userID,
		ProductID:     req.ProductID,
		ProductName:   req.ProductName,
		Platform:      strings.ToLower(req.Platform),
		ShareDate:     today,
		PointsAwarded: pts,
	}
	if err := s.db.Create(entry).Error; err != nil {
		return nil, err
	}
	if s.walletSvc != nil {
		_, _ = s.walletSvc.CreditPoints(userID, pts, "share_earn", "SHARE-"+today,
			fmt.Sprintf("Share & Earn (%s) · %s", strings.ToUpper(req.Platform), req.ProductName))
	}
	return entry, nil
}

func (s *RoadmapService) PlayLuckySpin(userID uuid.UUID) (*domain.GameSpinLog, error) {
	today := time.Now().Format("2006-01-02")
	var count int64
	s.db.Model(&domain.GameSpinLog{}).Where("user_id = ? AND spin_date = ?", userID, today).Count(&count)
	if count >= 1 {
		return nil, errors.New("you have already used your free daily spin today")
	}

	prizes := []struct {
		label string
		ptype string
		val   float64
	}{
		{"+5 Loyalty Points", "points", 5},
		{"+10 Loyalty Points", "points", 10},
		{"+15 Loyalty Points", "points", 15},
		{"+20 Loyalty Points", "points", 20},
		{"+50 Jackpot Points!", "points", 50},
		{"RM 10 Cash Voucher", "voucher", 10},
	}
	pick := prizes[rand.Intn(len(prizes))]

	logEntry := &domain.GameSpinLog{
		UserID:     userID,
		SpinDate:   today,
		PrizeLabel: pick.label,
		PrizeType:  pick.ptype,
		PrizeValue: pick.val,
	}
	if err := s.db.Create(logEntry).Error; err != nil {
		return nil, err
	}

	if pick.ptype == "points" && s.walletSvc != nil {
		_, _ = s.walletSvc.CreditPoints(userID, pick.val, "play_redeem", "SPIN-"+today,
			fmt.Sprintf("Play & Redeem Lucky Wheel · %s", pick.label))
	} else if pick.ptype == "voucher" && s.voucherRepo != nil {
		if v, err := s.voucherRepo.FindByCode("REFER10"); err == nil && v != nil {
			exp := time.Now().AddDate(0, 0, 30)
			_ = s.db.Create(&domain.UserVoucher{
				VoucherID: v.ID,
				UserID:    userID,
				ClaimedAt: time.Now(),
				ExpiresAt: &exp,
			}).Error
		}
	}
	return logEntry, nil
}

func (s *RoadmapService) ClaimBirthdayTreat(userID uuid.UUID) (*domain.BirthdayClaimLog, error) {
	year := time.Now().Year()
	var existing domain.BirthdayClaimLog
	if err := s.db.Where("user_id = ? AND claim_year = ?", userID, year).First(&existing).Error; err == nil {
		return nil, errors.New("you have already claimed your Birthday Treat for this year")
	}

	v, err := s.voucherRepo.FindByCode("BIRTHDAY20")
	if err != nil || v == nil {
		return nil, errors.New("birthday voucher campaign is not configured")
	}
	exp := time.Now().AddDate(0, 0, 30)
	_ = s.db.Create(&domain.UserVoucher{
		VoucherID: v.ID,
		UserID:    userID,
		ClaimedAt: time.Now(),
		ExpiresAt: &exp,
	}).Error

	rec := &domain.BirthdayClaimLog{
		UserID:      userID,
		ClaimYear:   year,
		VoucherCode: v.Code,
	}
	if err := s.db.Create(rec).Error; err != nil {
		return nil, err
	}
	return rec, nil
}

// ── 3. Marketing Content & Training Hub (Page 6 #3, #4, #5) ─────────────────

func (s *RoadmapService) ListMarketingAssets(category string, activeOnly bool) ([]domain.MarketingAsset, error) {
	q := s.db.Model(&domain.MarketingAsset{})
	if activeOnly {
		q = q.Where("is_active = true")
	}
	if category != "" && category != "all" {
		q = q.Where("category = ?", category)
	}
	var items []domain.MarketingAsset
	err := q.Order("sort_order ASC, created_at DESC").Find(&items).Error
	return items, err
}

func (s *RoadmapService) CreateMarketingAsset(a *domain.MarketingAsset) error {
	return s.db.Create(a).Error
}

func (s *RoadmapService) UpdateMarketingAsset(id uuid.UUID, updates map[string]interface{}) (*domain.MarketingAsset, error) {
	var a domain.MarketingAsset
	if err := s.db.First(&a, "id = ?", id).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&a).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *RoadmapService) DeleteMarketingAsset(id uuid.UUID) error {
	return s.db.Delete(&domain.MarketingAsset{}, "id = ?", id).Error
}

// ── 4. Multi-Merchant Mall & Fast Settlement (Page 3 Q3 & Page 5) ───────────

func (s *RoadmapService) ListPublicMerchants() ([]domain.Merchant, error) {
	var items []domain.Merchant
	err := s.db.Where("status = ?", "approved").Order("founding_partner DESC, created_at ASC").Find(&items).Error
	return items, err
}

func (s *RoadmapService) ListAdminMerchants() ([]domain.Merchant, error) {
	var items []domain.Merchant
	err := s.db.Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *RoadmapService) ApplyMerchant(req domain.ApplyMerchantRequest) (*domain.Merchant, error) {
	// Check Category Exclusivity warning (Page 5 #2): prevent duplicate approved merchant in same exclusive category
	var existing int64
	s.db.Model(&domain.Merchant{}).
		Where("LOWER(exclusive_category) = LOWER(?) AND status = ?", req.ExclusiveCategory, "approved").
		Count(&existing)
	if existing > 0 {
		return nil, fmt.Errorf("exclusive category %q is already held by an approved Founding Merchant", req.ExclusiveCategory)
	}

	m := &domain.Merchant{
		BusinessName:      req.BusinessName,
		BrandName:         req.BrandName,
		ExclusiveCategory: req.ExclusiveCategory,
		ContactName:       req.ContactName,
		ContactEmail:      req.ContactEmail,
		ContactPhone:      req.ContactPhone,
		BankName:          req.BankName,
		BankAccountNo:     req.BankAccountNo,
		CommissionRate:    10.0,
		Status:            "pending",
		FoundingPartner:   true,
		Description:       req.Description,
	}
	if err := s.db.Create(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

func (s *RoadmapService) ApproveMerchant(id uuid.UUID) (*domain.Merchant, error) {
	var m domain.Merchant
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, errors.New("merchant not found")
	}
	m.Status = "approved"
	m.ComplimentaryBAGranted = true

	// Page 5 #5: Grant complimentary Brand Ambassador (BA) account if user exists with contact email
	if u, err := s.userRepo.FindByEmail(m.ContactEmail); err == nil && u != nil {
		u.MemberRank = domain.RankBrandAmbassador
		u.HighestRank = domain.RankBrandAmbassador
		_ = s.userRepo.Update(u)
		m.UserID = &u.ID
	}

	if err := s.db.Save(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *RoadmapService) SuspendMerchant(id uuid.UUID) (*domain.Merchant, error) {
	var m domain.Merchant
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, errors.New("merchant not found")
	}
	m.Status = "suspended"
	return &m, s.db.Save(&m).Error
}

func (s *RoadmapService) ListSettlements() ([]domain.MerchantSettlement, error) {
	var items []domain.MerchantSettlement
	err := s.db.Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *RoadmapService) CreateSettlement(merchantID uuid.UUID, req domain.CreateSettlementRequest) (*domain.MerchantSettlement, error) {
	var m domain.Merchant
	if err := s.db.First(&m, "id = ?", merchantID).Error; err != nil {
		return nil, errors.New("merchant not found")
	}
	fee := round2(req.GrossSales * (m.CommissionRate / 100.0))
	net := round2(req.GrossSales - fee)
	no := fmt.Sprintf("MS-%s-%s", time.Now().Format("200601"), strings.ToUpper(uuid.New().String()[:5]))
	st := &domain.MerchantSettlement{
		MerchantID:   m.ID,
		MerchantName: m.BrandName,
		SettlementNo: no,
		PeriodLabel:  req.PeriodLabel,
		OrderCount:   req.OrderCount,
		GrossSales:   round2(req.GrossSales),
		PlatformFee:  fee,
		NetPayout:    net,
		Status:       "pending",
		Remark:       req.Remark,
	}
	if err := s.db.Create(st).Error; err != nil {
		return nil, err
	}
	return st, nil
}

func (s *RoadmapService) MarkSettlementPaid(id uuid.UUID) (*domain.MerchantSettlement, error) {
	var st domain.MerchantSettlement
	if err := s.db.First(&st, "id = ?", id).Error; err != nil {
		return nil, errors.New("settlement not found")
	}
	now := time.Now()
	st.Status = "paid"
	st.PaidAt = &now
	return &st, s.db.Save(&st).Error
}
