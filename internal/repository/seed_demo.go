package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDemoPresentationData idempotently populates a rich, presentation-ready AG dataset:
// - 5 Official AG Packages (Member 1/3/6 bottles, Brand Partner 15+1, Brand Ambassador 54+6)
// - 13-Member 3-Branch Network Tree matching ALL PDF Pages 1-9 scenarios
// - Paid Orders (both already-bonused historical orders & unbonused orders ready for live Daily/Monthly Bonus Runs)
// - Rank Change Audit Logs, Wallets, Transactions, Vouchers, Pending & Approved Withdrawals, and 1 Historical Confirmed Bonus Run
func SeedDemoPresentationData(db *gorm.DB) error {
	now := time.Now()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 10, 0, 0, 0, now.Location())
	// Ensure demo orders fall in current month AND are >= 8 days old when possible (for strict +7d daily settlement)
	dailyDemoTime := now.AddDate(0, 0, -8)
	if dailyDemoTime.Before(firstOfMonth) {
		dailyDemoTime = firstOfMonth
	}
	monthlyDemoTime := firstOfMonth.Add(24 * time.Hour)
	if monthlyDemoTime.After(now) {
		monthlyDemoTime = now.Add(-2 * time.Hour)
	}
	lastMonthTime := firstOfMonth.AddDate(0, -1, 5)

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("Password123"), bcrypt.DefaultCost)
	passHash := string(hashBytes)

	// Deterministic UUIDs for all 13 demo members
	adminID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	elenaID := uuid.MustParse("00000000-0000-0000-0000-000000000002")  // Root BA (AG10001)
	sarahID := uuid.MustParse("00000000-0000-0000-0000-000000000003")  // Branch 2: BP under Elena
	jasonID := uuid.MustParse("00000000-0000-0000-0000-000000000004")  // Branch 2: BP under Sarah
	mayaID := uuid.MustParse("00000000-0000-0000-0000-000000000005")   // Branch 1: M under Elena
	danielID := uuid.MustParse("00000000-0000-0000-0000-000000000006") // Branch 1: BP under Maya
	chloeID := uuid.MustParse("00000000-0000-0000-0000-000000000007")  // Branch 1: M under Daniel
	kevinID := uuid.MustParse("00000000-0000-0000-0000-000000000008")  // Branch 2: BP under Jason
	rachelID := uuid.MustParse("00000000-0000-0000-0000-000000000009") // Branch 2: M under Kevin
	graceID := uuid.MustParse("00000000-0000-0000-0000-000000000010")  // Branch 3: M under Elena
	marcusID := uuid.MustParse("00000000-0000-0000-0000-000000000011") // Branch 3: BA under Grace (1st-Gen BA)
	aishaID := uuid.MustParse("00000000-0000-0000-0000-000000000012")  // Branch 3: M under Marcus
	ryanID := uuid.MustParse("00000000-0000-0000-0000-000000000013")   // Branch 3: BA under Aisha (2nd-Gen BA)
	sitiID := uuid.MustParse("00000000-0000-0000-0000-000000000014")   // Branch 3: M under Ryan

	// 1. Ensure Maya is placed directly under Elena for the clean 3-branch demo tree
	db.Model(&domain.User{}).Where("id = ?", mayaID).Updates(map[string]interface{}{
		"referred_by_id":   elenaID,
		"referred_by_code": "ELENA888",
		"member_rank":      domain.RankMember,
		"highest_rank":     domain.RankMember,
	})

	// 2. Idempotently upsert the 9 additional branch members (Daniel, Chloe, Kevin, Rachel, Grace, Marcus, Aisha, Ryan, Siti)
	extraUsers := []domain.User{
		{
			ID: danielID, Email: "daniel@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Daniel", LastName: "Lee", Phone: "0128880005", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "DANIEL05", MemberCode: "AG10005",
			MemberRank: domain.RankBrandPartner, HighestRank: domain.RankBrandPartner,
			ReferredByCode: "MAYA0001", ReferredByID: &mayaID,
			BankName: "Maybank Berhad", BankAccountNo: "514200991122", PayeeName: "DANIEL LEE JUN WEI",
			AddressLine1: "15, Jalan Bangsar", City: "Kuala Lumpur", State: "WP Kuala Lumpur", Postcode: "59100", Country: "Malaysia",
		},
		{
			ID: chloeID, Email: "chloe@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Chloe", LastName: "Ng", Phone: "0128880006", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "CHLOE006", MemberCode: "AG10006",
			MemberRank: domain.RankMember, HighestRank: domain.RankMember,
			ReferredByCode: "DANIEL05", ReferredByID: &danielID,
			BankName: "CIMB Bank", BankAccountNo: "704588991122", PayeeName: "CHLOE NG PEI SHAN",
			AddressLine1: "8, Jalan Tun Razak", City: "Kuala Lumpur", State: "WP Kuala Lumpur", Postcode: "50400", Country: "Malaysia",
		},
		{
			ID: kevinID, Email: "kevin@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Kevin", LastName: "Tan", Phone: "0128880007", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "KEVIN007", MemberCode: "AG10007",
			MemberRank: domain.RankBrandPartner, HighestRank: domain.RankBrandPartner,
			ReferredByCode: "JASON111", ReferredByID: &jasonID,
			BankName: "Public Bank", BankAccountNo: "3190445566", PayeeName: "KEVIN TAN BOON HOCK",
			AddressLine1: "28, Lebuh Chulia", City: "George Town", State: "Penang", Postcode: "10200", Country: "Malaysia",
		},
		{
			ID: rachelID, Email: "rachel@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Rachel", LastName: "Ong", Phone: "0128880008", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "RACHEL08", MemberCode: "AG10008",
			MemberRank: domain.RankMember, HighestRank: domain.RankMember,
			ReferredByCode: "KEVIN007", ReferredByID: &kevinID,
			BankName: "RHB Bank", BankAccountNo: "214100889911", PayeeName: "RACHEL ONG SIEW LING",
			AddressLine1: "42, Jalan Imbi", City: "Kuala Lumpur", State: "WP Kuala Lumpur", Postcode: "55100", Country: "Malaysia",
		},
		{
			ID: graceID, Email: "grace@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Grace", LastName: "Lim", Phone: "0128880009", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "GRACE009", MemberCode: "AG10009",
			MemberRank: domain.RankMember, HighestRank: domain.RankMember,
			ReferredByCode: "ELENA888", ReferredByID: &elenaID,
			BankName: "Hong Leong Bank", BankAccountNo: "22401122334", PayeeName: "GRACE LIM YI TING",
			AddressLine1: "10, Jalan Ampang", City: "Kuala Lumpur", State: "WP Kuala Lumpur", Postcode: "50450", Country: "Malaysia",
		},
		{
			ID: marcusID, Email: "marcus@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Marcus", LastName: "Goh", Phone: "0128880010", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "MARCUS10", MemberCode: "AG10010",
			MemberRank: domain.RankBrandAmbassador, HighestRank: domain.RankBrandAmbassador,
			ReferredByCode: "GRACE009", ReferredByID: &graceID,
			BankName: "Maybank Berhad", BankAccountNo: "514277665544", PayeeName: "MARCUS GOH KAH MENG",
			AddressLine1: "66, Jalan PJU 8/1", City: "Petaling Jaya", State: "Selangor", Postcode: "47820", Country: "Malaysia",
		},
		{
			ID: aishaID, Email: "aisha@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Aisha", LastName: "Rahman", Phone: "0128880011", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "AISHA011", MemberCode: "AG10011",
			MemberRank: domain.RankMember, HighestRank: domain.RankMember,
			ReferredByCode: "MARCUS10", ReferredByID: &marcusID,
			BankName: "Bank Islam", BankAccountNo: "14014020112233", PayeeName: "AISHA BINTI ABDUL RAHMAN",
			AddressLine1: "19, Jalan Kristal", City: "Shah Alam", State: "Selangor", Postcode: "40000", Country: "Malaysia",
		},
		{
			ID: ryanID, Email: "ryan@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Ryan", LastName: "Chua", Phone: "0128880012", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "RYAN0012", MemberCode: "AG10012",
			MemberRank: domain.RankBrandAmbassador, HighestRank: domain.RankBrandAmbassador,
			ReferredByCode: "AISHA011", ReferredByID: &aishaID,
			BankName: "CIMB Bank", BankAccountNo: "704533221100", PayeeName: "RYAN CHUA ZHENG HAO",
			AddressLine1: "7, Jalan Tebrau", City: "Johor Bahru", State: "Johor", Postcode: "80250", Country: "Malaysia",
		},
		{
			ID: sitiID, Email: "siti@ascendgroup.my", PasswordHash: passHash,
			FirstName: "Siti", LastName: "Nur", Phone: "0128880013", Role: domain.RoleCustomer,
			IsActive: true, EmailVerified: true, ReferralCode: "SITI0013", MemberCode: "AG10013",
			MemberRank: domain.RankMember, HighestRank: domain.RankMember,
			ReferredByCode: "RYAN0012", ReferredByID: &ryanID,
			BankName: "Maybank Berhad", BankAccountNo: "514233445566", PayeeName: "SITI NUR AISYAH",
			AddressLine1: "33, Jalan Tun Ismail", City: "Kuantan", State: "Pahang", Postcode: "25000", Country: "Malaysia",
		},
	}

	for _, u := range extraUsers {
		var exists int64
		db.Model(&domain.User{}).Where("email = ?", u.Email).Count(&exists)
		if exists == 0 {
			_ = db.Create(&u).Error
		}
		// Ensure wallet exists
		var wCount int64
		db.Model(&domain.Wallet{}).Where("user_id = ?", u.ID).Count(&wCount)
		if wCount == 0 {
			bal := 180.00
			if u.MemberRank == domain.RankBrandAmbassador {
				bal = 1450.00
			} else if u.MemberRank == domain.RankBrandPartner {
				bal = 620.00
			}
			_ = db.Create(&domain.Wallet{ID: uuid.New(), UserID: u.ID, PointsBalance: bal}).Error
		}
	}

	// 3. Ensure the 5 Official AG Packages exist (even on upgraded DBs) & archive old pre-AG demo SKUs
	oldSKUs := []string{"AG-VIT-SUN", "AG-GLW-BER", "AG-GRN-AVO", "AG-GUT-VIO", "AG-BND-STR"}
	db.Model(&domain.Product{}).Where("sku IN ?", oldSKUs).Update("status", domain.ProductStatusArchived)

	agPackages := []struct {
		Product domain.Product
		Variant domain.ProductVariant
	}{
		{
			Product: domain.Product{
				SKU: "AG-PKG-1B", Name: "Ascend Vitality Elixir — 1 Bottle (Member Trial)", NameZH: "Ascend 活力精华饮 — 1瓶装（会员体验装）",
				Description: "Entry Member package (1 bottle @ RM250). Earns 250 PV & 250 Loyalty Redemption Points with 5% Member Repurchase Rebate.",
				Category: "Member Packages", Brand: "Ascend Group", ImageURL: "/images/products/ascend-citrus.jpg",
				Tags: `["Member", "250 PV", "1 Bottle", "Halal"]`, Status: domain.ProductStatusPublished, IsFeatured: true, SortOrder: 1, CreatedBy: adminID,
			},
			Variant: domain.ProductVariant{
				Name: "1 Bottle (RM250/bottle · 250 PV)", SKU: "AG-PKG-1B-250", RetailPrice: 250, DealerPrice: 250, BV: 250, PV: 250, StockOnHand: 500, LowStockAlert: 20, Weight: 0.5, IsActive: true,
			},
		},
		{
			Product: domain.Product{
				SKU: "AG-PKG-3B", Name: "Ascend Berry Bloom — 3 Bottles Value Set", NameZH: "Ascend 莓果焕采精华 — 3瓶超值套装",
				Description: "3-bottle Member wellness pack at RM208/bottle (Total RM624). Earns 624 PV & 624 Loyalty Redemption Points.",
				Category: "Member Packages", Brand: "Ascend Group", ImageURL: "/images/products/ascend-berry.jpg",
				Tags: `["Member", "624 PV", "RM208/Bottle", "Popular"]`, Status: domain.ProductStatusPublished, IsFeatured: true, SortOrder: 2, CreatedBy: adminID,
			},
			Variant: domain.ProductVariant{
				Name: "3 Bottles (RM208/bottle · 624 PV)", SKU: "AG-PKG-3B-624", RetailPrice: 624, DealerPrice: 624, BV: 624, PV: 624, StockOnHand: 420, LowStockAlert: 20, Weight: 1.4, IsActive: true,
			},
		},
		{
			Product: domain.Product{
				SKU: "AG-PKG-6B", Name: "Ascend Emerald Superfood — 6 Bottles Family Set", NameZH: "Ascend 翡翠超级营养饮 — 6瓶家庭套装",
				Description: "6-bottle Member value set at our lowest unit rate of RM188/bottle (Total RM1,128). Earns 1,128 PV & 1,128 Loyalty Redemption Points.",
				Category: "Member Packages", Brand: "Ascend Group", ImageURL: "/images/products/ascend-matcha.jpg",
				Tags: `["Member", "1,128 PV", "RM188/Bottle", "Best Member Value"]`, Status: domain.ProductStatusPublished, IsFeatured: true, SortOrder: 3, CreatedBy: adminID,
			},
			Variant: domain.ProductVariant{
				Name: "6 Bottles (RM188/bottle · 1,128 PV)", SKU: "AG-PKG-6B-1128", RetailPrice: 1128, DealerPrice: 1128, BV: 1128, PV: 1128, StockOnHand: 380, LowStockAlert: 20, Weight: 2.6, IsActive: true,
			},
		},
		{
			Product: domain.Product{
				SKU: "AG-PKG-BP15", Name: "Brand Partner Package — 15 + 1 Free Bottles", NameZH: "品牌合伙人套装 (Brand Partner) — 15瓶送1瓶",
				Description: "Official Brand Partner (BP) single-order qualification pack! 15 bottles @ RM188 + 1 FREE bottle = RM2,820 (2,820 PV ≥ 2,500 PV threshold).",
				Category: "Brand Partner", Brand: "Ascend Group", ImageURL: "/images/products/ascend-violet.jpg",
				Tags: `["Brand Partner", "2,820 PV", "15 + 1 FREE", "Unlocks 8% + Team"]`, Status: domain.ProductStatusPublished, IsFeatured: true, SortOrder: 4, CreatedBy: adminID,
			},
			Variant: domain.ProductVariant{
				Name: "15 + 1 Free Bottles (RM188/bottle · 2,820 PV)", SKU: "AG-PKG-BP-2820", RetailPrice: 2820, DealerPrice: 2820, BV: 2820, PV: 2820, StockOnHand: 300, LowStockAlert: 15, Weight: 6.8, IsActive: true,
			},
		},
		{
			Product: domain.Product{
				SKU: "AG-PKG-BA54", Name: "Brand Ambassador Package — 54 + 6 Free Bottles", NameZH: "品牌大使套装 (Brand Ambassador) — 54瓶送6瓶",
				Description: "Official Brand Ambassador (BA) single-order qualification pack! 54 bottles @ RM188 + 6 FREE bottles = RM10,152 (10,152 PV ≥ 10,000 PV threshold).",
				Category: "Brand Ambassador", Brand: "Ascend Group", ImageURL: "/images/products/ascend-bundle.jpg",
				Tags: `["Brand Ambassador", "10,152 PV", "54 + 6 FREE", "Max 10% + 3% + 1%"]`, Status: domain.ProductStatusPublished, IsFeatured: true, SortOrder: 5, CreatedBy: adminID,
			},
			Variant: domain.ProductVariant{
				Name: "54 + 6 Free Bottles (RM188/bottle · 10,152 PV)", SKU: "AG-PKG-BA-10152", RetailPrice: 10152, DealerPrice: 10152, BV: 10152, PV: 10152, StockOnHand: 150, LowStockAlert: 10, Weight: 24.0, IsActive: true,
			},
		},
	}

	variantBySKU := map[string]domain.ProductVariant{}
	productBySKU := map[string]domain.Product{}
	for _, pkg := range agPackages {
		var p domain.Product
		if err := db.Where("sku = ?", pkg.Product.SKU).First(&p).Error; err != nil {
			p = pkg.Product
			_ = db.Create(&p).Error
			v := pkg.Variant
			v.ProductID = p.ID
			_ = db.Create(&v).Error
			variantBySKU[v.SKU] = v
		} else {
			var v domain.ProductVariant
			if err := db.Where("product_id = ?", p.ID).First(&v).Error; err == nil {
				variantBySKU[v.SKU] = v
			}
		}
		productBySKU[pkg.Product.SKU] = p
	}

	// 4. Seed Presentation Orders (Idempotent by OrderNo)
	// - Orders AG-DEMO-D01 & AG-DEMO-D02 are UNBONUSED (affiliate_earned = false) so Admin can run DAILY BONUS LIVE!
	// - All 13 current-month orders populate the exact Monthly Bonus tree (Team Perf 5%/10%, BA 3%, Mentorship 1%)!
	// - Historical orders populate revenue charts & order history!
	type demoOrderSpec struct {
		OrderNo         string
		UserID          uuid.UUID
		SponsorCode     string
		ProductSKU      string
		VariantSKU      string
		IsFirstOrder    bool
		AffiliateEarned bool
		PaidAt          time.Time
		Status          domain.OrderStatus
		ShipStatus      domain.ShippingStatus
		ShippingName    string
		Note            string
	}

	demoOrders := []demoOrderSpec{
		// ── LIVE DAILY BONUS DEMO ORDERS (affiliate_earned = false, ready to calculate & confirm!) ──
		{
			OrderNo: "AG-DEMO-D01", UserID: danielID, SponsorCode: "MAYA0001",
			ProductSKU: "AG-PKG-BP15", VariantSKU: "AG-PKG-BP-2820",
			IsFirstOrder: true, AffiliateEarned: false, PaidAt: dailyDemoTime,
			Status: domain.OrderStatusPaid, ShipStatus: domain.ShippingShipped,
			ShippingName: "Daniel Lee", Note: "PDF Page 2 Demo: Initial BP Order (Maya 5% RM141 + Elena 5% RM141)",
		},
		{
			OrderNo: "AG-DEMO-D02", UserID: chloeID, SponsorCode: "DANIEL05",
			ProductSKU: "AG-PKG-1B", VariantSKU: "AG-PKG-1B-250",
			IsFirstOrder: false, AffiliateEarned: false, PaidAt: dailyDemoTime,
			Status: domain.OrderStatusPaid, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Chloe Ng", Note: "PDF Page 3 Demo: Repurchase (Chloe 5% RM12.50 + Daniel 3% RM7.50 + Maya 0% + Elena 2% RM5.00)",
		},

		// ── CURRENT-MONTH ORDERS FOR LIVE MONTHLY BONUS DEMO (Team Perf + BA 3% + Mentorship 1%) ──
		{
			OrderNo: "AG-DEMO-M01", UserID: elenaID, SponsorCode: "ASCENDHQ",
			ProductSKU: "AG-PKG-BA54", VariantSKU: "AG-PKG-BA-10152",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Elena Tan", Note: "Elena BA Monthly Order (10,152 PV)",
		},
		{
			OrderNo: "AG-DEMO-M02", UserID: mayaID, SponsorCode: "ELENA888",
			ProductSKU: "AG-PKG-6B", VariantSKU: "AG-PKG-6B-1128",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Maya Chong", Note: "Branch 1 Member Monthly Order (1,128 PV)",
		},
		{
			OrderNo: "AG-DEMO-M03", UserID: sarahID, SponsorCode: "ELENA888",
			ProductSKU: "AG-PKG-3B", VariantSKU: "AG-PKG-3B-624",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Sarah Lim", Note: "Branch 2 BP Monthly Order (624 PV)",
		},
		{
			OrderNo: "AG-DEMO-M04", UserID: jasonID, SponsorCode: "SARAH222",
			ProductSKU: "AG-PKG-BP15", VariantSKU: "AG-PKG-BP-2820",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Jason Wong", Note: "Branch 2 BP Monthly Order (2,820 PV)",
		},
		{
			OrderNo: "AG-DEMO-M05", UserID: kevinID, SponsorCode: "JASON111",
			ProductSKU: "AG-PKG-1B", VariantSKU: "AG-PKG-1B-250",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Kevin Tan", Note: "Branch 2 BP Monthly Order (250 PV)",
		},
		{
			OrderNo: "AG-DEMO-M06", UserID: rachelID, SponsorCode: "KEVIN007",
			ProductSKU: "AG-PKG-1B", VariantSKU: "AG-PKG-1B-250",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Rachel Ong", Note: "Branch 2 Member Compressed under Kevin (250 PV)",
		},
		{
			OrderNo: "AG-DEMO-M07", UserID: graceID, SponsorCode: "ELENA888",
			ProductSKU: "AG-PKG-6B", VariantSKU: "AG-PKG-6B-1128",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Grace Lim", Note: "Branch 3 Member under Elena (1,128 PV)",
		},
		{
			OrderNo: "AG-DEMO-M08", UserID: marcusID, SponsorCode: "GRACE009",
			ProductSKU: "AG-PKG-BP15", VariantSKU: "AG-PKG-BP-2820",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Marcus Goh", Note: "Branch 3 1st-Gen BA Breakaway (2,820 PV)",
		},
		{
			OrderNo: "AG-DEMO-M09", UserID: aishaID, SponsorCode: "MARCUS10",
			ProductSKU: "AG-PKG-6B", VariantSKU: "AG-PKG-6B-1128",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Aisha Rahman", Note: "Branch 3 Member under Marcus (1,128 PV)",
		},
		{
			OrderNo: "AG-DEMO-M10", UserID: ryanID, SponsorCode: "AISHA011",
			ProductSKU: "AG-PKG-BA54", VariantSKU: "AG-PKG-BA-10152",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Ryan Chua", Note: "Branch 3 2nd-Gen BA Breakaway (10,152 PV)",
		},
		{
			OrderNo: "AG-DEMO-M11", UserID: sitiID, SponsorCode: "RYAN0012",
			ProductSKU: "AG-PKG-6B", VariantSKU: "AG-PKG-6B-1128",
			IsFirstOrder: false, AffiliateEarned: true, PaidAt: monthlyDemoTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Siti Nur", Note: "Branch 3 Member under Ryan (1,128 PV)",
		},

		// ── HISTORICAL PRIOR-MONTH ORDERS (for Admin Revenue Chart & Order History) ──
		{
			OrderNo: "AG-DEMO-H01", UserID: sarahID, SponsorCode: "ELENA888",
			ProductSKU: "AG-PKG-BP15", VariantSKU: "AG-PKG-BP-2820",
			IsFirstOrder: true, AffiliateEarned: true, PaidAt: lastMonthTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Sarah Lim", Note: "Historical BP Qualification Order",
		},
		{
			OrderNo: "AG-DEMO-H02", UserID: marcusID, SponsorCode: "GRACE009",
			ProductSKU: "AG-PKG-BA54", VariantSKU: "AG-PKG-BA-10152",
			IsFirstOrder: true, AffiliateEarned: true, PaidAt: lastMonthTime,
			Status: domain.OrderStatusDelivered, ShipStatus: domain.ShippingDelivered,
			ShippingName: "Marcus Goh", Note: "Historical BA Qualification Order",
		},
	}

	for _, spec := range demoOrders {
		var count int64
		db.Model(&domain.Order{}).Where("order_no = ?", spec.OrderNo).Count(&count)
		if count > 0 {
			continue
		}
		prod, okP := productBySKU[spec.ProductSKU]
		variant, okV := variantBySKU[spec.VariantSKU]
		if !okP || !okV {
			continue
		}
		paidAt := spec.PaidAt
		ord := domain.Order{
			OrderNo:          spec.OrderNo,
			UserID:           spec.UserID,
			BuyerType:        "M",
			SponsorCode:      spec.SponsorCode,
			Status:           spec.Status,
			SubTotal:         variant.RetailPrice,
			ShippingFee:      0,
			DiscountAmount:   0,
			TotalAmount:      variant.RetailPrice,
			TotalBV:          variant.BV,
			TotalPV:          variant.PV,
			IsFirstOrder:     spec.IsFirstOrder,
			AffiliateEarned:  spec.AffiliateEarned,
			Currency:         "MYR",
			PaymentMethod:    "cod",
			PaidAt:           &paidAt,
			ShippingName:     spec.ShippingName,
			ShippingPhone:    "0128880000",
			ShippingLine1:    "Ascend Demo Address",
			ShippingCity:     "Kuala Lumpur",
			ShippingState:    "WP Kuala Lumpur",
			ShippingPostcode: "55100",
			ShippingCountry:  "Malaysia",
			ShippingStatus:   spec.ShipStatus,
			Notes:            spec.Note,
			CreatedAt:        paidAt,
			Items: []domain.OrderItem{
				{
					ProductID:   prod.ID,
					VariantID:   variant.ID,
					ProductName: prod.Name,
					VariantName: variant.Name,
					SKU:         variant.SKU,
					ImageURL:    prod.ImageURL,
					Quantity:    1,
					UnitPrice:   variant.RetailPrice,
					TotalPrice:  variant.RetailPrice,
					BV:          variant.BV,
					PV:          variant.PV,
				},
			},
		}
		_ = db.Create(&ord).Error
	}

	// 5. Seed Rank Change Audit Logs (for Admin Rank Trace modal)
	var rankLogCount int64
	db.Model(&domain.RankChangeLog{}).Count(&rankLogCount)
	if rankLogCount == 0 {
		logs := []domain.RankChangeLog{
			{UserID: elenaID, FromRank: domain.RankMember, ToRank: domain.RankBrandAmbassador, Source: "SINGLE_ORDER_10152PV", DoneBy: "SYSTEM", AchievedAt: lastMonthTime.AddDate(0, -1, 0)},
			{UserID: sarahID, FromRank: domain.RankMember, ToRank: domain.RankBrandPartner, Source: "AG-DEMO-H01 (2820 PV)", DoneBy: "SYSTEM", AchievedAt: lastMonthTime},
			{UserID: jasonID, FromRank: domain.RankMember, ToRank: domain.RankBrandPartner, Source: "AG-DEMO-M04 (2820 PV)", DoneBy: "SYSTEM", AchievedAt: monthlyDemoTime},
			{UserID: danielID, FromRank: domain.RankMember, ToRank: domain.RankBrandPartner, Source: "AG-DEMO-D01 (2820 PV)", DoneBy: "SYSTEM", AchievedAt: dailyDemoTime},
			{UserID: marcusID, FromRank: domain.RankMember, ToRank: domain.RankBrandAmbassador, Source: "AG-DEMO-H02 (10152 PV)", DoneBy: "SYSTEM", AchievedAt: lastMonthTime},
			{UserID: ryanID, FromRank: domain.RankMember, ToRank: domain.RankBrandAmbassador, Source: "AG-DEMO-M10 (10152 PV)", DoneBy: "SYSTEM", AchievedAt: monthlyDemoTime},
		}
		for _, l := range logs {
			_ = db.Create(&l).Error
		}
	}

	// 6. Seed Pending Withdrawals (demonstrating both RM 0 fee >= RM 100 AND RM 2.50 fee < RM 100!)
	demoWithdrawals := []domain.WithdrawalRequest{
		{
			ReceiptNo: "WD-DEMO-1001", UserID: sarahID,
			Amount: 250.00, FeeAmount: 0.00, NetAmount: 250.00, Currency: "MYR",
			BankName: "CIMB Bank", BankAccountNo: "704512349876", PayeeName: "SARAH LIM JIA YI", PayeeIDNo: "920815-10-4418",
			Status: "pending", AdminRemark: "",
		},
		{
			ReceiptNo: "WD-DEMO-1002", UserID: mayaID,
			Amount: 80.00, FeeAmount: 2.50, NetAmount: 77.50, Currency: "MYR",
			BankName: "Hong Leong Bank", BankAccountNo: "22400192837", PayeeName: "MAYA CHONG XIN YI", PayeeIDNo: "961108-14-3328",
			Status: "pending", AdminRemark: "",
		},
	}
	for _, wd := range demoWithdrawals {
		var cnt int64
		db.Model(&domain.WithdrawalRequest{}).Where("receipt_no = ?", wd.ReceiptNo).Count(&cnt)
		if cnt == 0 {
			_ = db.Create(&wd).Error
		}
	}

	// 7. Seed 1 Historical Confirmed Daily Bonus Run (so Run History & Member Statements show sample data immediately)
	var runCount int64
	db.Model(&domain.BonusRun{}).Count(&runCount)
	if runCount == 0 {
		histDate := lastMonthTime.AddDate(0, 0, 7).Format("2006-01-02")
		confirmedAt := lastMonthTime.AddDate(0, 0, 7)
		histLogs, _ := json.Marshal([]string{
			fmt.Sprintf("[09:00:00] AG DAILY BONUS RUN — Statement %s (Historical Seed)", histDate),
			"[09:00:01] Processed 2 settled orders: AG-DEMO-H01 (Sarah 2,820 PV) & AG-DEMO-H02 (Marcus 10,152 PV)",
			"[09:00:02] Elena Tan (BA): Introducer RM 282.00 + Override RM 507.60 = RM 789.60",
			"[09:00:02] Grace Lim (M): Introducer 5% on Marcus 10,152 PV = RM 507.60",
			"[09:00:03] CONFIRM COMPLETE — Credited RM 1,297.20 across 2 earners.",
		})
		histRun := domain.BonusRun{
			RunType:              "daily",
			StmtDate:             histDate,
			Status:               "confirmed",
			OrderCount:           2,
			EarnerCount:          2,
			TotalCompanySales:    12972.00,
			TotalPV:              12972.00,
			TotalBV:              12972.00,
			TotalIntroducerBonus: 1297.20,
			TotalBonusPayout:     1297.20,
			OrderIDs:             "[]",
			ProcessLogs:          string(histLogs),
			CalculatedBy:         "admin@ascendgroup.my",
			ConfirmedBy:          "admin@ascendgroup.my",
			ConfirmedAt:          &confirmedAt,
		}
		if err := db.Create(&histRun).Error; err == nil {
			recs := []domain.BonusDailyRecord{
				{
					BonusRunID: histRun.ID, RunType: "daily", StmtDate: histDate,
					UserID: elenaID, MemberCode: "AG10001", MemberName: "Elena Tan",
					MemberRank: domain.RankBrandAmbassador, HighestRank: domain.RankBrandAmbassador,
					PersonalPV: 0, GroupPV: 12972, IntroducerBonus: 789.60, TotalBonus: 789.60, Status: "confirmed",
				},
				{
					BonusRunID: histRun.ID, RunType: "daily", StmtDate: histDate,
					UserID: graceID, MemberCode: "AG10009", MemberName: "Grace Lim",
					MemberRank: domain.RankMember, HighestRank: domain.RankMember,
					PersonalPV: 0, GroupPV: 10152, IntroducerBonus: 507.60, TotalBonus: 507.60, Status: "confirmed",
				},
			}
			for _, r := range recs {
				_ = db.Create(&r).Error
			}
		}
	}

	// 8. Seed Roadmap Vouchers, Page 2 Products, Marketing/AI Training Hub & Multi-Merchant Mall
	seedRoadmapData(db, adminID)

	return nil
}

