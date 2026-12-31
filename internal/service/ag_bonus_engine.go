package service

import (
	"fmt"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
)

// AGPlanConfig holds all configurable rates & thresholds from the official AG Compensation Plan PDF.
type AGPlanConfig struct {
	IntroducerRates      map[domain.MemberRank]float64 // M:5, BP:8, BA:10
	RepurchaseRates      map[domain.MemberRank]float64 // M:5, BP:8, BA:10
	TeamPerfGen1Rate     float64                       // 5%
	TeamPerfGen2Rate     float64                       // 10%
	BAIncentiveRate      float64                       // 3%
	BAMentorshipRate     float64                       // 1%
	BrandPartnerMinPV    float64                       // 2500
	BrandAmbassadorMinPV float64                       // 10000
	MonthlyMinPersonalPV float64                       // 1
	DailySettlementDays  int                           // 7
}

func DefaultAGPlanConfig() AGPlanConfig {
	return AGPlanConfig{
		IntroducerRates: map[domain.MemberRank]float64{
			domain.RankMember:          5,
			domain.RankBrandPartner:    8,
			domain.RankBrandAmbassador: 10,
		},
		RepurchaseRates: map[domain.MemberRank]float64{
			domain.RankMember:          5,
			domain.RankBrandPartner:    8,
			domain.RankBrandAmbassador: 10,
		},
		TeamPerfGen1Rate:     5,
		TeamPerfGen2Rate:     10,
		BAIncentiveRate:      3,
		BAMentorshipRate:     1,
		BrandPartnerMinPV:    2500,
		BrandAmbassadorMinPV: 10000,
		MonthlyMinPersonalPV: 1,
		DailySettlementDays:  7,
	}
}

func maxRankRate(m map[domain.MemberRank]float64) float64 {
	mx := 0.0
	for _, v := range m {
		if v > mx {
			mx = v
		}
	}
	return mx
}

// RankForSingleOrderPV returns the rank qualified by a single order's PV (PV cannot be accumulated).
func RankForSingleOrderPV(orderPV float64, cfg AGPlanConfig) domain.MemberRank {
	if orderPV >= cfg.BrandAmbassadorMinPV {
		return domain.RankBrandAmbassador
	}
	if orderPV >= cfg.BrandPartnerMinPV {
		return domain.RankBrandPartner
	}
	return domain.RankMember
}

// AGMemberNode is a lightweight in-memory node for pure compensation calculations.
type AGMemberNode struct {
	ID         uuid.UUID
	MemberCode string
	Name       string
	Rank       domain.MemberRank
	IsActive   bool
	ParentID   *uuid.UUID
	MonthlyPV  float64
}

// AGPayoutLine represents a single incentive payout line produced by the AG engine.
type AGPayoutLine struct {
	EarnerID    uuid.UUID
	EarnerRank  domain.MemberRank
	GiverID     *uuid.UUID
	GiverName   string
	BonusType   string  // INTRODUCER | REPURCHASE | TEAM_PERF | BA_INCENTIVE | BA_MENTORSHIP
	Level       int     // 0=self, 1=L1/Gen1, 2=L2/Gen2
	BasisPV     float64
	Rate        float64
	Amount      float64
	Description string
}

// CalcIntroducerIncentive computes Benefit 1 (Introducer Incentive, 5%~10% differential).
// Applies ONLY to initial purchase; upline does not need a personal purchase.
func CalcIntroducerIncentive(
	buyer *AGMemberNode,
	orderPV float64,
	uplineChain []*AGMemberNode,
	cfg AGPlanConfig,
) []AGPayoutLine {
	if orderPV <= 0 || len(uplineChain) == 0 {
		return nil
	}
	topRate := maxRankRate(cfg.IntroducerRates)
	paidRate := 0.0
	level := 1
	out := make([]AGPayoutLine, 0)

	for _, up := range uplineChain {
		if paidRate >= topRate && topRate > 0 {
			break
		}
		if !up.IsActive {
			continue
		}
		rank := domain.NormalizeRank(up.Rank)
		rankRate := cfg.IntroducerRates[rank]
		if rankRate > paidRate {
			diff := rankRate - paidRate
			amt := round2(orderPV * (diff / 100.0))
			if amt > 0 {
				var gID *uuid.UUID
				gName := "Guest"
				if buyer != nil {
					idCopy := buyer.ID
					gID = &idCopy
					gName = buyer.Name
				}
				out = append(out, AGPayoutLine{
					EarnerID:    up.ID,
					EarnerRank:  rank,
					GiverID:     gID,
					GiverName:   gName,
					BonusType:   domain.BonusTypeIntroducer,
					Level:       level,
					BasisPV:     orderPV,
					Rate:        diff,
					Amount:      amt,
					Description: fmt.Sprintf("Introducer Incentive (%.0f%%) from %s", diff, gName),
				})
			}
			paidRate = rankRate
			level++
		}
	}
	return out
}

