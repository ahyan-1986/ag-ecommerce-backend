package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB connects to PostgreSQL and auto-migrates all domain models.
func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open: %w", err)
	}

	db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto;")

	err = db.AutoMigrate(
		&domain.User{},
		&domain.Product{},
		&domain.ProductVariant{},
		&domain.ProductReview{},
		&domain.CartItem{},
		&domain.Order{},
		&domain.OrderItem{},
		&domain.InventoryMovement{},
		&domain.Voucher{},
		&domain.UserVoucher{},
		&domain.VoucherRedemption{},
		&domain.AffiliateCommission{},
		&domain.AffiliateSettings{},
		&domain.RankChangeLog{},
		&domain.BonusRun{},
		&domain.BonusDailyRecord{},
		&domain.WhatsAppConfig{},
		&domain.WhatsAppTemplate{},
		&domain.WhatsAppBlast{},
		&domain.WhatsAppBlastRecipient{},
		&domain.ShippingRate{},
		&domain.AddressBook{},
		&domain.PaymentLog{},
		&domain.Wallet{},
		&domain.WalletTransaction{},
		&domain.WithdrawalRequest{},
		&domain.Banner{},
		&domain.Announcement{},
		&domain.DailyCheckIn{},
		&domain.ShareEarnLog{},
		&domain.GameSpinLog{},
		&domain.BirthdayClaimLog{},
		&domain.MarketingAsset{},
		&domain.Merchant{},
		&domain.MerchantSettlement{},
	)
	if err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}

	return db, nil
}

// EnsureDatabase creates the target database if it does not exist.
func EnsureDatabase(host, port, user, password, dbName, sslMode string) error {
	adminDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		host, port, user, password, sslMode,
	)
	sqlDB, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	var exists int
	row := sqlDB.QueryRow("SELECT 1 FROM pg_database WHERE datname=$1", dbName)
	if err := row.Scan(&exists); err != nil {
		_, cerr := sqlDB.Exec(fmt.Sprintf(`CREATE DATABASE "%s"`, dbName))
		if cerr != nil {
			return fmt.Errorf("create database %q: %w", dbName, cerr)
		}
	}
	return nil
}

