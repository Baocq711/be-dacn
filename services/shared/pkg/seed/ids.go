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
//  Categories (product-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	CatElectronicsID = p("019d90d3-68d4-7a4f-b0c9-53e0f8128558")
	CatPhonesID      = p("019d90d3-68d5-7311-8acc-7e4c15e7ea11")
	CatLaptopsID     = p("019d90d3-68d5-7312-9471-432155a88311")
	CatTabletsID     = p("019d90d3-68d5-7313-9785-e74f5a4dde54")
	CatClothingID    = p("019d90d3-68d5-7314-9967-4f948375bd39")
	CatMenID         = p("019d90d3-68d5-7315-91f9-eabe791a3ec5")
	CatWomenID       = p("019d90d3-68d5-7316-a38c-01d5107b5590")
	CatShoesID       = p("019d90d3-68d5-7317-9785-b665e0755b96")
	CatAccessoriesID = p("019d90d3-68d5-7318-84f1-e85cb20b8399")
	CatHomeID        = p("019d90d3-68d5-7319-9e56-3d82d858fa99")
)

// ═══════════════════════════════════════════════════════════════════════
//  Tags (product-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	TagNewArrivalID   = p("019d90d3-68d5-731a-a6ef-ea23212de455")
	TagBestSellerID   = p("019d90d3-68d5-731b-8081-e291fdc2a5e0")
	TagSaleID         = p("019d90d3-68d5-731c-9f13-444568b6730c")
	TagLimitedID      = p("019d90d3-68d5-7b2e-b8d5-e98cb4767536")
	TagEcoFriendlyID  = p("019d90d3-68d5-7b2f-9d17-d3b933f05d5a")
	TagPremiumID      = p("019d90d3-68d5-7b30-a0a2-54730aab0603")
	TagTrendingID     = p("019d90d3-68d5-7b31-bc7b-3f9af0e617a0")
	TagGiftIdeaID     = p("019d90d3-68d5-7b32-aa68-e3e42b0092b5")
	TagClearanceID    = p("019d90d3-68d5-7b33-b6ba-a9182f674975")
	TagSeasonalID     = p("019d90d3-68d5-7b34-8552-151a45dbfd31")
	TagFreeShippingID = p("019d90d3-68d5-7b35-9038-d71ad5890e6b")
	TagTopRatedID     = p("019d90d3-68d5-7b36-8f3c-63642249d0b3")
)

// ═══════════════════════════════════════════════════════════════════════
//  Products (product-service) — 55 products
// ═══════════════════════════════════════════════════════════════════════

