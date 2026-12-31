package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type bonusRunService struct {
	db            *gorm.DB
	affiliateRepo domain.AffiliateRepository
	affiliateSvc  domain.AffiliateService
	userRepo      domain.UserRepository
	walletSvc     domain.WalletService
}

func NewBonusRunService(
	db *gorm.DB,
	affiliateRepo domain.AffiliateRepository,
	affiliateSvc domain.AffiliateService,
	userRepo domain.UserRepository,
	walletSvc domain.WalletService,
) domain.BonusRunService {
	return &bonusRunService{
		db:            db,
		affiliateRepo: affiliateRepo,
		affiliateSvc:  affiliateSvc,
		userRepo:      userRepo,
		walletSvc:     walletSvc,
	}
}

func loadAGPlanConfig(s *domain.AffiliateSettings) AGPlanConfig {
	cfg := DefaultAGPlanConfig()
	if s == nil {
		return cfg
	}
	if s.TeamPerfGen1Rate > 0 {
		cfg.TeamPerfGen1Rate = s.TeamPerfGen1Rate
	}
	if s.TeamPerfGen2Rate > 0 {
		cfg.TeamPerfGen2Rate = s.TeamPerfGen2Rate
	}
	if s.BAIncentiveRate > 0 {
		cfg.BAIncentiveRate = s.BAIncentiveRate
	}
	if s.BAMentorshipRate > 0 {
		cfg.BAMentorshipRate = s.BAMentorshipRate
	}
	if s.BrandPartnerMinPV > 0 {
		cfg.BrandPartnerMinPV = s.BrandPartnerMinPV
	}
	if s.BrandAmbassadorMinPV > 0 {
		cfg.BrandAmbassadorMinPV = s.BrandAmbassadorMinPV
	}
	if s.MonthlyMinPersonalPV > 0 {
		cfg.MonthlyMinPersonalPV = s.MonthlyMinPersonalPV
	}
	if s.DailySettlementDays >= 0 {
		cfg.DailySettlementDays = s.DailySettlementDays
	}
	parseRankMap := func(raw string, dst map[domain.MemberRank]float64) {
		var tmp map[string]float64
		if err := json.Unmarshal([]byte(raw), &tmp); err == nil && len(tmp) > 0 {
			for k, v := range tmp {
				dst[domain.NormalizeRank(domain.MemberRank(k))] = v
			}
		}
	}
	parseRankMap(s.IntroducerRates, cfg.IntroducerRates)
	parseRankMap(s.RepurchaseRates, cfg.RepurchaseRates)
	return cfg
}