// SeedDefaults ensures Ascend Group demo data exists (idempotent).
func SeedDefaults(db *gorm.DB) error {
	systemAdminID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	leaderID := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	sarahID := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	jasonID := uuid.MustParse("00000000-0000-0000-0000-000000000004")
	mayaID := uuid.MustParse("00000000-0000-0000-0000-000000000005")

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("Password123"), bcrypt.DefaultCost)
	passHash := string(hashBytes)

	// 1. Seed Admin + 3-Tier AG MLM Demo Hierarchy (BA -> BP -> BP -> M)
	var adminCount int64
	db.Model(&domain.User{}).Where("email = ?", "admin@ascendgroup.my").Count(&adminCount)
	if adminCount == 0 {
		users := []domain.User{
			{
				ID:            systemAdminID,
				Email:         "admin@ascendgroup.my",
				PasswordHash:  passHash,
				FirstName:     "Ascend",
				LastName:      "Admin",
				Phone:         "0120000001",
				Role:          domain.RoleSuperAdmin,
				IsActive:      true,
				EmailVerified: true,
				ReferralCode:  "ASCENDHQ",
				MemberCode:    "AG00001",
				MemberRank:    domain.RankBrandAmbassador,
				HighestRank:   domain.RankBrandAmbassador,
				Country:       "Malaysia",
			},
			{
				ID:             leaderID,
				Email:          "leader@ascendgroup.my",
				PasswordHash:   passHash,
				FirstName:      "Elena",
				LastName:       "Tan",
				Phone:          "0128880001",
				Role:           domain.RoleCustomer,
				IsActive:       true,
				EmailVerified:  true,
				ReferralCode:   "ELENA888",
				MemberCode:     "AG10001",
				MemberRank:     domain.RankBrandAmbassador,
				HighestRank:    domain.RankBrandAmbassador,
				ReferredByCode: "ASCENDHQ",
				ReferredByID:   &systemAdminID,
				BankName:       "Maybank Berhad",
				BankAccountNo:  "514288019283",
				PayeeName:      "ELENA TAN MEI LING",
				PayeeIDNo:      "900412-14-5522",
				AddressLine1:   "Unit 18-02, Sunway Velocity",
				City:           "Kuala Lumpur",
				State:          "WP Kuala Lumpur",
				Postcode:       "55100",
				Country:        "Malaysia",
			},
			{
				ID:             sarahID,
				Email:          "sarah@ascendgroup.my",
				PasswordHash:   passHash,
				FirstName:      "Sarah",
				LastName:       "Lim",
				Phone:          "0128880002",
				Role:           domain.RoleCustomer,
				IsActive:       true,
				EmailVerified:  true,
				ReferralCode:   "SARAH222",
				MemberCode:     "AG10002",
				MemberRank:     domain.RankBrandPartner,
				HighestRank:    domain.RankBrandPartner,
				ReferredByCode: "ELENA888",
				ReferredByID:   &leaderID,
				BankName:       "CIMB Bank",
				BankAccountNo:  "704512349876",
				PayeeName:      "SARAH LIM JIA YI",
				PayeeIDNo:      "920815-10-4418",
				AddressLine1:   "No 22, Jalan SS2/66",
				City:           "Petaling Jaya",
				State:          "Selangor",
				Postcode:       "47300",
				Country:        "Malaysia",
			},
			{
				ID:             jasonID,
				Email:          "jason@ascendgroup.my",
				PasswordHash:   passHash,
				FirstName:      "Jason",
				LastName:       "Wong",
				Phone:          "0128880003",
				Role:           domain.RoleCustomer,
				IsActive:       true,
				EmailVerified:  true,
				ReferralCode:   "JASON111",
				MemberCode:     "AG10003",
				MemberRank:     domain.RankBrandPartner,
				HighestRank:    domain.RankBrandPartner,
				ReferredByCode: "SARAH222",
				ReferredByID:   &sarahID,
				BankName:       "Public Bank",
				BankAccountNo:  "3190887766",
				PayeeName:      "JASON WONG WEI MING",
				PayeeIDNo:      "940320-07-6611",
				AddressLine1:   "12A, Persiaran Gurney",
				City:           "George Town",
				State:          "Penang",
				Postcode:       "10250",
				Country:        "Malaysia",
			},
			{
				ID:             mayaID,
				Email:          "maya@ascendgroup.my",
				PasswordHash:   passHash,
				FirstName:      "Maya",
				LastName:       "Chong",
				Phone:          "0128880004",
				Role:           domain.RoleCustomer,
				IsActive:       true,
				EmailVerified:  true,
				ReferralCode:   "MAYA0001",
				MemberCode:     "AG10004",
				MemberRank:     domain.RankMember,
				HighestRank:    domain.RankMember,
				ReferredByCode: "JASON111",
				ReferredByID:   &jasonID,
				BankName:       "Hong Leong Bank",
				BankAccountNo:  "22400192837",
				PayeeName:      "MAYA CHONG XIN YI",
				PayeeIDNo:      "961108-14-3328",
				AddressLine1:   "88, Jalan Bukit Bintang",
				City:           "Kuala Lumpur",
				State:          "WP Kuala Lumpur",
				Postcode:       "55100",
				Country:        "Malaysia",
			},
		}
		for _, u := range users {
			db.Create(&u)
		}

		// Seed Wallets + Sample AG Incentive Activities for demo accounts
		leaderWallet := domain.Wallet{ID: uuid.New(), UserID: leaderID, PointsBalance: 2480.50}
		sarahWallet := domain.Wallet{ID: uuid.New(), UserID: sarahID, PointsBalance: 1120.00}
		jasonWallet := domain.Wallet{ID: uuid.New(), UserID: jasonID, PointsBalance: 540.00}
		mayaWallet := domain.Wallet{ID: uuid.New(), UserID: mayaID, PointsBalance: 285.00}
		for _, w := range []domain.Wallet{leaderWallet, sarahWallet, jasonWallet, mayaWallet} {
			db.Create(&w)
		}
		sampleTxs := []domain.WalletTransaction{
			{WalletID: leaderWallet.ID, UserID: leaderID, Amount: 430.50, BalanceType: "POINTS", Type: "ba_incentive", RefID: "AG-MONTHLY-202611", OrderNo: "AG-MONTHLY-202611", Description: "Brand Ambassador Incentive (3% Breakaway Group PV) · 2026-11"},
			{WalletID: leaderWallet.ID, UserID: leaderID, Amount: 284.50, BalanceType: "POINTS", Type: "team_perf_bonus", RefID: "AG-MONTHLY-202611", OrderNo: "AG-MONTHLY-202611", Description: "Team Performance Incentive (Gen 1 5% + Gen 2 10%) · 2026-11"},
			{WalletID: leaderWallet.ID, UserID: leaderID, Amount: 141.00, BalanceType: "POINTS", Type: "introducer_bonus", RefID: "AG-202611-DEMO02", OrderNo: "AG-202611-DEMO02", Description: "Introducer Incentive (5% Differential) · Brand Partner Package"},
			{WalletID: mayaWallet.ID, UserID: mayaID, Amount: 141.00, BalanceType: "POINTS", Type: "introducer_bonus", RefID: "AG-202611-DEMO01", OrderNo: "AG-202611-DEMO01", Description: "Introducer Incentive (5% Member Rate) · Brand Partner Package"},
			{WalletID: mayaWallet.ID, UserID: mayaID, Amount: 56.40, BalanceType: "POINTS", Type: "repurchase_bonus", RefID: "AG-202611-DEMO04", OrderNo: "AG-202611-DEMO04", Description: "Personal Rebate / Repurchase Incentive (5%) · 6-Bottle Package"},
		}
		for _, tx := range sampleTxs {
			db.Create(&tx)
		}

		// Seed Sample Withdrawal Receipt for Elena
		now := time.Now().AddDate(0, 0, -3)
		db.Create(&domain.WithdrawalRequest{
			ReceiptNo:     "WD-202611-8801",
			UserID:        leaderID,
			Amount:        500.00,
			FeeAmount:     0,
			NetAmount:     500.00,
			Currency:      "MYR",
			BankName:      "Maybank Berhad",
			BankAccountNo: "514288019283",
			PayeeName:     "ELENA TAN MEI LING",
			PayeeIDNo:     "900412-14-5522",
			Status:        "approved",
			AdminRemark:   "Wednesday payout transferred via DuitNow",
			ReviewedBy:    &systemAdminID,
			ReviewedAt:    &now,
		})
	}

	// Migrate any legacy S1/S2 -> BP and S3 -> BA ranks in existing databases
	db.Model(&domain.User{}).Where("member_rank IN ?", []string{"S1", "S2"}).Update("member_rank", domain.RankBrandPartner)
	db.Model(&domain.User{}).Where("highest_rank IN ?", []string{"S1", "S2"}).Update("highest_rank", domain.RankBrandPartner)
	db.Model(&domain.User{}).Where("member_rank = ?", "S3").Update("member_rank", domain.RankBrandAmbassador)
	db.Model(&domain.User{}).Where("highest_rank = ?", "S3").Update("highest_rank", domain.RankBrandAmbassador)

	// 2. Seed Official AG Compensation Plan AffiliateSettings
	var count int64
	db.Model(&domain.AffiliateSettings{}).Count(&count)
	if count == 0 {
		db.Create(&domain.AffiliateSettings{
			IntroducerRates:       `{"M":5,"BP":8,"BA":10}`,
			RepurchaseRates:       `{"M":5,"BP":8,"BA":10}`,
			TeamPerfGen1Rate:      5.0,
			TeamPerfGen2Rate:      10.0,
			BAIncentiveRate:       3.0,
			BAMentorshipRate:      1.0,
			BrandPartnerMinPV:     2500.0,
			BrandAmbassadorMinPV:  10000.0,
			MonthlyMinPersonalPV:  1.0,
			DailySettlementDays:   7,
			MinPayoutAmt:          100.0,
			WithdrawalBelowMinFee: 2.50,
			IsActive:              true,
		})
	} else {
		// Ensure upgraded DB rows have AG defaults populated
		db.Model(&domain.AffiliateSettings{}).
			Where("introducer_rates = '' OR introducer_rates IS NULL").
			Updates(map[string]interface{}{
				"introducer_rates":         `{"M":5,"BP":8,"BA":10}`,
				"repurchase_rates":         `{"M":5,"BP":8,"BA":10}`,
				"team_perf_gen1_rate":      5.0,
				"team_perf_gen2_rate":      10.0,
				"ba_incentive_rate":        3.0,
				"ba_mentorship_rate":       1.0,
				"brand_partner_min_pv":     2500.0,
				"brand_ambassador_min_pv":  10000.0,
				"monthly_min_personal_pv":  1.0,
				"daily_settlement_days":    7,
				"min_payout_amt":           100.0,
				"withdrawal_below_min_fee": 2.50,
			})
	}

	// 3. Seed Claimable & Welcome Vouchers
	var voucherCount int64
	db.Model(&domain.Voucher{}).Count(&voucherCount)
	if voucherCount == 0 {
		exp := time.Now().AddDate(0, 6, 0)
		vouchers := []domain.Voucher{
			{
				Code:               "ASCENDWELCOME",
				Name:               "Welcome First Order RM20 Off",
				Description:        "Enjoy RM20 instant savings on your very first Ascend Group wellness order (min. spend RM120).",
				Type:               domain.VoucherTypeCash,
				Value:              20.00,
				MinSpend:           120.00,
				MaxQty:             1000,
				PerUserLimit:       1,
				IsClaimable:        true,
				FirstPurchaseOnly:  true,
				ValidDaysFromClaim: 30,
				Active:             true,
				ExpiresAt:          &exp,
				CreatedBy:          systemAdminID,
			},
			{
				Code:               "DOPAMINE15",
				Name:               "Vibrant Energy 15% Off",
				Description:        "Celebrate vibrant daily wellness with 15% off any bundle or superfood box (capped at RM50).",
				Type:               domain.VoucherTypePercent,
				Value:              15.00,
				MinSpend:           150.00,
				MaxDiscount:        50.00,
				MaxQty:             500,
				PerUserLimit:       3,
				IsClaimable:        true,
				FirstPurchaseOnly:  false,
				ValidDaysFromClaim: 45,
				Active:             true,
				ExpiresAt:          &exp,
				CreatedBy:          systemAdminID,
			},
			{
				Code:               "ASCEND50VIP",
				Name:               "Ascend Circle RM50 Reward Voucher",
				Description:        "Exclusive RM50 off for Ascend Circle members on orders RM350 and above.",
				Type:               domain.VoucherTypeCash,
				Value:              50.00,
				MinSpend:           350.00,
				MaxQty:             300,
				PerUserLimit:       2,
				IsClaimable:        true,
				FirstPurchaseOnly:  false,
				ValidDaysFromClaim: 60,
				Active:             true,
				ExpiresAt:          &exp,
				CreatedBy:          systemAdminID,
			},
		}
		for _, v := range vouchers {
			db.Create(&v)
		}
	}

	// 4. Seed Announcements
	var annCount int64
	db.Model(&domain.Announcement{}).Count(&annCount)
	if annCount == 0 {
		anns := []domain.Announcement{
			{
				Title:    "Official Ascend Group (AG) Compensation Plan Now Live!",
				Content:  "Earn 5%–10% Introducer & Repurchase Incentives (credited +7 days), 5%–10% Compressed Team Performance, 3% Brand Ambassador Breakaway Incentive, and 1% Ambassador Mentorship!",
				IsActive: true,
			},
			{
				Title:    "Single-Order Qualification: Brand Partner (2,500 PV) & Brand Ambassador (10,000 PV)",
				Content:  "Unlock Brand Partner with our 15+1 Free Bottle Package (RM2,820 / 2,820 PV) or Brand Ambassador with our 54+6 Free Bottle Package (RM10,152 / 10,152 PV)!",
				IsActive: true,
			},
		}
		for _, a := range anns {
			db.Create(&a)
		}
	}

	// 5. Seed Official AG Compensation Plan Packages (Page 1 of COMPENSATION PLAN.pdf)
	var prodCount int64
	db.Model(&domain.Product{}).Count(&prodCount)
	if prodCount == 0 {
		products := []struct {
			Product domain.Product
			Variant domain.ProductVariant
		}{
			{
				Product: domain.Product{
					SKU:         "AG-PKG-1B",
					Name:        "Ascend Vitality Elixir — 1 Bottle (Member Trial)",
					NameZH:      "Ascend 活力精华饮 — 1瓶装（会员体验装）",
					Description: "Entry Member package (1 bottle @ RM250). Earns 250 PV & 250 Loyalty Redemption Points with 5% Member Repurchase Rebate.",
					Category:    "Member Packages",
					Brand:       "Ascend Group",
					ImageURL:    "/images/products/ascend-citrus.jpg",
					Tags:        `["Member", "250 PV", "1 Bottle", "Halal"]`,
					Status:      domain.ProductStatusPublished,
					IsFeatured:  true,
					SortOrder:   1,
					CreatedBy:   systemAdminID,
				},
				Variant: domain.ProductVariant{
					Name:          "1 Bottle (RM250/bottle · 250 PV)",
					SKU:           "AG-PKG-1B-250",
					RetailPrice:   250.00,
					DealerPrice:   250.00,
					BV:            250.00,
					PV:            250.00,
					StockOnHand:   500,
					LowStockAlert: 20,
					Weight:        0.50,
					IsActive:      true,
				},
			},
			{
				Product: domain.Product{
					SKU:         "AG-PKG-3B",
					Name:        "Ascend Berry Bloom — 3 Bottles Value Set",
					NameZH:      "Ascend 莓果焕采精华 — 3瓶超值套装",
					Description: "3-bottle Member wellness pack at RM208/bottle (Total RM624). Earns 624 PV & 624 Loyalty Redemption Points.",
					Category:    "Member Packages",
					Brand:       "Ascend Group",
					ImageURL:    "/images/products/ascend-berry.jpg",
					Tags:        `["Member", "624 PV", "RM208/Bottle", "Popular"]`,
					Status:      domain.ProductStatusPublished,
					IsFeatured:  true,
					SortOrder:   2,
					CreatedBy:   systemAdminID,
				},
				Variant: domain.ProductVariant{
					Name:          "3 Bottles (RM208/bottle · 624 PV)",
					SKU:           "AG-PKG-3B-624",
					RetailPrice:   624.00,
					DealerPrice:   624.00,
					BV:            624.00,
					PV:            624.00,
					StockOnHand:   420,
					LowStockAlert: 20,
					Weight:        1.40,
					IsActive:      true,
				},
			},
			{
				Product: domain.Product{
					SKU:         "AG-PKG-6B",
					Name:        "Ascend Emerald Superfood — 6 Bottles Family Set",
					NameZH:      "Ascend 翡翠超级营养饮 — 6瓶家庭套装",
					Description: "6-bottle Member value set at our lowest unit rate of RM188/bottle (Total RM1,128). Earns 1,128 PV & 1,128 Loyalty Redemption Points.",
					Category:    "Member Packages",
					Brand:       "Ascend Group",
					ImageURL:    "/images/products/ascend-matcha.jpg",
					Tags:        `["Member", "1,128 PV", "RM188/Bottle", "Best Member Value"]`,
					Status:      domain.ProductStatusPublished,
					IsFeatured:  true,
					SortOrder:   3,
					CreatedBy:   systemAdminID,
				},
				Variant: domain.ProductVariant{
					Name:          "6 Bottles (RM188/bottle · 1,128 PV)",
					SKU:           "AG-PKG-6B-1128",
					RetailPrice:   1128.00,
					DealerPrice:   1128.00,
					BV:            1128.00,
					PV:            1128.00,
					StockOnHand:   380,
					LowStockAlert: 20,
					Weight:        2.60,
					IsActive:      true,
				},
			},
			{
				Product: domain.Product{
					SKU:         "AG-PKG-BP15",
					Name:        "Brand Partner Package — 15 + 1 Free Bottles",
					NameZH:      "品牌合伙人套装 (Brand Partner) — 15瓶送1瓶",
					Description: "Official Brand Partner (BP) single-order qualification pack! 15 bottles @ RM188 + 1 FREE bottle = RM2,820 (2,820 PV ≥ 2,500 PV threshold). Unlocks 8% Introducer/Repurchase & 5%/10% Team Performance!",
					Category:    "Brand Partner",
					Brand:       "Ascend Group",
					ImageURL:    "/images/products/ascend-violet.jpg",
					Tags:        `["Brand Partner", "2,820 PV", "15 + 1 FREE", "Unlocks 8% + Team"]`,
					Status:      domain.ProductStatusPublished,
					IsFeatured:  true,
					SortOrder:   4,
					CreatedBy:   systemAdminID,
				},
				Variant: domain.ProductVariant{
					Name:          "15 + 1 Free Bottles (RM188/bottle · 2,820 PV)",
					SKU:           "AG-PKG-BP-2820",
					RetailPrice:   2820.00,
					DealerPrice:   2820.00,
					BV:            2820.00,
					PV:            2820.00,
					StockOnHand:   300,
					LowStockAlert: 15,
					Weight:        6.80,
					IsActive:      true,
				},
			},
			{
				Product: domain.Product{
					SKU:         "AG-PKG-BA54",
					Name:        "Brand Ambassador Package — 54 + 6 Free Bottles",
					NameZH:      "品牌大使套装 (Brand Ambassador) — 54瓶送6瓶",
					Description: "Official Brand Ambassador (BA) single-order qualification pack! 54 bottles @ RM188 + 6 FREE bottles = RM10,152 (10,152 PV ≥ 10,000 PV threshold). Unlocks maximum 10% Introducer/Repurchase, 5%/10% Team Performance, 3% BA Incentive & 1% Mentorship!",
					Category:    "Brand Ambassador",
					Brand:       "Ascend Group",
					ImageURL:    "/images/products/ascend-bundle.jpg",
					Tags:        `["Brand Ambassador", "10,152 PV", "54 + 6 FREE", "Max 10% + 3% + 1%"]`,
					Status:      domain.ProductStatusPublished,
					IsFeatured:  true,
					SortOrder:   5,
					CreatedBy:   systemAdminID,
				},
				Variant: domain.ProductVariant{
					Name:          "54 + 6 Free Bottles (RM188/bottle · 10,152 PV)",
					SKU:           "AG-PKG-BA-10152",
					RetailPrice:   10152.00,
					DealerPrice:   10152.00,
					BV:            10152.00,
					PV:            10152.00,
					StockOnHand:   150,
					LowStockAlert: 10,
					Weight:        24.00,
					IsActive:      true,
				},
			},
		}

		for _, item := range products {
			p := item.Product
			if err := db.Create(&p).Error; err != nil {
				continue
			}
			v := item.Variant
			v.ProductID = p.ID
			_ = db.Create(&v).Error
		}
	}

	// Ensure any previously seeded products using legacy image paths are upgraded to new Ascend Group photos
	legacyImageMap := map[string]string{
		"/images/products/mango-passion.jpg":       "/images/products/ascend-citrus.jpg",
		"/images/products/beaufica-cranberry.jpg":  "/images/products/ascend-berry.jpg",
		"/images/products/avocado-moringa.jpg":     "/images/products/ascend-matcha.jpg",
		"/images/products/purple-sweet-potato.jpg": "/images/products/ascend-violet.jpg",
		"/images/products/cocoa-oat.jpg":           "/images/products/ascend-bundle.jpg",
	}
	for oldURL, newURL := range legacyImageMap {
		db.Model(&domain.Product{}).Where("image_url = ?", oldURL).Update("image_url", newURL)
		db.Model(&domain.ProductVariant{}).Where("image_url = ?", oldURL).Update("image_url", newURL)
	}

	// 6. Seed rich 13-member 3-branch presentation dataset (idempotent)
	if err := SeedDemoPresentationData(db); err != nil {
		return err
	}

	return nil
}
