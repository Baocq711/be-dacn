package seed

import "github.com/google/uuid"

func p(s string) uuid.UUID { return uuid.MustParse(s) }

// ═══════════════════════════════════════════════════════════════════════
//  Roles
// ═══════════════════════════════════════════════════════════════════════

var (
	RoleSuperAdminID = p("019d90d3-68d4-7a45-a521-d3f5fc7e7e01")
	RoleAdminID      = p("019d90d3-68d4-7a46-9466-f3014dd27d19")
	RoleStaffID      = p("019d90d3-68d4-7a47-bf8e-9bec69409f60")
	RoleUserID       = p("019d90d3-68d4-7a48-bc79-e02b9ef22e12")

	// Backward-compatible alias for old seed references.
	RoleModeratorID = RoleStaffID
)

// ═══════════════════════════════════════════════════════════════════════
//  Users & Auth
// ═══════════════════════════════════════════════════════════════════════

var (
	UserSuperAdminID = p("019d90d3-68d4-7a44-9d0d-6f7b6e2a1001")
	UserAdminID      = p("019d90d3-68d4-7a49-8dbf-017fa0f09300")
	UserStaffID      = p("019d90d3-68d4-7a4a-b2e5-d3907c4b8992")
	UserNormalID     = p("019d90d3-68d4-7a4b-9289-d09b4e6b7d2f")
	AuthSuperAdminID = p("019d90d3-68d4-7a43-a71d-2f0425aa1001")
	AuthAdminID      = p("019d90d3-68d4-7a4c-99be-3b4da35c73da")
	AuthStaffID      = p("019d90d3-68d4-7a4d-b79e-23f2f4b6f98f")
	AuthNormalID     = p("019d90d3-68d4-7a4e-bf0f-2bae9d250525")

	// Backward-compatible aliases for old seed references.
	UserModeratorID = UserStaffID
	AuthModeratorID = AuthStaffID
)

// ═══════════════════════════════════════════════════════════════════════
//  Categories (product-service) — fashion only, 3 levels
// ═══════════════════════════════════════════════════════════════════════

var (
	CatThoiTrangNamID         = p("019d90d3-68d5-7315-91f9-eabe791a3ec5") // L1 — Thời trang Nam
	CatAoNamID                = p("8cb27d2c-7405-7e6d-bc2c-fb258f5c9182") // L2 — Áo nam
	CatAoThunBasicNamID       = p("019d90d3-68d5-7311-8acc-7e4c15e7ea11") // L3 — Áo thun basic nam
	CatAoThunOversizeNamID    = p("b5935168-6a7d-709e-a30a-61b90d24aa40") // L3 — Áo thun oversize nam
	CatAoPoloNamID            = p("030bb6a3-47d7-7f8a-b0b2-c730bbfa6447") // L3 — Áo polo nam
	CatAoSoMiCongSoNamID      = p("e1675194-b70a-7735-831e-78013277c041") // L3 — Áo sơ mi công sở nam
	CatAoSoMiCasualNamID      = p("ae46b7d0-ab09-7eb9-9eeb-be1b72b75952") // L3 — Áo sơ mi casual nam
	CatAoHoodieNamID          = p("774550c5-a215-7b19-b284-c8f777bd2081") // L3 — Áo hoodie nam
	CatAoSweaterNamID         = p("bf62da4a-08a9-7f60-bb73-4da8c1c302cd") // L3 — Áo sweater nam
	CatAoKhoacBomberNamID     = p("6c188a3f-69d4-7b9f-ba2b-6192fd022600") // L3 — Áo khoác bomber nam
	CatAoKhoacDenimNamID      = p("f0f1e7f6-f1b9-7338-a71a-b84a9c92781d") // L3 — Áo khoác denim nam
	CatAoBlazerNamID          = p("4b0d8a1c-1c7f-70ba-97f5-23f83af567de") // L3 — Áo blazer nam
	CatAoTanktopNamID         = p("a6be443a-7991-708e-8832-b6e348a1663e") // L3 — Áo tanktop nam
	CatQuanNamID              = p("7eb7a710-10ee-7af6-91fc-3e8bce634b8f") // L2 — Quần nam
	CatQuanJeansSlimNamID     = p("019d90d3-68d5-7312-9471-432155a88311") // L3 — Quần jeans slim nam
	CatQuanJeansStraightNamID = p("03a52224-4b77-7a1c-8abb-e2547a88c254") // L3 — Quần jeans straight nam
	CatQuanKakiNamID          = p("5bbc024a-8fb0-7733-90f2-0fbe544edf61") // L3 — Quần kaki nam
	CatQuanTayNamID           = p("fe1ef697-4a4e-79cd-b17c-2ed2927179a3") // L3 — Quần tây nam
	CatQuanShortNamID         = p("fd301ed5-2feb-7b73-80c2-febb5a052b53") // L3 — Quần short nam
	CatQuanJoggerNamID        = p("b9cd4c31-f299-7550-aefe-2358c9965531") // L3 — Quần jogger nam
	CatQuanCargoNamID         = p("d8a7e2a5-da2b-7c70-8cbc-a2c6ac5ae431") // L3 — Quần cargo nam
	CatQuanLinenNamID         = p("c4995c07-14bf-7e23-80ad-5034707a093d") // L3 — Quần linen nam
	CatThoiTrangNuID          = p("019d90d3-68d5-7316-a38c-01d5107b5590") // L1 — Thời trang Nữ
	CatAoNuID                 = p("f7ce3cf5-dc39-7d85-86b0-5bfec99d4cef") // L2 — Áo nữ
	CatAoThunBasicNuID        = p("5a037d0f-52dd-7166-8f3c-ea6e600304d6") // L3 — Áo thun basic nữ
	CatAoCroptopNuID          = p("d320298a-d6fa-71bc-9f89-da4bbcfb864e") // L3 — Áo croptop nữ
	CatAoKieuCongSoNuID       = p("019d90d3-68d5-7313-9785-e74f5a4dde54") // L3 — Áo kiểu công sở nữ
	CatAoSoMiNuID             = p("ad7c30f8-be6d-7ace-889e-dd2e91f92fcd") // L3 — Áo sơ mi nữ
	CatAoBlouseNuID           = p("f48b76d2-bd1a-7979-b500-ef32ff4d3a94") // L3 — Áo blouse nữ
	CatAoCardiganNuID         = p("73a70ea5-ec05-7ef6-b89e-999b8fa2222c") // L3 — Áo cardigan nữ
	CatAoHoodieNuID           = p("dc078ed7-6b8a-7e65-9858-a31fa96485b6") // L3 — Áo hoodie nữ
	CatAoKhoacBomberNuID      = p("99b39afb-1de6-7774-9b69-dbc41e049d82") // L3 — Áo khoác bomber nữ
	CatAoBlazerNuID           = p("1bfd6e0b-193c-724f-9b29-fb5b4e7c7c4b") // L3 — Áo blazer nữ
	CatAoHaiDayNuID           = p("a1d41a47-9f21-7d5f-bf35-775e220bceb2") // L3 — Áo hai dây nữ
	CatQuanNuID               = p("3e3c0d83-03ab-7a74-93da-5cbc030e0a18") // L2 — Quần nữ
	CatQuanJeansSkinnyNuID    = p("20eea9a2-7f97-7354-822e-bbcd97d21b3d") // L3 — Quần jeans skinny nữ
	CatQuanJeansWideLegNuID   = p("ed19026c-e193-70be-b313-21c6e256c9a8") // L3 — Quần jeans wide leg nữ
	CatQuanTayCongSoNuID      = p("019d90d3-68d5-7314-9967-4f948375bd39") // L3 — Quần tây công sở nữ
	CatQuanCulottesNuID       = p("6a5bc5fa-e024-7322-a3c0-0cfa205422da") // L3 — Quần culottes nữ
	CatQuanShortNuID          = p("e7237791-c30a-7466-89d3-415ced475a26") // L3 — Quần short nữ
	CatQuanJoggerNuID         = p("525831a8-f8c3-728b-94bb-ea9f460ce1cc") // L3 — Quần jogger nữ
	CatQuanCargoNuID          = p("bd276331-1ef6-7e88-8810-85694000f959") // L3 — Quần cargo nữ
	CatQuanLeggingNuID        = p("8cb8dd87-527c-71d6-9374-330953d01fda") // L3 — Quần legging nữ
	CatThoiTrangUnisexID      = p("019d90d3-68d5-7318-84f1-e85cb20b8399") // L1 — Thời trang Unisex
	CatAoUnisexID             = p("7fd3dc69-f66e-78ac-a136-29d382096712") // L2 — Áo unisex
	CatAoThunBasicUnisexID    = p("cdde1a4b-5a30-7021-9267-db52f649fa89") // L3 — Áo thun basic unisex
	CatAoThunOversizeUnisexID = p("367df613-f930-72ec-861f-897954f28f44") // L3 — Áo thun oversize unisex
	CatAoHoodieUnisexID       = p("e4a10e0b-41a4-7d83-800c-9fbefca15c9d") // L3 — Áo hoodie unisex
	CatAoSweaterUnisexID      = p("5bbcc759-02a5-7b6d-8917-8a068aaf287e") // L3 — Áo sweater unisex
	CatAoKhoacUnisexID        = p("2b9168c2-9388-7270-8236-29e6ff2df9d7") // L3 — Áo khoác unisex
	CatQuanUnisexID           = p("5c3654c2-5dc5-7882-9777-11ebe6f17222") // L2 — Quần unisex
	CatQuanJoggerUnisexID     = p("4a4e99e3-ba1d-7f97-87b0-edb8d6f63491") // L3 — Quần jogger unisex
	CatQuanCargoUnisexID      = p("06d984d0-6f6e-722b-af66-69f0e382b7ae") // L3 — Quần cargo unisex
	CatQuanShortUnisexID      = p("85fe7d98-22e1-70df-abad-a4a14c991b7c") // L3 — Quần short unisex
	CatQuanJeansUnisexID      = p("630d02b6-49b2-70b9-b8d5-1c1aa52b3df8") // L3 — Quần jeans unisex
	CatQuanNiUnisexID         = p("52aa9b38-5976-77c1-bc87-2a0d7625a62c") // L3 — Quần nỉ unisex

	// Backward-compatible aliases for old seed references.
	CatFashionMenID    = CatThoiTrangNamID
	CatMenShirtsID     = CatAoNamID
	CatMenPantsID      = CatQuanNamID
	CatFashionWomenID  = CatThoiTrangNuID
	CatWomenShirtsID   = CatAoNuID
	CatWomenPantsID    = CatQuanNuID
	CatFashionUnisexID = CatThoiTrangUnisexID
	CatUnisexShirtsID  = CatAoUnisexID
	CatUnisexPantsID   = CatQuanUnisexID
	CatMenTShirtID     = CatAoThunBasicNamID
	CatMenJeansID      = CatQuanJeansSlimNamID
	CatWomenBlousesID  = CatAoKieuCongSoNuID
	CatElectronicsID   = CatThoiTrangUnisexID
	CatPhonesID        = CatAoThunBasicNamID
	CatLaptopsID       = CatQuanJeansSlimNamID
	CatTabletsID       = CatAoKieuCongSoNuID
	CatClothingID      = CatThoiTrangUnisexID
	CatMenID           = CatThoiTrangNamID
	CatWomenID         = CatThoiTrangNuID
	CatShoesID         = CatQuanUnisexID
	CatAccessoriesID   = CatAoUnisexID
	CatHomeID          = CatQuanNuID
)

var CategoryIDs = [...]uuid.UUID{
	CatThoiTrangNamID,         // L1 — Thời trang Nam
	CatAoNamID,                // L2 — Áo nam
	CatAoThunBasicNamID,       // L3 — Áo thun basic nam
	CatAoThunOversizeNamID,    // L3 — Áo thun oversize nam
	CatAoPoloNamID,            // L3 — Áo polo nam
	CatAoSoMiCongSoNamID,      // L3 — Áo sơ mi công sở nam
	CatAoSoMiCasualNamID,      // L3 — Áo sơ mi casual nam
	CatAoHoodieNamID,          // L3 — Áo hoodie nam
	CatAoSweaterNamID,         // L3 — Áo sweater nam
	CatAoKhoacBomberNamID,     // L3 — Áo khoác bomber nam
	CatAoKhoacDenimNamID,      // L3 — Áo khoác denim nam
	CatAoBlazerNamID,          // L3 — Áo blazer nam
	CatAoTanktopNamID,         // L3 — Áo tanktop nam
	CatQuanNamID,              // L2 — Quần nam
	CatQuanJeansSlimNamID,     // L3 — Quần jeans slim nam
	CatQuanJeansStraightNamID, // L3 — Quần jeans straight nam
	CatQuanKakiNamID,          // L3 — Quần kaki nam
	CatQuanTayNamID,           // L3 — Quần tây nam
	CatQuanShortNamID,         // L3 — Quần short nam
	CatQuanJoggerNamID,        // L3 — Quần jogger nam
	CatQuanCargoNamID,         // L3 — Quần cargo nam
	CatQuanLinenNamID,         // L3 — Quần linen nam
	CatThoiTrangNuID,          // L1 — Thời trang Nữ
	CatAoNuID,                 // L2 — Áo nữ
	CatAoThunBasicNuID,        // L3 — Áo thun basic nữ
	CatAoCroptopNuID,          // L3 — Áo croptop nữ
	CatAoKieuCongSoNuID,       // L3 — Áo kiểu công sở nữ
	CatAoSoMiNuID,             // L3 — Áo sơ mi nữ
	CatAoBlouseNuID,           // L3 — Áo blouse nữ
	CatAoCardiganNuID,         // L3 — Áo cardigan nữ
	CatAoHoodieNuID,           // L3 — Áo hoodie nữ
	CatAoKhoacBomberNuID,      // L3 — Áo khoác bomber nữ
	CatAoBlazerNuID,           // L3 — Áo blazer nữ
	CatAoHaiDayNuID,           // L3 — Áo hai dây nữ
	CatQuanNuID,               // L2 — Quần nữ
	CatQuanJeansSkinnyNuID,    // L3 — Quần jeans skinny nữ
	CatQuanJeansWideLegNuID,   // L3 — Quần jeans wide leg nữ
	CatQuanTayCongSoNuID,      // L3 — Quần tây công sở nữ
	CatQuanCulottesNuID,       // L3 — Quần culottes nữ
	CatQuanShortNuID,          // L3 — Quần short nữ
	CatQuanJoggerNuID,         // L3 — Quần jogger nữ
	CatQuanCargoNuID,          // L3 — Quần cargo nữ
	CatQuanLeggingNuID,        // L3 — Quần legging nữ
	CatThoiTrangUnisexID,      // L1 — Thời trang Unisex
	CatAoUnisexID,             // L2 — Áo unisex
	CatAoThunBasicUnisexID,    // L3 — Áo thun basic unisex
	CatAoThunOversizeUnisexID, // L3 — Áo thun oversize unisex
	CatAoHoodieUnisexID,       // L3 — Áo hoodie unisex
	CatAoSweaterUnisexID,      // L3 — Áo sweater unisex
	CatAoKhoacUnisexID,        // L3 — Áo khoác unisex
	CatQuanUnisexID,           // L2 — Quần unisex
	CatQuanJoggerUnisexID,     // L3 — Quần jogger unisex
	CatQuanCargoUnisexID,      // L3 — Quần cargo unisex
	CatQuanShortUnisexID,      // L3 — Quần short unisex
	CatQuanJeansUnisexID,      // L3 — Quần jeans unisex
	CatQuanNiUnisexID,         // L3 — Quần nỉ unisex
}

// ═══════════════════════════════════════════════════════════════════════
//  Tags (product-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	TagBstHeID       = p("c90d417b-2946-7331-92ab-a1f6f0df8612") // Bộ sưu tập Hè
	TagBstDongID     = p("c4f12881-4e4c-738c-a11a-a1b9887d6c17") // Bộ sưu tập Đông
	TagNewArrivalID  = p("019d90d3-68d5-731a-a6ef-ea23212de455") // Hàng Mới Về
	TagBestSellerID  = p("019d90d3-68d5-731b-8081-e291fdc2a5e0") // Best Seller
	TagOversizeID    = p("65ac9a5e-abdf-7068-9d16-ca29782e42d5") // Oversize
	TagSlimFitID     = p("ba450d10-2de7-7abe-9085-84b179250b79") // Slim Fit
	TagRegularFitID  = p("5fa7566e-ba31-7584-b0eb-58496e9ef2ae") // Regular Fit
	TagUnisexID      = p("019d90d3-68d5-731c-9f13-444568b6730c") // Unisex
	TagLocalBrandID  = p("9e39ecb8-a6a5-7885-93b2-7a002e7f856b") // Local Brand
	TagEcoFriendlyID = p("019d90d3-68d5-7b2f-9d17-d3b933f05d5a") // Eco Friendly
	TagCongSoID      = p("ffea2be7-6c65-705c-a37e-b22a51e17432") // Công Sở
	TagDaoPhoID      = p("0125e14a-0038-73e8-b4c7-d14842c9ce21") // Dạo Phố
	TagBasicID       = p("fe37a228-3cce-7881-b999-5f5b2676ee73") // Basic
	TagPremiumID     = p("019d90d3-68d5-7b30-a0a2-54730aab0603") // Premium
	TagClearanceID   = p("019d90d3-68d5-7b33-b6ba-a9182f674975") // Clearance

	// Backward-compatible aliases for old seed references.
	TagSaleID         = TagUnisexID
	TagTrendingID     = TagDaoPhoID
	TagGiftIdeaID     = TagBasicID
	TagSeasonalID     = TagBstHeID
	TagFreeShippingID = TagLocalBrandID
	TagTopRatedID     = TagBestSellerID
)

var TagIDs = [...]uuid.UUID{
	TagBstHeID,       // Bộ sưu tập Hè
	TagBstDongID,     // Bộ sưu tập Đông
	TagNewArrivalID,  // Hàng Mới Về
	TagBestSellerID,  // Best Seller
	TagOversizeID,    // Oversize
	TagSlimFitID,     // Slim Fit
	TagRegularFitID,  // Regular Fit
	TagUnisexID,      // Unisex
	TagLocalBrandID,  // Local Brand
	TagEcoFriendlyID, // Eco Friendly
	TagCongSoID,      // Công Sở
	TagDaoPhoID,      // Dạo Phố
	TagBasicID,       // Basic
	TagPremiumID,     // Premium
	TagClearanceID,   // Clearance
}

// ═══════════════════════════════════════════════════════════════════════
//  Products (product-service) — 120 products, only shirts and pants
// ═══════════════════════════════════════════════════════════════════════