// CalculateDailyBonus handles BOTH official AG Compensation Plan bonus cycles:
// - runType == "daily"   (stmtDate YYYY-MM-DD): Benefit 1 (Introducer 5%/8%/10% initial purchase) + Benefit 2 (Personal Rebate / Repurchase 5%/8%/10% repeat purchase), +7 days settlement
// - runType == "monthly" (stmtDate YYYY-MM):    Benefit 3 (Team Performance 5%/10% compress) + Benefit 4 (BA Incentive 3%) + Benefit 5 (Ambassador Mentorship 1%), credited on 5th of next month
func (s *bonusRunService) CalculateDailyBonus(req domain.CalculateBonusRunRequest, adminEmail string) (*domain.BonusRunDetailResponse, error) {
	runType := strings.ToLower(strings.TrimSpace(req.RunType))
	if runType != "monthly" {
		runType = "daily"
	}
	stmtDate := strings.TrimSpace(req.StmtDate)

	if runType == "daily" {
		if _, err := time.Parse("2006-01-02", stmtDate); err != nil {
			return nil, errors.New("daily stmtDate must be YYYY-MM-DD")
		}
	} else {
		if _, err := time.Parse("2006-01", stmtDate); err != nil {
			return nil, errors.New("monthly stmtDate must be YYYY-MM")
		}
	}

	// Prevent overwriting a confirmed run; allow clean rerun if calculated
	var existing domain.BonusRun
	err := s.db.Where("run_type = ? AND stmt_date = ?", runType, stmtDate).Order("created_at DESC").First(&existing).Error
	if err == nil {
		if existing.Status == "confirmed" {
			return nil, fmt.Errorf("%s statement %s is already confirmed and locked", runType, stmtDate)
		}
		if !req.IsRerun {
			return nil, fmt.Errorf("%s statement %s already has a calculated run — enable Rerun to recalculate", runType, stmtDate)
		}
		s.db.Where("bonus_run_id = ?", existing.ID).Delete(&domain.BonusDailyRecord{})
		s.db.Where("status = 'pending' AND remark LIKE ?", fmt.Sprintf("%%[RUN:%s:%s]%%", runType, stmtDate)).Delete(&domain.AffiliateCommission{})
		s.db.Delete(&existing)
	}

	logs := make([]string, 0, 64)
	addLog := func(msg string) {
		logs = append(logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg))
	}

	settings, err := s.affiliateRepo.GetSettings()
	if err != nil {
		return nil, err
	}
	cfg := loadAGPlanConfig(settings)

	// Load all members
	var users []domain.User
	if err := s.db.Where("deleted_at IS NULL").Find(&users).Error; err != nil {
		return nil, err
	}
	nodeByID := make(map[uuid.UUID]*AGMemberNode, len(users))
	nodeByCode := make(map[string]*AGMemberNode, len(users))
	allNodes := make([]*AGMemberNode, 0, len(users))
	for i := range users {
		u := &users[i]
		name := strings.TrimSpace(u.FirstName + " " + u.LastName)
		if name == "" {
			name = u.Email
		}
		n := &AGMemberNode{
			ID:         u.ID,
			MemberCode: u.MemberCode,
			Name:       name,
			Rank:       domain.NormalizeRank(u.HighestRank),
			IsActive:   u.IsActive,
			ParentID:   u.ReferredByID,
		}
		nodeByID[u.ID] = n
		allNodes = append(allNodes, n)
		if u.ReferralCode != "" {
			nodeByCode[strings.ToUpper(u.ReferralCode)] = n
		}
		if u.MemberCode != "" {
			nodeByCode[strings.ToUpper(u.MemberCode)] = n
		}
		if u.Phone != "" {
			nodeByCode[strings.TrimSpace(u.Phone)] = n
		}
	}

	type memberAcc struct {
		node            *AGMemberNode
		personalPV      float64
		groupPV         float64
		introducerBonus float64
		repurchaseBonus float64
		teamPerfBonus   float64
		baIncentive     float64
		baMentorship    float64
	}
	accMap := make(map[uuid.UUID]*memberAcc, len(allNodes))
	for _, n := range allNodes {
		accMap[n.ID] = &memberAcc{node: n}
	}

	runTag := fmt.Sprintf("[RUN:%s:%s]", runType, stmtDate)
	commissions := make([]domain.AffiliateCommission, 0)
	processedOrderIDs := make([]string, 0)
	totalSales := 0.0
	totalPV := 0.0
	totalIntro := 0.0
	totalRepurch := 0.0
	totalTeam := 0.0
	totalBA := 0.0
	totalMentor := 0.0
	memberOrderCount := 0
	guestOrderCount := 0

	paidStatuses := []domain.OrderStatus{
		domain.OrderStatusPaid,
		domain.OrderStatusProcessing,
		domain.OrderStatusShipped,
		domain.OrderStatusDelivered,
	}

	if runType == "daily" {
		addLog(fmt.Sprintf("START AG Daily Bonus Run (Introducer + Personal Rebate/Repurchase) — stmtDate=%s, rerun=%v, by=%s", stmtDate, req.IsRerun, adminEmail))
		addLog(fmt.Sprintf("AG Config — M:%.0f%% / BP:%.0f%% / BA:%.0f%%, Settlement=+%d days, Ignore7DayHold=%v",
			cfg.IntroducerRates[domain.RankMember], cfg.IntroducerRates[domain.RankBrandPartner], cfg.IntroducerRates[domain.RankBrandAmbassador],
			cfg.DailySettlementDays, req.Ignore7DayHold))

		parsedDate, _ := time.Parse("2006-01-02", stmtDate)
		// Official rule: credited at 00:00 seven days after purchase date (e.g. Nov 1 -> Nov 8)
		purchaseDate := parsedDate.AddDate(0, 0, -cfg.DailySettlementDays)
		dayStart := time.Date(purchaseDate.Year(), purchaseDate.Month(), purchaseDate.Day(), 0, 0, 0, 0, time.Local)
		dayEnd := dayStart.Add(24 * time.Hour)

		var orders []domain.Order
		q := s.db.Where("affiliate_earned = false AND status IN ?", paidStatuses)
		if !req.IncludeAllUnbonused {
			if req.Ignore7DayHold {
				sStart := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.Local)
				q = q.Where("created_at >= ? AND created_at < ?", sStart, sStart.Add(24*time.Hour))
			} else {
				q = q.Where("created_at >= ? AND created_at < ?", dayStart, dayEnd)
			}
		}
		if err := q.Order("created_at ASC").Find(&orders).Error; err != nil {
			return nil, err
		}
		addLog(fmt.Sprintf("Step 1/4: Loaded %d members & %d unbonused paid order(s)", len(allNodes), len(orders)))

		getUpline := func(start *AGMemberNode, includeStart bool) []*AGMemberNode {
			chain := []*AGMemberNode{}
			visited := map[uuid.UUID]bool{}
			curr := start
			if includeStart && curr != nil {
				chain = append(chain, curr)
				visited[curr.ID] = true
			}
			for curr != nil && curr.ParentID != nil && len(chain) < 30 {
				pid := *curr.ParentID
				if visited[pid] {
					break
				}
				visited[pid] = true
				p := nodeByID[pid]
				if p == nil {
					break
				}
				chain = append(chain, p)
				curr = p
			}
			return chain
		}

		addLog("Step 2/4: Evaluating single-order rank qualifications (BP >= 2,500 PV, BA >= 10,000 PV) & computing incentives...")
		saleLogs := make([]string, 0, len(orders))

		for _, o := range orders {
			pv := o.TotalPV
			if pv <= 0 {
				pv = o.TotalBV
			}
			if pv <= 0 {
				pv = o.SubTotal
			}
			totalSales += o.TotalAmount
			totalPV += pv
			processedOrderIDs = append(processedOrderIDs, o.ID.String())

			payoutDue := o.CreatedAt.AddDate(0, 0, cfg.DailySettlementDays)
			oID := o.ID

			if o.BuyerType == "G" {
				guestOrderCount++
				sponsor := nodeByCode[strings.ToUpper(strings.TrimSpace(o.SponsorCode))]
				if sponsor == nil {
					sponsor = nodeByCode[strings.TrimSpace(o.SponsorCode)]
				}
				if sponsor == nil {
					continue
				}
				chain := getUpline(sponsor, true)
				lines := CalcIntroducerIncentive(nil, pv, chain, cfg)
				sl := fmt.Sprintf("Guest Order %s (PV %.2f, sponsor %s):", o.OrderNo, pv, sponsor.MemberCode)
				for _, l := range lines {
					accMap[l.EarnerID].introducerBonus += l.Amount
					totalIntro += l.Amount
					commissions = append(commissions, domain.AffiliateCommission{
						ReferrerID:     l.EarnerID,
						OrderID:        &oID,
						OrderNo:        o.OrderNo,
						BonusType:      l.BonusType,
						GiverName:      o.GuestName,
						EarnerRank:     l.EarnerRank,
						SaleAmount:     o.TotalAmount,
						OrderBV:        pv,
						CommissionRate: l.Rate,
						CommissionAmt:  l.Amount,
						Currency:       "MYR",
						Status:         "pending",
						Level:          l.Level,
						Remark:         l.Description + " " + runTag,
						PayoutDueAt:    &payoutDue,
					})
					sl += fmt.Sprintf(" %s %s %.0f%% = RM%.2f;", nodeByID[l.EarnerID].MemberCode, l.BonusType, l.Rate, l.Amount)
				}
				saleLogs = append(saleLogs, sl)
				continue
			}

			memberOrderCount++
			buyer := nodeByID[o.UserID]
			if buyer == nil {
				continue
			}
			accMap[buyer.ID].personalPV += pv
			accMap[buyer.ID].groupPV += pv

			// Single-order rank qualification (PV cannot be accumulated)
			qualifiedRank := RankForSingleOrderPV(pv, cfg)
			if qualifiedRank.Ordinal() > buyer.Rank.Ordinal() {
				_ = s.affiliateSvc.EvaluateSingleOrderRankUpgrade(buyer.ID, pv, "SINGLE_ORDER_QUALIFICATION")
				buyer.Rank = qualifiedRank
				addLog(fmt.Sprintf("  -> Rank Upgraded: %s (%s) promoted to %s via single order %s (%.2f PV)",
					buyer.MemberCode, buyer.Name, qualifiedRank.Label(), o.OrderNo, pv))
			}

			upline := getUpline(buyer, false)
			var lines []AGPayoutLine
			if o.IsFirstOrder {
				// Benefit 1: Introducer Incentive (initial purchase only; NO personal rebate for buyer)
				lines = CalcIntroducerIncentive(buyer, pv, upline, cfg)
			} else {
				// Benefit 2: Personal Rebate / Repurchase Incentive (self + differential upline)
				lines = CalcRepurchaseIncentive(buyer, pv, upline, cfg)
			}

			kindLabel := "Repeat"
			if o.IsFirstOrder {
				kindLabel = "Initial"
			}
			sl := fmt.Sprintf("Order %s (%s, %s %s, %.2f PV):", o.OrderNo, kindLabel, buyer.MemberCode, buyer.Rank, pv)
			for _, l := range lines {
				if l.BonusType == domain.BonusTypeIntroducer {
					accMap[l.EarnerID].introducerBonus += l.Amount
					totalIntro += l.Amount
				} else {
					accMap[l.EarnerID].repurchaseBonus += l.Amount
					totalRepurch += l.Amount
				}
				commissions = append(commissions, domain.AffiliateCommission{
					ReferrerID:     l.EarnerID,
					RefereeID:      l.GiverID,
					OrderID:        &oID,
					OrderNo:        o.OrderNo,
					BonusType:      l.BonusType,
					GiverName:      l.GiverName,
					EarnerRank:     l.EarnerRank,
					SaleAmount:     o.TotalAmount,
					OrderBV:        pv,
					CommissionRate: l.Rate,
					CommissionAmt:  l.Amount,
					Currency:       "MYR",
					Status:         "pending",
					Level:          l.Level,
					Remark:         l.Description + " " + runTag,
					PayoutDueAt:    &payoutDue,
				})
				sl += fmt.Sprintf(" %s %s %.0f%% = RM%.2f;", nodeByID[l.EarnerID].MemberCode, l.BonusType, l.Rate, l.Amount)
			}
			saleLogs = append(saleLogs, sl)
		}

		addLog(fmt.Sprintf("Step 3/4: Daily Calculation Done — Introducer RM%.2f + Repurchase RM%.2f = RM%.2f",
			round2(totalIntro), round2(totalRepurch), round2(totalIntro+totalRepurch)))
		addLog(fmt.Sprintf("==== Per-Order Incentive Distribution (%d order(s)) ====", len(saleLogs)))
		for _, sl := range saleLogs {
			addLog(sl)
		}
	} else {
		// ── MONTHLY RUN (Benefits 3, 4, 5 — credited 5th of next month) ──────
		addLog(fmt.Sprintf("START AG Monthly Bonus Run (Team Performance + BA 3%% + Mentorship 1%%) — month=%s, rerun=%v, by=%s", stmtDate, req.IsRerun, adminEmail))
		parsedMonth, _ := time.Parse("2006-01", stmtDate)
		mStart := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, time.Local)
		mEnd := mStart.AddDate(0, 1, 0)
		payoutDue := time.Date(mEnd.Year(), mEnd.Month(), 5, 0, 0, 0, 0, time.Local)

		var orders []domain.Order
		if err := s.db.Where("status IN ? AND buyer_type = 'M' AND created_at >= ? AND created_at < ?", paidStatuses, mStart, mEnd).
			Find(&orders).Error; err != nil {
			return nil, err
		}
		memberOrderCount = len(orders)
		for _, o := range orders {
			pv := o.TotalPV
			if pv <= 0 {
				pv = o.TotalBV
			}
			if pv <= 0 {
				pv = o.SubTotal
			}
			totalSales += o.TotalAmount
			totalPV += pv
			if n, ok := nodeByID[o.UserID]; ok {
				n.MonthlyPV += pv
				accMap[n.ID].personalPV += pv
				accMap[n.ID].groupPV += pv
			}
		}
		// Propagate monthly group PV upward for display
		for _, n := range allNodes {
			if n.MonthlyPV <= 0 {
				continue
			}
			curr := n
			visited := map[uuid.UUID]bool{n.ID: true}
			for curr.ParentID != nil {
				pid := *curr.ParentID
				if visited[pid] {
					break
				}
				visited[pid] = true
				if pAcc, ok := accMap[pid]; ok {
					pAcc.groupPV += n.MonthlyPV
				}
				curr = nodeByID[pid]
				if curr == nil {
					break
				}
			}
		}
		addLog(fmt.Sprintf("Step 1/3: Aggregated %d paid member order(s) for %s — Total Sales RM%.2f, Total PV %.2f",
			len(orders), stmtDate, totalSales, totalPV))

		lines := CalcMonthlyIncentives(allNodes, cfg)
		for _, l := range lines {
			switch l.BonusType {
			case domain.BonusTypeTeamPerf:
				accMap[l.EarnerID].teamPerfBonus += l.Amount
				totalTeam += l.Amount
			case domain.BonusTypeBAIncentive:
				accMap[l.EarnerID].baIncentive += l.Amount
				totalBA += l.Amount
			case domain.BonusTypeBAMentorship:
				accMap[l.EarnerID].baMentorship += l.Amount
				totalMentor += l.Amount
			}
			commissions = append(commissions, domain.AffiliateCommission{
				ReferrerID:     l.EarnerID,
				RefereeID:      l.GiverID,
				OrderNo:        "MTH-" + stmtDate,
				BonusType:      l.BonusType,
				GiverName:      l.GiverName,
				EarnerRank:     l.EarnerRank,
				SaleAmount:     l.BasisPV,
				OrderBV:        l.BasisPV,
				CommissionRate: l.Rate,
				CommissionAmt:  l.Amount,
				Currency:       "MYR",
				Status:         "pending",
				Level:          l.Level,
				Remark:         l.Description + " " + runTag,
				PayoutDueAt:    &payoutDue,
			})
		}
		addLog(fmt.Sprintf("Step 2/3: Monthly Incentives — Team Perf RM%.2f | BA 3%% RM%.2f | Mentorship 1%% RM%.2f (Payout Due: %s)",
			round2(totalTeam), round2(totalBA), round2(totalMentor), payoutDue.Format("2006-01-02")))
	}

	// Build sorted earner summary
	earners := make([]*memberAcc, 0)
	for _, a := range accMap {
		tot := a.introducerBonus + a.repurchaseBonus + a.teamPerfBonus + a.baIncentive + a.baMentorship
		if tot > 0 || a.personalPV > 0 {
			earners = append(earners, a)
		}
	}
	sort.Slice(earners, func(i, j int) bool {
		ti := earners[i].introducerBonus + earners[i].repurchaseBonus + earners[i].teamPerfBonus + earners[i].baIncentive + earners[i].baMentorship
		tj := earners[j].introducerBonus + earners[j].repurchaseBonus + earners[j].teamPerfBonus + earners[j].baIncentive + earners[j].baMentorship
		return ti > tj
	})

	earnerCount := 0
	addLog(fmt.Sprintf("==== AG Payout Summary (%s %s) ====", strings.ToUpper(runType), stmtDate))
	for _, e := range earners {
		tot := round2(e.introducerBonus + e.repurchaseBonus + e.teamPerfBonus + e.baIncentive + e.baMentorship)
		if tot > 0 {
			earnerCount++
			addLog(fmt.Sprintf("%s (%s, %s) -> RM%.2f [Intro:%.2f | Repurch:%.2f | Team:%.2f | BA3%%:%.2f | Mentor1%%:%.2f]",
				e.node.MemberCode, e.node.Name, e.node.Rank, tot,
				e.introducerBonus, e.repurchaseBonus, e.teamPerfBonus, e.baIncentive, e.baMentorship))
		}
	}

	grandTotal := round2(totalIntro + totalRepurch + totalTeam + totalBA + totalMentor)
	addLog(fmt.Sprintf("FINAL: %d earner(s), Total Payout RM%.2f — Status: CALCULATED (awaiting Admin Confirm)", earnerCount, grandTotal))

	orderIDsJSON, _ := json.Marshal(processedOrderIDs)
	logsJSON, _ := json.Marshal(logs)

	run := domain.BonusRun{
		ID:                     uuid.New(),
		RunType:                runType,
		StmtDate:               stmtDate,
		Status:                 "calculated",
		IsRerun:                req.IsRerun,
		OrderCount:             memberOrderCount,
		GuestOrderCount:        guestOrderCount,
		EarnerCount:            earnerCount,
		TotalCompanySales:      round2(totalSales),
		TotalPV:                round2(totalPV),
		TotalBV:                round2(totalPV),
		TotalIntroducerBonus:   round2(totalIntro),
		TotalRepurchaseBonus:   round2(totalRepurch),
		TotalTeamPerfBonus:     round2(totalTeam),
		TotalBAIncentiveBonus:  round2(totalBA),
		TotalBAMentorshipBonus: round2(totalMentor),
		TotalBonusPayout:       grandTotal,
		OrderIDs:               string(orderIDsJSON),
		ProcessLogs:            string(logsJSON),
		CalculatedBy:           adminEmail,
	}

	records := make([]domain.BonusDailyRecord, 0, len(earners))
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&run).Error; err != nil {
			return err
		}
		for _, e := range earners {
			tot := round2(e.introducerBonus + e.repurchaseBonus + e.teamPerfBonus + e.baIncentive + e.baMentorship)
			rec := domain.BonusDailyRecord{
				BonusRunID:        run.ID,
				RunType:           runType,
				StmtDate:          stmtDate,
				UserID:            e.node.ID,
				MemberCode:        e.node.MemberCode,
				MemberName:        e.node.Name,
				MemberRank:        e.node.Rank,
				HighestRank:       e.node.Rank,
				PersonalPV:        round2(e.personalPV),
				GroupPV:           round2(e.groupPV),
				IntroducerBonus:   round2(e.introducerBonus),
				RepurchaseBonus:   round2(e.repurchaseBonus),
				TeamPerfBonus:     round2(e.teamPerfBonus),
				BAIncentiveBonus:  round2(e.baIncentive),
				BAMentorshipBonus: round2(e.baMentorship),
				TotalBonus:        tot,
				Status:            "calculated",
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
			records = append(records, rec)
		}
		for i := range commissions {
			if err := tx.Create(&commissions[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &domain.BonusRunDetailResponse{
		Run:         run,
		Logs:        logs,
		Records:     records,
		Commissions: commissions,
	}, nil
}

// ConfirmDailyBonus atomically credits every earner's wallet, marks commissions paid,
// and marks daily orders as affiliate_earned = true so they can never be double-paid.
func (s *bonusRunService) ConfirmDailyBonus(runID uuid.UUID, adminEmail string) (*domain.BonusRunDetailResponse, error) {
	var run domain.BonusRun
	if err := s.db.First(&run, "id = ?", runID).Error; err != nil {
		return nil, errors.New("bonus run not found")
	}
	if run.Status == "confirmed" {
		return nil, errors.New("bonus run is already confirmed")
	}

	var records []domain.BonusDailyRecord
	if err := s.db.Where("bonus_run_id = ?", run.ID).Find(&records).Error; err != nil {
		return nil, err
	}

	var logs []string
	_ = json.Unmarshal([]byte(run.ProcessLogs), &logs)
	logs = append(logs, fmt.Sprintf("[%s] CONFIRM START (%s %s) — crediting wallets by %s",
		time.Now().Format("15:04:05"), strings.ToUpper(run.RunType), run.StmtDate, adminEmail))

	var orderIDStrings []string
	_ = json.Unmarshal([]byte(run.OrderIDs), &orderIDStrings)

	creditedCount := 0
	creditedTotal := 0.0
	now := time.Now()
	refTag := fmt.Sprintf("STMT-%s-%s", strings.ToUpper(run.RunType), run.StmtDate)

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var lockedRun domain.BonusRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedRun, "id = ?", run.ID).Error; err != nil {
			return err
		}
		if lockedRun.Status == "confirmed" {
			return errors.New("bonus run is already confirmed")
		}

		// Atomic transactional wallet credit directly on tx (no nested/external transaction)
		creditLine := func(uid uuid.UUID, amt float64, txType, desc string) error {
			if amt <= 0 {
				return nil
			}
			var wallet domain.Wallet
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", uid).First(&wallet).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					wallet = domain.Wallet{ID: uuid.New(), UserID: uid, RMBalance: 0, PointsBalance: 0}
					if err := tx.Create(&wallet).Error; err != nil {
						return fmt.Errorf("create wallet: %w", err)
					}
				} else {
					return err
				}
			}
			if err := tx.Model(&domain.Wallet{}).Where("id = ?", wallet.ID).
				Update("points_balance", gorm.Expr("points_balance + ?", amt)).Error; err != nil {
				return err
			}
			wtx := domain.WalletTransaction{
				WalletID:    wallet.ID,
				UserID:      uid,
				Amount:      amt,
				BalanceType: "POINTS",
				Type:        txType,
				RefID:       refTag,
				OrderNo:     refTag,
				Description: desc,
			}
			if err := tx.Create(&wtx).Error; err != nil {
				return err
			}
			creditedTotal += amt
			return nil
		}

		for _, rec := range records {
			if err := creditLine(rec.UserID, rec.IntroducerBonus, "introducer_incentive", fmt.Sprintf("Introducer Incentive · %s", run.StmtDate)); err != nil {
				return err
			}
			if err := creditLine(rec.UserID, rec.RepurchaseBonus, "repurchase_incentive", fmt.Sprintf("Personal Rebate / Repurchase · %s", run.StmtDate)); err != nil {
				return err
			}
			if err := creditLine(rec.UserID, rec.TeamPerfBonus, "team_performance", fmt.Sprintf("Team Performance Incentive · %s", run.StmtDate)); err != nil {
				return err
			}
			if err := creditLine(rec.UserID, rec.BAIncentiveBonus, "ba_incentive", fmt.Sprintf("Brand Ambassador Incentive (3%%) · %s", run.StmtDate)); err != nil {
				return err
			}
			if err := creditLine(rec.UserID, rec.BAMentorshipBonus, "ba_mentorship", fmt.Sprintf("Ambassador Mentorship (1%%) · %s", run.StmtDate)); err != nil {
				return err
			}
			if rec.TotalBonus > 0 {
				creditedCount++
			}
		}

		logs = append(logs, fmt.Sprintf("[%s] CONFIRM COMPLETE — credited %d member(s), total RM%.2f, locked %d order(s). Statement %s LOCKED.",
			now.Format("15:04:05"), creditedCount, round2(creditedTotal), len(orderIDStrings), run.StmtDate))
		logsJSON, _ := json.Marshal(logs)

		run.Status = "confirmed"
		run.ConfirmedBy = adminEmail
		run.ConfirmedAt = &now
		run.ProcessLogs = string(logsJSON)

		if err := tx.Save(&run).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.BonusDailyRecord{}).Where("bonus_run_id = ?", run.ID).Update("status", "confirmed").Error; err != nil {
			return err
		}
		runTag := fmt.Sprintf("%%[RUN:%s:%s]%%", run.RunType, run.StmtDate)
		if err := tx.Model(&domain.AffiliateCommission{}).
			Where("status = 'pending' AND remark LIKE ?", runTag).
			Updates(map[string]interface{}{"status": "paid", "paid_at": &now}).Error; err != nil {
			return err
		}
		if run.RunType == "daily" && len(orderIDStrings) > 0 {
			if err := tx.Model(&domain.Order{}).Where("id IN ?", orderIDStrings).Update("affiliate_earned", true).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetBonusRunDetail(run.ID)
}

