package service

import (
	"math"
	"testing"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

// ── Page 1: Single-Order PV Qualification (PV Cannot Be Accumulated) ─────────

func TestAGPlan_Page1_SingleOrderRankQualification(t *testing.T) {
	cfg := DefaultAGPlanConfig()
	cases := []struct {
		name    string
		orderPV float64
		want    domain.MemberRank
	}{
		{"1 Bottle Member (250 PV)", 250, domain.RankMember},
		{"3 Bottles Member (624 PV)", 624, domain.RankMember},
		{"6 Bottles Member (1,128 PV)", 1128, domain.RankMember},
		{"Just below BP (2,499 PV)", 2499, domain.RankMember},
		{"Exact BP threshold (2,500 PV)", 2500, domain.RankBrandPartner},
		{"BP Package 15+1 (2,820 PV)", 2820, domain.RankBrandPartner},
		{"Just below BA (9,999 PV)", 9999, domain.RankBrandPartner},
		{"Exact BA threshold (10,000 PV)", 10000, domain.RankBrandAmbassador},
		{"BA Package 54+6 (10,152 PV)", 10152, domain.RankBrandAmbassador},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RankForSingleOrderPV(tc.orderPV, cfg)
			if got != tc.want {
				t.Fatalf("RankForSingleOrderPV(%.0f) = %s, want %s", tc.orderPV, got, tc.want)
			}
		})
	}
}

// ── Page 2: Benefit 1 — Introducer Incentive (5% ~ 10% Differential) ─────────

func TestAGPlan_Page2_IntroducerIncentive(t *testing.T) {
	cfg := DefaultAGPlanConfig()
	ba := &AGMemberNode{ID: uuid.New(), Name: "Brand Ambassador", Rank: domain.RankBrandAmbassador, IsActive: true}
	m := &AGMemberNode{ID: uuid.New(), Name: "Member Introducer", Rank: domain.RankMember, IsActive: true, ParentID: &ba.ID}
	newBP := &AGMemberNode{ID: uuid.New(), Name: "New Brand Partner", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &m.ID}

	// PDF Page 2 Example:
	// New BP initial purchase RM 2,820 (2,820 PV).
	// Sponsoring upline: Member (5%) -> BA (10%).
	// Expected: Member = 5% * 2,820 = RM 141.00; BA = (10% - 5%) * 2,820 = RM 141.00; New BP = RM 0.
	lines := CalcIntroducerIncentive(newBP, 2820, []*AGMemberNode{m, ba}, cfg)
	if len(lines) != 2 {
		t.Fatalf("expected 2 introducer payout lines, got %d", len(lines))
	}
	byEarner := map[uuid.UUID]AGPayoutLine{}
	for _, l := range lines {
		byEarner[l.EarnerID] = l
	}
	if _, buyerPaid := byEarner[newBP.ID]; buyerPaid {
		t.Fatalf("buyer must NOT receive personal rebate on initial purchase")
	}
	if !almostEqual(byEarner[m.ID].Amount, 141.00) || !almostEqual(byEarner[m.ID].Rate, 5) {
		t.Fatalf("Member introducer: got RM %.2f (%.0f%%), want RM 141.00 (5%%)", byEarner[m.ID].Amount, byEarner[m.ID].Rate)
	}
	if !almostEqual(byEarner[ba.ID].Amount, 141.00) || !almostEqual(byEarner[ba.ID].Rate, 5) {
		t.Fatalf("BA introducer override: got RM %.2f (%.0f%%), want RM 141.00 (5%%)", byEarner[ba.ID].Amount, byEarner[ba.ID].Rate)
	}
}

// ── Page 3: Benefit 2 — Personal Rebate / Repurchase Incentive (5% ~ 10%) ────

