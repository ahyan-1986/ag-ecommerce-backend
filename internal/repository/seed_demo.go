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

	return nil
}