func (s *bonusRunService) ListBonusRuns(page, pageSize int) ([]domain.BonusRun, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	var total int64
	s.db.Model(&domain.BonusRun{}).Count(&total)
	var runs []domain.BonusRun
	err := s.db.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&runs).Error
	return runs, total, err
}

func (s *bonusRunService) GetBonusRunDetail(runID uuid.UUID) (*domain.BonusRunDetailResponse, error) {
	var run domain.BonusRun
	if err := s.db.First(&run, "id = ?", runID).Error; err != nil {
		return nil, err
	}
	var logs []string
	_ = json.Unmarshal([]byte(run.ProcessLogs), &logs)
	var records []domain.BonusDailyRecord
	s.db.Where("bonus_run_id = ?", run.ID).Order("total_bonus DESC").Find(&records)
	var commissions []domain.AffiliateCommission
	runTag := fmt.Sprintf("%%[RUN:%s:%s]%%", run.RunType, run.StmtDate)
	s.db.Preload("Referrer").Where("remark LIKE ?", runTag).Order("created_at ASC").Find(&commissions)

	return &domain.BonusRunDetailResponse{
		Run:         run,
		Logs:        logs,
		Records:     records,
		Commissions: commissions,
	}, nil
}

func (s *bonusRunService) ListMyBonusStatements(userID uuid.UUID, page, pageSize int) ([]domain.BonusDailyRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	var total int64
	q := s.db.Model(&domain.BonusDailyRecord{}).Where("user_id = ? AND status = 'confirmed'", userID)
	q.Count(&total)
	var items []domain.BonusDailyRecord
	err := q.Order("stmt_date DESC, created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *bonusRunService) GetBonusStatementDetail(recordID uuid.UUID, requesterID uuid.UUID, isAdmin bool) (*domain.BonusStatementDetailResponse, error) {
	var rec domain.BonusDailyRecord
	if err := s.db.First(&rec, "id = ?", recordID).Error; err != nil {
		return nil, errors.New("bonus statement not found")
	}
	if !isAdmin && rec.UserID != requesterID {
		return nil, errors.New("access denied")
	}
	var run domain.BonusRun
	_ = s.db.First(&run, "id = ?", rec.BonusRunID).Error

	runTag := fmt.Sprintf("%%[RUN:%s:%s]%%", rec.RunType, rec.StmtDate)
	var commissions []domain.AffiliateCommission
	s.db.Preload("Referrer").Preload("Referee").
		Where("referrer_id = ? AND remark LIKE ?", rec.UserID, runTag).
		Order("bonus_type ASC, level ASC, created_at ASC").
		Find(&commissions)

	type catDef struct {
		code  string
		label string
	}
	defs := []catDef{
		{domain.BonusTypeIntroducer, "Introducer Incentive (5%–10% Differential)"},
		{domain.BonusTypeRepurchase, "Personal Rebate / Repurchase (5%–10%)"},
		{domain.BonusTypeTeamPerf, "Team Performance Incentive (Gen 1 5% · Gen 2 10%)"},
		{domain.BonusTypeBAIncentive, "Brand Ambassador Incentive (3% Breakaway)"},
		{domain.BonusTypeBAMentorship, "Ambassador Mentorship Incentive (1% 1st-Gen BA)"},
	}

	summaryMap := make(map[string]*domain.BonusCategorySummary, len(defs))
	for _, d := range defs {
		summaryMap[d.code] = &domain.BonusCategorySummary{
			BonusType: d.code,
			Label:     d.label,
		}
	}
	for _, c := range commissions {
		if entry, ok := summaryMap[c.BonusType]; ok {
			entry.Count++
			pv := c.OrderBV
			if pv <= 0 {
				pv = c.SaleAmount
			}
			entry.TotalPV = round2(entry.TotalPV + pv)
			entry.TotalAmt = round2(entry.TotalAmt + c.CommissionAmt)
		}
	}
	// Fallback totals from BonusDailyRecord for historical seeded statements without raw commission rows
	if len(commissions) == 0 {
		summaryMap[domain.BonusTypeIntroducer].TotalAmt = rec.IntroducerBonus
		summaryMap[domain.BonusTypeRepurchase].TotalAmt = rec.RepurchaseBonus
		summaryMap[domain.BonusTypeTeamPerf].TotalAmt = rec.TeamPerfBonus
		summaryMap[domain.BonusTypeBAIncentive].TotalAmt = rec.BAIncentiveBonus
		summaryMap[domain.BonusTypeBAMentorship].TotalAmt = rec.BAMentorshipBonus
	}

	summary := make([]domain.BonusCategorySummary, 0, len(defs))
	for _, d := range defs {
		summary = append(summary, *summaryMap[d.code])
	}

	return &domain.BonusStatementDetailResponse{
		Statement:   rec,
		Run:         run,
		Summary:     summary,
		Commissions: commissions,
	}, nil
}