func TestAGPlan_Page3_RepurchaseIncentive(t *testing.T) {
	cfg := DefaultAGPlanConfig()
	ba := &AGMemberNode{ID: uuid.New(), Name: "BA (10%)", Rank: domain.RankBrandAmbassador, IsActive: true}
	midM := &AGMemberNode{ID: uuid.New(), Name: "Middle Member (5%)", Rank: domain.RankMember, IsActive: true, ParentID: &ba.ID}
	bp := &AGMemberNode{ID: uuid.New(), Name: "BP (8%)", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &midM.ID}
	buyerM := &AGMemberNode{ID: uuid.New(), Name: "Buyer Member (5%)", Rank: domain.RankMember, IsActive: true, ParentID: &bp.ID}

	// PDF Page 3 Example:
	// Buyer M (5%) repurchases 1,000 PV under BP (8%) under M (5%) under BA (10%).
	// Expected: Buyer M = 5% (RM50), BP = 3% (RM30), Middle M = 0% (not paid), BA = 2% (RM20).
	lines := CalcRepurchaseIncentive(buyerM, 1000, []*AGMemberNode{bp, midM, ba}, cfg)
	if len(lines) != 3 {
		t.Fatalf("expected 3 repurchase lines (Buyer 5%%, BP 3%%, BA 2%%), got %d", len(lines))
	}
	byEarner := map[uuid.UUID]AGPayoutLine{}
	for _, l := range lines {
		byEarner[l.EarnerID] = l
	}
	if !almostEqual(byEarner[buyerM.ID].Amount, 50.00) {
		t.Fatalf("Buyer M: got %.2f, want 50.00", byEarner[buyerM.ID].Amount)
	}
	if !almostEqual(byEarner[bp.ID].Amount, 30.00) {
		t.Fatalf("BP: got %.2f, want 30.00", byEarner[bp.ID].Amount)
	}
	if _, ok := byEarner[midM.ID]; ok {
		t.Fatalf("Middle M (5%%) should get 0%% because paidRate is already 8%%")
	}
	if !almostEqual(byEarner[ba.ID].Amount, 20.00) {
		t.Fatalf("BA: got %.2f, want 20.00", byEarner[ba.ID].Amount)
	}
}

// ── Page 4: Benefit 3 — Team Performance Incentive (Example A: Compression) ──