var ProductIDs = [55]uuid.UUID{
	p("019d90d3-68d5-7b37-bb5e-3270b24f0442"), // 0  — iPhone 16 Pro Max
	p("019d90d3-68d5-7b38-8351-bfb1cedf5be6"), // 1  — iPhone 16
	p("019d90d3-68d5-7b39-8a9e-d2ab77944391"), // 2  — Samsung Galaxy S25 Ultra
	p("019d90d3-68d5-7b3a-85c2-a0aae8137d44"), // 3  — Samsung Galaxy S25
	p("019d90d3-68d6-740c-91e8-675c08f8608b"), // 4  — Xiaomi 15 Pro
	p("019d90d3-68d6-740d-aec4-949dd1c52ecf"), // 5  — Google Pixel 9 Pro
	p("019d90d3-68d6-740e-9c3c-dda448792191"), // 6  — OPPO Find X8
	p("019d90d3-68d6-740f-b92e-d468aab332e4"), // 7  — MacBook Pro 16 M4
	p("019d90d3-68d6-7410-9fa9-ce3a084dc933"), // 8  — MacBook Air 15 M4
	p("019d90d3-68d6-7411-bc14-61b539c302ef"), // 9  — Dell XPS 16
	p("019d90d3-68d6-7412-a0d0-3ce5fc0e55f5"), // 10 — ASUS ROG Zephyrus G16
	p("019d90d3-68d6-7413-8f34-279412c1d738"), // 11 — Lenovo ThinkPad X1 Carbon
	p("019d90d3-68d6-7414-b3fb-1eb0aa7e84c8"), // 12 — HP Spectre x360
	p("019d90d3-68d6-7415-8f9d-bc2b17b5f383"), // 13 — iPad Pro M4
	p("019d90d3-68d6-7416-95a1-a4e6dd732439"), // 14 — iPad Air M3
	p("019d90d3-68d6-7417-b79f-25768876a066"), // 15 — Samsung Galaxy Tab S10
	p("019d90d3-68d6-7418-a584-1bad108b1ac9"), // 16 — Áo thun nam basic
	p("019d90d3-68d6-7c2f-bc93-a0fd9101cdd3"), // 17 — Áo polo nam
	p("019d90d3-68d6-7c30-be9b-5dfcee8048b1"), // 18 — Áo sơ mi nam Oxford
	p("019d90d3-68d6-7c31-940c-c446c454d957"), // 19 — Quần jean nam slim fit
	p("019d90d3-68d6-7c32-a8d1-350333f9d420"), // 20 — Quần kaki nam
	p("019d90d3-68d6-7c33-a924-12b659cacfad"), // 21 — Áo hoodie nam
	p("019d90d3-68d6-7c34-8790-5cb828bac739"), // 22 — Áo khoác bomber nam
	p("019d90d3-68d6-7c35-bb76-49955a70b510"), // 23 — Đầm nữ midi
	p("019d90d3-68d6-7c36-916d-b7ac451adb4b"), // 24 — Áo blouse nữ
	p("019d90d3-68d6-7c37-9f45-63a51408704a"), // 25 — Chân váy nữ A-line
	p("019d90d3-68d6-7c38-9428-4b6204eca27c"), // 26 — Quần culottes nữ
	p("019d90d3-68d6-7c39-972b-9f96cca9c8b6"), // 27 — Áo thun nữ crop top
	p("019d90d3-68d6-7c3a-8f0d-3db3441ea589"), // 28 — Áo len nữ cổ lọ
	p("019d90d3-68d7-7522-a2c2-edb1334d71d3"), // 29 — Áo khoác dạ nữ
	p("019d90d3-68d7-7523-8a21-da4a9c263fac"), // 30 — Giày chạy bộ Nike
	p("019d90d3-68d7-7524-80bd-3b5356de11ea"), // 31 — Giày sneaker Adidas
	p("019d90d3-68d7-7525-b5bf-b216d3d0d622"), // 32 — Giày da nam Oxford
	p("019d90d3-68d7-7526-a7a7-e3735b5fed5b"), // 33 — Giày cao gót nữ
	p("019d90d3-68d7-7527-8e1c-4aea7ab66b96"), // 34 — Dép sandal nữ
	p("019d90d3-68d7-7528-b491-7965588ff006"), // 35 — Giày boot nam
	p("019d90d3-68d7-7529-8fb0-7ebed5285f8e"), // 36 — Balo laptop
	p("019d90d3-68d7-752a-9329-7e647325919f"), // 37 — Túi tote nữ
	p("019d90d3-68d7-752b-8abd-8f904e3b3679"), // 38 — Ví da nam
	p("019d90d3-68d7-752c-8146-71a800186ff2"), // 39 — Kính mát unisex
	p("019d90d3-68d7-752d-ab86-4050e91a62dd"), // 40 — Đồng hồ thông minh
	p("019d90d3-68d7-7d33-8bd3-ff3324610967"), // 41 — Tai nghe Bluetooth
	p("019d90d3-68d7-7d34-92bd-fbc2b8fac7e3"), // 42 — Sạc dự phòng 20000mAh
	p("019d90d3-68d7-7d35-9bd7-9b1a53c02233"), // 43 — Ốp lưng iPhone
	p("019d90d3-68d7-7d36-958f-938b757d8d21"), // 44 — Bàn phím cơ
	p("019d90d3-68d7-7d37-bf71-6e9fc00d16a8"), // 45 — Chuột gaming
	p("019d90d3-68d7-7d38-80fb-8c607d9fbf52"), // 46 — Nệm cao su thiên nhiên
	p("019d90d3-68d7-7d39-8109-3093680b52dc"), // 47 — Bộ chăn ga gối
	p("019d90d3-68d7-7d3a-abe1-89f1e1ac94f7"), // 48 — Nồi chiên không dầu
	p("019d90d3-68d7-7d3b-a241-105910258e72"), // 49 — Máy hút bụi robot
	p("019d90d3-68d7-7d3c-8863-29e666fcd3da"), // 50 — Quạt điều hòa
	p("019d90d3-68d7-7d3d-a7b7-a2e77b511ffb"), // 51 — Bình giữ nhiệt
	p("019d90d3-68d7-7d3e-a1db-dbd98bb4fad4"), // 52 — Áo thể thao nam
	p("019d90d3-68d7-7d3f-aec5-d8b0c83be3ef"), // 53 — Quần short thể thao
	p("019d90d3-68d8-760c-9fcd-2f29c748f556"), // 54 — Mũ bucket unisex
}