// CalcRepurchaseIncentive computes Benefit 2 (Personal Rebate / Repurchase Incentive, 5%~10% differential).
// Applies to repeat purchases; buyer earns self rate (Level 0) and active higher-ranking uplines earn differential.
func CalcRepurchaseIncentive(
	buyer *AGMemberNode,
	orderPV float64,
	uplineChain []*AGMemberNode,
	cfg AGPlanConfig,
) []AGPayoutLine {
	if buyer == nil || orderPV <= 0 {
		return nil
	}
	topRate := maxRankRate(cfg.RepurchaseRates)
	paidRate := 0.0
	out := make([]AGPayoutLine, 0)
	bID := buyer.ID

	// Self personal rebate (Level 0) — account must be active
	if buyer.IsActive {
		bRank := domain.NormalizeRank(buyer.Rank)
		bRate := cfg.RepurchaseRates[bRank]
		if bRate > 0 {
			amt := round2(orderPV * (bRate / 100.0))
			if amt > 0 {
				out = append(out, AGPayoutLine{
					EarnerID:    buyer.ID,
					EarnerRank:  bRank,
					GiverID:     &bID,
					GiverName:   buyer.Name,
					BonusType:   domain.BonusTypeRepurchase,
					Level:       0,
					BasisPV:     orderPV,
					Rate:        bRate,
					Amount:      amt,
					Description: fmt.Sprintf("Personal Rebate (%.0f%%)", bRate),
				})
			}
			paidRate = bRate
		}
	}

	// Differential upline repurchase incentive
	level := 1
	for _, up := range uplineChain {
		if paidRate >= topRate && topRate > 0 {
			break
		}
		if !up.IsActive {
			continue
		}
		rank := domain.NormalizeRank(up.Rank)
		rankRate := cfg.RepurchaseRates[rank]
		if rankRate > paidRate {
			diff := rankRate - paidRate
			amt := round2(orderPV * (diff / 100.0))
			if amt > 0 {
				out = append(out, AGPayoutLine{
					EarnerID:    up.ID,
					EarnerRank:  rank,
					GiverID:     &bID,
					GiverName:   buyer.Name,
					BonusType:   domain.BonusTypeRepurchase,
					Level:       level,
					BasisPV:     orderPV,
					Rate:        diff,
					Amount:      amt,
					Description: fmt.Sprintf("Repurchase Override (%.0f%%) from %s", diff, buyer.Name),
				})
			}
			paidRate = rankRate
			level++
		}
	}
	return out
}