var ProductIDs = [120]uuid.UUID{
	p("019d90d3-68d6-7418-a584-1bad108b1ac9"), // 000 — Áo thun basic nam Basic MS001
	p("019d90d3-68d6-7c2f-bc93-a0fd9101cdd3"), // 001 — Áo thun oversize nam Premium MS002
	p("019d90d3-68d6-7c30-be9b-5dfcee8048b1"), // 002 — Áo polo nam Regular Fit MS003
	p("019d90d3-68d6-7c31-940c-c446c454d957"), // 003 — Áo sơ mi công sở nam Slim Fit MS004
	p("019d90d3-68d6-7c32-a8d1-350333f9d420"), // 004 — Áo sơ mi casual nam Oversize MS005
	p("019d90d3-68d6-7c33-a924-12b659cacfad"), // 005 — Áo hoodie nam Minimal MS006
	p("019d90d3-68d6-7c34-8790-5cb828bac739"), // 006 — Áo sweater nam Streetwear MS007
	p("019d90d3-68d6-7c36-916d-b7ac451adb4b"), // 007 — Áo khoác bomber nam Signature MS008
	p("019d90d3-68d6-7c38-9428-4b6204eca27c"), // 008 — Áo khoác denim nam Daily Wear MS009
	p("019d90d3-68d6-7c37-9f45-63a51408704a"), // 009 — Áo blazer nam Essential MS010
	p("019d90d3-68d7-7d3e-a1db-dbd98bb4fad4"), // 010 — Áo tanktop nam Basic MS011
	p("019d90d3-68d7-7d3f-aec5-d8b0c83be3ef"), // 011 — Quần jeans slim nam Premium MS012
	p("2b2e6a35-6398-70e8-9d48-fc66ccf9c2db"), // 012 — Quần jeans straight nam Regular Fit MS013
	p("60748013-94df-7cf6-81cc-ae3daf8bfe8c"), // 013 — Quần kaki nam Slim Fit MS014
	p("28014eac-3758-7430-9ac7-6d7804303f9d"), // 014 — Quần tây nam Oversize MS015
	p("5b6a5883-72e3-7a4a-b538-25b68a454aa1"), // 015 — Quần short nam Minimal MS016
	p("3e33ccbc-f940-7c3d-9884-30e6cf50922c"), // 016 — Quần jogger nam Streetwear MS017
	p("35e1b2a6-c16e-70a4-8ba2-48d105c6306c"), // 017 — Quần cargo nam Signature MS018
	p("41d3c09c-7d6c-7349-acda-d1d52472d8cd"), // 018 — Quần linen nam Daily Wear MS019
	p("b56e445c-0373-787d-9091-49378ec4cfaf"), // 019 — Áo thun basic nữ Essential MS020
	p("524cfa73-0570-7b28-90bb-e4630fe15318"), // 020 — Áo croptop nữ Basic MS021
	p("0add399e-c813-7ecc-8699-cab1869ffbd8"), // 021 — Áo kiểu công sở nữ Premium MS022
	p("7b43e7fe-8225-72ee-84c1-d96862af811a"), // 022 — Áo sơ mi nữ Regular Fit MS023
	p("d52ca306-516a-7ad7-9696-3fea52176fcd"), // 023 — Áo blouse nữ Slim Fit MS024
	p("f4653145-c920-7144-b47e-4a3df5bed044"), // 024 — Áo cardigan nữ Oversize MS025
	p("8b395aaf-855f-78e6-b057-d3abdae21e89"), // 025 — Áo hoodie nữ Minimal MS026
	p("8bcfcc9e-cb21-7328-9bbb-24fec55f24a9"), // 026 — Áo khoác bomber nữ Streetwear MS027
	p("cf8cc342-bf4e-7724-8e31-9aaae1aaf99d"), // 027 — Áo blazer nữ Signature MS028
	p("d18ae8d6-fe61-76c1-a9b1-a99d61106d7c"), // 028 — Áo hai dây nữ Daily Wear MS029
	p("3e3ad1ee-d38a-775f-bbce-66ea5c4e9c59"), // 029 — Quần jeans skinny nữ Essential MS030
	p("5c478380-7f20-7b3d-ad00-2601aa6c0c8b"), // 030 — Quần jeans wide leg nữ Basic MS031
	p("90e66b61-66fb-7e07-9b2a-3ded17374b57"), // 031 — Quần tây công sở nữ Premium MS032
	p("87af99ae-cbfc-7dec-9848-9c2590f24f30"), // 032 — Quần culottes nữ Regular Fit MS033
	p("8538ee5f-0d07-79d6-98a2-7e8e2b540123"), // 033 — Quần short nữ Slim Fit MS034
	p("83ad0b18-850d-7d6f-a929-d456104068ed"), // 034 — Quần jogger nữ Oversize MS035
	p("8e51bcff-ead7-7b77-8843-525f748b798f"), // 035 — Quần cargo nữ Minimal MS036
	p("4fd6692b-56cb-764e-a3be-6d9d06d921ca"), // 036 — Quần legging nữ Streetwear MS037
	p("4559c41c-1529-7243-b922-5b68bf45cf7c"), // 037 — Áo thun basic unisex Signature MS038
	p("2c366b41-945f-7272-96a7-b0d558143110"), // 038 — Áo thun oversize unisex Daily Wear MS039
	p("f63ce1c5-c40c-735b-b7b3-efe89e7771fe"), // 039 — Áo hoodie unisex Essential MS040
	p("5274120c-d995-729a-99d5-23a194557f9a"), // 040 — Áo sweater unisex Basic MS041
	p("2e1af77f-91c6-7e5b-8e3d-a2d950de2686"), // 041 — Áo khoác unisex Premium MS042
	p("0ba3e91b-993a-7ace-8abd-087720a8b6ad"), // 042 — Quần jogger unisex Regular Fit MS043
	p("223ad924-3a4a-7cd2-a94e-3d2059276e19"), // 043 — Quần cargo unisex Slim Fit MS044
	p("8bcd45cc-fd6e-7827-b0cb-5421900c9565"), // 044 — Quần short unisex Oversize MS045
	p("43c9ec91-1c40-7760-873d-a5fd2abced7e"), // 045 — Quần jeans unisex Minimal MS046
	p("e377ac73-0878-7fcf-981f-ff445597a65d"), // 046 — Quần nỉ unisex Streetwear MS047
	p("336190cf-9926-7166-8375-0e000ab9998c"), // 047 — Áo thun basic nam Signature MS048
	p("9e91ac12-4798-7907-92df-3d7bc26880d7"), // 048 — Áo thun oversize nam Daily Wear MS049
	p("d9934f8b-ac44-7285-bb5d-6ec4141941e4"), // 049 — Áo polo nam Essential MS050
	p("69d42752-3612-7456-9800-556efdeb7346"), // 050 — Áo sơ mi công sở nam Basic MS051
	p("a8b8d2f9-dcfc-7dd4-94da-35d70a7e6e7b"), // 051 — Áo sơ mi casual nam Premium MS052
	p("1739971a-59f0-7a02-90d7-07ce8c5340a8"), // 052 — Áo hoodie nam Regular Fit MS053
	p("d0a687d4-0dd2-7e19-81cd-92c3a98db273"), // 053 — Áo sweater nam Slim Fit MS054
	p("776b19a7-2e2e-75d9-a411-3b7d5a4aff64"), // 054 — Áo khoác bomber nam Oversize MS055
	p("4deb6720-5b46-76c1-ad44-c215fa02815a"), // 055 — Áo khoác denim nam Minimal MS056
	p("e9106e23-0d7b-7b51-9965-60651fcfb9ed"), // 056 — Áo blazer nam Streetwear MS057
	p("eac1566c-80e9-7c23-b466-7d53a525cd3b"), // 057 — Áo tanktop nam Signature MS058
	p("273b7b34-d749-7a6f-967c-bad783bb9e57"), // 058 — Quần jeans slim nam Daily Wear MS059
	p("8a2e1732-e1d6-7c77-91b1-0254e2555280"), // 059 — Quần jeans straight nam Essential MS060
	p("52717f08-96d9-74f6-9964-b7502e8474ea"), // 060 — Quần kaki nam Basic MS061
	p("f8715e69-eaf2-7754-ac8d-73fe2eb3bb96"), // 061 — Quần tây nam Premium MS062
	p("255dfaba-e941-7508-8d5b-b619487a1cf0"), // 062 — Quần short nam Regular Fit MS063
	p("5168f79d-5036-77fd-961d-ca3842fcf5c4"), // 063 — Quần jogger nam Slim Fit MS064
	p("9e09f69a-eed6-736c-ad20-9608b8a7e101"), // 064 — Quần cargo nam Oversize MS065
	p("dae0afa2-7f8e-71f2-be85-a43fc317ab5f"), // 065 — Quần linen nam Minimal MS066
	p("6d5be64e-2341-7ef0-bb44-448d3fa06a9a"), // 066 — Áo thun basic nữ Streetwear MS067
	p("81b02290-3b41-748d-b4d0-3e3f8192d26b"), // 067 — Áo croptop nữ Signature MS068
	p("a5ee97e9-1586-721c-8aea-dc10693b180f"), // 068 — Áo kiểu công sở nữ Daily Wear MS069
	p("ee9ca731-72dd-72da-8c02-43762d6bc112"), // 069 — Áo sơ mi nữ Essential MS070
	p("e7f91ff7-0bfc-7f08-a4dd-41b33e568628"), // 070 — Áo blouse nữ Basic MS071
	p("8ceb54aa-72cc-7e06-827a-a8f32be3d354"), // 071 — Áo cardigan nữ Premium MS072
	p("a47de376-bb2e-7326-979d-1c83e19fdcea"), // 072 — Áo hoodie nữ Regular Fit MS073
	p("65e5f4f1-5981-7cc0-b19f-057958db06cc"), // 073 — Áo khoác bomber nữ Slim Fit MS074
	p("8dc932d3-7af4-7575-b364-63067869a8bc"), // 074 — Áo blazer nữ Oversize MS075
	p("1bcd4f29-7ec2-77af-b13e-9427da49e165"), // 075 — Áo hai dây nữ Minimal MS076
	p("53b9fa3b-8c55-7b99-b3d6-f0a6288cf75d"), // 076 — Quần jeans skinny nữ Streetwear MS077
	p("811c7837-4321-7e24-a45c-e6bbb3628173"), // 077 — Quần jeans wide leg nữ Signature MS078
	p("38bb26fb-59fa-77a2-b8f8-4e15dcd3c422"), // 078 — Quần tây công sở nữ Daily Wear MS079
	p("0d4a557a-1c7d-724e-abf1-034dd25f612e"), // 079 — Quần culottes nữ Essential MS080
	p("1a90413a-def9-7f20-97ce-eb8a540c21a8"), // 080 — Quần short nữ Basic MS081
	p("c57bc9cb-e661-7f4f-8e11-93cc6f5ec99d"), // 081 — Quần jogger nữ Premium MS082
	p("527a017a-2f1d-7c01-909f-6820700c6409"), // 082 — Quần cargo nữ Regular Fit MS083
	p("fc10dd4b-2ac1-7a1e-93fd-053dc9958eef"), // 083 — Quần legging nữ Slim Fit MS084
	p("d33f503e-a369-7bf1-8fad-8a3de8b88341"), // 084 — Áo thun basic unisex Oversize MS085
	p("6fcfdc56-b2f2-7e80-b2fd-ba9cd473163d"), // 085 — Áo thun oversize unisex Minimal MS086
	p("93f08d2d-0439-7f65-a1d0-06dd913f944b"), // 086 — Áo hoodie unisex Streetwear MS087
	p("8c178dc1-39d7-76c7-b429-e85e8c5c5423"), // 087 — Áo sweater unisex Signature MS088
	p("23c50a6b-8b5e-7c89-8b11-36b38da857df"), // 088 — Áo khoác unisex Daily Wear MS089
	p("e0305711-bbc7-74e8-9fd2-25bb133b8921"), // 089 — Quần jogger unisex Essential MS090
	p("201a7d8e-0539-7c82-bf4a-971840510ff4"), // 090 — Quần cargo unisex Basic MS091
	p("63cd618f-a039-793c-9722-3b5436aa5202"), // 091 — Quần short unisex Premium MS092
	p("714998d4-e85b-7b59-8907-40d9bed70962"), // 092 — Quần jeans unisex Regular Fit MS093
	p("362439cd-664f-76db-8aea-f7e839867460"), // 093 — Quần nỉ unisex Slim Fit MS094
	p("f40a8da5-73c0-708b-9aaf-43d14cd2fb07"), // 094 — Áo thun basic nam Oversize MS095
	p("d9f4a159-1337-7f30-902a-6e1739ef0282"), // 095 — Áo thun oversize nam Minimal MS096
	p("fe90ad0a-f7f8-7d9c-9be0-5535a15c2b7a"), // 096 — Áo polo nam Streetwear MS097
	p("74fa6ddb-6071-70bc-a8b6-65b3a5b027ec"), // 097 — Áo sơ mi công sở nam Signature MS098
	p("d1118938-a5c6-7c7b-9286-bba1d53b142a"), // 098 — Áo sơ mi casual nam Daily Wear MS099
	p("4e885959-00a3-7efb-a957-346acd5863bb"), // 099 — Áo hoodie nam Essential MS100
	p("f88e6ebd-240a-7b09-b9fd-e3de641417ba"), // 100 — Áo sweater nam Basic MS101
	p("92b44054-ea4c-7c26-81a1-c7a646da9bbd"), // 101 — Áo khoác bomber nam Premium MS102
	p("c0946ea0-9f65-7d35-bcfb-2f7a92b92d0d"), // 102 — Áo khoác denim nam Regular Fit MS103
	p("e799a196-48f3-75b3-a5fe-28c1078b27a3"), // 103 — Áo blazer nam Slim Fit MS104
	p("4e456ca6-4c33-78e5-b27d-15bf6723f169"), // 104 — Áo tanktop nam Oversize MS105
	p("52f782d0-a14e-7054-bfd0-9042cedb85d5"), // 105 — Quần jeans slim nam Minimal MS106
	p("baf3034f-7376-7130-add4-9449a8492e46"), // 106 — Quần jeans straight nam Streetwear MS107
	p("c249fa22-43de-7ce8-b1e2-c6c3d5b317fc"), // 107 — Quần kaki nam Signature MS108
	p("fcfcceb8-370a-7664-ba41-7dd595f08cdd"), // 108 — Quần tây nam Daily Wear MS109
	p("1aad57b8-f984-7d75-b2ee-1a7ca886aceb"), // 109 — Quần short nam Essential MS110
	p("981f09ff-1019-7f43-9f7e-8d84e47488df"), // 110 — Quần jogger nam Basic MS111
	p("c57c8600-bd44-772f-b8bf-c28b433ff95a"), // 111 — Quần cargo nam Premium MS112
	p("f5434c6f-664a-79de-8b2f-57ea00a577c7"), // 112 — Quần linen nam Regular Fit MS113
	p("de82ba02-9479-7b7c-a93c-6067af3944f5"), // 113 — Áo thun basic nữ Slim Fit MS114
	p("d5a6d857-995e-72f1-a646-559913a9e6a1"), // 114 — Áo croptop nữ Oversize MS115
	p("f692b2a9-771e-7928-a99c-d0423bdea6d4"), // 115 — Áo kiểu công sở nữ Minimal MS116
	p("ab3e3d10-2343-717f-9aec-3705ddb22edf"), // 116 — Áo sơ mi nữ Streetwear MS117
	p("b0e533aa-75f3-733d-9b79-ec94c76e0522"), // 117 — Áo blouse nữ Signature MS118
	p("63ef7563-e314-7dbc-94e1-266108481485"), // 118 — Áo cardigan nữ Daily Wear MS119
	p("3f96ef1a-d751-7c7e-ab05-d504adc7ff6a"), // 119 — Áo hoodie nữ Essential MS120
}

// ═══════════════════════════════════════════════════════════════════════
//  Variants (product-service) — 1200 variants
// ═══════════════════════════════════════════════════════════════════════