func TestAGPlan_Page4_TeamPerformance_ExampleA(t *testing.T) {
	cfg := DefaultAGPlanConfig()
	ba := &AGMemberNode{ID: uuid.New(), Name: "BA", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	m1 := &AGMemberNode{ID: uuid.New(), Name: "M1", Rank: domain.RankMember, IsActive: true, ParentID: &ba.ID, MonthlyPV: 1128}
	bp := &AGMemberNode{ID: uuid.New(), Name: "BP", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &m1.ID, MonthlyPV: 2820}
	m2 := &AGMemberNode{ID: uuid.New(), Name: "M2", Rank: domain.RankMember, IsActive: true, ParentID: &bp.ID, MonthlyPV: 250}

	// PDF Page 4 Example A:
	// BA (10,152) -> M1 (1,128) -> BP (2,820) -> M2 (250)
	// M1 compresses into BA; BP is BA's 1st Gen leader carrying BP(2,820) + M2(250) = 3,070 PV.
	// BA Team Performance = 3,070 * 5% = RM 153.50.
	lines := CalcMonthlyIncentives([]*AGMemberNode{ba, m1, bp, m2}, cfg)
	var baTeamPerf float64
	for _, l := range lines {
		if l.EarnerID == ba.ID && l.BonusType == domain.BonusTypeTeamPerf {
			baTeamPerf += l.Amount
		}
	}
	if !almostEqual(baTeamPerf, 153.50) {
		t.Fatalf("Page 4 Example A: BA TeamPerf = RM %.2f, want RM 153.50", baTeamPerf)
	}
}

// ── Page 5: Benefit 3 — Team Performance Incentive (Example B: 2 Generations)

func TestAGPlan_Page5_TeamPerformance_ExampleB(t *testing.T) {
	cfg := DefaultAGPlanConfig()
	ba := &AGMemberNode{ID: uuid.New(), Name: "BA", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	bpA := &AGMemberNode{ID: uuid.New(), Name: "BP A", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &ba.ID, MonthlyPV: 50}
	bpB := &AGMemberNode{ID: uuid.New(), Name: "BP B", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &bpA.ID, MonthlyPV: 2820}
	bpC := &AGMemberNode{ID: uuid.New(), Name: "BP C", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &bpB.ID, MonthlyPV: 250}

	// PDF Page 5 Example B:
	// BA = 50*5% + 2,820*10% = 2.50 + 282.00 = RM 284.50
	// BP A = 2,820*5% + 250*10% = 141.00 + 25.00 = RM 166.00
	// BP B = 250*5% = RM 12.50
	lines := CalcMonthlyIncentives([]*AGMemberNode{ba, bpA, bpB, bpC}, cfg)
	teamPerf := map[uuid.UUID]float64{}
	for _, l := range lines {
		if l.BonusType == domain.BonusTypeTeamPerf {
			teamPerf[l.EarnerID] += l.Amount
		}
	}
	if !almostEqual(teamPerf[ba.ID], 284.50) {
		t.Fatalf("BA TeamPerf = %.2f, want 284.50", teamPerf[ba.ID])
	}
	if !almostEqual(teamPerf[bpA.ID], 166.00) {
		t.Fatalf("BP A TeamPerf = %.2f, want 166.00", teamPerf[bpA.ID])
	}
	if !almostEqual(teamPerf[bpB.ID], 12.50) {
		t.Fatalf("BP B TeamPerf = %.2f, want 12.50", teamPerf[bpB.ID])
	}
	if !almostEqual(teamPerf[bpC.ID], 0.00) {
		t.Fatalf("BP C TeamPerf = %.2f, want 0.00", teamPerf[bpC.ID])
	}

	// Also verify min 1 PV/month qualification: if BP A has 0 PV, BP A gets RM 0
	bpA.MonthlyPV = 0
	linesNoQual := CalcMonthlyIncentives([]*AGMemberNode{ba, bpA, bpB, bpC}, cfg)
	for _, l := range linesNoQual {
		if l.EarnerID == bpA.ID && l.BonusType == domain.BonusTypeTeamPerf {
			t.Fatalf("BP A with 0 monthly PV must NOT earn Team Performance, got %.2f", l.Amount)
		}
	}
}

// ── Page 6: Benefit 4 — Brand Ambassador Incentive (3% Breakaway) ────────────

func TestAGPlan_Page6_BAIncentive(t *testing.T) {
	cfg := DefaultAGPlanConfig()

	// Scenario A: BA(10,152) -> M(1,128) -> BP(2,820) -> M(250) => 14,350 * 3% = RM 430.50
	ba := &AGMemberNode{ID: uuid.New(), Name: "BA", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	m1 := &AGMemberNode{ID: uuid.New(), Name: "M1", Rank: domain.RankMember, IsActive: true, ParentID: &ba.ID, MonthlyPV: 1128}
	bp := &AGMemberNode{ID: uuid.New(), Name: "BP", Rank: domain.RankBrandPartner, IsActive: true, ParentID: &m1.ID, MonthlyPV: 2820}
	m2 := &AGMemberNode{ID: uuid.New(), Name: "M2", Rank: domain.RankMember, IsActive: true, ParentID: &bp.ID, MonthlyPV: 250}

	linesA := CalcMonthlyIncentives([]*AGMemberNode{ba, m1, bp, m2}, cfg)
	var baIncA float64
	for _, l := range linesA {
		if l.EarnerID == ba.ID && l.BonusType == domain.BonusTypeBAIncentive {
			baIncA += l.Amount
		}
	}
	if !almostEqual(baIncA, 430.50) {
		t.Fatalf("Page 6 Scenario A: BA Incentive = RM %.2f, want RM 430.50", baIncA)
	}

	// Scenario B: BA(A)(10,152) -> M(1,128) -> BA(B)(2,820) -> M(1,128)
	// BA(A) = (10,152 + 1,128) * 3% = RM 338.40
	// BA(B) = (2,820 + 1,128) * 3% = RM 118.44
	baA := &AGMemberNode{ID: uuid.New(), Name: "BA(A)", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	mA := &AGMemberNode{ID: uuid.New(), Name: "M(A)", Rank: domain.RankMember, IsActive: true, ParentID: &baA.ID, MonthlyPV: 1128}
	baB := &AGMemberNode{ID: uuid.New(), Name: "BA(B)", Rank: domain.RankBrandAmbassador, IsActive: true, ParentID: &mA.ID, MonthlyPV: 2820}
	mB := &AGMemberNode{ID: uuid.New(), Name: "M(B)", Rank: domain.RankMember, IsActive: true, ParentID: &baB.ID, MonthlyPV: 1128}

	linesB := CalcMonthlyIncentives([]*AGMemberNode{baA, mA, baB, mB}, cfg)
	baIncB := map[uuid.UUID]float64{}
	for _, l := range linesB {
		if l.BonusType == domain.BonusTypeBAIncentive {
			baIncB[l.EarnerID] += l.Amount
		}
	}
	if !almostEqual(baIncB[baA.ID], 338.40) {
		t.Fatalf("Page 6 Scenario B: BA(A) = %.2f, want 338.40", baIncB[baA.ID])
	}
	if !almostEqual(baIncB[baB.ID], 118.44) {
		t.Fatalf("Page 6 Scenario B: BA(B) = %.2f, want 118.44", baIncB[baB.ID])
	}
}

// ── Pages 7 & 8: Benefit 5 — Ambassador Mentorship Incentive (1%) ────────────

func TestAGPlan_Pages7And8_BAMentorship(t *testing.T) {
	cfg := DefaultAGPlanConfig()

	// Scenario A: No downline BA -> Mentorship = RM 0
	baOnly := &AGMemberNode{ID: uuid.New(), Name: "BA", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	mOnly := &AGMemberNode{ID: uuid.New(), Name: "M", Rank: domain.RankMember, IsActive: true, ParentID: &baOnly.ID, MonthlyPV: 1128}
	linesA := CalcMonthlyIncentives([]*AGMemberNode{baOnly, mOnly}, cfg)
	for _, l := range linesA {
		if l.BonusType == domain.BonusTypeBAMentorship {
			t.Fatalf("Scenario A: expected RM 0 mentorship, got %.2f", l.Amount)
		}
	}

	// Scenario B: BA(A) -> M -> BA(B)(2,820) -> M(1,128)
	// BA(A) Mentorship = (2,820 + 1,128) * 1% = RM 39.48
	baA := &AGMemberNode{ID: uuid.New(), Name: "BA(A)", Rank: domain.RankBrandAmbassador, IsActive: true, MonthlyPV: 10152}
	mA := &AGMemberNode{ID: uuid.New(), Name: "M(A)", Rank: domain.RankMember, IsActive: true, ParentID: &baA.ID, MonthlyPV: 1128}
	baB := &AGMemberNode{ID: uuid.New(), Name: "BA(B)", Rank: domain.RankBrandAmbassador, IsActive: true, ParentID: &mA.ID, MonthlyPV: 2820}
	mB := &AGMemberNode{ID: uuid.New(), Name: "M(B)", Rank: domain.RankMember, IsActive: true, ParentID: &baB.ID, MonthlyPV: 1128}

	linesB := CalcMonthlyIncentives([]*AGMemberNode{baA, mA, baB, mB}, cfg)
	mentorB := map[uuid.UUID]float64{}
	for _, l := range linesB {
		if l.BonusType == domain.BonusTypeBAMentorship {
			mentorB[l.EarnerID] += l.Amount
		}
	}
	if !almostEqual(mentorB[baA.ID], 39.48) {
		t.Fatalf("Page 7 Scenario B: BA(A) Mentorship = %.2f, want 39.48", mentorB[baA.ID])
	}

	// Scenario C: BA(A) -> M -> BA(B)(2,820) -> M(1,128) -> BA(C)(10,152) -> M(1,128)
	// BA(A) Mentorship = BA(B) group excl BA(C) = (2,820 + 1,128) * 1% = RM 39.48
	// BA(B) Mentorship = BA(C) group = (10,152 + 1,128) * 1% = RM 112.80
	// BA(C) Mentorship = RM 0
	baC := &AGMemberNode{ID: uuid.New(), Name: "BA(C)", Rank: domain.RankBrandAmbassador, IsActive: true, ParentID: &mB.ID, MonthlyPV: 10152}
	mC := &AGMemberNode{ID: uuid.New(), Name: "M(C)", Rank: domain.RankMember, IsActive: true, ParentID: &baC.ID, MonthlyPV: 1128}

	linesC := CalcMonthlyIncentives([]*AGMemberNode{baA, mA, baB, mB, baC, mC}, cfg)
	mentorC := map[uuid.UUID]float64{}
	for _, l := range linesC {
		if l.BonusType == domain.BonusTypeBAMentorship {
			mentorC[l.EarnerID] += l.Amount
		}
	}
	if !almostEqual(mentorC[baA.ID], 39.48) {
		t.Fatalf("Page 8 Scenario C: BA(A) Mentorship = %.2f, want 39.48", mentorC[baA.ID])
	}
	if !almostEqual(mentorC[baB.ID], 112.80) {
		t.Fatalf("Page 8 Scenario C: BA(B) Mentorship = %.2f, want 112.80", mentorC[baB.ID])
	}
	if !almostEqual(mentorC[baC.ID], 0.00) {
		t.Fatalf("Page 8 Scenario C: BA(C) Mentorship = %.2f, want 0.00", mentorC[baC.ID])
	}
}

// ── Page 9: Withdrawal Fee Rules (RM 100 standard / RM 2.50 below RM 100) ─────

func TestAGPlan_Page9_WithdrawalFeeRule(t *testing.T) {
	ws := &walletService{}
	if fee := ws.computeWithdrawalFee(100.00, 100.0, 2.50); !almostEqual(fee, 0.00) {
		t.Fatalf("RM 100 withdrawal fee = %.2f, want 0.00", fee)
	}
	if fee := ws.computeWithdrawalFee(250.00, 100.0, 2.50); !almostEqual(fee, 0.00) {
		t.Fatalf("RM 250 withdrawal fee = %.2f, want 0.00", fee)
	}
	if fee := ws.computeWithdrawalFee(99.99, 100.0, 2.50); !almostEqual(fee, 2.50) {
		t.Fatalf("RM 99.99 withdrawal fee = %.2f, want 2.50", fee)
	}
	if fee := ws.computeWithdrawalFee(50.00, 100.0, 2.50); !almostEqual(fee, 2.50) {
		t.Fatalf("RM 50 withdrawal fee = %.2f, want 2.50", fee)
	}
}