// CalcMonthlyIncentives computes Benefits 3, 4, and 5 across the full network tree for a given month:
// - Benefit 3: Team Performance Incentive (1st Gen 5%, 2nd Gen 10%, BP & BA only, min 1 PV/mo, compress system)
// - Benefit 4: Brand Ambassador Incentive (3% on BA breakaway group PV, BA only, min 1 PV/mo)
// - Benefit 5: Ambassador Mentorship Incentive (1% on each 1st-Gen BA's breakaway group PV, BA only, min 1 PV/mo)
func CalcMonthlyIncentives(nodes []*AGMemberNode, cfg AGPlanConfig) []AGPayoutLine {
	byID := make(map[uuid.UUID]*AGMemberNode, len(nodes))
	children := make(map[uuid.UUID][]*AGMemberNode, len(nodes))
	for _, n := range nodes {
		n.Rank = domain.NormalizeRank(n.Rank)
		byID[n.ID] = n
	}
	for _, n := range nodes {
		if n.ParentID != nil {
			if _, ok := byID[*n.ParentID]; ok {
				children[*n.ParentID] = append(children[*n.ParentID], n)
			}
		}
	}

	isLeader := func(r domain.MemberRank) bool {
		return r == domain.RankBrandPartner || r == domain.RankBrandAmbassador
	}

	// leaderGroupPV(L): L's MonthlyPV + all non-leader (Member) descendants under L, stopping at any BP/BA
	var leaderGroupPV func(id uuid.UUID, visited map[uuid.UUID]bool) float64
	leaderGroupPV = func(id uuid.UUID, visited map[uuid.UUID]bool) float64 {
		if visited[id] {
			return 0
		}
		visited[id] = true
		n := byID[id]
		if n == nil {
			return 0
		}
		sum := n.MonthlyPV
		for _, ch := range children[id] {
			if isLeader(ch.Rank) {
				continue // generation boundary
			}
			sum += leaderGroupPV(ch.ID, visited)
		}
		return sum
	}

	// findNextLeaders(rootID): compresses through Members and returns all first BP/BA leaders beneath rootID
	var findNextLeaders func(id uuid.UUID, visited map[uuid.UUID]bool) []*AGMemberNode
	findNextLeaders = func(id uuid.UUID, visited map[uuid.UUID]bool) []*AGMemberNode {
		res := make([]*AGMemberNode, 0)
		for _, ch := range children[id] {
			if visited[ch.ID] {
				continue
			}
			visited[ch.ID] = true
			if isLeader(ch.Rank) {
				res = append(res, ch)
			} else {
				res = append(res, findNextLeaders(ch.ID, visited)...)
			}
		}
		return res
	}

	// baGroupPV(BA): BA's MonthlyPV + all descendants (M and BP) stopping at any other BA (breakaway)
	var baGroupPV func(id uuid.UUID, visited map[uuid.UUID]bool) float64
	baGroupPV = func(id uuid.UUID, visited map[uuid.UUID]bool) float64 {
		if visited[id] {
			return 0
		}
		visited[id] = true
		n := byID[id]
		if n == nil {
			return 0
		}
		sum := n.MonthlyPV
		for _, ch := range children[id] {
			if ch.Rank == domain.RankBrandAmbassador {
				continue // BA breakaway boundary
			}
			sum += baGroupPV(ch.ID, visited)
		}
		return sum
	}

	// findFirstGenBAs(rootID): compresses through M and BP and returns all 1st-Gen downline BAs
	var findFirstGenBAs func(id uuid.UUID, visited map[uuid.UUID]bool) []*AGMemberNode
	findFirstGenBAs = func(id uuid.UUID, visited map[uuid.UUID]bool) []*AGMemberNode {
		res := make([]*AGMemberNode, 0)
		for _, ch := range children[id] {
			if visited[ch.ID] {
				continue
			}
			visited[ch.ID] = true
			if ch.Rank == domain.RankBrandAmbassador {
				res = append(res, ch)
			} else {
				res = append(res, findFirstGenBAs(ch.ID, visited)...)
			}
		}
		return res
	}

	out := make([]AGPayoutLine, 0)

	for _, earner := range nodes {
		if !earner.IsActive || earner.MonthlyPV < cfg.MonthlyMinPersonalPV {
			continue
		}

		// Benefit 3: Team Performance Incentive (BP & BA)
		if isLeader(earner.Rank) {
			gen1Leaders := findNextLeaders(earner.ID, map[uuid.UUID]bool{earner.ID: true})
			for _, g1 := range gen1Leaders {
				g1PV := round2(leaderGroupPV(g1.ID, map[uuid.UUID]bool{}))
				if g1PV > 0 && cfg.TeamPerfGen1Rate > 0 {
					amt := round2(g1PV * (cfg.TeamPerfGen1Rate / 100.0))
					if amt > 0 {
						g1ID := g1.ID
						out = append(out, AGPayoutLine{
							EarnerID:    earner.ID,
							EarnerRank:  earner.Rank,
							GiverID:     &g1ID,
							GiverName:   g1.Name,
							BonusType:   domain.BonusTypeTeamPerf,
							Level:       1,
							BasisPV:     g1PV,
							Rate:        cfg.TeamPerfGen1Rate,
							Amount:      amt,
							Description: fmt.Sprintf("Team Performance 1st Gen (%.0f%%) · %s Group (%.2f PV)", cfg.TeamPerfGen1Rate, g1.Name, g1PV),
						})
					}
				}

				// 2nd Generation leaders under g1 (compressing through Members)
				gen2Leaders := findNextLeaders(g1.ID, map[uuid.UUID]bool{g1.ID: true})
				for _, g2 := range gen2Leaders {
					g2PV := round2(leaderGroupPV(g2.ID, map[uuid.UUID]bool{}))
					if g2PV > 0 && cfg.TeamPerfGen2Rate > 0 {
						amt := round2(g2PV * (cfg.TeamPerfGen2Rate / 100.0))
						if amt > 0 {
							g2ID := g2.ID
							out = append(out, AGPayoutLine{
								EarnerID:    earner.ID,
								EarnerRank:  earner.Rank,
								GiverID:     &g2ID,
								GiverName:   g2.Name,
								BonusType:   domain.BonusTypeTeamPerf,
								Level:       2,
								BasisPV:     g2PV,
								Rate:        cfg.TeamPerfGen2Rate,
								Amount:      amt,
								Description: fmt.Sprintf("Team Performance 2nd Gen (%.0f%%) · %s Group (%.2f PV)", cfg.TeamPerfGen2Rate, g2.Name, g2PV),
							})
						}
					}
				}
			}
		}

		// Benefit 4 & 5: Brand Ambassador Incentive (3%) & Ambassador Mentorship Incentive (1%)
		if earner.Rank == domain.RankBrandAmbassador {
			myGroupPV := round2(baGroupPV(earner.ID, map[uuid.UUID]bool{}))
			if myGroupPV > 0 && cfg.BAIncentiveRate > 0 {
				amt := round2(myGroupPV * (cfg.BAIncentiveRate / 100.0))
				if amt > 0 {
					eID := earner.ID
					out = append(out, AGPayoutLine{
						EarnerID:    earner.ID,
						EarnerRank:  earner.Rank,
						GiverID:     &eID,
						GiverName:   earner.Name,
						BonusType:   domain.BonusTypeBAIncentive,
						Level:       0,
						BasisPV:     myGroupPV,
						Rate:        cfg.BAIncentiveRate,
						Amount:      amt,
						Description: fmt.Sprintf("Brand Ambassador Incentive (%.0f%%) · Group Sales %.2f PV", cfg.BAIncentiveRate, myGroupPV),
					})
				}
			}

			// Benefit 5: 1% on each 1st-Gen downline BA's breakaway group PV
			firstGenBAs := findFirstGenBAs(earner.ID, map[uuid.UUID]bool{earner.ID: true})
			for _, downBA := range firstGenBAs {
				downBAPV := round2(baGroupPV(downBA.ID, map[uuid.UUID]bool{}))
				if downBAPV > 0 && cfg.BAMentorshipRate > 0 {
					amt := round2(downBAPV * (cfg.BAMentorshipRate / 100.0))
					if amt > 0 {
						dID := downBA.ID
						out = append(out, AGPayoutLine{
							EarnerID:    earner.ID,
							EarnerRank:  earner.Rank,
							GiverID:     &dID,
							GiverName:   downBA.Name,
							BonusType:   domain.BonusTypeBAMentorship,
							Level:       1,
							BasisPV:     downBAPV,
							Rate:        cfg.BAMentorshipRate,
							Amount:      amt,
							Description: fmt.Sprintf("Ambassador Mentorship (%.0f%%) · %s Group Sales %.2f PV", cfg.BAMentorshipRate, downBA.Name, downBAPV),
						})
					}
				}
			}
		}
	}

	return out
}