var VariantIDs = [1200]uuid.UUID{
	// Variant IDs 0000-0009
	p("019d90d3-68da-779c-862c-46948b3f46d8"), // 0000
	p("019d90d3-68da-779d-b8b7-7ad32b018a4b"), // 0001
	p("019d90d3-68da-779e-9ce4-f4b191c333d3"), // 0002
	p("019d90d3-68da-779f-aa89-d2a397568363"), // 0003
	p("019d90d3-68da-77a0-aaf8-ee8aea90b2ff"), // 0004
	p("019d90d3-68da-77a1-90b0-9ffb625f2c63"), // 0005
	p("019d90d3-68da-77a2-ba89-8abb4d41bbdd"), // 0006
	p("019d90d3-68da-77a3-9dad-1dcd441ffb22"), // 0007
	p("019d90d3-68da-77a4-a3e5-c97d6937b9f9"), // 0008
	p("019d90d3-68da-77a5-a5e2-a7a459deeb44"), // 0009
	// Variant IDs 0010-0019
	p("019d90d3-68db-70a3-bae6-a12aa1684273"), // 0010
	p("019d90d3-68db-70a4-b75d-cdcac97d15bf"), // 0011
	p("019d90d3-68db-70a5-a053-31fa0412ed74"), // 0012
	p("019d90d3-68db-70a6-ae04-d909a1b14559"), // 0013
	p("019d90d3-68db-70a7-aeb3-fb23aac2f24a"), // 0014
	p("019d90d3-68db-70a8-b744-a20df16ac4bd"), // 0015
	p("019d90d3-68db-70a9-897c-4897f2b968cb"), // 0016
	p("019d90d3-68db-70aa-9bcd-d418baaf8e1b"), // 0017
	p("019d90d3-68db-78a3-aaa5-c486620ff0c5"), // 0018
	p("019d90d3-68db-78a4-a025-1a556ff71b28"), // 0019
	// Variant IDs 0020-0029
	p("019d90d3-68db-78a5-933d-14fc6bcba7a6"), // 0020
	p("019d90d3-68db-78a9-9efc-e2975a72679d"), // 0021
	p("019d90d3-68db-78aa-8f16-26f04c7864a9"), // 0022
	p("019d90d3-68db-78ab-a364-607c789d5e51"), // 0023
	p("019d90d3-68dc-723b-b9d1-172fb963ec03"), // 0024
	p("019d90d3-68dc-723c-b012-743850fe763c"), // 0025
	p("019d90d3-68dc-723d-abab-7b6710786a3e"), // 0026
	p("019d90d3-68dc-723e-8d8c-2d726758191c"), // 0027
	p("019d90d3-68dc-723f-9bbe-e8842913278a"), // 0028
	p("019d90d3-68dc-7240-96fe-b3f2863e09f9"), // 0029
	// Variant IDs 0030-0039
	p("019d90d3-68dc-7241-9aef-ed83d3defbd0"), // 0030
	p("019d90d3-68dc-7242-8a60-e298ac9b56df"), // 0031
	p("019d90d3-68dc-7243-a3e7-70f46871741c"), // 0032
	p("019d90d3-68dc-7244-992b-76cb6088ab46"), // 0033
	p("019d90d3-68dc-7245-8bd2-3e9587482c59"), // 0034
	p("019d90d3-68dc-7a86-bcfd-90fbea893a47"), // 0035
	p("019d90d3-68df-758b-a0f3-ff3f0ad13e2b"), // 0036
	p("019d90d3-68df-758c-9ba2-690c1e6aa2c4"), // 0037
	p("019d90d3-68df-758d-beb6-8dd65746527b"), // 0038
	p("019d90d3-68df-758e-8b82-54241618861d"), // 0039
	// Variant IDs 0040-0049
	p("019d90d3-68df-758f-9701-b7e6e968c0b0"), // 0040
	p("019d90d3-68df-7590-bf0a-31cce57c3480"), // 0041
	p("2f2a8155-773d-74c8-9c7a-5cf8a1c1bd61"), // 0042
	p("e129002b-7445-7f31-aa6f-7f9bfad12347"), // 0043
	p("8869aa1d-48da-7522-99f4-6823ccdffca0"), // 0044
	p("1226d9c7-7cd4-7fd0-8fe1-1fd5e6b78a36"), // 0045
	p("4e65381b-be4c-7a93-978c-d50f60dc8c7b"), // 0046
	p("97ec4a2a-c194-78e1-b88e-fadeacb699fa"), // 0047
	p("fb4383b1-39c2-7a61-987d-3787047c383b"), // 0048
	p("2b5c1eb9-1a4a-7329-bee7-0c96793e4b29"), // 0049
	// Variant IDs 0050-0059
	p("55f30fff-cce9-76f1-895e-8bf1988cfaa3"), // 0050
	p("119c9020-648a-78b9-81a8-585fadc2649c"), // 0051
	p("c39c4c5d-ea57-7ed9-ad8b-fc9424c8e8f5"), // 0052
	p("b1961f5e-acfa-7698-a738-7f25f289ba3e"), // 0053
	p("0a2735f1-26f6-7fdd-84ee-a0057d9ea20f"), // 0054
	p("93916bfc-f91d-7d4b-a802-b873a59fe251"), // 0055
	p("2ffd45d1-cdd2-7b23-a39d-ae112c7ea88c"), // 0056
	p("53955b76-9218-704b-b678-f63368e4f7be"), // 0057
	p("94f2ac60-7749-70d6-97b7-e6c111633ab0"), // 0058
	p("74e77566-c058-715e-bca3-8ab0825dc2bb"), // 0059
	// Variant IDs 0060-0069
	p("db5d3a4d-584c-797a-9a2d-1c127637c82b"), // 0060
	p("1d7972d2-6225-70d3-99b5-e0aa20f88b9f"), // 0061
	p("bac4276a-2ed6-706c-a4d9-226fd9a2742f"), // 0062
	p("914514d8-9b8e-775a-9e2d-55a3457dd8b1"), // 0063
	p("83a38ceb-3515-7c5b-91b3-571da0dc58bc"), // 0064
	p("f4ce08a4-5324-78d5-b25c-6b32fefaedbf"), // 0065
	p("ada3e164-69a1-7ec6-9ed3-9e970fa3a252"), // 0066
	p("7698c8f0-3aac-7bd4-9cab-b24be46cddac"), // 0067
	p("b8a2b09e-fa2e-72ab-bcc9-af6c20f26c4b"), // 0068
	p("701b12be-177f-7ea6-a60a-6a2ef4d0f909"), // 0069
	// Variant IDs 0070-0079
	p("59193765-fe46-7dc7-88b2-4aee69c1c127"), // 0070
	p("1ec5cca4-1aec-7310-bf4e-c75ba2a984f0"), // 0071
	p("c62b5f28-72a0-771b-be8d-73bd2750003e"), // 0072
	p("785c7880-ddca-7820-b19b-adb9d40e9312"), // 0073
	p("799f06b0-67dc-7a60-a16d-208cdfb9e412"), // 0074
	p("69d115b4-4833-78af-aff5-b3b01ef995c3"), // 0075
	p("9e2db9fd-2c7f-7947-91e8-db87ea5f79b6"), // 0076
	p("fe8bf62b-126b-759c-b235-77749eac48d2"), // 0077
	p("c5a854aa-d304-7d15-8946-30045e556d0c"), // 0078
	p("ef3f66ed-b218-76c2-b915-d67f98bedb69"), // 0079
	// Variant IDs 0080-0089
	p("ec7475ef-232b-7b92-9e15-5dbb21427c19"), // 0080
	p("13e7bd10-534e-7c6b-9f7e-49db3f5da596"), // 0081
	p("81892f48-3ae1-74a6-bec6-7b794096778f"), // 0082
	p("56dd2f1c-4765-7421-b081-5ffa1a01aa4f"), // 0083
	p("c09c0323-d718-714f-99dc-1d62a5596856"), // 0084
	p("375f220c-3fb7-7dcc-80f3-c2195ca7b9c1"), // 0085
	p("5cab35d2-ab8a-7184-bab2-64f4c7402ab6"), // 0086
	p("851269d7-5388-7266-b93b-9f1ad084c5f9"), // 0087
	p("4c8cf48a-b738-7fb3-bae4-3f45942e927d"), // 0088
	p("c4fa3791-6d1b-7dd4-95e0-100596cc5125"), // 0089
	// Variant IDs 0090-0099
	p("49814c23-d6fd-7af7-bb9b-ab1cb332e939"), // 0090
	p("7934fdd2-505b-7489-bbac-db7b1ea887ce"), // 0091
	p("b0064266-00ae-77f8-a463-ac7059b47b43"), // 0092
	p("13d3b894-edb1-7f2d-8b53-da4095206592"), // 0093
	p("80d452d0-c978-79bb-8682-57bc68fbfeea"), // 0094
	p("6fbf5863-d478-7b4b-ae1e-a63eaa1f0ea9"), // 0095
	p("11ab0a3e-2a5f-7030-b6f1-c7f61eddd5f1"), // 0096
	p("094a15bd-acb1-7633-ad72-48b3e4cdf8e6"), // 0097
	p("0c3e4b15-beb5-7475-8e72-6140a342cfa9"), // 0098
	p("418d05a4-4543-7824-99a4-3bf58a26b036"), // 0099
	// Variant IDs 0100-0109
	p("b09bdd86-e050-7c12-a7fc-9e76ebcfca10"), // 0100
	p("4d92ace6-7306-746b-9023-8e639ff6e2b7"), // 0101
	p("893bb43b-476d-7df7-9602-e0c82808f041"), // 0102
	p("0260b763-0219-7783-8d26-378ca8ebaf28"), // 0103
	p("b4b4caab-a104-77f4-aae7-9eab432fce55"), // 0104
	p("b5bf1177-228f-79ad-b14a-107283f08e6c"), // 0105
	p("471bd30e-9ccb-7c04-ae78-11ac75322857"), // 0106
	p("7c471e3b-d4a3-7ea0-9493-cfe599ee9d2e"), // 0107
	p("f21d6325-f9d0-74b6-b2d1-64b61ae334aa"), // 0108
	p("d6a21c72-e247-7cb4-bbde-245ce8a0de7d"), // 0109
	// Variant IDs 0110-0119
	p("0b2c5f45-97a4-733a-834e-b14008a5ca35"), // 0110
	p("6c69a92a-2db1-7b82-91c3-29cbdecfe3ba"), // 0111
	p("265f95e0-8e5a-7f8d-aaf7-9e45abdd0c57"), // 0112
	p("aed136f5-9b6b-7aa8-85c7-199bda781f90"), // 0113
	p("690ae649-277e-72bf-b356-69ba25867056"), // 0114
	p("d4503293-06c6-7f5e-9b8d-387467507519"), // 0115
	p("f8d8bf2a-661b-709b-a106-9885fb1fe9b1"), // 0116
	p("8f60be3c-fa72-7fef-a821-b03e5ecb9ee2"), // 0117
	p("7c6f5945-2d80-7e27-ac35-87f3c1328b72"), // 0118
	p("621a3d61-9f82-7241-80a9-d14faf73eb70"), // 0119
	// Variant IDs 0120-0129
	p("ebb84c0c-61af-75c7-b184-3f2582e87885"), // 0120
	p("b90c5fdb-5153-7e18-b42f-4ee3f6d5876f"), // 0121
	p("3157bab1-3cec-7781-b16c-c8b00f1792f0"), // 0122
	p("08815e0f-2623-79b8-8bfc-a184d591eb3e"), // 0123
	p("ee3c66b8-412c-7fb8-bb6f-5c3f6c3f8960"), // 0124
	p("ca10018c-ddd9-7e38-a4a1-4bbea033af0f"), // 0125
	p("dba69d15-5f69-7513-8c69-1ab020456c02"), // 0126
	p("31636ddb-a004-7883-a90d-4731ded98fc1"), // 0127
	p("87a977e0-dfee-7dad-9d01-df478deef41b"), // 0128
	p("2ba3fa78-4c3b-7347-9343-105f4837823e"), // 0129
	// Variant IDs 0130-0139
	p("9a1543d9-fd41-7731-ac84-4438983eef0a"), // 0130
	p("f82732f5-28b8-7c99-be1b-b9f036602eb1"), // 0131
	p("a4426a0f-d19d-7c2f-9710-64b370084503"), // 0132
	p("12482e36-5908-7469-bee2-64aa6c2362b2"), // 0133
	p("80737665-c65d-708d-9a91-683b5d3bb3cf"), // 0134
	p("0b5dda52-bcca-705f-b158-0ea1674c8a22"), // 0135
	p("3ac34416-a17b-7d9e-bccf-1a63e36b9bda"), // 0136
	p("a206de62-8ecc-7e25-b556-dc460ae925b8"), // 0137
	p("f3e5513d-264e-7f33-97ca-3b0cf1863a1e"), // 0138
	p("21e32e89-6532-7566-882f-e8e1f90465bb"), // 0139
	// Variant IDs 0140-0149
	p("c9f40239-bc81-7d7f-a9bf-8377ebcd40c3"), // 0140
	p("f0d4b440-a4d8-773b-9cbf-8e63ab4c8440"), // 0141
	p("c30fc319-a304-7ccb-9f2b-8782f23cc4a0"), // 0142
	p("e1d3bfc4-cfea-74d3-b646-e02e71089431"), // 0143
	p("dbf2b9c1-f92e-787d-a5f7-13bea5a70fed"), // 0144
	p("707a543a-0efe-770c-8bb4-00b648c5a029"), // 0145
	p("e076417f-7915-755b-b200-bf0b2815f204"), // 0146
	p("256e5052-d695-7c8f-a592-33c9b5878f96"), // 0147
	p("16637b66-3dc6-7020-8fff-e7494221b64e"), // 0148
	p("3af4c0b4-1df5-71d3-97a2-453556835ded"), // 0149
	// Variant IDs 0150-0159
	p("8911a504-ede7-79e7-9f4d-b7431af069c5"), // 0150
	p("cb0a2c40-17ae-743c-8b39-ec3b6cb1ba27"), // 0151
	p("d823ff41-7e52-7bff-9664-c7c8fd9c5eee"), // 0152
	p("d8060cfe-3ac5-7e7b-9e12-f24c8ab559d1"), // 0153
	p("634673eb-a6ce-7fe7-887b-4bd7678b4a2c"), // 0154
	p("98c92395-6856-7d14-a9f3-fa03536c1744"), // 0155
	p("7ba7aace-7712-7811-90de-d3ce65a445e0"), // 0156
	p("22bf925d-baf2-730a-89c0-ccd89ac3c3be"), // 0157
	p("51bd70ce-cc55-7081-94d0-fae767a197b3"), // 0158
	p("da48111f-2041-78c8-8160-f4c87b08f2c6"), // 0159
	// Variant IDs 0160-0169
	p("727bde1f-6cf9-7ab3-ae8d-e980500a2127"), // 0160
	p("c403bd44-4e14-725f-adbf-c749616514fc"), // 0161
	p("cfa4aa21-c137-78de-aee2-eabd72b30e31"), // 0162
	p("befd3afd-7380-7ca1-b94e-0498ab1568f2"), // 0163
	p("00ccd2a0-b981-7ffd-ae44-be01896ac716"), // 0164
	p("65a7982c-5592-77c2-8056-dd98e87553ea"), // 0165
	p("989e8e47-e1a6-7878-b3bc-7061e3b54d3e"), // 0166
	p("4cfe0718-baa9-7c24-bff1-0a35f6cb590f"), // 0167
	p("d669b80c-9595-7910-bd42-7dd970bb0aa6"), // 0168
	p("59c80987-9af6-7cd9-9957-2f0133c57ac4"), // 0169
	// Variant IDs 0170-0179
	p("3aa74852-4c00-74e6-9156-8f2ecc1f207e"), // 0170
	p("6fba8100-8fc3-7ed1-84c2-0abe0c042c87"), // 0171
	p("5d5990f5-c2ba-754c-a934-f8827db45626"), // 0172
	p("0f230833-dd5e-76a2-b0f0-fdc1591780db"), // 0173
	p("e28f0030-ee1b-72ce-816f-a17f7dda66d9"), // 0174
	p("464b23a9-f3cf-796b-8585-51addc9a1833"), // 0175
	p("19313b1a-2e92-70b5-a673-3eb50a7c7950"), // 0176
	p("21bb8971-a52b-73e6-81fa-9c49232e3546"), // 0177
	p("2fe73ee1-06fe-7d3f-aa2b-c49f62bff04f"), // 0178
	p("a2590e6c-f6ff-7a0b-9475-f95e4edf073c"), // 0179
	// Variant IDs 0180-0189
	p("dbb69267-4ac9-7491-8395-718258d9e586"), // 0180
	p("82805a79-eda3-7b62-bf73-a6b136546629"), // 0181
	p("568045ed-d82b-7019-b1ae-2e36e0439898"), // 0182
	p("01acc719-2511-7029-b32d-e5bcdc384791"), // 0183
	p("7e29ae72-3b2a-795b-90aa-4b55f70cef9c"), // 0184
	p("781d14d5-8d08-7f64-9987-222ec66fc9b5"), // 0185
	p("de793906-cbe2-722a-a10c-b6b7fb6cb381"), // 0186
	p("88f84316-d364-79c4-8c70-25d9dc4a27f2"), // 0187
	p("5dfdee3d-1af9-7571-acb9-7e370094be94"), // 0188
	p("f03c49d3-e58c-71d6-a477-5d34c214d4db"), // 0189
	// Variant IDs 0190-0199
	p("f58319a3-e5bd-72b5-a926-70cd2f8d7289"), // 0190
	p("9e843d4f-682e-7f50-aecf-46951b7de15c"), // 0191
	p("34d49742-0f66-729b-9ad7-b4f81abac495"), // 0192
	p("d8ea74a5-c04d-73a2-b826-afa5bf434ec7"), // 0193
	p("839512cc-8243-717d-925a-935b401258c3"), // 0194
	p("40d5e134-fd76-70f7-9d50-354e0994c7f6"), // 0195
	p("59dd0faa-5812-7bb7-b865-dc7efe6ebdab"), // 0196
	p("67e94afd-cd23-7888-b517-d069c1937275"), // 0197
	p("a7278a72-a6e7-7bdf-ae0e-557a9f693cca"), // 0198
	p("f5ed1b0e-b276-7318-9656-df37f8041eb5"), // 0199
	// Variant IDs 0200-0209
	p("e919acf7-775b-7701-8f01-6aa2d25f7dc1"), // 0200
	p("d3921fa3-654b-7e4d-bcd6-6c8fa69d23a9"), // 0201
	p("0870f4f3-0a26-7893-9bcf-4e80bd345c4f"), // 0202
	p("eea15189-235a-7ba1-b7bd-3d4d7fb8d313"), // 0203
	p("58096e59-a9db-7213-98c6-3fe1a58559ff"), // 0204
	p("6b23b6aa-68be-7be1-a435-0b01b11b4ba3"), // 0205
	p("80b3a418-7ef7-7614-a851-92b0a540a45f"), // 0206
	p("46f1dc44-c9b8-7b73-bb7f-20a93940f0b9"), // 0207
	p("4ca09618-6f3f-74db-8187-5ec4caf09644"), // 0208
	p("36acecf4-3ecf-72c2-9bcc-7c588f79075e"), // 0209
	// Variant IDs 0210-0219
	p("c4e57eac-9708-7056-a826-c9da4d43aa8a"), // 0210
	p("035fa2e6-2338-7fef-bcb9-089979d55131"), // 0211
	p("3670153e-14fd-7e5e-af96-ad5bd68db109"), // 0212
	p("c7450180-f3c1-764b-b19c-4251e75e743a"), // 0213
	p("63ca0556-6050-755f-9015-48d732ef56f0"), // 0214
	p("388d25c1-9e77-7d9c-b217-103c1a685cdd"), // 0215
	p("3556cc2b-0dc2-74a4-a7a4-1aa554643354"), // 0216
	p("a54ad661-a570-7809-a76b-3ddd0a40685c"), // 0217
	p("69790745-680b-7922-a18d-2f1d5208b556"), // 0218
	p("414349d0-8b6a-714b-a8ac-96e3cbdfdf3b"), // 0219
	// Variant IDs 0220-0229
	p("39ce4712-e5c9-70da-9df3-b01e54e4375c"), // 0220
	p("84d1a127-7fb5-76bf-95c5-8718c1d29a32"), // 0221
	p("2f67ea8d-8d42-748f-9149-54e4393a173b"), // 0222
	p("e65bdba2-78e7-7393-908b-9375dd2c8d33"), // 0223
	p("782875af-0596-7f18-8039-50cad521b892"), // 0224
	p("f36668a5-6368-74cd-ae77-2a3d7d4c0627"), // 0225
	p("4ec22c03-6544-7edf-a145-c31ab0a7a441"), // 0226
	p("71a551ea-4890-7081-be79-9c667b8f7762"), // 0227
	p("0ec93059-5a8c-7efe-aa9e-1015d664c1cf"), // 0228
	p("5c63e290-8e5f-760e-9c7e-818546989ff6"), // 0229
	// Variant IDs 0230-0239
	p("785f0750-dbc7-792c-a1e9-554b344fa885"), // 0230
	p("2bcf9ff4-a251-715c-ba77-f47123179c1b"), // 0231
	p("209d91d7-5336-79f8-a2dc-b2e9b4af7a7c"), // 0232
	p("5639c991-cad8-7610-a81d-f40b37a71c01"), // 0233
	p("4d76b65e-3247-7c41-a34d-671a3f873de1"), // 0234
	p("7cdb07d0-ec13-7a85-b76c-fcb300581e0c"), // 0235
	p("6291593c-926a-7812-80bb-a5cc41ab836c"), // 0236
	p("1175c960-40e3-7ec4-b2f6-91a2b2add106"), // 0237
	p("ce7bfef7-2026-7123-a38b-6dfb8c48cac8"), // 0238
	p("6ee3a816-e3d4-7d5e-b3ff-d6f22dd2c98d"), // 0239
	// Variant IDs 0240-0249
	p("1783ea1b-8fd9-740d-a9ac-4a980f77dc31"), // 0240
	p("8b7b0217-2aa5-7382-bd54-e46dbc583107"), // 0241
	p("5eee93c1-dc79-78f2-823e-c298f61c3327"), // 0242
	p("19c20ff7-8420-790b-b49d-b1c97315af3b"), // 0243
	p("cb6b8046-10b1-7103-9695-585c50ad10fe"), // 0244
	p("a0dd93a4-ecaf-7bc2-bb0b-e69d9bd32c5e"), // 0245
	p("bc815a2b-f3df-791a-a53e-3b844e0f82df"), // 0246
	p("40639ff0-e8c3-7c54-9d7c-cab30a1c4ea8"), // 0247
	p("d44dbeaa-46a4-7473-8c52-1544b3c38054"), // 0248
	p("8c713f85-9902-70e8-8235-7320d4183b1d"), // 0249
	// Variant IDs 0250-0259
	p("47c7837b-4934-79b1-83b2-ad4c20fe8269"), // 0250
	p("ad0871ec-f1ff-7268-9222-fc1b547a64d9"), // 0251
	p("25bae2a5-22a9-75ac-85f1-2d2dfdef8290"), // 0252
	p("c3300b23-43bc-783d-aa8d-7156969baa84"), // 0253
	p("ca69f663-ca8a-766f-a4a1-25cdf92e0da9"), // 0254
	p("5765d7ea-a327-7864-a569-447459f78c01"), // 0255
	p("343cb643-3d44-7a7d-b89d-ede6edd0a491"), // 0256
	p("d7f17f49-a787-7bdd-81ad-060e2b6d8ffa"), // 0257
	p("77cfdb05-97de-7cf8-beff-c52a81843f3e"), // 0258
	p("5fbfc5bc-9430-73c4-9b6c-28bd610cae2b"), // 0259
	// Variant IDs 0260-0269
	p("ebfe1b40-3acc-7087-88ca-13dc8bad3252"), // 0260
	p("41aed46c-98bb-755f-a0d6-d9db437c627b"), // 0261
	p("c19d1a3b-72a8-7b09-9053-c827fbb064d9"), // 0262
	p("c4dd1f1f-5746-714e-b3c9-500032b33a58"), // 0263
	p("ec463a3b-c73f-7e5b-a408-a7a5674df9e8"), // 0264
	p("d0e7a54d-8c0e-7d5b-b3b1-4ace7ca2dd5a"), // 0265
	p("d76c7c43-6387-7859-afd4-1a420f51d295"), // 0266
	p("ee0b065b-3e9d-7a16-bf91-271623633bb3"), // 0267
	p("36f72d65-d4ea-79c6-a163-2f9448cd630b"), // 0268
	p("5ab6e4ad-bf17-7d69-b340-accae2fdc061"), // 0269
	// Variant IDs 0270-0279
	p("15396d1b-4fc2-7f83-a0be-5ca64b1f203d"), // 0270
	p("1b9c6b06-8286-7d25-807d-527d0c21ab90"), // 0271
	p("dfc32166-571d-7b33-bfed-7b64829e4679"), // 0272
	p("76789d96-3858-7167-be29-9de2f457533b"), // 0273
	p("9c3bd31c-ca4a-7754-a29e-209827fae63d"), // 0274
	p("940849b3-c4be-75aa-aa13-dad8368bf70e"), // 0275
	p("217f4aab-2f3f-7d5a-9970-75e5528210a0"), // 0276
	p("d7da173a-6e5c-7cfe-843f-48caceaa2915"), // 0277
	p("18cf2c07-3c24-71c1-9e10-c17125a3611c"), // 0278
	p("da80f43d-ffac-72d7-9b59-dcabce249dd6"), // 0279
	// Variant IDs 0280-0289
	p("ecd08d60-9a11-7cb7-accc-1f194755442d"), // 0280
	p("e3549a44-0cfb-717d-908e-efbdfc10d274"), // 0281
	p("3be8e144-0eba-7fa6-96e4-777e277115ef"), // 0282
	p("ac3f21db-1721-744a-99b8-eecbfbff05c4"), // 0283
	p("bcc4ac45-0c9e-776d-a6f8-55caddeec281"), // 0284
	p("9370a0fc-8439-7673-a3d0-e1e63f25adcb"), // 0285
	p("89dc4f71-b70f-70b9-8306-50a8478c1dfc"), // 0286
	p("d37bc329-9650-7532-998e-4a9ade51f15e"), // 0287
	p("0c542be5-d44d-7a28-9b09-84a7121f73ad"), // 0288
	p("eb9c12dd-546f-77a5-91b8-57697029675d"), // 0289
	// Variant IDs 0290-0299
	p("0966cb55-1ccb-71ad-9ebd-149f33934a0c"), // 0290
	p("89dfcff2-0519-7fb2-9b21-e106f62e82b1"), // 0291
	p("64ea3c72-c047-7a0c-8d33-b149e4d3707e"), // 0292
	p("0f973230-abd0-7f91-bab4-60030255fdc0"), // 0293
	p("c9036328-b9ea-7496-9ec6-6dc7d5535b30"), // 0294
	p("789d59d5-7269-7e41-bb24-26ad8eda7a87"), // 0295
	p("e419fc0b-54ef-72f9-8be8-44acb9acc669"), // 0296
	p("9632db63-88bc-7562-9592-a7633abcd12a"), // 0297
	p("03f7c8a5-3fdf-7f2b-8b93-328535b32184"), // 0298
	p("799cd06c-2e68-719b-8db1-274b128cd91c"), // 0299
	// Variant IDs 0300-0309
	p("98243f02-5ef8-7109-8a66-fea8ea915fa2"), // 0300
	p("f2792644-2be4-7221-b406-97ca25c578cd"), // 0301
	p("bee21fdc-9c39-752c-8eb9-f496412fad29"), // 0302
	p("d84f29cb-2fda-7f25-b07b-718b6d095047"), // 0303
	p("a6765894-09d0-7f5b-a5f4-f5c52ece8d11"), // 0304
	p("39b2176d-c11e-7940-ad0a-ad9d42e4e342"), // 0305
	p("b0158757-1d3d-78ec-ac0d-b7f94fc5c0aa"), // 0306
	p("f95664cd-8d05-7de6-9c47-834a7fb6829c"), // 0307
	p("a2e22c36-4bea-7c49-b843-70f66f2acd3c"), // 0308
	p("fb51afae-0e49-70fe-b6d8-9bf1d214f6ed"), // 0309
	// Variant IDs 0310-0319
	p("19d55ee2-6b42-7d0d-86c9-6dd43cda1a34"), // 0310
	p("f3fab8f5-9b3a-7a45-ba2d-7ee667169d70"), // 0311
	p("f46b3771-c3e9-79d5-9f23-af9a7d836f0f"), // 0312
	p("814283b7-eba7-7a8c-91e5-4034d2f9b637"), // 0313
	p("68ca36fc-b2bc-72a3-900a-41a02d5e57c6"), // 0314
	p("f39a97a8-33cc-7c0e-b8a2-ae6c5cf7aa72"), // 0315
	p("eb8c6442-6e26-7bd1-9eff-3dd9323f49ea"), // 0316
	p("e0aab392-b7c3-70c5-b865-8814c04b795d"), // 0317
	p("40736ceb-84a1-70f9-8962-f53530dff6e3"), // 0318
	p("7331a5a5-8af9-73a2-b77b-50d23efe0117"), // 0319
	// Variant IDs 0320-0329
	p("5cce5239-4d44-766d-ad58-0cefd0a30590"), // 0320
	p("c7bfe340-5b53-724c-9824-db365541891a"), // 0321
	p("ed4d48e5-92e9-7e0c-aeb7-02fc952e52af"), // 0322
	p("d61ee1ba-766c-71a4-9e8c-74dec3290f3d"), // 0323
	p("de1a8ee4-ebe0-7d43-9f83-5e6a894f8ee0"), // 0324
	p("cd72adb0-d96f-7f06-87c9-5ecc6d397341"), // 0325
	p("d8dd5449-2847-7226-bed8-50b604f4d3d3"), // 0326
	p("2eb4478f-78d8-78b8-86bc-e249eefd3f92"), // 0327
	p("d5357c4a-a096-7054-87e5-2bd8adf7c3ad"), // 0328
	p("8e83c683-c1eb-7ed8-bfca-02ead9d2ddb3"), // 0329
	// Variant IDs 0330-0339
	p("864523c5-9816-7e3f-b381-166d6c6ff33e"), // 0330
	p("3f66f5bf-0cb2-74fe-812d-129c23370bbe"), // 0331
	p("495ec389-212e-7e15-9f18-37b12e37795e"), // 0332
	p("6ccb37f5-ed0c-71f9-bc7d-f22d209fa419"), // 0333
	p("29c8645a-6ac0-73c8-bc3d-e3038d245213"), // 0334
	p("7b527dff-a825-78bc-941a-69fd2050f008"), // 0335
	p("24cd7509-2041-74cc-9354-0c03aab4900e"), // 0336
	p("a0bdd107-e1e7-7d62-83cd-ab1bc854ffca"), // 0337
	p("b0947019-149d-7a25-a82f-e799e2c3086e"), // 0338
	p("0773356c-3c27-7de5-b22a-7e8d7e38eb83"), // 0339
	// Variant IDs 0340-0349
	p("4bc74154-f156-790f-91a4-09ef8dd9f033"), // 0340
	p("80b4805e-b851-78e2-a1d9-e924bb3f3030"), // 0341
	p("4b05e255-e7a7-737d-8269-eba2e58662dc"), // 0342
	p("709a23cf-9c50-7423-b6ce-b0cac7f0c42d"), // 0343
	p("dcf9ae3d-c532-7f7a-bb1c-084e5c64b033"), // 0344
	p("282f5619-2d31-7d6a-8213-30f8fa89fc86"), // 0345
	p("22b09165-ed37-766a-8dc9-ec4f2cd1d287"), // 0346
	p("351561d6-c976-7639-93d4-f28f5742ad90"), // 0347
	p("d2cbb94d-2b38-7e82-8447-6d78487171f5"), // 0348
	p("cc67028d-f1af-7d37-9e67-f79c1856477c"), // 0349
	// Variant IDs 0350-0359
	p("a0c514e5-4378-770b-a4a6-f331aee741e3"), // 0350
	p("45c9e185-64ba-7825-8677-6dbf13fb6e5a"), // 0351
	p("e8ee6ec0-4f05-7a53-88f2-3ac790c27166"), // 0352
	p("31d50e58-3e9b-7bf0-9582-04460188f7df"), // 0353
	p("3069bb36-61c3-7730-8eb2-cc391a64ac51"), // 0354
	p("0a6ec29d-1ddc-7a9f-bed3-af8b3b54f6aa"), // 0355
	p("04670c95-90ae-7171-ab1f-cca334b9fbf8"), // 0356
	p("e1849b2e-9a81-763e-aca9-bb21a9296fb8"), // 0357
	p("6de3b8c2-37f3-7b20-a5a4-c72c7122db93"), // 0358
	p("aab7806b-ae42-7187-bbd2-699289a4256b"), // 0359
	// Variant IDs 0360-0369
	p("5e4ac34e-fd47-798e-9ffc-aed339056288"), // 0360
	p("ea608b1c-afe3-7153-81ef-16564e770e7a"), // 0361
	p("e5ec7826-3f80-7812-859e-a93af6eee00b"), // 0362
	p("4f5fdf64-1f17-7a12-9d90-b0c227499ed8"), // 0363
	p("c039f049-8bbf-7163-b354-8510a2fdaefa"), // 0364
	p("f1b8cb3e-0df1-71be-ab6f-5381b3de5be3"), // 0365
	p("7ceeedd9-47f1-7daa-91e7-e59e617fb9e2"), // 0366
	p("05f70893-131b-7519-9070-d11712efd5e1"), // 0367
	p("32eb3c0c-0313-737d-a2d3-ede36d1aa85b"), // 0368
	p("15dbb07b-38ec-7243-a5e8-fc992e9e6c9c"), // 0369
	// Variant IDs 0370-0379
	p("a3fa8200-1a15-7d14-b668-a2c82846b6f3"), // 0370
	p("4dbcba60-624b-7949-bc13-0a91be0d6e9f"), // 0371
	p("14e0d4ff-c8ee-7df1-b861-04bfa2779add"), // 0372
	p("86ecdde4-f69c-7a2d-8f90-c6546be055b3"), // 0373
	p("aa81aedc-2da8-7d47-b8b7-9e477693e693"), // 0374
	p("caa9b9ae-f4b4-7202-8b63-7f9e06f72648"), // 0375
	p("f81b8369-c2c7-7b92-af51-1678fc14fc15"), // 0376
	p("161c63f6-0f3c-711b-8a72-c94bc567b94b"), // 0377
	p("2f4eb47b-c7c9-76a8-b914-6f1a07455720"), // 0378
	p("07c58174-5d85-7c49-a6cc-6a3252bab233"), // 0379
	// Variant IDs 0380-0389
	p("c73721e6-786e-7adc-970f-f11cb3a07818"), // 0380
	p("437f1d05-abc1-70a0-b688-31f2ef80060c"), // 0381
	p("1eb3a162-b304-77a0-a36e-6fa3b705471e"), // 0382
	p("3749e8a3-db90-7cd2-b781-113f8f86d0ee"), // 0383
	p("1492255f-4ab0-7f40-9c5e-615c5f8d8a3d"), // 0384
	p("4e0477fe-41cf-711e-9b8d-0006846b9554"), // 0385
	p("b22b0546-31da-7bc6-b6ad-b0ec83dc4cdd"), // 0386
	p("948d6bea-4bc9-7288-9a66-230841a8cb8d"), // 0387
	p("ce9db72f-e0ad-72c7-894f-6a3b7f5bf3f4"), // 0388
	p("c06ce86c-d727-73c9-9c69-8ae611168065"), // 0389
	// Variant IDs 0390-0399
	p("baffe8c5-1442-70f6-ba9f-867509bde260"), // 0390
	p("69ae616b-21b0-7cb9-a600-28a322117f60"), // 0391
	p("bdae728a-b9f3-7fd4-b87f-d68fd9987071"), // 0392
	p("62e9581f-e000-7d99-b06d-987cda164837"), // 0393
	p("2b2de05d-3938-71ca-a313-daec3f6b94fc"), // 0394
	p("0c4b3fe8-55fd-7e3a-80a3-994e9deb7efb"), // 0395
	p("b7d25218-d1ac-781f-93b7-fd0a1d69ac7c"), // 0396
	p("88a1fdf0-50dc-7785-ad16-5735819e841d"), // 0397
	p("90401280-05e5-7b03-b6df-5bebe8e7de20"), // 0398
	p("25954d75-6023-73bb-8ff7-7275cf593ba2"), // 0399
	// Variant IDs 0400-0409
	p("9226ec95-a0a1-7ebf-9a4b-93344693e480"), // 0400
	p("437c3aa3-d4c8-7b91-9c67-4d4339ee5c63"), // 0401
	p("a4921cb1-7111-765c-a6d0-ce944c98bcfc"), // 0402
	p("141f476a-6364-76b5-ab2a-caf57dd10eb1"), // 0403
	p("579912fe-e810-799c-9357-0aec702ca508"), // 0404
	p("688ace38-26ca-764e-9460-c24ec6c6f59f"), // 0405
	p("20472d7e-0ffd-792b-9c91-4ee8c023e8a9"), // 0406
	p("8d26aaa8-b3ec-7285-8b79-b25527e18094"), // 0407
	p("3fc4249f-8467-7fc1-b188-16d6681a80b3"), // 0408
	p("006620d5-3a0f-70dc-a153-85191344977b"), // 0409
	// Variant IDs 0410-0419
	p("a5b977c7-faf4-78b9-8f5a-05212e01b625"), // 0410
	p("b7015e69-282a-7791-87ad-ec7f2b8190f1"), // 0411
	p("854acd26-0c51-7fcb-80e6-17853fb2bbff"), // 0412
	p("e0d552ce-f304-7df3-9aae-46d067451169"), // 0413
	p("3394209f-2dc8-7d66-bf60-8ee6668d7876"), // 0414
	p("725b6ae2-7c6b-79f5-9af6-1621e2afe1ff"), // 0415
	p("885e5f0e-c54f-7019-8151-547259e2bc6d"), // 0416
	p("af633d15-d5f4-7ed6-8a98-bd81b33fd725"), // 0417
	p("fdcf891a-8b4a-7cdc-9228-575f780bed41"), // 0418
	p("f08f05f9-ae1a-7dc4-b65d-0a25a5e7e30f"), // 0419
	// Variant IDs 0420-0429
	p("df6eee68-fd50-7c75-bdb3-a94903f07b4f"), // 0420
	p("a98bcf03-25de-7db5-9c36-44f881db65f5"), // 0421
	p("60b9f647-48ad-7d59-820e-e4a4a8f1d54f"), // 0422
	p("1af43189-5a00-7052-b5d5-fbf01728cb2a"), // 0423
	p("fc601e42-2583-702e-89e0-31c00c06c980"), // 0424
	p("8929d670-8b8f-7f57-8765-bd1fe934542b"), // 0425
	p("ca1ffde0-97db-7072-9e0e-b998a1fc0eb2"), // 0426
	p("e3e07ea1-2b95-7356-baf1-8306ef53f085"), // 0427
	p("db076470-529b-7c39-bd7a-1c65b5c67849"), // 0428
	p("fb77e879-8a9c-70a6-b156-a815221dc0e7"), // 0429
	// Variant IDs 0430-0439
	p("69213880-329e-744c-a608-64d9a9c9bf14"), // 0430
	p("4962dc6f-32fa-7d5e-bc32-f571fc6e3b0e"), // 0431
	p("96aac5b4-d06c-738c-96b9-4bc5ee88a1ed"), // 0432
	p("faa3ed56-2b96-70ad-93c6-6db5fb6561c0"), // 0433
	p("1d27bfd7-c887-75be-8ba0-e246270d75d3"), // 0434
	p("7efe5b9d-8205-7fdf-af3b-784c1874fcd6"), // 0435
	p("8bc1d5ba-6ab2-7235-b41f-c02c6b456e91"), // 0436
	p("61edafae-03a0-7708-a5df-f59e10ffc085"), // 0437
	p("cf638a1e-64f9-794f-b3c6-122cd0b9be83"), // 0438
	p("1ba42185-5a10-78f3-9415-da4a022bdb83"), // 0439
	// Variant IDs 0440-0449
	p("d0d30371-69c3-7255-9f68-bcae6cc4f349"), // 0440
	p("4dce9141-7a09-78d9-8899-a0478499d61b"), // 0441
	p("7c1353b2-17ac-72e5-8718-75dd04b56593"), // 0442
	p("7699f304-acd7-76d2-aa9d-254dc84e1e83"), // 0443
	p("cf1c4add-3fc4-7cbc-813b-8385c782b705"), // 0444
	p("0c23734e-f9f5-7a11-bd9b-61616b132586"), // 0445
	p("e2c60fe3-51bd-78b1-b989-d1828d343e99"), // 0446
	p("451a3468-4eb2-77e6-9bec-7ed6f1aa27d7"), // 0447
	p("4e9ee18a-a8b6-7f0d-bfd1-0ac42fc56d14"), // 0448
	p("83222b27-4063-70e7-a238-5ab5226ee222"), // 0449
	// Variant IDs 0450-0459
	p("886d4116-a978-760e-8762-348c1d67fb90"), // 0450
	p("2026b74e-7bca-7686-a235-a9ffde8acb75"), // 0451
	p("85992488-e9fd-78ac-b284-e487d75b30df"), // 0452
	p("977e81b9-a888-7201-bb4e-09ae33d5975d"), // 0453
	p("91d3b791-5625-790e-9941-8cb9711aaafc"), // 0454
	p("d01fb162-ca77-75d5-ba9b-f63fe956082f"), // 0455
	p("b1f93ef2-6d65-7449-9a52-6b070a0b7aa1"), // 0456
	p("cb36cfa4-a8a7-77da-b773-3f0e418ce8e6"), // 0457
	p("754f0f97-e99a-7231-992c-fbd5e79671ac"), // 0458
	p("d9bf0c9f-b26b-7089-ae07-6bda1b2fc767"), // 0459
	// Variant IDs 0460-0469
	p("b0663f11-91d1-7b1e-be06-1ee984492770"), // 0460
	p("d89b86ab-cbca-7a62-b89a-92e0cc5e7b88"), // 0461
	p("b06e41de-9391-7abf-a343-d1643ef6f79d"), // 0462
	p("1f62dbc3-ff45-703d-9e6d-f8f684a06825"), // 0463
	p("6b20ec6b-957f-7ae9-a5ff-464788a7fd38"), // 0464
	p("c609e595-1ba2-71cc-859e-0b396afccd7d"), // 0465
	p("3a2a9be8-dd46-758c-9378-83d907b33cd9"), // 0466
	p("fc1506e5-b029-704b-b851-fcd2cd400d11"), // 0467
	p("085f3697-ffd2-7d96-a8ea-10c378a46729"), // 0468
	p("536f0022-10f7-7936-a8b4-f8fc09aa89f1"), // 0469
	// Variant IDs 0470-0479
	p("5c2d6722-1656-7d6c-8266-700aca333c15"), // 0470
	p("86dbfbff-33af-7dc7-b227-39d12dc2f6be"), // 0471
	p("e8f459ea-55a9-78eb-bc9d-63df78276049"), // 0472
	p("fd41a2c7-0af0-7310-83ce-d745dd5e120f"), // 0473
	p("5d88acce-0b16-7707-85fc-c2cafdeeef7b"), // 0474
	p("68e40383-c556-7a5b-9e96-df20c06b81ab"), // 0475
	p("03f4b659-4a5b-7440-a1e1-e7b85fc1894c"), // 0476
	p("c4a87ea8-390a-7ae8-a7be-2ea42d2db18a"), // 0477
	p("7ef037ad-b017-778f-b023-b5a5557d63f8"), // 0478
	p("895b95f0-21c7-7de5-b251-366ec3c35729"), // 0479
	// Variant IDs 0480-0489
	p("97fe4b94-6bbf-720f-82d9-189402f78189"), // 0480
	p("a75bbcfe-1ada-747e-ac35-0a125d9906ac"), // 0481
	p("962f53ee-0bb2-7c96-94bc-fc0a54cb392a"), // 0482
	p("38e8aeb1-56ef-7324-8989-e59d5d54fe14"), // 0483
	p("a52aabc5-7396-7cd9-ba8d-a8f6142a04c1"), // 0484
	p("64868faf-fc5e-7687-842e-7b0f00d7d531"), // 0485
	p("f721d603-29b5-77a4-85ea-5a78c73ed894"), // 0486
	p("b8450880-3e3f-7f2b-a655-cac9e15a6317"), // 0487
	p("5203d670-6bd6-78c1-8c50-bc2161c623c4"), // 0488
	p("264c38ef-8c7f-708b-ad01-543cd7487840"), // 0489
	// Variant IDs 0490-0499
	p("91600e97-56b6-7242-a972-46299f62f450"), // 0490
	p("efb5b501-47e2-715c-9cf0-8a84997b32a8"), // 0491
	p("ad90b457-37b0-7c06-bebb-38dcf85169c4"), // 0492
	p("b1792f52-26b8-7a66-a2f8-c9e38c4de7a4"), // 0493
	p("e708ed18-3f9a-7882-8a7f-7710b6463967"), // 0494
	p("b0402282-f085-73ad-b8a1-ec1da8f4de6a"), // 0495
	p("bb0b8039-34cc-7312-baa0-1e39e1ae4dad"), // 0496
	p("e7c12eea-cd12-7293-b134-dc6ead52211c"), // 0497
	p("970d34c5-4d18-79fe-8f6d-590c1b1dd2ff"), // 0498
	p("6feac1cc-a8a1-7d3e-bec1-484dd2841949"), // 0499
	// Variant IDs 0500-0509
	p("e915f9a1-78d7-762b-b662-97e6cf9e4b5c"), // 0500
	p("793ed478-020f-75e9-83de-52b525d2a295"), // 0501
	p("c320cf81-5a1b-7167-8735-e8f2f6b53148"), // 0502
	p("466a668f-af88-783d-97f5-377c538ea64b"), // 0503
	p("0b7975c1-b81b-76da-88d5-e828865eee6a"), // 0504
	p("26983cc8-dfaf-71a1-af87-c8b50a5d01e7"), // 0505
	p("7a7efc82-fcfc-700c-94bf-920501bf7ac1"), // 0506
	p("43e84429-0141-7c87-bf8d-e605c5f47518"), // 0507
	p("74cacf3e-b067-786c-9cdb-55e0d72f3fe4"), // 0508
	p("904693c3-b9ac-7f55-ad86-756abc0055d7"), // 0509
	// Variant IDs 0510-0519
	p("d48af690-9b36-7f01-ba06-2522cbd9a179"), // 0510
	p("70c69cac-ff24-7455-a556-96a6d8798c0b"), // 0511
	p("04927d3e-c76c-734b-85e6-34fcb12cb1c4"), // 0512
	p("5f13b486-0e98-753f-8d21-56cf4f097836"), // 0513
	p("d0a642af-e3f9-7236-b809-5b5dac6c46b2"), // 0514
	p("cbcdbc2b-6ceb-7c28-8e1d-c3b2493ad27c"), // 0515
	p("df49e387-3ed1-7e7c-8358-21fd0f466a14"), // 0516
	p("bcbeffc1-6b53-7620-964d-8b1cca7b7f30"), // 0517
	p("edf962db-616d-7bf5-bcf8-6c5eadc021c4"), // 0518
	p("162354f5-932c-7876-9b25-34865f5b0c5d"), // 0519
	// Variant IDs 0520-0529
	p("6835678c-4b47-7415-bd24-f95e7e113568"), // 0520
	p("7a704f02-9327-7877-8d40-69946ae056ee"), // 0521
	p("10ac1a5c-6e37-7218-8d7a-72ad76e408af"), // 0522
	p("e75af0ec-298d-7211-88aa-4f6b122ccba0"), // 0523
	p("81277fb9-4044-73f8-916e-d5e28294ca6c"), // 0524
	p("ceb5ce7e-201a-7fab-8e42-2d8c93136324"), // 0525
	p("98e369a6-0329-7ae5-93d0-782dc6e9075f"), // 0526
	p("4df86833-ee89-76d0-9c1d-868bce7cdbf2"), // 0527
	p("dd73b092-d020-7bc7-a643-62ecf75e0978"), // 0528
	p("cc237b8f-f001-727b-9805-5e584741f42e"), // 0529
	// Variant IDs 0530-0539
	p("4bb5cb53-aeb7-74b1-a7cc-c473d9a9a0cc"), // 0530
	p("03b2fcdb-a541-7936-8a1d-5b19476c4781"), // 0531
	p("06cf1902-7d0b-75c8-bb9c-47c0cceff6d5"), // 0532
	p("28376e92-0e5b-76ca-9790-b2103962902f"), // 0533
	p("bc3417c5-d2af-7a36-ad31-ae4de1332e13"), // 0534
	p("1fd17d06-f5dc-792a-899b-ae2218eea05e"), // 0535
	p("48b70bd6-7a7e-7d8b-82fa-1d5e3acf7a78"), // 0536
	p("c8da1001-4a1e-7bb0-a6e9-91e642c46abe"), // 0537
	p("8747d7d1-b66d-7c07-9067-b62d1f40409c"), // 0538
	p("8af70646-fa46-742b-9260-7b33f8bb3059"), // 0539
	// Variant IDs 0540-0549
	p("7629353f-9299-7651-af27-7b1ecf580ce1"), // 0540
	p("5a72fe0f-38e6-76ef-8024-c15facf13575"), // 0541
	p("73212855-7f50-7118-a191-41c676ba282b"), // 0542
	p("7a735369-6d23-7c4f-bc6c-e77f763f03f4"), // 0543
	p("d7a424f8-a0ce-7643-85f8-19144f133629"), // 0544
	p("3ad65583-672f-765a-8319-8eb301401a87"), // 0545
	p("a0069420-1f0f-74b0-b635-c5e945aca809"), // 0546
	p("aaba43c9-ad3b-7e62-8c95-dd42da491a91"), // 0547
	p("33e7ffc9-2b46-7365-8a15-d226f585abef"), // 0548
	p("bc4e7354-152d-7d93-83e8-b5a1dcd97ab8"), // 0549
	// Variant IDs 0550-0559
	p("b770c8dc-cc18-7e14-aa87-dcb567981a49"), // 0550
	p("cd4d65ec-a68b-7bd1-be75-31702919b541"), // 0551
	p("1c703aa7-11fe-7610-9dd7-84098eb8b100"), // 0552
	p("5ad878d2-0b18-7189-a878-87f52f4ec473"), // 0553
	p("564fd846-a2f4-78d3-b45f-67aa766e31a4"), // 0554
	p("221d1ee3-a182-79e2-abee-f466cea52b02"), // 0555
	p("5daee023-32af-777a-8273-1a1a113b8fe1"), // 0556
	p("1e667370-cca7-7ba6-afd4-44c7f43355a5"), // 0557
	p("ace69fe1-b572-7234-8fc4-45a11f0e692a"), // 0558
	p("c18663c4-3a48-7f20-8841-4938f71439f3"), // 0559
	// Variant IDs 0560-0569
	p("f80a7022-b51b-7a27-b128-c08c30367562"), // 0560
	p("8fd4c219-47b7-7486-b20a-799fc1de6bd8"), // 0561
	p("bba53708-5d62-75d1-bdfa-755b9d65dc71"), // 0562
	p("3d003cd1-5468-7ba8-9fea-1fc1a1c52f10"), // 0563
	p("a75421de-aa22-7cee-9bdc-d24f393c8860"), // 0564
	p("f953cae9-1aa1-799e-811e-ee7773af0c87"), // 0565
	p("227e7a2e-177b-71e2-b05c-4379119c7f62"), // 0566
	p("0504cab3-a1e2-7b79-856b-087ab0a0e410"), // 0567
	p("5881bc08-2786-7c7f-921e-0c38f206d494"), // 0568
	p("d4ba23b0-aa0c-7397-8652-3d3651fb3360"), // 0569
	// Variant IDs 0570-0579
	p("e0833835-4e83-776e-baf6-8f7ad7c4b007"), // 0570
	p("eae773d2-ebd7-71eb-82ce-5978f8631e21"), // 0571
	p("3bb97165-7ad0-73fa-b14c-6a38a0e0d3e6"), // 0572
	p("528b793c-6db9-7067-baec-097c0ec48057"), // 0573
	p("327dfaee-21c7-756e-8379-42ff728c7e40"), // 0574
	p("59182920-3088-78c1-8db0-d8b74fd5ff7e"), // 0575
	p("11a299cd-3a03-7efc-b1e6-b6eb1aee996c"), // 0576
	p("c9ee7c1a-e5b4-7478-9fc5-c505b916d11a"), // 0577
	p("7e44a160-2a5c-745c-9a18-3c54072afe75"), // 0578
	p("0e0d8406-9036-783a-b3fe-0becbb9f5e5b"), // 0579
	// Variant IDs 0580-0589
	p("11dc7d9a-1c3e-77aa-ad7b-ba7ea4cf7408"), // 0580
	p("4e388fee-6495-7a80-bddc-f76c97fa24ee"), // 0581
	p("c0177280-5c20-70e6-b1e6-c64c01dc64c2"), // 0582
	p("678ccdc7-af34-7f35-908f-1cf10fada759"), // 0583
	p("970e7841-e5d8-7c0d-ac0a-448647d0a85c"), // 0584
	p("dc733ebe-540c-7598-9be9-6cb00a8b11f0"), // 0585
	p("2ad449cc-de65-7587-885b-5c409c085f3e"), // 0586
	p("aee2c97e-6a91-7f2f-8ab4-931d11322431"), // 0587
	p("5ccdf606-2ade-7b2b-b88c-43e89d4641e2"), // 0588
	p("e7d40595-70ec-76be-9d36-a2197667d40e"), // 0589
	// Variant IDs 0590-0599
	p("f305f572-1465-70bb-a238-5719b67b7912"), // 0590
	p("95e26127-26cc-7bcf-b9b9-609553fa19d9"), // 0591
	p("601727cb-db3d-7112-b56e-9d4d367dfcbb"), // 0592
	p("295ccd53-5cba-7c80-b33c-dc7d3d50c826"), // 0593
	p("8a5d560e-a74a-7d98-aa4f-2b52fd02f0fd"), // 0594
	p("24b3791f-9c5a-7bf8-9ea3-0c62a727d9d5"), // 0595
	p("7adc50eb-28ba-716a-86f1-1d861448b565"), // 0596
	p("90a7df2e-7c4a-7602-8714-1c45f0d09dc3"), // 0597
	p("211f1054-951e-7e3a-b550-17466f3264a2"), // 0598
	p("3de1e690-1237-7b6e-ae21-311fb1e08938"), // 0599
	// Variant IDs 0600-0609
	p("f80daa0d-8e5c-704c-a907-f8561b2dc892"), // 0600
	p("cf479759-c7ef-7125-a7ab-355a48b3f7f3"), // 0601
	p("5a121a1d-abf3-7997-913e-2c3181447dc2"), // 0602
	p("3ac95e8f-e551-76ab-959d-56c6e4cd47b7"), // 0603
	p("b86e9126-890b-78ac-9e21-450f15e39398"), // 0604
	p("7e827e06-a095-7bdf-a34e-1bdf9495d10d"), // 0605
	p("1f741c89-c4e0-762b-91af-4e5f5dbd0fb0"), // 0606
	p("ad3409cb-4e90-7a58-b206-7fabd6b92a8e"), // 0607
	p("dce308ef-79bc-70cd-b9c9-d0250e2ca25a"), // 0608
	p("3f10d43e-0dd4-7278-b6b2-91cdb30db674"), // 0609
	// Variant IDs 0610-0619
	p("8fce306f-039b-7354-993c-73551efc9c6d"), // 0610
	p("2f2a4972-af45-70d0-9fcd-6edbafb77c8c"), // 0611
	p("7a2f148e-543e-75b4-971f-a504a3404112"), // 0612
	p("d7bd25e0-cb0a-7af4-9f56-ff10b586e1cf"), // 0613
	p("0db7cf83-2b81-709b-9fb7-72ec576b4f3f"), // 0614
	p("cb479df0-e848-7036-802c-499925eec004"), // 0615
	p("0abb583c-75b5-733e-8487-1c9a44da27b1"), // 0616
	p("d53fe75e-43fc-719d-872b-f642728264f6"), // 0617
	p("e9edd93d-2280-71a8-b862-6bb1ded779b4"), // 0618
	p("2fc900f1-d406-7ed6-9b8e-90841b92c1d8"), // 0619
	// Variant IDs 0620-0629
	p("21c4a804-912a-7927-a277-449cc3887f1f"), // 0620
	p("ee80d9fc-c82c-7f38-8b8a-2d479ebd8810"), // 0621
	p("5a31e103-1e0f-7d93-b98f-fb4fb15a2681"), // 0622
	p("0d3b9d13-667a-77a9-9e39-15c0e6a30f6d"), // 0623
	p("ea39a979-d579-7c71-80ea-a2b210e088e3"), // 0624
	p("1c56faca-1c4f-7d29-8b4c-a6c791fddba1"), // 0625
	p("f440d9a0-52b3-7de4-b53a-a808c578643c"), // 0626
	p("c6898550-4386-7e98-8e73-aaeed841ea37"), // 0627
	p("e4277706-d9f8-7fab-b9c7-c08c5bbd9840"), // 0628
	p("1e978584-36b1-7406-9fa3-50221d8001d2"), // 0629
	// Variant IDs 0630-0639
	p("d0cb19ea-5d50-7f6b-b364-398c1a66389b"), // 0630
	p("428caf3b-92d0-7103-a9a3-1beab6b21d27"), // 0631
	p("9c3d94ac-330f-7325-a3f7-daef8b8734b0"), // 0632
	p("05feef4e-d0f8-773d-a249-e7088bbe8d70"), // 0633
	p("4068da1c-599b-7ded-aa61-b8fb60467124"), // 0634
	p("b18c2360-a88e-74ef-8c73-56b7fe2b2b02"), // 0635
	p("46c5fb26-5606-7336-8980-b4ecef9e039d"), // 0636
	p("b06a689a-7a42-715f-a57a-540537f2cca1"), // 0637
	p("7f999e40-248c-786c-9f6c-78fffc4ed482"), // 0638
	p("a1b86558-7a2b-70e2-bdc7-192b70154879"), // 0639
	// Variant IDs 0640-0649
	p("93a7568c-a4dc-7173-be3e-6237b518866f"), // 0640
	p("02fbf8b9-f38c-7c31-9d48-b6faef3ad132"), // 0641
	p("c6c9ba1c-cddf-7bbd-9cea-238d3983883d"), // 0642
	p("4cfeef04-ea78-7dd9-aad0-0a11c18888b8"), // 0643
	p("7908a84f-8048-754e-8f71-a7a8b2dabc33"), // 0644
	p("5b74d4b0-7ad7-703e-ac52-342c1a6e308c"), // 0645
	p("d012b8c6-3d41-7fa8-975b-bdfc1b0d2394"), // 0646
	p("e4f12c8d-306b-7c11-b369-0efca05bbfd2"), // 0647
	p("cf244a9f-1217-747c-8c21-842be8979a50"), // 0648
	p("b049ec26-ade1-731c-977f-8b8f3a3cdf1e"), // 0649
	// Variant IDs 0650-0659
	p("49827bdf-ce23-7a67-bcc7-22a78f4a3ba7"), // 0650
	p("35e74586-73f6-77dc-be8a-f170d4c6d5fb"), // 0651
	p("3c552df3-d875-7e67-a9f6-3357cfc13a83"), // 0652
	p("6c063d67-cca4-728c-9978-e3fb29a8df5a"), // 0653
	p("9707dbd7-c65d-736e-b975-dc297343105d"), // 0654
	p("a9d2385c-cbf1-76b6-870f-ab4ad82cde50"), // 0655
	p("9c69322d-adb9-7882-bfe9-43baa7d0b7ca"), // 0656
	p("0108ce26-bd5c-73d9-8359-693b18d37d27"), // 0657
	p("f4270df5-b9db-755a-bd49-cbac7c848bd3"), // 0658
	p("0fe90700-b79a-7cd9-899a-c55d6364d92d"), // 0659
	// Variant IDs 0660-0669
	p("fa58106a-c843-7f0d-8894-178afc8b33f9"), // 0660
	p("509860d5-b365-7ac0-a600-8e7ed0d90da0"), // 0661
	p("5afd4eeb-a238-75fd-aa9f-acebddf17d3c"), // 0662
	p("e9fcf7dd-ac64-7b61-8ca8-e88f402e0e32"), // 0663
	p("df85966b-6129-7c9f-87aa-d7f0f8343030"), // 0664
	p("e11a73e9-e176-7521-bf5f-ccbc6e524cc5"), // 0665
	p("2b28ed87-318e-764d-ac2e-8b0fdd64c5a3"), // 0666
	p("04ea38d2-46c9-7f0d-b1dd-545d8952f38a"), // 0667
	p("8d835c2f-6f84-773a-ac06-6053bd917c8e"), // 0668
	p("fe0f63fe-18b2-77e3-89eb-df9157487d10"), // 0669
	// Variant IDs 0670-0679
	p("e6b25885-e35d-750d-8a16-df0f1163dfb3"), // 0670
	p("d2818d0d-7669-783e-836b-387d45bc4c39"), // 0671
	p("a8a1c623-8a01-7835-975c-84b5898e7ff2"), // 0672
	p("fcb212f0-3931-7d35-b02d-7269202ca5f0"), // 0673
	p("548ce32b-caf8-7be3-92de-ffe1b60b942f"), // 0674
	p("4d261714-0b59-722b-825e-a7e852f37727"), // 0675
	p("fec87e82-0489-74a6-9349-192867bf794f"), // 0676
	p("246943a7-3880-7b81-afdd-a18b00091193"), // 0677
	p("9a632521-65bf-7957-8f04-63f09543aa6e"), // 0678
	p("a234f3b2-e640-7c95-80af-bdd0d75425dd"), // 0679
	// Variant IDs 0680-0689
	p("cc38d91b-8141-7a41-a09f-3de1ef8d209f"), // 0680
	p("4124d4fe-7045-78b6-b579-83be5170c8f2"), // 0681
	p("0fe397a3-f4ac-749c-883a-6c8ccab9dad4"), // 0682
	p("d90ee318-862c-729d-890d-e563bc8fca56"), // 0683
	p("a4eb4711-514d-7356-ac45-00d9b5ca32a3"), // 0684
	p("ab51ee1d-b14b-7c45-bf2d-13fb33fdebdd"), // 0685
	p("97d10630-3936-7c1c-a25e-d3731e631bca"), // 0686
	p("7bd0be2a-f9b1-7f59-8d0e-dfef21e40e1e"), // 0687
	p("c652c92e-6bca-70d5-a8a2-1c55f85a500d"), // 0688
	p("efd1be90-ea7e-7d1c-a24a-5c8cbacff3b7"), // 0689
	// Variant IDs 0690-0699
	p("3a01ccdc-d624-7a06-bba3-2635a27fed1f"), // 0690
	p("14a5308d-2a7c-7c6b-83b1-5b883e8b5ffa"), // 0691
	p("e27921b5-2d9f-7eae-b246-27f6da4c71df"), // 0692
	p("2ffe9c6c-22a7-7a65-97df-5c6d08c7f0b9"), // 0693
	p("d5fd6afc-dc77-7838-a354-643f3dfdf5ad"), // 0694
	p("83bc644e-e657-7f4f-b3bd-e43b27ec6ddb"), // 0695
	p("c406dc0e-5766-7c7b-9a40-e75e4b9d070f"), // 0696
	p("1fba3a58-e58b-75ad-93e8-1283249e4a7a"), // 0697
	p("a2d4e44b-4d7d-70a0-a5dd-46247a00ce28"), // 0698
	p("eadc6110-33b4-75f5-a180-0edea8c04a3c"), // 0699
	// Variant IDs 0700-0709
	p("5e694fdc-93cc-7a74-89a4-8b4af8407233"), // 0700
	p("89d217fb-57ca-7e27-8b91-04008cfa9eeb"), // 0701
	p("a69aa2bf-ad35-7b20-a50a-2fbf177db381"), // 0702
	p("8c9d3cf4-ede6-78f8-9ea1-e6a5015202fa"), // 0703
	p("30fccfdb-603a-78b2-b8e0-f0ea11b27ed3"), // 0704
	p("d859bb66-aa05-744e-866d-db4958fdbbbe"), // 0705
	p("8128c5ef-ef38-7edb-b909-7b85f6c91971"), // 0706
	p("954e6fcb-54b5-7fa0-b054-f609be807cba"), // 0707
	p("009b309c-de54-7f3f-b385-ccf3eb1f5381"), // 0708
	p("60ec7529-5db2-7f08-b7d5-4ae310ca076e"), // 0709
	// Variant IDs 0710-0719
	p("56d8e9ee-379a-7e3c-8a72-7c2a21aab4c4"), // 0710
	p("c083f136-b940-7680-9c6f-ee695cdfb8bb"), // 0711
	p("cc25f357-29b3-77c9-a323-1baf0ff41ae9"), // 0712
	p("b7b1ef63-3250-75da-a6a5-c2b9ec26bd2b"), // 0713
	p("5b20bacf-4ef6-720e-b777-e475bd498410"), // 0714
	p("9ba88220-b7dc-7a65-a089-a8b28ac66db0"), // 0715
	p("d844c602-0db7-7691-ad3b-85fa39e88e64"), // 0716
	p("9d86110e-ee5b-7caf-847a-ff3d660b5e40"), // 0717
	p("6725b896-30e6-7650-9863-29dae216d116"), // 0718
	p("af8ae4fd-0ddd-7804-a63c-21e9a062cd4e"), // 0719
	// Variant IDs 0720-0729
	p("e2d890a9-474f-70a1-b177-172110552861"), // 0720
	p("15651fcd-9201-7539-99ff-9c685531ef7e"), // 0721
	p("dda8c929-e307-727b-8ed8-3dff05016147"), // 0722
	p("f6199b84-2d64-797f-8e37-c26ced78ac10"), // 0723
	p("f3c605ef-0dc8-7ba1-a655-df0484d28e66"), // 0724
	p("570cd40d-56c6-702d-bd1e-bd296f60e398"), // 0725
	p("c8b5ac24-7369-7f55-90f6-4c9b342fa421"), // 0726
	p("7fc8cab7-0d81-7881-8ba5-7c323288bfb7"), // 0727
	p("b68fcf1c-cf79-7b54-941e-9b3930959ac4"), // 0728
	p("8ee0338a-239a-75b2-a4c1-01f584cb27aa"), // 0729
	// Variant IDs 0730-0739
	p("2ec96ba9-9a44-7517-a048-f33a07c5fc4c"), // 0730
	p("18c308c2-638d-79ff-bd91-3050850e665e"), // 0731
	p("72c61582-580c-75ea-ba01-d87c0094e158"), // 0732
	p("15f9fa7b-c34f-78f1-bfed-92aee03b544d"), // 0733
	p("b40a6c80-0152-7df2-b326-46c8d9e6b0ab"), // 0734
	p("fdf8fbad-341d-7479-874e-6ead0f213553"), // 0735
	p("53b1979b-ed1f-755a-97b5-cd50ad94209d"), // 0736
	p("e362e439-df6c-77dc-ad89-afc86d10074f"), // 0737
	p("0d63bc99-fec5-7c30-8466-6af19f7d7a35"), // 0738
	p("ee589a3d-0193-7948-bddf-c6f83d0a27f7"), // 0739
	// Variant IDs 0740-0749
	p("196264fe-257b-7e28-879b-04432107b2bd"), // 0740
	p("295d6f09-0317-7442-83db-2e65d597790f"), // 0741
	p("5cd513ef-974f-7b38-952f-9d872b34031d"), // 0742
	p("5477b8eb-15d8-75d6-b6d0-57411be362fa"), // 0743
	p("cd00455a-8b5a-79d0-800f-1ae9f323f724"), // 0744
	p("8a16ebae-a736-7d71-af5b-e0ff87c54d4d"), // 0745
	p("de37340a-4c20-7e79-a669-877934ef1f98"), // 0746
	p("ffc49808-33d5-7c83-88d3-3ab29b8b0f1a"), // 0747
	p("1f1b1c64-f329-7f01-80b6-1ace82540263"), // 0748
	p("3cb3afb3-f87c-746e-9752-5fd6ee3cee87"), // 0749
	// Variant IDs 0750-0759
	p("d2eef538-b379-7ac1-acb5-05ee849e225e"), // 0750
	p("45f61d2e-65b2-7d17-9e08-310659bd4501"), // 0751
	p("28b1eab5-a718-7a9c-887d-a5999a0ea67f"), // 0752
	p("a718b5cf-97cc-73c7-9d88-5e24d73fc5a9"), // 0753
	p("70482fe0-23b8-7382-ba5b-fb009d859aa4"), // 0754
	p("7112339d-1c85-782f-b26b-d027d6172405"), // 0755
	p("7ab85ed5-5b57-7ae7-8b7b-11ca9664bcde"), // 0756
	p("c8020d91-ece8-7777-865e-3231d1c26201"), // 0757
	p("3fba3e8f-9b0b-77cb-b614-7b124acd9774"), // 0758
	p("e64baa52-13f6-749d-9352-00d212526236"), // 0759
	// Variant IDs 0760-0769
	p("1e423e97-412b-7c24-b655-493efe68ab81"), // 0760
	p("0bca2fc3-870f-780f-88f3-b72d3cc6cb1e"), // 0761
	p("4c0cede1-1f98-7915-bf08-463d07e1cd72"), // 0762
	p("94441191-1be0-717d-a9b5-845069854060"), // 0763
	p("f93b68ae-c287-707d-b44a-20de7ddc0542"), // 0764
	p("249d2e48-100d-7d54-b58d-5b37ce455953"), // 0765
	p("ded7b68b-eb04-7192-88fe-950eb92fb5a4"), // 0766
	p("f0734d0d-da75-7e2b-ba5a-6d27487e3868"), // 0767
	p("5f4b36c4-3dcf-722c-951c-737b778ccce3"), // 0768
	p("1f8bacd3-fc78-71b6-aa89-216fd963bf5b"), // 0769
	// Variant IDs 0770-0779
	p("aed60bce-35c6-7421-8348-63271d28f0a7"), // 0770
	p("86fd901f-c865-735a-972c-aa4fbd5ef69c"), // 0771
	p("2067cb5f-3ddd-71f5-867f-746f188fc4de"), // 0772
	p("2c2fbb6d-509e-7043-af70-15e2711ad624"), // 0773
	p("f8d80880-ff6a-7640-b6ab-fd07754d86f1"), // 0774
	p("88dbb2ef-9427-7e9f-bf1c-64e062808665"), // 0775
	p("f3f08531-17ee-7952-9c47-b235dde7e758"), // 0776
	p("4029f554-e0c2-7888-a995-06bbbd0c3a1e"), // 0777
	p("74dc1bc6-9667-723e-834a-8e06e1c36279"), // 0778
	p("6585b462-1afb-764c-b2bb-ef8b0c4c8d88"), // 0779
	// Variant IDs 0780-0789
	p("c46b7885-8437-7be9-b691-845399b89118"), // 0780
	p("98179ba8-fac8-7b94-af6e-97b91493a9d4"), // 0781
	p("67211aa5-63de-7ba8-8921-fa26cd783da0"), // 0782
	p("222bcb4c-7a6d-70a8-98f8-2e19389a0b10"), // 0783
	p("5fdcc486-c3b7-7a7e-ab58-3448d6613cde"), // 0784
	p("a803010a-2226-7c8e-b024-cd5e2ef6c125"), // 0785
	p("bd3160d6-3e16-7c6d-ab67-62ef26cae7c7"), // 0786
	p("460a98ca-cb38-725e-824a-5b8f9dba27a9"), // 0787
	p("ba664931-4a3f-767d-bd3d-d0550ba9d962"), // 0788
	p("b97bda42-9145-7aff-a02c-828a093337e7"), // 0789
	// Variant IDs 0790-0799
	p("b4b102c4-5731-743f-b7c1-21acb6e073b6"), // 0790
	p("06b9723b-dc7c-7cf2-9f15-cf07ac84bfbf"), // 0791
	p("8be9bfb2-44a2-7db0-98a1-99d34d73700a"), // 0792
	p("67ae5e2e-9da3-7e77-b3e7-b7bb5292c9c7"), // 0793
	p("628204ba-17f7-70db-8a6c-f82dd5068ea4"), // 0794
	p("338b8149-a3b6-72e5-ae00-7c61efdc2c9d"), // 0795
	p("8f75d36d-0308-791b-94f9-71c8181df7bb"), // 0796
	p("aac9025e-a50e-72e3-8281-45bfdf178cee"), // 0797
	p("bfd4fec0-78c4-7ddc-aa33-27b5cda44243"), // 0798
	p("13636b95-cf03-788f-8002-bb1c53ddd557"), // 0799
	// Variant IDs 0800-0809
	p("f0d74233-8349-748c-b2d7-f9ec7b7a5c7a"), // 0800
	p("5c5d886e-dac9-701e-b891-8a231b16fbbe"), // 0801
	p("5cf0cca0-911e-7e2f-8f0d-0781938660ad"), // 0802
	p("e528612a-68cf-78c3-8390-a0f982a2b11f"), // 0803
	p("f5596dc3-917e-7e6a-bc13-731b2946ca44"), // 0804
	p("05137035-02d4-7c90-ad79-00ca51e54b89"), // 0805
	p("9458fe5b-5141-7f50-a869-e7dc856ce680"), // 0806
	p("0cf5eb19-7a5b-7c6c-8ccc-20fca5e93d98"), // 0807
	p("736123cc-52a1-7765-ae60-d41f075861b1"), // 0808
	p("8e79b2fd-aaf3-7bf6-80ea-e23f67c27d0e"), // 0809
	// Variant IDs 0810-0819
	p("45488d69-0015-79af-a469-cf9cfe5a3d5f"), // 0810
	p("62eb277d-4721-7096-82c2-50b45e5f56a1"), // 0811
	p("567b0f56-8001-77c8-9085-67b93af80129"), // 0812
	p("80849960-8698-7bf0-9b9f-ebaf92cf7ddd"), // 0813
	p("6886aa91-d4bc-70d8-b06a-089c32cb01c9"), // 0814
	p("cce80d28-f759-7e9a-ae34-741f30975425"), // 0815
	p("6950dded-9e55-7fae-a72e-257b2f5a72c2"), // 0816
	p("a23bb636-b212-7979-a04f-ed4e0a6229c9"), // 0817
	p("65b77a21-695a-761c-a5bf-b1ae3f88a059"), // 0818
	p("6c6d2c16-0fc9-7a48-8fcd-4f700eb7d73c"), // 0819
	// Variant IDs 0820-0829
	p("92683f6b-0c18-71c4-b3a4-3913bc8bdd20"), // 0820
	p("7e294f4b-d9e1-7255-ab4b-96836f575aa5"), // 0821
	p("bad10ae3-c5e3-7226-a360-ac3ea769b4c1"), // 0822
	p("6b203a46-6fe6-74dc-9e17-ec908ef5008b"), // 0823
	p("8963d6ca-0e05-7f35-998e-81fed2f2a4a5"), // 0824
	p("2e4eaf73-2fd9-77af-b7e7-6adc6cb3b03e"), // 0825
	p("df214243-2ef9-7be7-ab80-a3723cb0a847"), // 0826
	p("754c884d-34c1-7a5f-b411-434ab1b2a5b9"), // 0827
	p("e8713e70-348a-7d7e-87ff-ce595a7ec74e"), // 0828
	p("9d25503c-1211-72a4-9d26-c5fa0f9e62a1"), // 0829
	// Variant IDs 0830-0839
	p("4ed6cee8-a6f6-7f58-95d9-399da703a0a5"), // 0830
	p("9df24e28-df95-75e1-aeef-cd8693ad554c"), // 0831
	p("554d37dc-1d0b-702a-af23-c6def9a0a985"), // 0832
	p("4feb27a6-5776-7971-a300-9d47e8168984"), // 0833
	p("42ecfa93-652b-7212-848a-b46a0f6b41a7"), // 0834
	p("474c79af-97d1-7f82-8c0f-d955d57518e7"), // 0835
	p("ed30d8b8-bbac-7fce-8fd5-741a1392ef8d"), // 0836
	p("7f1eb4ce-68c8-78e6-a9f8-993fb2ca6185"), // 0837
	p("156c458a-d3f9-7016-a3be-73e27530194c"), // 0838
	p("71ef0bb9-e163-77a3-9114-9871611a33e6"), // 0839
	// Variant IDs 0840-0849
	p("40713972-ced6-7cd7-bc24-e56f96a17c73"), // 0840
	p("1a70e5ee-203e-7b90-bcb8-ddd31767dd9c"), // 0841
	p("f3830d3b-2e82-7902-b0f2-7837254afbc6"), // 0842
	p("c61b7d40-7026-78be-ba04-95532e5018fe"), // 0843
	p("11158fec-52c2-7b51-a50e-78d52844805c"), // 0844
	p("2b9bf7b2-7024-76e6-aabc-4901e0a2d108"), // 0845
	p("2ce3f120-b6bd-7915-90e9-2bce2fbaa2a2"), // 0846
	p("80e39e88-6269-7daf-8c48-7056d242f561"), // 0847
	p("a241c2c8-e284-7d95-85d1-d103d5772588"), // 0848
	p("a9f982a4-d0ff-74aa-83f9-83e82c20e81b"), // 0849
	// Variant IDs 0850-0859
	p("c1b8da8e-6517-7a63-b08d-98551c6cb0ee"), // 0850
	p("c0211bc3-c3d7-7cbf-b3cc-801f6e8e2f9e"), // 0851
	p("efc9003b-868d-7227-b6a9-5af25fcf38c6"), // 0852
	p("5daed369-eeaa-7284-b865-37fe7e3b556d"), // 0853
	p("2a6904a0-141e-739a-99fe-5ae632249e60"), // 0854
	p("90349f08-e7d7-7bb1-8870-e3a9ab8d2a78"), // 0855
	p("82ebe8b1-0e03-7027-8e03-0ef64242cc55"), // 0856
	p("9da22637-dd28-798d-9742-db5cda77276e"), // 0857
	p("1f3c2eb1-e3c4-7df2-95db-eb7a2915c871"), // 0858
	p("ac9eb748-ae98-7154-9f6b-1aa80d680d15"), // 0859
	// Variant IDs 0860-0869
	p("f24b2d31-fe2a-7e26-95c7-76b5c494b714"), // 0860
	p("5a8c58cc-6060-746c-af21-03a9476231f7"), // 0861
	p("3208f572-ba74-7938-84f6-dd1584267605"), // 0862
	p("a81ad861-f70b-7b2c-8af2-7b8664ae743d"), // 0863
	p("7313e444-b9d9-761a-89dc-a7c26bd28579"), // 0864
	p("34b48372-1ab6-72f3-8ab9-046e10eac8d4"), // 0865
	p("690f957c-a519-700c-8505-b667fa5512f0"), // 0866
	p("ddfd00a7-8654-7a28-a4ea-b842695de0a1"), // 0867
	p("64cc6eec-3b84-7c3e-bbea-3a543ea974c9"), // 0868
	p("3dbccf78-cb8c-763a-9b86-869816a806cb"), // 0869
	// Variant IDs 0870-0879
	p("3cbdf3af-7497-7189-9429-9b7d670b3e6c"), // 0870
	p("e1df6658-947b-749d-a43f-bd6cbb7604e7"), // 0871
	p("dceb7ef3-4ca7-7e96-9abe-4b565670825a"), // 0872
	p("d5563a09-d3c8-714d-a6a3-27c08ad7c5f7"), // 0873
	p("21e952db-426c-756f-9f75-c5bbf4797826"), // 0874
	p("79430c4e-45fc-7638-9122-01152745a5ed"), // 0875
	p("22378ce5-897c-7db0-badb-86e77403a55a"), // 0876
	p("7e0514b8-ceae-754d-a1bd-04c823a1acdf"), // 0877
	p("e7c4bedd-1bc5-7e19-be8b-2cb479567d54"), // 0878
	p("25941690-0bb0-792c-b3a7-d867cebaf5cb"), // 0879
	// Variant IDs 0880-0889
	p("c3888312-100f-71a1-9c55-8d4e07a8e2d9"), // 0880
	p("96e257bb-4f7b-7ae5-a61d-9c1835d64853"), // 0881
	p("ea74b7fc-4a4e-7be8-a302-e40734fd3d11"), // 0882
	p("20b99fe6-b9b2-720e-97d1-f0965b1c041a"), // 0883
	p("44d88f93-3386-7cb8-a71c-673386baca48"), // 0884
	p("99e34e49-6e13-7e92-8084-0a65123dfdf6"), // 0885
	p("0415cc70-5911-700f-9ecc-94766804515b"), // 0886
	p("8c24144c-1fec-7940-a069-a4372bdc5e52"), // 0887
	p("bcfda18d-8cab-760e-ab74-f4672f00a850"), // 0888
	p("96ec84e7-72e2-7453-a6f5-baec81bbb69d"), // 0889
	// Variant IDs 0890-0899
	p("1a32f739-2af5-713a-9394-670e0b761e4e"), // 0890
	p("0329f9ab-9411-73f9-b7e5-3aac1e3c532a"), // 0891
	p("37008764-b904-7a54-83df-d9ede8978a7b"), // 0892
	p("0f976a51-6bde-7bac-abef-e67de9f89585"), // 0893
	p("4392cf97-548d-72e6-829e-b793d206b66b"), // 0894
	p("d4947cfb-a501-7473-a325-58610ab7b9ae"), // 0895
	p("d0cf41c7-ed25-7b2b-90d2-b5cf981b696d"), // 0896
	p("d56c8624-582e-7c35-bfcf-72cc4d010468"), // 0897
	p("c15d4769-b91c-764f-bb89-c80bacc3c882"), // 0898
	p("6a27fe2f-45cc-7543-9940-ad8ab6af31ba"), // 0899
	// Variant IDs 0900-0909
	p("bf96cb1c-065f-74ea-937b-d65c3b922b2b"), // 0900
	p("23789ba4-c427-7dbc-b7ba-866e371ecfe6"), // 0901
	p("f369beb6-286d-76bd-b2d9-087605ab3921"), // 0902
	p("9d0809f6-8747-76e7-931f-51d0a83dc10a"), // 0903
	p("b6ef344d-3a78-7749-8dfa-eb79dd7ac13a"), // 0904
	p("074c9da9-8867-796f-bad2-1dca5eae34c2"), // 0905
	p("b35db2e8-33cb-7e2d-8c1a-0a0610dc90cf"), // 0906
	p("eddd92de-2c0c-7f46-91db-d0992009e228"), // 0907
	p("dc5520ba-3fbd-79cb-a388-e88ea1e77e05"), // 0908
	p("866e1536-4a7b-7699-b55f-8827ce59fa6e"), // 0909
	// Variant IDs 0910-0919
	p("6b0b00ac-abf8-73d3-9196-f52545e27a99"), // 0910
	p("dd9c2e1e-2985-7c7c-bedb-0cee9f9ec789"), // 0911
	p("228e2dbf-7ca8-7873-8abd-124372f11388"), // 0912
	p("059f0cc0-54e2-74ca-823e-8bd98058dbdd"), // 0913
	p("4891222c-b1f9-7bcf-af24-6eb46b4612d8"), // 0914
	p("4ac4371c-51e9-7f94-9fdd-8fba432ea65d"), // 0915
	p("fe02a2a8-ec39-74cb-8143-a63d9fb67e40"), // 0916
	p("355df54e-4ab6-79aa-8f6a-67bcf8b28c93"), // 0917
	p("dc0b3b30-6bc8-75f9-96e5-99e09ba4985f"), // 0918
	p("f86ad6b5-8554-7326-9452-115a5f4d0647"), // 0919
	// Variant IDs 0920-0929
	p("80572353-f38d-745c-b3ba-cdb0debac3cc"), // 0920
	p("3c7e3b81-8e39-7878-995c-3957a2e22691"), // 0921
	p("cdab84f1-23b6-7349-bc8b-b63940dbcffb"), // 0922
	p("3614fa49-7db6-745a-b673-d7667f812de8"), // 0923
	p("4ab2c186-080d-7ec5-86a3-995165d4bdb2"), // 0924
	p("addc3f19-d0c9-7809-b0c2-60dc6c5bf6eb"), // 0925
	p("bde7a24b-b39a-7032-ad0e-4b2b02a93f95"), // 0926
	p("085fc6a8-30f7-732a-8b1b-6f1369bcf138"), // 0927
	p("d4a379bf-e801-72cf-af12-a80bf045ff15"), // 0928
	p("2a0c7352-9148-707f-bb9a-7959a17d348b"), // 0929
	// Variant IDs 0930-0939
	p("b4c8d3f3-0fbe-7ba6-ad63-31694ae05105"), // 0930
	p("e931d1d6-c483-7398-b67d-a918278d1128"), // 0931
	p("9572da6c-087c-7b72-bc94-9465d1490c15"), // 0932
	p("24ac5d30-cace-7186-8de9-0fbf9b81a34c"), // 0933
	p("441674e1-e9e8-7620-943d-c98cafeda988"), // 0934
	p("d1598e8b-ed84-7fa2-84de-ba35e6bd70b3"), // 0935
	p("731fe24c-f67b-7ffe-83c3-bef1607ccb41"), // 0936
	p("0864f465-83ae-7739-8490-690af0bfe9b7"), // 0937
	p("53a0b55d-38e4-7a02-bb79-5d2436ffe1f6"), // 0938
	p("e465e0e7-b12b-71b2-88c1-7dc2ded40c0c"), // 0939
	// Variant IDs 0940-0949
	p("af4d8513-7f9b-747f-8ac1-22e2978d49c3"), // 0940
	p("6e0c2e4a-f03c-7baf-ba41-88006621bafd"), // 0941
	p("2268763f-0e55-7863-ab86-7675f62e4707"), // 0942
	p("6b80f984-dd12-7150-9167-27afd69cb725"), // 0943
	p("0f90f48e-ceb7-7d34-b946-fd6a1bd9479b"), // 0944
	p("f56d5c65-9908-72b4-a522-fccab6daee86"), // 0945
	p("5c5ae307-056b-734e-adce-04eb3ddced22"), // 0946
	p("ae97295d-542b-7c33-b183-26c9451ad333"), // 0947
	p("b7e459b2-c01f-746e-9620-0f01ddd9dbe8"), // 0948
	p("74e00f5b-b41b-782b-99f3-0cae0bafeb99"), // 0949
	// Variant IDs 0950-0959
	p("94eaab5a-2cfc-7446-a8ed-87f1462b580b"), // 0950
	p("6729501f-680c-7264-8223-b9786aa29308"), // 0951
	p("3b7152f0-aa65-7f88-99b1-0250e675b857"), // 0952
	p("879e7465-c836-74a2-8edc-7d0d87f00545"), // 0953
	p("fd2b24c9-32d8-7461-ba76-6222ba9edd07"), // 0954
	p("55a00221-2c3f-7fc4-9c5e-37dd3a2fa930"), // 0955
	p("0ff63f5a-2ed5-7c14-acd2-ca6272ae7cbd"), // 0956
	p("47ee92a0-0e37-76a3-9509-5fc5f0541ca2"), // 0957
	p("8020a1c4-d5a7-7124-a42e-ebe9be94d63f"), // 0958
	p("c2cbc927-849b-7147-8921-bd3e31555107"), // 0959
	// Variant IDs 0960-0969
	p("03068548-d695-7ae0-9dab-4ff4f8bbc377"), // 0960
	p("1bb98a5f-67e3-7394-90b1-2b36bd948566"), // 0961
	p("e0168d32-2aa8-7ee0-a2af-46fcda7d0ab6"), // 0962
	p("3f1cad71-e087-7eb8-8d3f-f39795ad5ab8"), // 0963
	p("6039d076-3785-7eda-be13-3a61e69b99c3"), // 0964
	p("c4f30871-322f-7ea4-9949-c2b6e9f6c6bc"), // 0965
	p("349c9fe8-1244-7816-bc7c-9e41ec10fcfa"), // 0966
	p("6faf76b4-cf8c-719e-8b35-22110719161f"), // 0967
	p("242cfeb2-84d2-7e3f-959f-bc4f875b074d"), // 0968
	p("d3d81c62-4838-7658-85bc-64d5cc5d7752"), // 0969
	// Variant IDs 0970-0979
	p("4743df05-1f49-7b1e-89d3-0241640c9c8c"), // 0970
	p("829017ee-ffc9-76eb-a62e-410c614093e1"), // 0971
	p("cb81ffa9-37b6-7a2f-aaf6-6987d8d7dbe6"), // 0972
	p("ba37bcf4-e639-7b91-977d-caffa40105d2"), // 0973
	p("a60946c8-4cf9-72f4-a4ce-11e3ae68eaf0"), // 0974
	p("3c5ed3da-3f3d-7108-841a-213a6a92958e"), // 0975
	p("98b677c2-f8b7-711e-9d6b-c0bd39150056"), // 0976
	p("43936341-bbdd-7fc8-b318-6470d80b3ba0"), // 0977
	p("ebc4bd7e-1d88-73c2-a2b1-c77c838823dc"), // 0978
	p("5dbfd733-162d-791b-9225-fe05a52ec67e"), // 0979
	// Variant IDs 0980-0989
	p("773c10c2-318d-7094-8a24-a3f776506e9e"), // 0980
	p("8daab9e7-1b9c-7392-8d26-9edfdccec40d"), // 0981
	p("dcfa3c8c-1c4a-7a57-a1a1-02b0bae01f93"), // 0982
	p("02ceda64-7aa1-796b-9582-450c8e8d275a"), // 0983
	p("f7a3e974-dd6e-75ff-941d-5a50d4e2319c"), // 0984
	p("35fa8519-9d48-7f67-8fb9-222ff8c76e78"), // 0985
	p("575c62fc-dbbd-79b5-accc-f5ad835563eb"), // 0986
	p("4b32a807-bdcd-7d36-906e-cdeeeaccdbd2"), // 0987
	p("0877900f-844c-7cf4-83dd-55b6d28c8978"), // 0988
	p("7b495b21-a688-7d0a-93ca-f36cb26b7351"), // 0989
	// Variant IDs 0990-0999
	p("8125d381-ab79-7973-8c0b-b824865aadf7"), // 0990
	p("cdff3786-a82c-70d2-a586-7b4f08a7946d"), // 0991
	p("59bd1c93-36a0-7512-b382-43896684e16a"), // 0992
	p("27a258b2-e08e-7fe8-848e-2631d08e91dc"), // 0993
	p("1455dc90-c65c-7bec-b580-19c2ab653170"), // 0994
	p("7bd16444-bc33-7ec0-bc28-bd0d09bc1054"), // 0995
	p("0118f441-2be2-76b7-8169-84683964ae9e"), // 0996
	p("ec9e6884-e1f9-7d97-a85d-0d9f9e86d855"), // 0997
	p("bd241ae0-7d30-7353-b5ce-81dd7c2caa78"), // 0998
	p("6d492502-a5ad-724f-a91a-5725f9d81cc8"), // 0999
	// Variant IDs 1000-1009
	p("8e2ef63f-64d6-711f-bf59-67a6bc8f5e3a"), // 1000
	p("73c8f3ca-cfaa-7370-91ed-ee698d28e1bf"), // 1001
	p("cb13607a-a295-7c31-8202-0ad733a33523"), // 1002
	p("0e6b183b-d4a5-7bd4-a408-569d31cfb08e"), // 1003
	p("94c40ee1-5309-706e-b9f7-9a16046a8d0f"), // 1004
	p("e3689352-9d0c-707d-b6d2-c09f4b4986a0"), // 1005
	p("5e0fc02f-561a-7538-802f-9add2676c23a"), // 1006
	p("bc6fa37c-8cad-7936-9dd6-880bcb57b383"), // 1007
	p("cbb61ccf-f357-78a9-acae-61942720f17e"), // 1008
	p("42275b40-fd6e-75fe-927e-92bd192b5c1e"), // 1009
	// Variant IDs 1010-1019
	p("bfeb6531-94ae-79dc-8d48-3d91039b8b6b"), // 1010
	p("20821291-aa9d-7983-bbd7-ec2c83244171"), // 1011
	p("002322cf-e791-79ba-a31e-3a93ce4a5688"), // 1012
	p("83c7c3ee-39ea-7207-8e0d-fdf9f60ca395"), // 1013
	p("755e8cd6-34eb-7b63-a5fb-f0199e7ff705"), // 1014
	p("99ba1633-3240-7439-8ecb-e0df9c81ed2d"), // 1015
	p("ffa9ae8e-2302-7bc9-b6e7-ebd0707a63aa"), // 1016
	p("ad33b562-82f0-7faa-b188-f4996c94be14"), // 1017
	p("c742d0a2-ec76-7cdc-8227-9fb38bd5cb6a"), // 1018
	p("42eb1cbf-084c-7d2e-8528-bf5ee4d278d4"), // 1019
	// Variant IDs 1020-1029
	p("6305970f-1fc7-79f9-9d08-48505307dc50"), // 1020
	p("1f902dcf-7b23-7665-aa30-b4a117a83cbf"), // 1021
	p("74da57a4-f3d3-7c84-bd81-0dc62ce3f815"), // 1022
	p("e2156533-9d4c-71e5-96bf-594ee253b384"), // 1023
	p("fb45a1eb-f4c2-7d29-850e-596da9b5083d"), // 1024
	p("480a2b47-0f06-733c-9689-449d70ef4fb0"), // 1025
	p("6e282dc6-d9eb-7f37-a702-bccf2e165868"), // 1026
	p("cb68f5cd-1358-7f26-932e-01744399215e"), // 1027
	p("14f4884c-735a-7f0b-a1b4-954aaec9c33b"), // 1028
	p("7613206d-80a7-74ab-8fab-2efbe1eac648"), // 1029
	// Variant IDs 1030-1039
	p("21d07868-a0db-7715-ab01-a3a2627718b4"), // 1030
	p("1470aae1-8a0f-7f1e-bf5b-b9649cd3953d"), // 1031
	p("d267f471-6647-7308-8621-37483ca91e09"), // 1032
	p("62044327-6ba2-7023-85b3-f3ec7ce64f90"), // 1033
	p("e557688f-dd08-737b-9bf4-46efef80d9c3"), // 1034
	p("a1d4302c-074f-7805-a882-3263fcc6cf37"), // 1035
	p("37dcaf7b-3ba9-7c5e-9bd5-4c7e3abbcdda"), // 1036
	p("a768f64b-be04-732b-aa16-6d67b4aae4a2"), // 1037
	p("86731fa7-7797-7f61-adbf-531a314bda82"), // 1038
	p("4dfc62f6-629c-72b6-b1ec-8c094072499c"), // 1039
	// Variant IDs 1040-1049
	p("abcdf2e0-a984-7a7e-90fa-82f5f698d209"), // 1040
	p("3c26164b-cfa7-75b5-9316-9ce56c4424ad"), // 1041
	p("a3d55d6d-f800-79d9-96fe-33d2fe37055c"), // 1042
	p("19f2afaf-5a6f-75b2-b4f7-938cc12d4583"), // 1043
	p("72dec2e5-19a3-751a-a63d-01aa10af6414"), // 1044
	p("636aa770-dfb9-7d6f-a572-8987d312d766"), // 1045
	p("6e4084db-bb0c-7bf9-b250-3b30a6b71fe5"), // 1046
	p("a4f1f48c-a805-79b5-96a5-086568cd633a"), // 1047
	p("0a437487-9d49-742a-b21d-c4e95040e442"), // 1048
	p("fbaccfe5-8f0e-7e3f-9bf1-5f01374ddd4d"), // 1049
	// Variant IDs 1050-1059
	p("624b1009-f90e-7c11-b3a7-b65b3445e6b6"), // 1050
	p("a503b3b9-fac3-7b9d-9211-272ee995e07c"), // 1051
	p("235d4f26-c922-78ad-940f-556dd7616151"), // 1052
	p("8fc9789b-683e-75d1-9cf8-e7336703c583"), // 1053
	p("c6e693fc-bdd0-7de1-b23f-20b9a5e2c5ea"), // 1054
	p("da06699e-2c51-7e62-a6ca-3782c9e611b0"), // 1055
	p("75a0fde0-b52e-7c90-b274-aae5f0f4adb1"), // 1056
	p("41a4c496-d28c-79f8-81c7-f6046583e157"), // 1057
	p("6865da26-3c43-7a4c-bfe0-a4ae3b6575f0"), // 1058
	p("c2200c23-433f-71de-bd29-39a0e24e1daf"), // 1059
	// Variant IDs 1060-1069
	p("9db62724-7b24-7449-9182-5c071e409ff0"), // 1060
	p("751e5fdf-9d6f-780d-b384-acc24470c0d9"), // 1061
	p("9f22f193-7de6-7e68-afff-06755aa8b297"), // 1062
	p("19838072-24e3-7278-94f4-5fea69aa913e"), // 1063
	p("0094a6a5-bb99-7203-95d0-a6dc35c764f4"), // 1064
	p("7c392f67-69d8-7274-8ce1-f7f8b40f88da"), // 1065
	p("cdddc76e-f9c9-7782-aae9-aaf516a49eac"), // 1066
	p("1721077d-a095-7b5f-858e-5db0c16f089c"), // 1067
	p("7c6d43e1-e141-7e5a-b36b-39c068747cb7"), // 1068
	p("8131212a-ca7e-7df2-88a5-81afc7361235"), // 1069
	// Variant IDs 1070-1079
	p("6194ffcc-09f6-71df-b1e8-be3722cea32d"), // 1070
	p("b59f11b4-c786-7177-b066-fd167ee681d5"), // 1071
	p("e601aa12-3f50-7e2c-8061-d783d35dbadf"), // 1072
	p("f9672b3d-ebce-78c5-a366-582a9046884f"), // 1073
	p("6c18a8a3-16de-74a5-8cb7-1af8db3fab50"), // 1074
	p("3b8666b4-f08a-7676-b95b-0b0d58bd5066"), // 1075
	p("eb8557f9-ffbf-7b06-8476-0cd96dd4ca35"), // 1076
	p("35bf3189-1f25-73f7-bde4-60341ccf2a6a"), // 1077
	p("4fbba928-1a19-70d9-8afd-2e5fdd81d8aa"), // 1078
	p("065ec9b4-98bb-7e9c-8b73-f70fb24dc84a"), // 1079
	// Variant IDs 1080-1089
	p("850960e1-7526-7a86-b992-8df56ce45330"), // 1080
	p("f23e87b3-c284-779c-a3c4-0c77a1cbe7bf"), // 1081
	p("25b79340-f17b-7d34-a86e-ed2e115a3bd8"), // 1082
	p("110cb5a1-57dd-7c63-a3f5-0a34ec49c608"), // 1083
	p("98a048bd-514c-70c7-aa92-b7a5ba264436"), // 1084
	p("f133aee6-765b-784f-b68c-9c08cd3d2259"), // 1085
	p("c8b807cb-4349-72ef-8c57-49d2b5e1ba3b"), // 1086
	p("54b34f66-f1fa-7389-8cdd-a11ffbce74e7"), // 1087
	p("64411dfc-f1f2-7d63-9bf8-f3fd27372e52"), // 1088
	p("c101e0a1-e9fc-711d-9059-1377db470e63"), // 1089
	// Variant IDs 1090-1099
	p("e8112162-11c5-7fe7-907c-53000535452c"), // 1090
	p("17e0792b-e50b-794b-a09a-d1ada9c38bb6"), // 1091
	p("f956d891-0405-75d6-b7f1-e7cbc91b18ca"), // 1092
	p("3316af0e-e575-750a-9912-96930cd30f24"), // 1093
	p("36e6abd6-5844-7b1c-ad4d-f1ef7e681d14"), // 1094
	p("63d4526d-8412-7388-8306-9f7cce0adc37"), // 1095
	p("a5fc73dd-6896-7878-a5ec-86948ca0f730"), // 1096
	p("eed9573e-af18-7aca-bc4d-079d7a9a02ac"), // 1097
	p("c5a0b5c2-c657-75d4-ba54-95e1c058a45a"), // 1098
	p("b3b163d4-ea0a-7187-a9af-217ebbdbbf5c"), // 1099
	// Variant IDs 1100-1109
	p("205f145b-c32f-7540-a0e0-71f80b50991e"), // 1100
	p("411b16a5-f643-73be-8477-bc9179cc840b"), // 1101
	p("9acfda1d-7058-74b2-ad16-5542b510c21b"), // 1102
	p("a7805fd5-f4c0-7131-9047-2915259668be"), // 1103
	p("f96e4652-25e3-7cca-8660-ea38a84ed2fb"), // 1104
	p("b8279087-ba2e-7536-992b-c738a02f3aca"), // 1105
	p("31c265d6-d173-7820-80fc-7099dc2efff9"), // 1106
	p("ccb54242-7a62-7a70-bbf6-05183579d752"), // 1107
	p("78843516-5e30-729b-ad73-8a707fad67ec"), // 1108
	p("eb8cef8e-dbf9-72d4-ad3c-b689b05a62ea"), // 1109
	// Variant IDs 1110-1119
	p("412d7530-d056-70bf-ab42-f18936cdae82"), // 1110
	p("65b65990-e239-7615-b13d-e90e31b7f4de"), // 1111
	p("649c80af-06fc-7a96-93ee-006320ea11a7"), // 1112
	p("84e03672-dc32-70a6-9e42-f65a363e0f3d"), // 1113
	p("1fc062dd-bebf-71b1-9d51-82bd722a7a4f"), // 1114
	p("9e99ea6b-309e-72ee-b036-b9b4786cfafd"), // 1115
	p("6ca02678-c6b4-7873-b5d2-f65bb41ae8bc"), // 1116
	p("06f311df-e149-7f5a-a8e0-01c066ec87d3"), // 1117
	p("465582b1-e2bf-7d6d-8714-e327e6c0a129"), // 1118
	p("4a509e2b-3b3a-7afc-af30-49819d1865db"), // 1119
	// Variant IDs 1120-1129
	p("4e8cd66f-8a88-7097-acdf-5abbd78a9df4"), // 1120
	p("077aa2f2-b9b0-7ea1-94ec-4ea2781d2517"), // 1121
	p("c34b1669-aeb3-7396-892e-a57e33fb551e"), // 1122
	p("3d3d8e9c-5f21-7212-960e-e21e5a884e2f"), // 1123
	p("0af5cbbf-ff97-7f43-a8a6-01bb812132a2"), // 1124
	p("01ed4805-3049-75b0-8c15-4ab595424f6c"), // 1125
	p("b4f7d69d-3c89-727b-9f85-25dcbf62a7cc"), // 1126
	p("a1b973c7-0368-774c-8f8f-f804984fc228"), // 1127
	p("45241fa4-960a-7a26-8c97-ea76a977554a"), // 1128
	p("f698ccda-3c9c-709c-b8b5-6459976dc0c6"), // 1129
	// Variant IDs 1130-1139
	p("3d547aa9-2d03-79f0-908a-b67903250da6"), // 1130
	p("a3a80559-221f-71ee-a9d1-84bb0247273e"), // 1131
	p("9033b8d0-a418-777e-87b7-ed3d8a6c2731"), // 1132
	p("8ebc8dca-9913-7b75-b00d-b4ae8d90af2c"), // 1133
	p("4f51bec1-5481-73f0-9267-5f5805c96382"), // 1134
	p("c1f4773e-0079-7a5b-9014-3e36e1400338"), // 1135
	p("b80a4fb6-d222-73cf-a021-8fcd7406bf58"), // 1136
	p("9356de53-ff5e-7b03-a775-4a0bf69e7c37"), // 1137
	p("f0679cd1-efd1-7c89-9f80-d1f4a56ba807"), // 1138
	p("3b7da337-7462-7bfa-8976-3a14cbd13dc2"), // 1139
	// Variant IDs 1140-1149
	p("7a39459a-d5bc-76f0-bb40-0c5efae8f30c"), // 1140
	p("d1dcec33-8b97-762d-a463-6f1cd1b467fd"), // 1141
	p("6531c00f-709a-738c-ab5e-4a04b4214210"), // 1142
	p("231e0ac4-84a5-7475-9ade-654f2bcaa288"), // 1143
	p("33dc1da3-2aa9-72be-bdab-8d114734051a"), // 1144
	p("2bb6d43c-d567-7ba2-b4ed-169989c7fc6b"), // 1145
	p("1ed41ed0-0795-7f4b-9f7b-fed8029b93d0"), // 1146
	p("1d0b382c-c6dd-7466-987d-41d6e933cd56"), // 1147
	p("58d89be8-27ac-72e0-acff-cdfd9d27cdf5"), // 1148
	p("3ee0c60f-bb2a-74ef-94ee-58ff4f13c583"), // 1149
	// Variant IDs 1150-1159
	p("4981bf01-e725-727e-af73-64391adfec10"), // 1150
	p("0410e30e-febc-78b1-8227-929b142d75fe"), // 1151
	p("3c4920b1-c7a2-7dee-aa2e-58f984c1292a"), // 1152
	p("e7bbaebc-d6eb-7bab-bfb8-c6f50d2a39f1"), // 1153
	p("e17fbad7-b65f-7af3-a794-010f415d359f"), // 1154
	p("25fb6bf6-8b4c-7708-8a23-597f831213e3"), // 1155
	p("f5a798e6-4ec7-783a-bd82-82118b446c4a"), // 1156
	p("228073e5-2964-708d-9f6c-80052f0c3a81"), // 1157
	p("97b4d020-ea4b-7770-8209-001b157c56da"), // 1158
	p("3d56b686-154c-7155-a45b-aaa1049d0114"), // 1159
	// Variant IDs 1160-1169
	p("815fa117-be0d-719a-a08f-1489771fedf4"), // 1160
	p("f8d4dfac-6d30-706d-99ab-4d8d495ea0ac"), // 1161
	p("8974e35a-44d0-7fb1-9b61-da3eb858e890"), // 1162
	p("7417dbb6-f127-7dc8-be11-277fa467badc"), // 1163
	p("4bc399db-a8d6-7d8f-b5e6-3b2397960fdb"), // 1164
	p("3b2fe6aa-bbc1-7a1a-b894-dcd05989b943"), // 1165
	p("2f93a003-99c7-7fdc-82a1-5dee06e2f975"), // 1166
	p("45d1d138-4064-74ee-967e-1c5e1b592f24"), // 1167
	p("484f3c0a-c544-71b4-a660-3c4781b13522"), // 1168
	p("adff8011-f630-7d22-9e7d-1e72cfdabf8c"), // 1169
	// Variant IDs 1170-1179
	p("3480332d-c0dd-7a52-a3f0-81ab5fee251b"), // 1170
	p("75fb945e-ba39-7b4b-a39f-c82a5ae1c328"), // 1171
	p("e560e5c8-ab83-7e4e-be4f-9ae2bd9a4be2"), // 1172
	p("175c3236-b198-7077-a392-26d0fae76386"), // 1173
	p("3f216239-5b6c-7a40-8f21-68906a160fad"), // 1174
	p("82e4112c-b22b-7ab9-8536-e806f0c9da2d"), // 1175
	p("6440b41e-42bd-78a8-949b-0377a3f99761"), // 1176
	p("7305343a-1bf6-71d9-8817-b8b9310268b6"), // 1177
	p("850e358a-0054-7acd-8624-cbc6d6f7d158"), // 1178
	p("77399229-039b-74fa-b4e2-caeff7a3efdd"), // 1179
	// Variant IDs 1180-1189
	p("f2f75fa0-1878-72ff-8c9e-6225c5ccecc1"), // 1180
	p("8b797474-24df-7d69-8d60-28b3ea8dbbdf"), // 1181
	p("4a1f3b36-ea66-7947-8178-fb453a654b83"), // 1182
	p("cdb8736e-059d-73a5-ad92-e8690f2d2d63"), // 1183
	p("e26cb924-65d0-77d7-9d1e-e686a3e916f2"), // 1184
	p("463c5d4d-299f-7e0b-bf24-ca094a326fcc"), // 1185
	p("ccd0b313-a3ea-7ad5-b393-13d849298011"), // 1186
	p("89f52aef-b9e7-7088-aec7-529996d018a6"), // 1187
	p("1704ea64-9378-7036-8fcf-c5e7e4c2ef0c"), // 1188
	p("03b2e967-7ccd-745b-9afb-5d57a35a1115"), // 1189
	// Variant IDs 1190-1199
	p("baade1ed-dc41-74b9-9933-356bf87a49d6"), // 1190
	p("ffd8e40d-18b6-77a4-9af9-c0e59bb2c116"), // 1191
	p("4ddee63a-0d9c-7aa4-8c30-29ad00d5d3fb"), // 1192
	p("cc70e5af-8aaa-7ec6-9dfb-3f2c570adf39"), // 1193
	p("c90f37b6-3c83-7069-b33b-fb8fd1e06328"), // 1194
	p("fa65cc5b-cd92-729e-acea-eaf1fb960bd2"), // 1195
	p("4359ca0a-9ae7-722d-ad8c-d0e98469a95c"), // 1196
	p("0c7af706-3aea-7a66-938c-4fcbc27fb7b9"), // 1197
	p("608ca3ee-355d-73ff-ad1d-773666373fe4"), // 1198
	p("271a555b-ebb0-7c88-b287-574c42506cdc"), // 1199
}