// ═══════════════════════════════════════════════════════════════════════
//  Variants (product-service) — 165 variants (3 per product)
// ═══════════════════════════════════════════════════════════════════════

var VariantIDs = [165]uuid.UUID{
	// Product 0 variants (iPhone 16 Pro Max)
	p("019d90d3-68d8-760d-a68a-d4be98d18e65"), // 0
	p("019d90d3-68d8-760e-a5c1-192f9fb1d019"), // 1
	p("019d90d3-68d8-760f-a00b-1b933da7ed1e"), // 2
	// Product 1 variants (iPhone 16)
	p("019d90d3-68d8-7610-a0f8-431242e582ef"), // 3
	p("019d90d3-68d8-7611-9310-9fa107764e92"), // 4
	p("019d90d3-68d8-7612-af89-3d8e1a9fa9a3"), // 5
	// Product 2 variants (Samsung Galaxy S25 Ultra)
	p("019d90d3-68d8-7613-887b-7d8d054f6049"), // 6
	p("019d90d3-68d8-7614-b8b1-1e9f3ee31b2f"), // 7
	p("019d90d3-68d8-7615-b298-a8cdf1083041"), // 8
	// Product 3 variants (Samsung Galaxy S25)
	p("019d90d3-68d8-7616-a9f5-5e9e93a70a77"), // 9
	p("019d90d3-68d8-7617-bd5c-7b74d3f53fe7"), // 10
	p("019d90d3-68d8-7618-b96e-8468bcee6856"), // 11
	// Product 4 variants (Xiaomi 15 Pro)
	p("019d90d3-68d8-7e07-b10e-8e4547adb4af"), // 12
	p("019d90d3-68d8-7e08-8d82-0761f4203315"), // 13
	p("019d90d3-68d8-7e09-bd3c-565adbabadc4"), // 14
	// Product 5 variants (Google Pixel 9 Pro)
	p("019d90d3-68d8-7e0a-83c0-9ad3ac7dad64"), // 15
	p("019d90d3-68d8-7e0b-afb1-253614c79843"), // 16
	p("019d90d3-68d8-7e0c-b38d-fd3192b14097"), // 17
	// Product 6 variants (OPPO Find X8)
	p("019d90d3-68d8-7e0d-b1e9-116c085bc165"), // 18
	p("019d90d3-68d8-7e0e-9c1b-2d9e68d55eaf"), // 19
	p("019d90d3-68d8-7e0f-9827-48f7f3186ef4"), // 20
	// Product 7 variants (MacBook Pro 16 M4)
	p("019d90d3-68d8-7e10-9c7a-2b2d97b95aee"), // 21
	p("019d90d3-68d8-7e11-93da-b018edcf07ba"), // 22
	p("019d90d3-68d9-76c0-8c97-05cbbe0c95d3"), // 23
	// Product 8 variants (MacBook Air 15 M4)
	p("019d90d3-68d9-76c1-afe9-c0d0f1c42983"), // 24
	p("019d90d3-68d9-76c2-863b-604e80d9d9e6"), // 25
	p("019d90d3-68d9-76c3-9bb6-61a791d7f7d7"), // 26
	// Product 9 variants (Dell XPS 16)
	p("019d90d3-68d9-76c4-b3c7-86dddc0dc1c7"), // 27
	p("019d90d3-68d9-76c5-b6e1-33105e1055ba"), // 28
	p("019d90d3-68d9-76c6-bbd0-022411273cb4"), // 29
	// Product 10 variants (ASUS ROG)
	p("019d90d3-68d9-76c7-9b51-ccddc55806b4"), // 30
	p("019d90d3-68d9-76c8-b857-1bea2044e2e4"), // 31
	p("019d90d3-68d9-76c9-98b5-febe4ea2a3a9"), // 32
	// Product 11 variants (Lenovo ThinkPad)
	p("019d90d3-68d9-76ca-8b42-a453a552b3af"), // 33
	p("019d90d3-68d9-7ecf-9006-c0c6317f9c8a"), // 34
	p("019d90d3-68d9-7ed0-b6ea-5e143dfd879f"), // 35
	// Product 12 variants (HP Spectre)
	p("019d90d3-68d9-7ed1-a008-ebd783541cf6"), // 36
	p("019d90d3-68d9-7ed2-828b-5e9bbb2a0e58"), // 37
	p("019d90d3-68d9-7ed3-9364-a9cd2ae875bc"), // 38
	// Product 13 variants (iPad Pro)
	p("019d90d3-68d9-7ed4-8b0e-5783062f17e0"), // 39
	p("019d90d3-68d9-7ed5-8461-76656b15309e"), // 40
	p("019d90d3-68d9-7ed6-a8fa-8b667d90bf2f"), // 41
	// Product 14 variants (iPad Air)
	p("019d90d3-68d9-7ed7-9976-bf5cb3d2875c"), // 42
	p("019d90d3-68d9-7ed8-aec1-c619239c62a5"), // 43
	p("019d90d3-68d9-7ed9-aa2d-dc2b527c3ee4"), // 44
	// Product 15 variants (Galaxy Tab)
	p("019d90d3-68d9-7eda-845b-e147b74fc8f9"), // 45
	p("019d90d3-68da-779a-ba17-7bfa5edae417"), // 46
	p("019d90d3-68da-779b-a09c-102f5b1fe020"), // 47
	// Product 16 variants (Áo thun nam basic)
	p("019d90d3-68da-779c-862c-46948b3f46d8"), // 48
	p("019d90d3-68da-779d-b8b7-7ad32b018a4b"), // 49
	p("019d90d3-68da-779e-9ce4-f4b191c333d3"), // 50
	// Product 17 variants (Áo polo nam)
	p("019d90d3-68da-779f-aa89-d2a397568363"), // 51
	p("019d90d3-68da-77a0-aaf8-ee8aea90b2ff"), // 52
	p("019d90d3-68da-77a1-90b0-9ffb625f2c63"), // 53
	// Product 18 variants (Áo sơ mi nam Oxford)
	p("019d90d3-68da-77a2-ba89-8abb4d41bbdd"), // 54
	p("019d90d3-68da-77a3-9dad-1dcd441ffb22"), // 55
	p("019d90d3-68da-77a4-a3e5-c97d6937b9f9"), // 56
	// Product 19 variants (Quần jean nam slim fit)
	p("019d90d3-68da-77a5-a5e2-a7a459deeb44"), // 57
	p("019d90d3-68db-70a3-bae6-a12aa1684273"), // 58
	p("019d90d3-68db-70a4-b75d-cdcac97d15bf"), // 59
	// Product 20 variants (Quần kaki nam)
	p("019d90d3-68db-70a5-a053-31fa0412ed74"), // 60
	p("019d90d3-68db-70a6-ae04-d909a1b14559"), // 61
	p("019d90d3-68db-70a7-aeb3-fb23aac2f24a"), // 62
	// Product 21 variants (Áo hoodie nam)
	p("019d90d3-68db-70a8-b744-a20df16ac4bd"), // 63
	p("019d90d3-68db-70a9-897c-4897f2b968cb"), // 64
	p("019d90d3-68db-70aa-9bcd-d418baaf8e1b"), // 65
	// Product 22 variants (Áo khoác bomber nam)
	p("019d90d3-68db-78a3-aaa5-c486620ff0c5"), // 66
	p("019d90d3-68db-78a4-a025-1a556ff71b28"), // 67
	p("019d90d3-68db-78a5-933d-14fc6bcba7a6"), // 68
	// Product 23 variants (Đầm nữ midi)
	p("019d90d3-68db-78a6-a7ee-5475879774e7"), // 69
	p("019d90d3-68db-78a7-b627-7c864d57029f"), // 70
	p("019d90d3-68db-78a8-8ae3-0b8158eb10f2"), // 71
	// Product 24 variants (Áo blouse nữ)
	p("019d90d3-68db-78a9-9efc-e2975a72679d"), // 72
	p("019d90d3-68db-78aa-8f16-26f04c7864a9"), // 73
	p("019d90d3-68db-78ab-a364-607c789d5e51"), // 74
	// Product 25 variants (Chân váy nữ A-line)
	p("019d90d3-68db-78ac-87e4-80f2ea1685f9"), // 75
	p("019d90d3-68db-78ad-9edf-7864c3d7d6c9"), // 76
	p("019d90d3-68db-78ae-a1be-105dbaf47c28"), // 77
	// Product 26 variants (Quần culottes nữ)
	p("019d90d3-68dc-723b-b9d1-172fb963ec03"), // 78
	p("019d90d3-68dc-723c-b012-743850fe763c"), // 79
	p("019d90d3-68dc-723d-abab-7b6710786a3e"), // 80
	// Product 27 variants (Áo thun nữ crop top)
	p("019d90d3-68dc-723e-8d8c-2d726758191c"), // 81
	p("019d90d3-68dc-723f-9bbe-e8842913278a"), // 82
	p("019d90d3-68dc-7240-96fe-b3f2863e09f9"), // 83
	// Product 28 variants (Áo len nữ cổ lọ)
	p("019d90d3-68dc-7241-9aef-ed83d3defbd0"), // 84
	p("019d90d3-68dc-7242-8a60-e298ac9b56df"), // 85
	p("019d90d3-68dc-7243-a3e7-70f46871741c"), // 86
	// Product 29 variants (Áo khoác dạ nữ)
	p("019d90d3-68dc-7244-992b-76cb6088ab46"), // 87
	p("019d90d3-68dc-7245-8bd2-3e9587482c59"), // 88
	p("019d90d3-68dc-7a86-bcfd-90fbea893a47"), // 89
	// Product 30 variants (Giày chạy bộ Nike)
	p("019d90d3-68dc-7a87-8f17-2da0a5f03189"), // 90
	p("019d90d3-68dc-7a88-bb89-c71596d1d59a"), // 91
	p("019d90d3-68dc-7a89-ab4c-21b2f1dd995a"), // 92
	// Product 31 variants (Giày sneaker Adidas)
	p("019d90d3-68dc-7a8a-b96c-293249679083"), // 93
	p("019d90d3-68dc-7a8b-b68a-60db289c7f91"), // 94
	p("019d90d3-68dc-7a8c-829f-8d498418c50e"), // 95
	// Product 32 variants (Giày da nam Oxford)
	p("019d90d3-68dc-7a8d-b639-c6b32eea379b"), // 96
	p("019d90d3-68dc-7a8e-b0b5-6845530b1c17"), // 97
	p("019d90d3-68dc-7a8f-a03e-327456fc1574"), // 98
	// Product 33 variants (Giày cao gót nữ)
	p("019d90d3-68dc-7a90-a00c-426345b6f60a"), // 99
	p("019d90d3-68dc-7a91-9a62-62acb1eb7909"), // 100
	p("019d90d3-68dc-7a92-b060-8214d86c6460"), // 101
	// Product 34 variants (Dép sandal nữ)
	p("019d90d3-68dd-734f-9b4f-113ac49ec66a"), // 102
	p("019d90d3-68dd-7350-bc8b-41d9d4fff9ed"), // 103
	p("019d90d3-68dd-7351-8887-b7191da6ed91"), // 104
	// Product 35 variants (Giày boot nam)
	p("019d90d3-68dd-7352-9151-7a2049ebf7ef"), // 105
	p("019d90d3-68dd-7353-9fc2-58b89b180334"), // 106
	p("019d90d3-68dd-7354-96d9-d614033a411c"), // 107
	// Product 36 variants (Balo laptop)
	p("019d90d3-68dd-7355-b408-9bca690a2fc0"), // 108
	p("019d90d3-68dd-7356-b862-eeca10b7d37d"), // 109
	p("019d90d3-68dd-7357-b5da-6f603c98c24e"), // 110
	// Product 37 variants (Túi tote nữ)
	p("019d90d3-68dd-7358-bf78-42dcdfde2612"), // 111
	p("019d90d3-68dd-7359-af36-cdc8496b07c0"), // 112
	p("019d90d3-68dd-735a-9f41-c76c00bf94f4"), // 113
	// Product 38 variants (Ví da nam)
	p("019d90d3-68dd-7b3c-800c-3818a73a4426"), // 114
	p("019d90d3-68dd-7b3d-8ea1-337f556b5f8e"), // 115
	p("019d90d3-68dd-7b3e-95bd-415d9a7f2351"), // 116
	// Product 39 variants (Kính mát unisex)
	p("019d90d3-68dd-7b3f-96c3-af189efa6f3d"), // 117
	p("019d90d3-68dd-7b40-a7f7-2e6f9be11ac9"), // 118
	p("019d90d3-68dd-7b41-a0b1-17cafae73e75"), // 119
	// Product 40 variants (Đồng hồ thông minh)
	p("019d90d3-68dd-7b42-9b1e-9e12554974b3"), // 120
	p("019d90d3-68dd-7b43-9616-5e096f1bb5b9"), // 121
	p("019d90d3-68dd-7b44-a6e3-017decd70a14"), // 122
	// Product 41 variants (Tai nghe Bluetooth)
	p("019d90d3-68dd-7b45-bb17-29da09c3d41d"), // 123
	p("019d90d3-68dd-7b46-825c-f5664f91d2e4"), // 124
	p("019d90d3-68dd-7b47-903e-0b3646fe2642"), // 125
	// Product 42 variants (Sạc dự phòng)
	p("019d90d3-68de-7414-a3c1-9f17173c9d20"), // 126
	p("019d90d3-68de-7415-98ba-3098773bbff4"), // 127
	p("019d90d3-68de-7416-9813-83b9d0d0089e"), // 128
	// Product 43 variants (Ốp lưng iPhone)
	p("019d90d3-68de-7417-857d-0f15e0790a5d"), // 129
	p("019d90d3-68de-7418-9fcd-50e5ab447c3f"), // 130
	p("019d90d3-68de-7419-8391-5df31142b70e"), // 131
	// Product 44 variants (Bàn phím cơ)
	p("019d90d3-68de-741a-b5f1-bd67cf65fc0c"), // 132
	p("019d90d3-68de-741b-9784-975f397c42e1"), // 133
	p("019d90d3-68de-741c-84ec-70d0c2e81bad"), // 134
	// Product 45 variants (Chuột gaming)
	p("019d90d3-68de-741d-8d26-f42d1d5ea819"), // 135
	p("019d90d3-68de-741e-9aea-9ebb310149df"), // 136
	p("019d90d3-68de-741f-a0be-df912cd34437"), // 137
	// Product 46 variants (Nệm cao su)
	p("019d90d3-68de-7420-a7e8-a3676b091f56"), // 138
	p("019d90d3-68de-7421-9a51-a5c1d421bc14"), // 139
	p("019d90d3-68de-7ca0-a57d-7b9d05d49cca"), // 140
	// Product 47 variants (Bộ chăn ga gối)
	p("019d90d3-68de-7ca1-9e36-0a2834614439"), // 141
	p("019d90d3-68de-7ca2-9aa0-7d1ed99355ad"), // 142
	p("019d90d3-68de-7ca3-854b-9538133c16e9"), // 143
	// Product 48 variants (Nồi chiên không dầu)
	p("019d90d3-68de-7ca4-ad3d-c9c86d946a9b"), // 144
	p("019d90d3-68de-7ca5-b78b-3aa3f16f0a97"), // 145
	p("019d90d3-68de-7ca6-9561-31842e75b998"), // 146
	// Product 49 variants (Máy hút bụi robot)
	p("019d90d3-68de-7ca7-ac0c-1ed52919a857"), // 147
	p("019d90d3-68de-7ca8-9695-ee0d9999b659"), // 148
	p("019d90d3-68de-7ca9-acd7-1700c798e9ee"), // 149
	// Product 50 variants (Quạt điều hòa)
	p("019d90d3-68de-7caa-888e-02e84cb48f0b"), // 150
	p("019d90d3-68de-7cab-9524-23adc28f032e"), // 151
	p("019d90d3-68df-7587-a820-bb91ab1bda80"), // 152
	// Product 51 variants (Bình giữ nhiệt)
	p("019d90d3-68df-7588-8f75-79c4a003979c"), // 153
	p("019d90d3-68df-7589-b77e-db0e90d8d9c7"), // 154
	p("019d90d3-68df-758a-b39a-8351f4804b48"), // 155
	// Product 52 variants (Áo thể thao nam)
	p("019d90d3-68df-758b-a0f3-ff3f0ad13e2b"), // 156
	p("019d90d3-68df-758c-9ba2-690c1e6aa2c4"), // 157
	p("019d90d3-68df-758d-beb6-8dd65746527b"), // 158
	// Product 53 variants (Quần short thể thao)
	p("019d90d3-68df-758e-8b82-54241618861d"), // 159
	p("019d90d3-68df-758f-9701-b7e6e968c0b0"), // 160
	p("019d90d3-68df-7590-bf0a-31cce57c3480"), // 161
	// Product 54 variants (Mũ bucket)
	p("019d90d3-68df-7e0c-867a-11d9db63ef6b"), // 162
	p("019d90d3-68df-7e0d-8c82-dd94594942af"), // 163
	p("019d90d3-68df-7e0e-b8ee-123cdc29bd21"), // 164
}

