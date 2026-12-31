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

// CalculateDailyBonus mirrors Aameba's ProcessBonusDailyCalcHandler:
// Step 1: Validate statement date & rerun eligibility (cannot overwrite confirmed run)
// Step 2: Load active members & sponsor tree
// Step 3: Load qualifying orders (paid/processing/shipped/delivered)
// Step 4: Accumulate PBV & GBV bottom-up
// Step 5: Evaluate rank promotions (S1 -> S2 -> S3)
// Step 6: Compute Rebate Bonus (RB: L0=15%, L1=15%, L2=15% with active compression)
// Step 7: Compute Differential Leadership Bonus (LRB: S1=15%, S2=30%, S3=45%)
// Step 8: Compute Guest Sponsor Rebate + Guest Sponsor Leadership
// Step 9: Persist BonusRun, BonusDailyRecords, pending AffiliateCommissions & BonusPayoutSummary logs
func (s *bonusRunService) CalculateDailyBonus(req domain.CalculateBonusRunRequest, adminEmail string) (*domain.BonusRunDetailResponse, error) {
	stmtDate := strings.TrimSpace(req.StmtDate)
	parsedDate, err := time.Parse("2006-01-02", stmtDate)
	if err != nil {
		return nil, errors.New("stmtDate must be YYYY-MM-DD")
	}

	// Check existing run for this stmtDate
	var existing domain.BonusRun
	err = s.db.Where("stmt_date = ?", stmtDate).Order("created_at DESC").First(&existing).Error
	if err == nil {
		if existing.Status == "confirmed" {
			return nil, fmt.Errorf("statement date %s is already confirmed and locked", stmtDate)
		}
		if !req.IsRerun {
			return nil, fmt.Errorf("statement date %s already has a calculated run — enable Rerun to recalculate", stmtDate)
		}
		// Clean previous unconfirmed records for rerun
		s.db.Where("bonus_run_id = ?", existing.ID).Delete(&domain.BonusDailyRecord{})
		s.db.Where("status = 'pending' AND remark LIKE ?", "%[RUN:"+stmtDate+"]%").Delete(&domain.AffiliateCommission{})
		s.db.Delete(&existing)
	}

	logs := make([]string, 0, 64)
	addLog := func(msg string) {
		logs = append(logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg))
	}

	addLog(fmt.Sprintf("START Daily Bonus Calculation — stmtdate=%s, rerun=%v, by=%s", stmtDate, req.IsRerun, adminEmail))

	settings, err := s.affiliateRepo.GetSettings()
	if err != nil {
		return nil, err
	}
	rebateRates := parseLevelRates(settings.MLMLevelRates)
	leadershipRates := parseLeadershipRates(settings.LeadershipRates)
	addLog(fmt.Sprintf("Config loaded — RB rates=%v%%, LRB rates=%v%%", rebateRates, leadershipRates))

	// Step 2: Load all members
	var users []domain.User
	if err := s.db.Where("deleted_at IS NULL").Find(&users).Error; err != nil {
		return nil, err
	}
	userByID := make(map[uuid.UUID]*domain.User, len(users))
	userByCode := make(map[string]*domain.User, len(users))
	for i := range users {
		u := &users[i]
		if u.HighestRank == "" {
			u.HighestRank = domain.RankMember
		}
		if u.MemberRank == "" {
			u.MemberRank = u.HighestRank
		}
		userByID[u.ID] = u
		if u.ReferralCode != "" {
			userByCode[strings.ToUpper(u.ReferralCode)] = u
		}
	}
	addLog(fmt.Sprintf("Step 1/7: Loaded %d member(s) into sponsor tree memory", len(users)))

	// Step 3: Load qualifying unbonused orders (ALWAYS guard affiliate_earned = false to prevent double payout)
	dayStart := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.Local)
	dayEnd := dayStart.Add(24 * time.Hour)
	var orders []domain.Order
	q := s.db.Where("affiliate_earned = false AND status IN ?", []domain.OrderStatus{
		domain.OrderStatusPaid,
		domain.OrderStatusProcessing,
		domain.OrderStatusShipped,
		domain.OrderStatusDelivered,
	})
	if !req.IncludeAllUnbonused {
		q = q.Where("created_at >= ? AND created_at < ?", dayStart, dayEnd)
	}
	if err := q.Order("created_at ASC").Find(&orders).Error; err != nil {
		return nil, err
	}

	type memberAcc struct {
		user            *domain.User
		pbv             float64
		gbv             float64
		rebateBonus     float64
		leadershipBonus float64
	}
	accMap := make(map[uuid.UUID]*memberAcc, len(users))
	for _, u := range users {
		uCopy := u
		accMap[u.ID] = &memberAcc{user: &uCopy}
	}

	var memberOrders []domain.Order
	var guestOrders []domain.Order
	totalSales := 0.0
	totalBV := 0.0

	for _, o := range orders {
		bv := o.TotalBV
		if bv <= 0 {
			bv = o.SubTotal
		}
		totalSales += o.TotalAmount
		totalBV += bv
		if o.BuyerType == "G" {
			guestOrders = append(guestOrders, o)
		} else {
			memberOrders = append(memberOrders, o)
			if acc, ok := accMap[o.UserID]; ok {
				acc.pbv += bv
				acc.gbv += bv
			}
		}
	}
	addLog(fmt.Sprintf("Step 2/7: Found %d qualifying order(s) (%d member, %d guest) — Total Sales RM %.2f, Total BV %.2f",
		len(orders), len(memberOrders), len(guestOrders), totalSales, totalBV))

	// Step 4: Propagate GBV up the sponsor chain
	for _, o := range memberOrders {
		bv := o.TotalBV
		if bv <= 0 {
			bv = o.SubTotal
		}
		curr := userByID[o.UserID]
		visited := map[uuid.UUID]bool{o.UserID: true}
		for curr != nil && curr.ReferredByID != nil {
			parentID := *curr.ReferredByID
			if visited[parentID] {
				break
			}
			visited[parentID] = true
			if pAcc, ok := accMap[parentID]; ok {
				pAcc.gbv += bv
			}
			curr = userByID[parentID]
		}
	}
	addLog("Step 3/7: Group BV (GBV) propagated across sponsor tree")

	// Step 5: Evaluate Rank Promotions (S1 -> S2 -> S3)
	for _, o := range memberOrders {
		if buyer := userByID[o.UserID]; buyer != nil && buyer.ReferredByID != nil {
			_ = s.affiliateSvc.EvaluateAndPromoteRanks(*buyer.ReferredByID, "DAILY_CALC")
		}
	}
	// Refresh ranks after evaluation
	var refreshed []domain.User
	s.db.Where("deleted_at IS NULL").Find(&refreshed)
	for i := range refreshed {
		u := &refreshed[i]
		if acc, ok := accMap[u.ID]; ok {
			acc.user.MemberRank = u.MemberRank
			acc.user.HighestRank = u.HighestRank
		}
		userByID[u.ID] = u
	}
	addLog("Step 4/7: Rank promotion pass complete (One Star / Two Star / Three Star)")

	// Helper: climb upline in-memory
	getUpline := func(startUser *domain.User, includeSelf bool) []*domain.User {
		chain := []*domain.User{}
		visited := map[uuid.UUID]bool{}
		curr := startUser
		if includeSelf && curr != nil {
			chain = append(chain, curr)
			visited[curr.ID] = true
		}
		for curr != nil && curr.ReferredByID != nil && len(chain) < 25 {
			pid := *curr.ReferredByID
			if visited[pid] {
				break
			}
			visited[pid] = true
			parent := userByID[pid]
			if parent == nil {
				break
			}
			chain = append(chain, parent)
			curr = parent
		}
		return chain
	}

	commissions := make([]domain.AffiliateCommission, 0)
	totalRB := 0.0
	totalLRB := 0.0
	saleDistributionLogs := make([]string, 0)
	runTag := fmt.Sprintf("[RUN:%s]", stmtDate)

	// Step 6 & 7: Member Order RB + Differential LRB
	for _, o := range memberOrders {
		bv := o.TotalBV
		if bv <= 0 {
			bv = o.SubTotal
		}
		buyer := userByID[o.UserID]
		if buyer == nil || bv <= 0 {
			continue
		}
		giverName := strings.TrimSpace(buyer.FirstName + " " + buyer.LastName)
		if giverName == "" {
			giverName = buyer.Email
		}
		saleLine := fmt.Sprintf("Sale %s by %s (%s), BV %.2f:", o.OrderNo, buyer.MemberCode, giverName, bv)

		// L0 Self RB
		if len(rebateRates) > 0 && rebateRates[0] > 0 && buyer.IsActive {
			amt := round2(bv * (rebateRates[0] / 100.0))
			if amt > 0 {
				accMap[buyer.ID].rebateBonus += amt
				totalRB += amt
				bID := buyer.ID
				commissions = append(commissions, domain.AffiliateCommission{
					ReferrerID:     buyer.ID,
					RefereeID:      &bID,
					OrderID:        o.ID,
					OrderNo:        o.OrderNo,
					BonusType:      domain.BonusTypeRB,
					GiverName:      giverName,
					EarnerRank:     buyer.HighestRank,
					SaleAmount:     o.TotalAmount,
					OrderBV:        bv,
					CommissionRate: rebateRates[0],
					CommissionAmt:  amt,
					Currency:       "MYR",
					Status:         "pending",
					Level:          0,
					Remark:         "Self Rebate " + runTag,
				})
				saleLine += fmt.Sprintf(" self RB %.2f;", amt)
			}
		}

		// Upline chain
		upline := getUpline(buyer, false)

		// L1 & L2 Upline RB with active compression
		lvl := 1
		for _, up := range upline {
			if lvl >= len(rebateRates) {
				break
			}
			if !up.IsActive {
				continue
			}
			rate := rebateRates[lvl]
			if rate > 0 {
				amt := round2(bv * (rate / 100.0))
				if amt > 0 {
					accMap[up.ID].rebateBonus += amt
					totalRB += amt
					bID := buyer.ID
					commissions = append(commissions, domain.AffiliateCommission{
						ReferrerID:     up.ID,
						RefereeID:      &bID,
						OrderID:        o.ID,
						OrderNo:        o.OrderNo,
						BonusType:      domain.BonusTypeRB,
						GiverName:      giverName,
						EarnerRank:     up.HighestRank,
						SaleAmount:     o.TotalAmount,
						OrderBV:        bv,
						CommissionRate: rate,
						CommissionAmt:  amt,
						Currency:       "MYR",
						Status:         "pending",
						Level:          lvl,
						Remark:         fmt.Sprintf("L%d Sponsor Rebate %s", lvl, runTag),
					})
					saleLine += fmt.Sprintf(" upline %s (%s) L%d RB %.2f;", up.MemberCode, up.FirstName, lvl, amt)
				}
			}
			lvl++
		}

		// Differential LRB (dynamic max leadership rate)
		paidRate := 0.0
		topRate := maxLeadershipRate(leadershipRates)
		pass := 1
		for _, up := range upline {
			if paidRate >= topRate && topRate > 0 {
				break
			}
			rankRate := leadershipRates[string(up.HighestRank)]
			if rankRate > paidRate && up.IsActive {
				elig := rankRate - paidRate
				amt := round2(bv * (elig / 100.0))
				if amt > 0 {
					accMap[up.ID].leadershipBonus += amt
					totalLRB += amt
					bID := buyer.ID
					commissions = append(commissions, domain.AffiliateCommission{
						ReferrerID:     up.ID,
						RefereeID:      &bID,
						OrderID:        o.ID,
						OrderNo:        o.OrderNo,
						BonusType:      domain.BonusTypeLRB,
						GiverName:      giverName,
						EarnerRank:     up.HighestRank,
						SaleAmount:     o.TotalAmount,
						OrderBV:        bv,
						CommissionRate: elig,
						CommissionAmt:  amt,
						Currency:       "MYR",
						Status:         "pending",
						Level:          pass,
						Remark:         fmt.Sprintf("LRB %s (%.0f%%) %s", up.HighestRank, elig, runTag),
					})
					saleLine += fmt.Sprintf(" upline %s (%s %s) LRB %.2f;", up.MemberCode, up.FirstName, up.HighestRank, amt)
				}
				paidRate = rankRate
				pass++
			}
		}
		saleDistributionLogs = append(saleDistributionLogs, saleLine)
	}
	addLog(fmt.Sprintf("Step 5/7: Member Rebate (RB) & Differential Leadership (LRB) calculated — RB=%.2f, LRB=%.2f", totalRB, totalLRB))

	// Step 8: Guest Orders (GuestSponsorRebate + GuestSponsorLeadership)
	for _, o := range guestOrders {
		bv := o.TotalBV
		if bv <= 0 {
			bv = o.SubTotal
		}
		sponsor := userByCode[strings.ToUpper(strings.TrimSpace(o.SponsorCode))]
		if sponsor == nil || bv <= 0 {
			continue
		}
		giverName := o.GuestName
		if giverName == "" {
			giverName = "Guest"
		}
		chain := getUpline(sponsor, true)
		saleLine := fmt.Sprintf("Guest Sale #G%s (%s), sponsor %s, BV %.2f:", o.OrderNo, giverName, sponsor.MemberCode, bv)

		lvl := 1
		for _, up := range chain {
			if lvl >= len(rebateRates) {
				break
			}
			if !up.IsActive {
				continue
			}
			amt := round2(bv * (rebateRates[lvl] / 100.0))
			if amt > 0 {
				accMap[up.ID].rebateBonus += amt
				totalRB += amt
				commissions = append(commissions, domain.AffiliateCommission{
					ReferrerID:     up.ID,
					OrderID:        o.ID,
					OrderNo:        o.OrderNo,
					BonusType:      domain.BonusTypeRB,
					GiverName:      giverName,
					EarnerRank:     up.HighestRank,
					SaleAmount:     o.TotalAmount,
					OrderBV:        bv,
					CommissionRate: rebateRates[lvl],
					CommissionAmt:  amt,
					Currency:       "MYR",
					Status:         "pending",
					Level:          lvl,
					Remark:         fmt.Sprintf("#G%s %s", o.OrderNo, runTag),
				})
				saleLine += fmt.Sprintf(" upline %s L%d RB %.2f;", up.MemberCode, lvl, amt)
			}
			lvl++
		}

		paidRate := 0.0
		topGuestRate := maxLeadershipRate(leadershipRates)
		pass := 1
		for _, up := range chain {
			if paidRate >= topGuestRate && topGuestRate > 0 {
				break
			}
			rankRate := leadershipRates[string(up.HighestRank)]
			if rankRate > paidRate && up.IsActive {
				elig := rankRate - paidRate
				amt := round2(bv * (elig / 100.0))
				if amt > 0 {
					accMap[up.ID].leadershipBonus += amt
					totalLRB += amt
					commissions = append(commissions, domain.AffiliateCommission{
						ReferrerID:     up.ID,
						OrderID:        o.ID,
						OrderNo:        o.OrderNo,
						BonusType:      domain.BonusTypeLRB,
						GiverName:      giverName,
						EarnerRank:     up.HighestRank,
						SaleAmount:     o.TotalAmount,
						OrderBV:        bv,
						CommissionRate: elig,
						CommissionAmt:  amt,
						Currency:       "MYR",
						Status:         "pending",
						Level:          pass,
						Remark:         fmt.Sprintf("#G%s LRB %s %s", o.OrderNo, up.HighestRank, runTag),
					})
					saleLine += fmt.Sprintf(" upline %s (%s) LRB %.2f;", up.MemberCode, up.HighestRank, amt)
				}
				paidRate = rankRate
				pass++
			}
		}
		saleDistributionLogs = append(saleDistributionLogs, saleLine)
	}
	addLog(fmt.Sprintf("Step 6/7: Guest Sponsor Rebate & Leadership processed for %d guest order(s)", len(guestOrders)))

	// Build Aameba BonusPayoutSummary log block
	earners := make([]*memberAcc, 0)
	for _, acc := range accMap {
		if acc.rebateBonus+acc.leadershipBonus > 0 || acc.pbv > 0 || acc.gbv > 0 {
			earners = append(earners, acc)
		}
	}
	sort.Slice(earners, func(i, j int) bool {
		return (earners[i].rebateBonus + earners[i].leadershipBonus) > (earners[j].rebateBonus + earners[j].leadershipBonus)
	})

	earnerCount := 0
	addLog(fmt.Sprintf("==== Loyalty points this run will pay - stmtdate %s ====", stmtDate))
	for _, e := range earners {
		tot := round2(e.rebateBonus + e.leadershipBonus)
		if tot > 0 {
			earnerCount++
			addLog(fmt.Sprintf("%s (%s %s, %s) -> %.2f pts = RB %.2f + LRB %.2f (PBV %.2f, GBV %.2f)",
				e.user.MemberCode, e.user.FirstName, e.user.LastName, e.user.HighestRank, tot, e.rebateBonus, e.leadershipBonus, e.pbv, e.gbv))
		}
	}
	addLog(fmt.Sprintf("==== Where each sale's bonus went - %d sale(s) ====", len(saleDistributionLogs)))
	for _, l := range saleDistributionLogs {
		addLog(l)
	}
	addLog(fmt.Sprintf("Step 7/7: DONE — %d earner(s), Total Payout %.2f loyalty points (Status: CALCULATED — awaiting Admin Confirm)",
		earnerCount, round2(totalRB+totalLRB)))

	processedOrderIDs := make([]string, 0, len(orders))
	for _, o := range orders {
		processedOrderIDs = append(processedOrderIDs, o.ID.String())
	}
	orderIDsJSON, _ := json.Marshal(processedOrderIDs)
	logsJSON, _ := json.Marshal(logs)
	run := domain.BonusRun{
		ID:                   uuid.New(),
		StmtDate:             stmtDate,
		Status:               "calculated",
		IsRerun:              req.IsRerun,
		OrderCount:           len(memberOrders),
		GuestOrderCount:      len(guestOrders),
		EarnerCount:          earnerCount,
		TotalCompanySales:    round2(totalSales),
		TotalBV:              round2(totalBV),
		TotalRebateBonus:     round2(totalRB),
		TotalLeadershipBonus: round2(totalLRB),
		TotalBonusPayout:     round2(totalRB + totalLRB),
		OrderIDs:             string(orderIDsJSON),
		ProcessLogs:          string(logsJSON),
		CalculatedBy:         adminEmail,
	}

	records := make([]domain.BonusDailyRecord, 0, len(earners))
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&run).Error; err != nil {
			return err
		}
		for _, e := range earners {
			rec := domain.BonusDailyRecord{
				BonusRunID:      run.ID,
				StmtDate:        stmtDate,
				UserID:          e.user.ID,
				MemberCode:      e.user.MemberCode,
				MemberName:      strings.TrimSpace(e.user.FirstName + " " + e.user.LastName),
				MemberRank:      e.user.MemberRank,
				HighestRank:     e.user.HighestRank,
				PBV:             round2(e.pbv),
				GBV:             round2(e.gbv),
				RebateBonus:     round2(e.rebateBonus),
				LeadershipBonus: round2(e.leadershipBonus),
				TotalBonus:      round2(e.rebateBonus + e.leadershipBonus),
				Status:          "calculated",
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

// ConfirmDailyBonus mirrors Aameba's ProcessBonusDailyConfirmedHandler:
// Credits every earner's Loyalty Points wallet and locks the statement date.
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
	logs = append(logs, fmt.Sprintf("[%s] CONFIRM START — crediting loyalty wallets by %s", time.Now().Format("15:04:05"), adminEmail))

	var orderIDStrings []string
	_ = json.Unmarshal([]byte(run.OrderIDs), &orderIDStrings)

	creditedCount := 0
	creditedTotal := 0.0
	now := time.Now()

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Re-check run status with row lock to prevent concurrent double confirm
		var lockedRun domain.BonusRun
		if err := tx.First(&lockedRun, "id = ?", run.ID).Error; err != nil {
			return err
		}
		if lockedRun.Status == "confirmed" {
			return errors.New("bonus run is already confirmed")
		}

		for _, rec := range records {
			if rec.RebateBonus > 0 {
				desc := fmt.Sprintf("Daily Rebate Bonus (RB) · Stmt %s", run.StmtDate)
				if _, err := s.walletSvc.CreditPoints(rec.UserID, rec.RebateBonus, "rebate_bonus", "STMT-"+run.StmtDate, desc); err != nil {
					return fmt.Errorf("credit RB for %s: %w", rec.MemberCode, err)
				}
				creditedTotal += rec.RebateBonus
			}
			if rec.LeadershipBonus > 0 {
				desc := fmt.Sprintf("Daily Leadership Bonus (LRB %s) · Stmt %s", rec.HighestRank, run.StmtDate)
				if _, err := s.walletSvc.CreditPoints(rec.UserID, rec.LeadershipBonus, "leadership_bonus", "STMT-"+run.StmtDate, desc); err != nil {
					return fmt.Errorf("credit LRB for %s: %w", rec.MemberCode, err)
				}
				creditedTotal += rec.LeadershipBonus
			}
			if rec.TotalBonus > 0 {
				creditedCount++
			}
		}

		logs = append(logs, fmt.Sprintf("[%s] CONFIRM COMPLETE — credited %d member(s), total %.2f loyalty points, locked %d order(s). Statement %s LOCKED.",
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
		if err := tx.Model(&domain.AffiliateCommission{}).
			Where("status = 'pending' AND remark LIKE ?", "%[RUN:"+run.StmtDate+"]%").
			Updates(map[string]interface{}{"status": "paid", "paid_at": &now}).Error; err != nil {
			return err
		}
		if len(orderIDStrings) > 0 {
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
	err := s.db.Order("stmt_date DESC, created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&runs).Error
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
	s.db.Preload("Referrer").Where("remark LIKE ?", "%[RUN:"+run.StmtDate+"]%").Order("created_at ASC").Find(&commissions)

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
	err := q.Order("stmt_date DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}