// ═══════════════════════════════════════════════════════════════════════
//  Carts (cart-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	CartAdminID  = p("019d90d3-68df-7e0f-ae48-ae17bc833567")
	CartStaffID  = p("019d90d3-68df-7e10-ba9f-83ea27fe86d9")
	CartNormalID = p("019d90d3-68df-7e11-8102-5ced1ca348ca")

	// Backward-compatible alias for old seed references.
	CartModeratorID = CartStaffID
)

// ═══════════════════════════════════════════════════════════════════════
//  Orders (order-service)
// ═══════════════════════════════════════════════════════════════════════

var OrderIDs = [13]uuid.UUID{
	p("019d90d3-68df-7e12-bea6-a3d30b6807f1"), // 0
	p("019d90d3-68df-7e13-8be4-bb635afaf88b"), // 1
	p("019d90d3-68df-7e14-8ed9-804cdeb600fe"), // 2
	p("019d90d3-68df-7e15-a9c2-e7eb5f5378e9"), // 3
	p("019d90d3-68df-7e16-87a9-54bbd367625c"), // 4
	p("019d90d3-68e0-76f7-aad3-bd32f44716bf"), // 5
	p("019d90d3-68e0-76f8-bc6b-eeb181729334"), // 6
	p("019d90d3-68e0-76f9-ac5d-971712bd1f4e"), // 7
	p("019d90d3-68e0-76fa-b234-a6a2240df4d7"), // 8
	p("019d90d3-68e0-76fb-8f37-27570a8a415e"), // 9
	p("019d90d3-68e0-76fc-b539-9f620c3c7f02"), // 10
	p("019d90d3-68e0-76fd-83f0-4a0676147615"), // 11
	p("019d90d3-68e0-76fe-92e0-e6174709dd73"), // 12
}