// ═══════════════════════════════════════════════════════════════════════
//  Carts (cart-service)
// ═══════════════════════════════════════════════════════════════════════

var (
	CartAdminID     = p("019d90d3-68df-7e0f-ae48-ae17bc833567")
	CartModeratorID = p("019d90d3-68df-7e10-ba9f-83ea27fe86d9")
	CartNormalID    = p("019d90d3-68df-7e11-8102-5ced1ca348ca")
)

// ═══════════════════════════════════════════════════════════════════════
//  Orders (order-service)
// ═══════════════════════════════════════════════════════════════════════

var OrderIDs = [13]uuid.UUID{
	p("019d90d3-68df-7e12-bea6-a3d30b6807f1"), // 0  — COMPLETED
	p("019d90d3-68df-7e13-8be4-bb635afaf88b"), // 1  — COMPLETED
	p("019d90d3-68df-7e14-8ed9-804cdeb600fe"), // 2  — COMPLETED
	p("019d90d3-68df-7e15-a9c2-e7eb5f5378e9"), // 3  — COMPLETED
	p("019d90d3-68df-7e16-87a9-54bbd367625c"), // 4  — DELIVERING
	p("019d90d3-68e0-76f7-aad3-bd32f44716bf"), // 5  — DELIVERING
	p("019d90d3-68e0-76f8-bc6b-eeb181729334"), // 6  — CONFIRMED
	p("019d90d3-68e0-76f9-ac5d-971712bd1f4e"), // 7  — CONFIRMED
	p("019d90d3-68e0-76fa-b234-a6a2240df4d7"), // 8  — PACKING
	p("019d90d3-68e0-76fb-8f37-27570a8a415e"), // 9  — PENDING
	p("019d90d3-68e0-76fc-b539-9f620c3c7f02"), // 10 — PENDING
	p("019d90d3-68e0-76fd-83f0-4a0676147615"), // 11 — CANCELLED
	p("019d90d3-68e0-76fe-92e0-e6174709dd73"), // 12 — RETURNED
}