func seedRoadmapData(db *gorm.DB, adminID uuid.UUID) {
	// A. "SHARE, REGISTER & GET" + Birthday Vouchers (Page 2 #3, Page 4 #1, #7, #8)
	promoExp := time.Date(2027, 6, 30, 23, 59, 59, 0, time.UTC)
	roadmapVouchers := []domain.Voucher{
		{
			Code: "WELCOME10", Name: "RM10 Welcome Voucher & Free Gift",
			Description: "Instant RM10 Welcome Voucher auto-granted upon new member registration (SHARE, REGISTER & GET Launch Promo).",
			Type: domain.VoucherTypeCash, Value: 10.00, MinSpend: 30.00, MaxQty: 10000, PerUserLimit: 1,
			IsClaimable: true, FirstPurchaseOnly: true, ValidDaysFromClaim: 60, Active: true, ExpiresAt: &promoExp, CreatedBy: adminID,
		},
		{
			Code: "REFER10", Name: "RM10 Refer & Earn Cash Voucher",
			Description: "Auto-rewarded to referrers for every successful new member registration! Min. spend RM30 (excluding shipping fees).",
			Type: domain.VoucherTypeCash, Value: 10.00, MinSpend: 30.00, MaxQty: 50000, PerUserLimit: 100,
			IsClaimable: false, FirstPurchaseOnly: false, ValidDaysFromClaim: 60, Active: true, ExpiresAt: &promoExp, CreatedBy: adminID,
		},
		{
			Code: "BIRTHDAY20", Name: "RM20 Birthday Month Treat",
			Description: "Celebrate your birthday month with an exclusive RM20 voucher on any Ascend Group wellness or beauty order!",
			Type: domain.VoucherTypeCash, Value: 20.00, MinSpend: 80.00, MaxQty: 10000, PerUserLimit: 1,
			IsClaimable: false, FirstPurchaseOnly: false, ValidDaysFromClaim: 30, Active: true, CreatedBy: adminID,
		},
	}
	for _, v := range roadmapVouchers {
		var cnt int64
		db.Model(&domain.Voucher{}).Where("code = ?", v.Code).Count(&cnt)
		if cnt == 0 {
			_ = db.Create(&v).Error
		}
	}

	// B. Client Page 2 Official Product Lineup (Wellness & Supplements, Beauty, Food & Beverage)
	roadmapProducts := []struct {
		SKU, Name, NameZH, Category, Image, Desc string
		Price, PV                                float64
	}{
		{"AG-WLN-SEABUCK", "Seabuck Elixir", "沙棘活力精华饮 (Seabuck Elixir)", "Wellness & Supplements", "/images/products/ascend-citrus.jpg", "Signature Omega-7 sea buckthorn botanical elixir supporting cellular vitality and daily immunity.", 250, 250},
		{"AG-WLN-REVIVC", "Reviv C", "维C焕活饮 (Reviv C)", "Wellness & Supplements", "/images/products/ascend-citrus.jpg", "High-absorption botanical Vitamin C complex with citrus bioflavonoids for bright energy and immune defense.", 168, 168},
		{"AG-WLN-TRIBIO", "Tribiotics (Gut Health)", "三联益生元肠道饮 (Tribiotics)", "Wellness & Supplements", "/images/products/ascend-violet.jpg", "Prebiotic + Probiotic + Postbiotic triple-action formula for calm digestion and gut microbiome harmony.", 198, 198},
		{"AG-WLN-FITOBIO", "Fitobiotics (Weight Management)", "轻盈代谢益生菌 (Fitobiotics)", "Wellness & Supplements", "/images/products/ascend-matcha.jpg", "Plant-powered metabolic support & fiber blend crafted for healthy, sustainable weight management.", 218, 218},
		{"AG-WLN-LUMIBIO", "Lumibiotics (Gut-to-Skin Support)", "透亮美肌益生饮 (Lumibiotics)", "Wellness & Supplements", "/images/products/ascend-berry.jpg", "Gut-to-skin radiance formula combining marine botanicals and skin-brightening antioxidants.", 228, 228},
		{"AG-BTY-CLEANSE", "Botanical Cleanser", "植萃净透洁面乳 (Cleanser)", "Beauty", "/images/products/ascend-berry.jpg", "Gentle amino-acid botanical facial cleanser by Founding Beauty Merchant PureGlow Botanics.", 88, 88},
		{"AG-BTY-MIST", "Hydra Glow Mist", "水润亮肤喷雾 (Mist)", "Beauty", "/images/products/ascend-violet.jpg", "Ultra-fine hyaluronic & rosewater soothing mist for instant all-day hydration.", 98, 98},
		{"AG-BTY-EXFOL", "Gentle Enzyme Exfoliant", "温和酵素去角质凝胶 (Exfoliant)", "Beauty", "/images/products/ascend-citrus.jpg", "Fruit-enzyme resurfacing exfoliant that sweeps away dullness without irritation.", 118, 118},
		{"AG-FNB-COFFEE", "Ascend Wellness Coffee", "Ascend 活力养生咖啡 (Coffee)", "Food & Beverage", "/images/products/ascend-matcha.jpg", "Rich Arabica functional coffee infused with prebiotic fiber and clean botanical adaptogens.", 78, 78},
	}
	for i, rp := range roadmapProducts {
		var cnt int64
		db.Model(&domain.Product{}).Where("sku = ?", rp.SKU).Count(&cnt)
		if cnt > 0 {
			continue
		}
		p := domain.Product{
			SKU: rp.SKU, Name: rp.Name, NameZH: rp.NameZH, Description: rp.Desc,
			Category: rp.Category, Brand: "Ascend Group", ImageURL: rp.Image,
			Tags: fmt.Sprintf(`["%s","%.0f PV"]`, rp.Category, rp.PV),
			Status: domain.ProductStatusPublished, IsFeatured: i < 3, SortOrder: 10 + i, CreatedBy: adminID,
		}
		if err := db.Create(&p).Error; err == nil {
			_ = db.Create(&domain.ProductVariant{
				ProductID: p.ID, Name: fmt.Sprintf("Standard Pack (%.0f PV)", rp.PV),
				SKU: rp.SKU + "-STD", RetailPrice: rp.Price, DealerPrice: rp.Price,
				BV: rp.PV, PV: rp.PV, StockOnHand: 300, LowStockAlert: 20, Weight: 0.4, IsActive: true,
			}).Error
		}
	}

	// C. Marketing Content & AI/Step-by-Step Training Hub (Page 6 #3, #4, #5)
	var assetCount int64
	db.Model(&domain.MarketingAsset{}).Count(&assetCount)
	if assetCount == 0 {
		assets := []domain.MarketingAsset{
			{
				Title: "SHARE, REGISTER & GET — RM10 Launch Promo Poster", Category: "poster", Tag: "Launch Campaign",
				Description: "High-converting bright Dopamine poster for WhatsApp Status, Instagram Story & Facebook.",
				MediaURL: "/images/products/ascend-bundle.jpg",
				Content: "🎉 Free RM10 Welcome Voucher + Free Gift! Register with my link today and enjoy instant savings on Seabuck Elixir, Tribiotics & Lumibiotics!",
				IsActive: true, SortOrder: 1,
			},
			{
				Title: "Seabuck Elixir — 30-Second Viral TikTok / XHS Script", Category: "script", Tag: "Copy-Paste Script",
				Description: "Ready-to-shoot short video hook + CTA script for TikTok & Xiaohongshu.",
				MediaURL: "/images/products/ascend-citrus.jpg",
				Content: "【Hook 0-3s】每天下午3点就累到睁不开眼？试试我最近超爱的 Seabuck Elixir！\n【Value 4-15s】富含 Omega-7 沙棘果植萃，0 蔗糖，喝起来酸甜清爽，连喝 7 天精神和气色明显提亮！\n【CTA 16-30s】现在通过我主页链接免费注册就送 RM10 迎新礼券，评论区扣【活力】领链接！",
				IsActive: true, SortOrder: 2,
			},
			{
				Title: "Lumibiotics Gut-to-Skin Real Customer Testimonial", Category: "testimonial", Tag: "Social Proof",
				Description: "Verified 14-day glow story you can share directly in customer follow-ups.",
				MediaURL: "/images/products/ascend-berry.jpg",
				Content: "“After 2 weeks on Tribiotics + Lumibiotics, my bloating disappeared and my coworkers asked what skincare I switched to! Best part — I earned 5% repurchase points on my second box.” — Chloe N., Kuala Lumpur",
				IsActive: true, SortOrder: 3,
			},
			{
				Title: "AI Class #1: Write 30 Days of XHS & TikTok Posts in 10 Mins", Category: "ai_class", Tag: "AI Class Training",
				Description: "Step-by-step AI prompt blueprint for Brand Partners & Ambassadors.",
				MediaURL: "/images/products/ascend-matcha.jpg",
				Content: "Step 1: Open AI Assistant in your portal.\nStep 2: Paste prompt: 'Write a warm, authentic Xiaohongshu post about Fitobiotics for busy working moms in Malaysia, include 3 benefits and a soft CTA for RM10 Welcome Voucher.'\nStep 3: Pair with a real lifestyle photo holding your bottle and pin your personal replicated link!",
				IsActive: true, SortOrder: 4,
			},
			{
				Title: "Step-by-Step Training: First 10 Registrations in 7 Days", Category: "training", Tag: "Beginner Path",
				Description: "Structured social-selling playbook for new Members & Brand Partners.",
				MediaURL: "/images/products/ascend-violet.jpg",
				Content: "Day 1: Share your personal replicated link on WhatsApp Status with the RM10 Welcome Voucher poster.\nDay 2-3: DM 10 close friends offering their free RM10 Welcome Voucher (you also earn RM10 Cash Voucher per sign-up!).\nDay 4-5: Post a 15s unboxing video of Seabuck Elixir or Wellness Coffee.\nDay 6-7: Follow up and invite interested builders to upgrade to Brand Partner (15+1 Free = 2,820 PV).",
				IsActive: true, SortOrder: 5,
			},
			{
				Title: "Hari Raya Gifting Bundle — Promo Video Kit", Category: "video", Tag: "Seasonal Promo",
				Description: "Festive product showcase reel & caption template for Raya campaign.",
				MediaURL: "/images/products/ascend-bundle.jpg",
				Content: "✨ Gift Vibrant Health this Hari Raya! Our 3-Bottle & 6-Bottle Wellness Sets come with instant Loyalty Points and festive packaging. Order via my personal store link today!",
				IsActive: true, SortOrder: 6,
			},
		}
		for _, a := range assets {
			_ = db.Create(&a).Error
		}
	}

	// D. Multi-Merchant Mall & Fast Settlements (Page 3 Q3 & Page 5)
	var mCount int64
	db.Model(&domain.Merchant{}).Count(&mCount)
	if mCount == 0 {
		m1 := domain.Merchant{
			BusinessName: "PureGlow Botanics Sdn Bhd", BrandName: "PureGlow Botanics",
			ExclusiveCategory: "Beauty", ContactName: "Evelyn Koay",
			ContactEmail: "evelyn@pureglow.my", ContactPhone: "0127771001",
			BankName: "Maybank Berhad", BankAccountNo: "514211998877",
			CommissionRate: 10.0, Status: "approved", FoundingPartner: true, ComplimentaryBAGranted: true,
			LogoURL: "/images/products/ascend-berry.jpg",
			Description: "Exclusive Founding Beauty Merchant offering clean botanical Cleanser, Hydra Mist & Gentle Exfoliant.",
		}
		m2 := domain.Merchant{
			BusinessName: "Roast & Thrive Sdn Bhd", BrandName: "Roast & Thrive Wellness",
			ExclusiveCategory: "Food & Beverage", ContactName: "Darren Lim",
			ContactEmail: "darren@roastthrive.my", ContactPhone: "0127771002",
			BankName: "CIMB Bank", BankAccountNo: "704566778899",
			CommissionRate: 10.0, Status: "approved", FoundingPartner: true, ComplimentaryBAGranted: true,
			LogoURL: "/images/products/ascend-matcha.jpg",
			Description: "Exclusive Founding F&B Merchant crafting Ascend Functional Wellness Coffee.",
		}
		m3 := domain.Merchant{
			BusinessName: "ZenHome Living Sdn Bhd", BrandName: "ZenHome Lifestyle",
			ExclusiveCategory: "Lifestyle", ContactName: "Nadia Aziz",
			ContactEmail: "nadia@zenhome.my", ContactPhone: "0127771003",
			BankName: "Public Bank", BankAccountNo: "3190223344",
			CommissionRate: 10.0, Status: "pending", FoundingPartner: true, ComplimentaryBAGranted: false,
			LogoURL: "/images/products/ascend-violet.jpg",
			Description: "Aromatherapy diffusers & mindful home wellness essentials — applying for Exclusive Lifestyle Category.",
		}
		_ = db.Create(&m1).Error
		_ = db.Create(&m2).Error
		_ = db.Create(&m3).Error

		paidAt := time.Now().AddDate(0, 0, -5)
		_ = db.Create(&domain.MerchantSettlement{
			MerchantID: m1.ID, MerchantName: m1.BrandName, SettlementNo: "MS-202612-001",
			PeriodLabel: "Week 1–2 Settlement", OrderCount: 28, GrossSales: 4680.00,
			PlatformFee: 468.00, NetPayout: 4212.00, Status: "paid", PaidAt: &paidAt,
			Remark: "Fast settlement cycle transferred via DuitNow",
		}).Error
		_ = db.Create(&domain.MerchantSettlement{
			MerchantID: m2.ID, MerchantName: m2.BrandName, SettlementNo: "MS-202612-002",
			PeriodLabel: "Current Week Settlement", OrderCount: 19, GrossSales: 2340.00,
			PlatformFee: 234.00, NetPayout: 2106.00, Status: "pending",
			Remark: "Ready for admin fast payout approval",
		}).Error
	}
}