// ═══════════════════════════════════════════════════════════════════════
//  Order idempotency keys (1 per order)
// ═══════════════════════════════════════════════════════════════════════

var OrderIdempotencyKeys = DeterministicV7Slice("order.idempotency_keys", 13)

// ═══════════════════════════════════════════════════════════════════════
//  Order items, payments, shipments, status histories, relations
// ═══════════════════════════════════════════════════════════════════════

var (
	OrderItemIDs          = DeterministicV7Slice("order.order_items", 64)
	PaymentIDs            = DeterministicV7Slice("order.payments", 13)
	ShipmentIDs           = DeterministicV7Slice("order.shipments", 13)
	OrderStatusHistoryIDs = DeterministicV7Slice("order.status_histories", 256)
	OrderRelationIDs      = DeterministicV7Slice("order.relations", 16)
)

// ═══════════════════════════════════════════════════════════════════════
//  Return requests (order-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	ReturnRequestIDs     = DeterministicV7Slice("order.return_requests", 3)
	ReturnRequestItemIDs = DeterministicV7Slice("order.return_request_items", 16)
)

// ═══════════════════════════════════════════════════════════════════════
//  Permissions (auth-service)
// ═══════════════════════════════════════════════════════════════════════

var PermissionIDs = DeterministicV7Slice("auth.permissions", 128)

// ═══════════════════════════════════════════════════════════════════════
//  Product domain — reviews, promotions, stock movements, flash sales,
//  bulk discount tiers
// ═══════════════════════════════════════════════════════════════════════

var (
	ReviewIDs           = DeterministicV7Slice("product.reviews", 16)
	PromotionIDs        = DeterministicV7Slice("product.promotions", 16)
	StockMovementIDs    = DeterministicV7Slice("product.stock_movements", 1200)
	FlashSaleIDs        = DeterministicV7Slice("product.flash_sales", 8)
	FlashSaleItemIDs    = DeterministicV7Slice("product.flash_sale_items", 16)
	BulkDiscountTierIDs = DeterministicV7Slice("product.bulk_discount_tiers", 16)
)

// ═══════════════════════════════════════════════════════════════════════
//  Address-service — shipping providers, provider location mappings
// ═══════════════════════════════════════════════════════════════════════

var (
	ShippingProviderGHNID  = DeterministicV7("address.shipping_providers", 0)
	ShippingProviderGHTKID = DeterministicV7("address.shipping_providers", 1)
)
