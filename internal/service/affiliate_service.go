package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type affiliateService struct {
	affiliateRepo domain.AffiliateRepository
	userRepo      domain.UserRepository
	walletSvc     domain.WalletService
	db            *gorm.DB
}

func NewAffiliateService(
	affiliateRepo domain.AffiliateRepository,
	userRepo domain.UserRepository,
	walletSvc domain.WalletService,
	db *gorm.DB,
) domain.AffiliateService {
	return &affiliateService{
		affiliateRepo: affiliateRepo,
		userRepo:      userRepo,
		walletSvc:     walletSvc,
		db:            db,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (s *affiliateService) GetSettings() (*domain.AffiliateSettings, error) {
	return s.affiliateRepo.GetSettings()
}

func (s *affiliateService) UpdateSettings(adminID uuid.UUID, req domain.UpdateAffiliateSettingsRequest) (*domain.AffiliateSettings, error) {
	settings, err := s.affiliateRepo.GetSettings()
	if err != nil {
		return nil, err
	}
	settings.UpdatedBy = adminID
	settings.IsActive = req.IsActive
	if len(req.IntroducerRates) > 0 {
		b, _ := json.Marshal(req.IntroducerRates)
		settings.IntroducerRates = string(b)
	}
	if len(req.RepurchaseRates) > 0 {
		b, _ := json.Marshal(req.RepurchaseRates)
		settings.RepurchaseRates = string(b)
	}
	if req.TeamPerfGen1Rate > 0 {
		settings.TeamPerfGen1Rate = req.TeamPerfGen1Rate
	}
	if req.TeamPerfGen2Rate > 0 {
		settings.TeamPerfGen2Rate = req.TeamPerfGen2Rate
	}
	if req.BAIncentiveRate > 0 {
		settings.BAIncentiveRate = req.BAIncentiveRate
	}
	if req.BAMentorshipRate > 0 {
		settings.BAMentorshipRate = req.BAMentorshipRate
	}
	if req.BrandPartnerMinPV > 0 {
		settings.BrandPartnerMinPV = req.BrandPartnerMinPV
	}
	if req.BrandAmbassadorMinPV > 0 {
		settings.BrandAmbassadorMinPV = req.BrandAmbassadorMinPV
	}
	if req.MonthlyMinPersonalPV > 0 {
		settings.MonthlyMinPersonalPV = req.MonthlyMinPersonalPV
	}
	if req.DailySettlementDays >= 0 {
		settings.DailySettlementDays = req.DailySettlementDays
	}
	if req.MinPayoutAmt > 0 {
		settings.MinPayoutAmt = req.MinPayoutAmt
	}
	if req.WithdrawalBelowMinFee >= 0 {
		settings.WithdrawalBelowMinFee = req.WithdrawalBelowMinFee
	}
	return settings, s.affiliateRepo.UpdateSettings(settings)
}

// ProcessOrderCommission is retained for direct/unit-test execution of AG Introducer / Repurchase incentives.
func (s *affiliateService) ProcessOrderCommission(order *domain.Order) error {
	settings, err := s.affiliateRepo.GetSettings()
	if err != nil || !settings.IsActive {
		return nil
	}
	if _, err := s.affiliateRepo.FindCommissionByOrder(order.ID); err == nil {
		return nil
	}
	cfg := loadAGPlanConfig(settings)
	pv := order.TotalPV
	if pv <= 0 {
		pv = order.TotalBV
	}
	if pv <= 0 {
		pv = order.SubTotal
	}
	if pv <= 0 {
		return nil
	}

	buyer, err := s.userRepo.FindByID(order.UserID)
	if err != nil || buyer == nil {
		return nil
	}
	buyerNode := &AGMemberNode{
		ID:         buyer.ID,
		MemberCode: buyer.MemberCode,
		Name:       strings.TrimSpace(buyer.FirstName + " " + buyer.LastName),
		Rank:       domain.NormalizeRank(buyer.HighestRank),
		IsActive:   buyer.IsActive,
	}
	uplineUsers, _ := s.affiliateRepo.GetUplineChain(buyer.ID, 25)
	uplineNodes := make([]*AGMemberNode, 0, len(uplineUsers))
	for i := range uplineUsers {
		u := &uplineUsers[i]
		uplineNodes = append(uplineNodes, &AGMemberNode{
			ID:         u.ID,
			MemberCode: u.MemberCode,
			Name:       strings.TrimSpace(u.FirstName + " " + u.LastName),
			Rank:       domain.NormalizeRank(u.HighestRank),
			IsActive:   u.IsActive,
		})
	}

	var lines []AGPayoutLine
	if order.IsFirstOrder {
		lines = CalcIntroducerIncentive(buyerNode, pv, uplineNodes, cfg)
	} else {
		lines = CalcRepurchaseIncentive(buyerNode, pv, uplineNodes, cfg)
	}

	now := time.Now()
	oID := order.ID
	for _, l := range lines {
		c := &domain.AffiliateCommission{
			ReferrerID:     l.EarnerID,
			RefereeID:      l.GiverID,
			OrderID:        &oID,
			OrderNo:        order.OrderNo,
			BonusType:      l.BonusType,
			GiverName:      l.GiverName,
			EarnerRank:     l.EarnerRank,
			SaleAmount:     order.TotalAmount,
			OrderBV:        pv,
			CommissionRate: l.Rate,
			CommissionAmt:  l.Amount,
			Currency:       "MYR",
			Status:         "paid",
			Level:          l.Level,
			Remark:         l.Description,
			PaidAt:         &now,
		}
		if err := s.affiliateRepo.CreateCommission(c); err == nil {
			_, _ = s.walletSvc.CreditPoints(l.EarnerID, l.Amount, strings.ToLower(l.BonusType), order.OrderNo, l.Description+" · "+order.OrderNo)
		}
	}
	if s.db != nil {
		s.db.Model(&domain.Order{}).Where("id = ?", order.ID).Update("affiliate_earned", true)
	}
	return nil
}

// EvaluateSingleOrderRankUpgrade upgrades a member's rank based on a single order's PV (PV cannot be accumulated).
func (s *affiliateService) EvaluateSingleOrderRankUpgrade(userID uuid.UUID, orderPV float64, source string) error {
	settings, _ := s.affiliateRepo.GetSettings()
	cfg := loadAGPlanConfig(settings)
	user, err := s.userRepo.FindByID(userID)
	if err != nil || user == nil {
		return nil
	}
	current := domain.NormalizeRank(user.HighestRank)
	qualified := RankForSingleOrderPV(orderPV, cfg)
	if qualified.Ordinal() > current.Ordinal() {
		user.MemberRank = qualified
		user.HighestRank = qualified
		if err := s.userRepo.Update(user); err == nil {
			_ = s.affiliateRepo.CreateRankChangeLog(&domain.RankChangeLog{
				UserID:   user.ID,
				FromRank: current,
				ToRank:   qualified,
				Source:   source,
				DoneBy:   "SYSTEM",
			})
		}
	}
	return nil
}

func (s *affiliateService) EvaluateAndPromoteRanks(userID uuid.UUID, source string) error {
	if s.db == nil {
		return nil
	}
	var maxSinglePV float64
	s.db.Model(&domain.Order{}).
		Where("user_id = ? AND status IN ?", userID, []domain.OrderStatus{domain.OrderStatusPaid, domain.OrderStatusProcessing, domain.OrderStatusShipped, domain.OrderStatusDelivered}).
		Select("COALESCE(MAX(GREATEST(total_pv, total_bv)), 0)").
		Scan(&maxSinglePV)
	return s.EvaluateSingleOrderRankUpgrade(userID, maxSinglePV, source)
}

func (s *affiliateService) ReleaseGuestHeldPoints(user *domain.User) error {
	return nil
}

func (s *affiliateService) SetMemberRankManual(userID uuid.UUID, newRank domain.MemberRank, adminEmail string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	oldRank := domain.NormalizeRank(user.HighestRank)
	norm := domain.NormalizeRank(newRank)
	user.MemberRank = norm
	user.HighestRank = norm
	if err := s.userRepo.Update(user); err != nil {
		return err
	}
	_ = s.affiliateRepo.CreateRankChangeLog(&domain.RankChangeLog{
		UserID:   user.ID,
		FromRank: oldRank,
		ToRank:   norm,
		Source:   "ADMIN_MANUAL",
		DoneBy:   adminEmail,
	})
	return nil
}

func (s *affiliateService) GetRankProgress(userID uuid.UUID) (*domain.RankProgressResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	settings, _ := s.affiliateRepo.GetSettings()
	cfg := loadAGPlanConfig(settings)

	var maxSinglePV float64
	var monthlyPV float64
	if s.db != nil {
		paidStatuses := []domain.OrderStatus{domain.OrderStatusPaid, domain.OrderStatusProcessing, domain.OrderStatusShipped, domain.OrderStatusDelivered}
		s.db.Model(&domain.Order{}).
			Where("user_id = ? AND status IN ?", userID, paidStatuses).
			Select("COALESCE(MAX(GREATEST(total_pv, total_bv)), 0)").
			Scan(&maxSinglePV)

		now := time.Now()
		mStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
		s.db.Model(&domain.Order{}).
			Where("user_id = ? AND status IN ? AND created_at >= ?", userID, paidStatuses, mStart).
			Select("COALESCE(SUM(GREATEST(total_pv, total_bv)), 0)").
			Scan(&monthlyPV)
	}

	cur := domain.NormalizeRank(user.HighestRank)
	ladder := []domain.MemberRank{domain.RankMember, domain.RankBrandPartner, domain.RankBrandAmbassador}
	rungs := make([]domain.RankRung, 0, 3)
	for _, code := range ladder {
		rungs = append(rungs, domain.RankRung{
			Code:    code,
			Label:   code.Label(),
			Earned:  code.Ordinal() <= cur.Ordinal(),
			Current: code == cur,
		})
	}

	resp := &domain.RankProgressResponse{
		CurrentRank:       cur,
		CurrentRankLabel:  cur.Label(),
		HighestSinglePV:   round2(maxSinglePV),
		MonthlyPersonalPV: round2(monthlyPV),
		MonthlyQualified:  monthlyPV >= cfg.MonthlyMinPersonalPV,
		Rungs:             rungs,
		Requirements:      []domain.RankRequirement{},
	}

	pct := func(c, t float64) int {
		if t <= 0 {
			return 100
		}
		p := int(math.Round((c / t) * 100))
		if p > 100 {
			p = 100
		}
		if p < 0 {
			p = 0
		}
		return p
	}

	switch cur {
	case domain.RankMember:
		nr := domain.RankBrandPartner
		resp.NextRank = &nr
		resp.NextRankLabel = nr.Label()
		resp.Requirements = []domain.RankRequirement{
			{
				Metric:  "SINGLE_ORDER_PV",
				Label:   "Single Qualifying Order PV (Cannot Be Accumulated)",
				Kind:    "pv",
				Current: round2(maxSinglePV),
				Target:  cfg.BrandPartnerMinPV,
				Percent: pct(maxSinglePV, cfg.BrandPartnerMinPV),
			},
		}
	case domain.RankBrandPartner:
		nr := domain.RankBrandAmbassador
		resp.NextRank = &nr
		resp.NextRankLabel = nr.Label()
		resp.Requirements = []domain.RankRequirement{
			{
				Metric:  "SINGLE_ORDER_PV",
				Label:   "Single Qualifying Order PV (Cannot Be Accumulated)",
				Kind:    "pv",
				Current: round2(maxSinglePV),
				Target:  cfg.BrandAmbassadorMinPV,
				Percent: pct(maxSinglePV, cfg.BrandAmbassadorMinPV),
			},
		}
	}

	return resp, nil
}

func (s *affiliateService) GetMemberDashboard(userID uuid.UUID) (*domain.MemberDashboardResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	directCount, _ := s.affiliateRepo.CountDownline(userID, 1)
	totalDownline, _ := s.affiliateRepo.CountDownline(userID, 0)
	wallet, _ := s.walletSvc.GetOrCreateWallet(userID)
	availPts := 0.0
	if wallet != nil {
		availPts = wallet.PointsBalance
	}
	lifetimePts, _ := s.walletSvc.SumLifetimePointsEarned(userID)
	rankProg, err := s.GetRankProgress(userID)
	if err != nil {
		return nil, err
	}
	rank := domain.NormalizeRank(user.HighestRank)
	return &domain.MemberDashboardResponse{
		MemberCode:      user.MemberCode,
		ReferralCode:    user.ReferralCode,
		MemberRank:      rank,
		MemberRankLabel: rank.Label(),
		TotalReferrals:  directCount,
		TotalDownline:   totalDownline,
		AvailablePoints: round2(availPts),
		LifetimePoints:  round2(lifetimePts),
		RankProgress:    *rankProg,
	}, nil
}

func (s *affiliateService) GetRankTrace(userID uuid.UUID) (*domain.MemberRankTraceResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	logs, _ := s.affiliateRepo.ListRankChangeLogs(userID)
	purchases, _ := s.affiliateRepo.GetDirectDownlinePurchases(userID)
	qualified := 0
	combined := 0.0
	for _, p := range purchases {
		if p.TotalSpend > 0 {
			qualified++
			combined += p.TotalSpend
		}
	}
	var maxSinglePV float64
	if s.db != nil {
		s.db.Model(&domain.Order{}).
			Where("user_id = ? AND status IN ?", userID, []domain.OrderStatus{domain.OrderStatusPaid, domain.OrderStatusProcessing, domain.OrderStatusShipped, domain.OrderStatusDelivered}).
			Select("COALESCE(MAX(GREATEST(total_pv, total_bv)), 0)").
			Scan(&maxSinglePV)
	}
	return &domain.MemberRankTraceResponse{
		UserID:          user.ID,
		MemberCode:      user.MemberCode,
		CurrentRank:     domain.NormalizeRank(user.HighestRank),
		HighestSinglePV: round2(maxSinglePV),
		RankChanges:     logs,
		DirectDownlines: purchases,
		QualifiedCount:  qualified,
		CombinedSpend:   round2(combined),
	}, nil
}

func (s *affiliateService) GetMyStats(userID uuid.UUID, referralCode string) (*domain.AffiliateStats, error) {
	totalEarned, err := s.affiliateRepo.SumCommissions(userID, "")
	if err != nil {
		return nil, err
	}
	pendingEarned, _ := s.affiliateRepo.SumCommissions(userID, "pending")
	directCount, _ := s.affiliateRepo.CountDownline(userID, 1)
	return &domain.AffiliateStats{
		TotalEarned:    totalEarned,
		PendingEarned:  pendingEarned,
		TotalReferrals: directCount,
		MyReferralCode: referralCode,
	}, nil
}

func (s *affiliateService) GetMyNetworkStats(userID uuid.UUID, referralCode string) (*domain.MLMNetworkStats, error) {
	nodes, err := s.affiliateRepo.GetDownlineFlat(userID, 10)
	if err != nil {
		return nil, err
	}
	totalDownline := int64(len(nodes))
	directReferrals := int64(0)
	downlineByLevel := make(map[int]int64)
	for _, n := range nodes {
		downlineByLevel[n.Level]++
		if n.Level == 1 {
			directReferrals++
		}
	}
	totalEarned, _ := s.affiliateRepo.SumCommissions(userID, "")
	pendingEarned, _ := s.affiliateRepo.SumCommissions(userID, "pending")
	earnedByLevel, _ := s.affiliateRepo.SumCommissionsByLevel(userID)
	conversions, _ := s.affiliateRepo.CountDirectDownlineConversions(userID)

	return &domain.MLMNetworkStats{
		TotalDownline:    totalDownline,
		DirectReferrals:  directReferrals,
		TotalEarned:      round2(totalEarned),
		PendingEarned:    round2(pendingEarned),
		EarnedByLevel:    earnedByLevel,
		DownlineByLevel:  downlineByLevel,
		MyReferralCode:   referralCode,
		LevelRates:       []float64{5, 8, 10},
		LeadershipRates:  map[string]float64{"M": 5, "BP": 8, "BA": 10},
		TotalConversions: conversions,
	}, nil
}

func (s *affiliateService) GetMySponsor(userID uuid.UUID) (*domain.SponsorInfo, error) {
	upline, err := s.affiliateRepo.GetUplineChain(userID, 1)
	if err != nil || len(upline) == 0 {
		return &domain.SponsorInfo{HasSponsor: false}, nil
	}
	sp := upline[0]
	return &domain.SponsorInfo{
		HasSponsor:   true,
		SponsorID:    sp.ID,
		MemberCode:   sp.MemberCode,
		FirstName:    sp.FirstName,
		LastName:     sp.LastName,
		Email:        sp.Email,
		Phone:        sp.Phone,
		ReferralCode: sp.ReferralCode,
		MemberRank:   domain.NormalizeRank(sp.HighestRank),
		JoinedAt:     sp.CreatedAt,
	}, nil
}

func (s *affiliateService) GetMyNetworkTree(userID uuid.UUID) (*domain.MLMTreeNode, error) {
	return s.buildTree(userID, 6)
}

func (s *affiliateService) GetAdminNetworkTree(rootUserID uuid.UUID) (*domain.MLMTreeNode, error) {
	tree, err := s.buildTree(rootUserID, 10)
	if err != nil {
		return nil, err
	}
	// Populate Admin-only upline chain up to root so Admin can traverse upline until company root.
	// Members calling GetMyNetworkTree NEVER receive ParentID or UplineChain.
	if rootUser, err := s.userRepo.FindByID(rootUserID); err == nil && rootUser != nil {
		tree.ParentID = rootUser.ReferredByID
	}
	if uplines, err := s.affiliateRepo.GetUplineChain(rootUserID, 30); err == nil && len(uplines) > 0 {
		// GetUplineChain returns [directSponsor, ..., root]; reverse to [root, ..., directSponsor]
		chain := make([]domain.UplineBreadcrumb, 0, len(uplines))
		for i := len(uplines) - 1; i >= 0; i-- {
			u := uplines[i]
			chain = append(chain, domain.UplineBreadcrumb{
				UserID:     u.ID,
				MemberCode: u.MemberCode,
				FirstName:  u.FirstName,
				LastName:   u.LastName,
				MemberRank: domain.NormalizeRank(u.HighestRank),
			})
		}
		tree.UplineChain = chain
	}
	return tree, nil
}

func (s *affiliateService) buildTree(rootID uuid.UUID, maxDepth int) (*domain.MLMTreeNode, error) {
	root, err := s.userRepo.FindByID(rootID)
	if err != nil {
		return nil, err
	}
	nodes, err := s.affiliateRepo.GetDownlineFlat(rootID, maxDepth)
	if err != nil {
		return nil, err
	}
	rootNode := &domain.MLMTreeNode{
		UserID:       root.ID,
		MemberCode:   root.MemberCode,
		FirstName:    root.FirstName,
		LastName:     root.LastName,
		Email:        root.Email,
		ReferralCode: root.ReferralCode,
		MemberRank:   domain.NormalizeRank(root.HighestRank),
		Level:        0,
		JoinedAt:     root.CreatedAt,
		Children:     []*domain.MLMTreeNode{},
	}
	purchases, _ := s.affiliateRepo.GetDirectDownlinePurchases(rootID)
	spendMap := make(map[uuid.UUID]domain.DirectDownlinePurchase, len(purchases))
	for _, p := range purchases {
		spendMap[p.UserID] = p
	}
	nodeMap := make(map[uuid.UUID]*domain.MLMTreeNode, len(nodes)+1)
	nodeMap[rootID] = rootNode
	for i := range nodes {
		n := &nodes[i]
		p := spendMap[n.UserID]
		nodeMap[n.UserID] = &domain.MLMTreeNode{
			UserID:       n.UserID,
			MemberCode:   n.MemberCode,
			FirstName:    n.FirstName,
			LastName:     n.LastName,
			Email:        n.Email,
			ReferralCode: n.ReferralCode,
			MemberRank:   domain.NormalizeRank(n.MemberRank),
			Level:        n.Level,
			JoinedAt:     n.JoinedAt,
			TotalOrders:  p.OrderCount,
			TotalSpend:   p.TotalSpend,
			Children:     []*domain.MLMTreeNode{},
		}
	}
	for i := range nodes {
		n := &nodes[i]
		if n.ParentID != nil {
			if parent, ok := nodeMap[*n.ParentID]; ok {
				parent.Children = append(parent.Children, nodeMap[n.UserID])
			}
		}
	}
	return rootNode, nil
}

func (s *affiliateService) ListMyCommissions(userID uuid.UUID, page, pageSize int) ([]domain.AffiliateCommission, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	return s.affiliateRepo.ListCommissions(&userID, "", page, pageSize)
}

func (s *affiliateService) ListAllCommissions(status string, page, pageSize int) ([]domain.AffiliateCommission, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.affiliateRepo.ListCommissions(nil, status, page, pageSize)
}

func (s *affiliateService) ApproveCommission(id uuid.UUID) error {
	return s.affiliateRepo.ApproveCommission(id)
}

func (s *affiliateService) MarkCommissionPaid(id uuid.UUID) error {
	comm, err := s.affiliateRepo.GetCommissionByID(id)
	if err != nil {
		return err
	}
	if comm.Status == "paid" {
		return nil
	}
	desc := fmt.Sprintf("%s · %s", comm.BonusType, comm.OrderNo)
	if _, err := s.walletSvc.CreditPoints(comm.ReferrerID, comm.CommissionAmt, strings.ToLower(comm.BonusType), comm.OrderNo, desc); err != nil {
		return fmt.Errorf("failed to credit wallet: %w", err)
	}
	return s.affiliateRepo.MarkPaid(id)
}
