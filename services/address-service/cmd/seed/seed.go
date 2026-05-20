package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ─── GSO API models (provinces.open-api.vn) ─────────────────────────────────

type GSOProvince struct {
	Code      int           `json:"code"`
	Name      string        `json:"name"`
	NameEn    string        `json:"name_en"`
	FullName  string        `json:"full_name"`
	CodeName  string        `json:"code_name"`
	Districts []GSODistrict `json:"districts"`
}

type GSODistrict struct {
	Code         int       `json:"code"`
	Name         string    `json:"name"`
	NameEn       string    `json:"name_en"`
	FullName     string    `json:"full_name"`
	CodeName     string    `json:"code_name"`
	ProvinceCode int       `json:"province_code"`
	Wards        []GSOWard `json:"wards"`
}

type GSOWard struct {
	Code         int    `json:"code"`
	Name         string `json:"name"`
	NameEn       string `json:"name_en"`
	FullName     string `json:"full_name"`
	CodeName     string `json:"code_name"`
	DistrictCode int    `json:"district_code"`
}

// ─── GHN API models ─────────────────────────────────────────────────────────

type GHNResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type GHNProvince struct {
	ProvinceId   int    `json:"ProvinceId"`
	ProvinceName string `json:"ProvinceName"`
}

type GHNDistrict struct {
	DistrictId   int    `json:"DistrictId"`
	ProvinceId   int    `json:"ProvinceId"`
	DistrictName string `json:"DistrictName"`
}

type GHNWard struct {
	WardCode   string `json:"WardCode"`
	DistrictId int    `json:"DistrictId"`
	WardName   string `json:"WardName"`
}

// ─── Normalization for fuzzy matching ────────────────────────────────────────

// removeDiacritics strips Vietnamese diacritical marks
func removeDiacritics(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, _ := transform.String(t, s)
	return result
}

// normalize produces a lowercase, diacritic-free, trimmed string for matching
func normalize(s string) string {
	s = strings.TrimSpace(s)
	s = removeDiacritics(s)
	s = strings.ToLower(s)
	// Remove common prefixes for better matching
	s = strings.ReplaceAll(s, "  ", " ")
	return s
}

// stripPrefix removes Vietnamese admin prefixes for fallback matching
func stripPrefix(s string) string {
	prefixes := []string{
		"thanh pho ", "tinh ", "quan ", "huyen ", "thi xa ", "xa ",
		"phuong ", "thi tran ", "tp. ", "tp ",
	}
	lower := normalize(s)
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return strings.TrimSpace(lower[len(p):])
		}
	}
	return lower
}

// ─── HTTP helpers ────────────────────────────────────────────────────────────

var httpClient = &http.Client{Timeout: 30 * time.Second}

func fetchJSON(url string, headers map[string]string, target any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return json.Unmarshal(body, target)
}

// ─── GHN API fetchers ───────────────────────────────────────────────────────

const ghnBaseUrl = "https://online-gateway.ghn.vn/shiip/public-api/master-data"

func fetchGHNProvinces(token string) ([]GHNProvince, error) {
	var resp GHNResponse[[]GHNProvince]
	err := fetchJSON(ghnBaseUrl+"/province", map[string]string{"Token": token}, &resp)
	if err != nil {
		return nil, fmt.Errorf("fetch GHN provinces: %w", err)
	}
	return resp.Data, nil
}

func fetchGHNDistricts(token string, provinceId int) ([]GHNDistrict, error) {
	var resp GHNResponse[[]GHNDistrict]
	url := fmt.Sprintf("%s/district?province_id=%d", ghnBaseUrl, provinceId)
	err := fetchJSON(url, map[string]string{"Token": token}, &resp)
	if err != nil {
		return nil, fmt.Errorf("fetch GHN districts for province %d: %w", provinceId, err)
	}
	return resp.Data, nil
}

func fetchGHNWards(token string, districtId int) ([]GHNWard, error) {
	var resp GHNResponse[[]GHNWard]
	url := fmt.Sprintf("%s/ward?district_id=%d", ghnBaseUrl, districtId)
	err := fetchJSON(url, map[string]string{"Token": token}, &resp)
	if err != nil {
		return nil, fmt.Errorf("fetch GHN wards for district %d: %w", districtId, err)
	}
	return resp.Data, nil
}

// ─── Main ────────────────────────────────────────────────────────────────────

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Lỗi không thể load file .env")
	}

	ghnToken := os.Getenv("GHN_TOKEN")
	if ghnToken == "" {
		log.Fatal("GHN_TOKEN env var is required")
	}
	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"),
		os.Getenv("DATABASE_HOST"), os.Getenv("DATABASE_PORT"),
		os.Getenv("DATABASE_NAME"), os.Getenv("DATABASE_SSLMODE"),
	)
	log.Printf("Connecting to %s", os.Getenv("DATABASE_NAME"))

	ctx := context.Background()

	// ── Connect to database ──
	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Cannot connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Cannot ping database: %v", err)
	}
	log.Println("Connected to database")

	// ── Step 0: Clean existing data for idempotent re-seeding ──
	log.Println("Cleaning existing data ...")
	_, err = pool.Exec(ctx, `TRUNCATE addresses, provider_location_mappings, shipping_providers, wards, districts, provinces CASCADE`)
	if err != nil {
		log.Fatalf("Failed to truncate tables: %v", err)
	}
	log.Println("Cleaned all tables")

	// ── Step 0.5: Seed shipping_providers with deterministic IDs ──
	log.Println("Seeding shipping_providers ...")
	_, err = pool.Exec(ctx,
		`INSERT INTO shipping_providers (id, code, name, is_active)
		 VALUES ($1, 'GHN', 'Giao Hàng Nhanh', TRUE),
		        ($2, 'GHTK', 'Giao Hàng Tiết Kiệm', TRUE)`,
		seed.ShippingProviderGHNID, seed.ShippingProviderGHTKID,
	)
	if err != nil {
		log.Fatalf("Failed to insert shipping_providers: %v", err)
	}

	// ── Step 1: Fetch GSO data ──
	log.Println("Fetching GSO administrative data from provinces.open-api.vn ...")
	var gsoProvinces []GSOProvince
	err = fetchJSON("https://provinces.open-api.vn/api/?depth=3", nil, &gsoProvinces)
	if err != nil {
		log.Fatalf("Failed to fetch GSO data: %v", err)
	}
	log.Printf("Fetched %d GSO provinces", len(gsoProvinces))

	// ── Step 2: Insert GSO data into provinces/districts/wards ──
	log.Println("Inserting GSO provinces, districts, wards ...")

	totalDistricts := 0
	totalWards := 0

	for _, p := range gsoProvinces {
		pCode := fmt.Sprintf("%d", p.Code)
		_, err := pool.Exec(ctx,
			`INSERT INTO provinces (code, name, name_en, full_name, code_name)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (code) DO UPDATE SET name=$2, name_en=$3, full_name=$4, code_name=$5`,
			pCode, p.Name, p.NameEn, p.FullName, p.CodeName,
		)
		if err != nil {
			log.Printf("WARN: insert province %s (%s): %v", pCode, p.Name, err)
		}

		for _, d := range p.Districts {
			totalDistricts++
			dCode := fmt.Sprintf("%d", d.Code)
			_, err := pool.Exec(ctx,
				`INSERT INTO districts (code, province_code, name, name_en, full_name, code_name)
				 VALUES ($1, $2, $3, $4, $5, $6)
				 ON CONFLICT (code) DO UPDATE SET province_code=$2, name=$3, name_en=$4, full_name=$5, code_name=$6`,
				dCode, pCode, d.Name, d.NameEn, d.FullName, d.CodeName,
			)
			if err != nil {
				log.Printf("WARN: insert district %s (%s): %v", dCode, d.Name, err)
			}

			for _, w := range d.Wards {
				totalWards++
				wCode := fmt.Sprintf("%d", w.Code)
				_, err := pool.Exec(ctx,
					`INSERT INTO wards (code, district_code, name, name_en, full_name, code_name)
					 VALUES ($1, $2, $3, $4, $5, $6)
					 ON CONFLICT (code) DO UPDATE SET district_code=$2, name=$3, name_en=$4, full_name=$5, code_name=$6`,
					wCode, dCode, w.Name, w.NameEn, w.FullName, w.CodeName,
				)
				if err != nil {
					log.Printf("WARN: insert ward %s (%s): %v", wCode, w.Name, err)
				}
			}
		}
	}
	log.Printf("Inserted %d provinces, %d districts, %d wards", len(gsoProvinces), totalDistricts, totalWards)

	// ── Step 3: Use deterministic GHN provider Id ──
	providerId := seed.ShippingProviderGHNID
	log.Printf("GHN provider_id: %s", providerId)

	mappingCounter := 0
	nextMappingID := func() string {
		id := seed.DeterministicV7("address.mappings", mappingCounter)
		mappingCounter++
		return id.String()
	}

	// ── Step 4: Fetch GHN provinces and match to GSO ──
	log.Println("Fetching GHN provinces ...")
	ghnProvinces, err := fetchGHNProvinces(ghnToken)
	if err != nil {
		log.Fatalf("Failed to fetch GHN provinces: %v", err)
	}
	log.Printf("Fetched %d GHN provinces", len(ghnProvinces))

	// Build GSO province lookup: normalized_name -> code
	gsoProvMap := make(map[string]string)           // normalized name -> GSO code
	gsoProvStrippedMap := make(map[string]string)   // stripped prefix name -> GSO code
	gsoDistByProv := make(map[string][]GSODistrict) // GSO province code -> districts

	for _, p := range gsoProvinces {
		pCode := fmt.Sprintf("%d", p.Code)
		gsoProvMap[normalize(p.Name)] = pCode
		gsoProvStrippedMap[stripPrefix(p.Name)] = pCode
		gsoDistByProv[pCode] = p.Districts
	}

	// Match provinces: GHN -> GSO
	type provinceMatch struct {
		gsoCode string
		ghnId   int
	}

	var provMatches []provinceMatch
	unmatchedProvinces := 0

	for _, gp := range ghnProvinces {
		gsoCode := ""
		normName := normalize(gp.ProvinceName)
		strippedName := stripPrefix(gp.ProvinceName)

		// Try exact normalized match
		if code, ok := gsoProvMap[normName]; ok {
			gsoCode = code
		} else if code, ok := gsoProvStrippedMap[strippedName]; ok {
			gsoCode = code
		} else {
			// Fuzzy: find best match by smallest length difference
			bestDiff := -1
			for gsoName, code := range gsoProvStrippedMap {
				if strings.Contains(strippedName, gsoName) || strings.Contains(gsoName, strippedName) {
					diff := len(strippedName) - len(gsoName)
					if diff < 0 {
						diff = -diff
					}
					if bestDiff < 0 || diff < bestDiff {
						bestDiff = diff
						gsoCode = code
					}
				}
			}
		}

		if gsoCode == "" {
			log.Printf("WARN: No GSO match for GHN province: %s (Id=%d)", gp.ProvinceName, gp.ProvinceId)
			unmatchedProvinces++
			continue
		}

		provMatches = append(provMatches, provinceMatch{gsoCode: gsoCode, ghnId: gp.ProvinceId})

		_, err := pool.Exec(ctx,
			`INSERT INTO provider_location_mappings (id, provider_id, level, internal_code, provider_location_code)
			 VALUES ($1, $2, 'province', $3, $4)
			 ON CONFLICT (provider_id, level, internal_code) DO UPDATE SET provider_location_code=$4`,
			nextMappingID(), providerId, gsoCode, fmt.Sprintf("%d", gp.ProvinceId),
		)
		if err != nil {
			log.Printf("WARN: insert province mapping GSO=%s -> GHN=%d: %v", gsoCode, gp.ProvinceId, err)
		}
	}
	log.Printf("Matched %d/%d GHN provinces (unmatched: %d)", len(provMatches), len(ghnProvinces), unmatchedProvinces)

	// ── Step 5: Fetch GHN districts per province and match to GSO ──
	log.Println("Fetching GHN districts and matching to GSO ...")

	totalDistMappings := 0
	unmatchedDistricts := 0

	// Build GSO ward lookup by district code for step 6
	type gsoWardInfo struct {
		districts []GSODistrict
	}

	for _, pm := range provMatches {
		ghnDistricts, err := fetchGHNDistricts(ghnToken, pm.ghnId)
		if err != nil {
			log.Printf("WARN: %v", err)
			continue
		}

		// Build GSO district lookup for this province
		gsoDistMap := make(map[string]GSODistrict)
		gsoDistStrippedMap := make(map[string]GSODistrict)
		for _, d := range gsoDistByProv[pm.gsoCode] {
			gsoDistMap[normalize(d.Name)] = d
			gsoDistStrippedMap[stripPrefix(d.Name)] = d
		}

		for _, gd := range ghnDistricts {
			normName := normalize(gd.DistrictName)
			strippedName := stripPrefix(gd.DistrictName)

			var matchedDist *GSODistrict

			if d, ok := gsoDistMap[normName]; ok {
				matchedDist = &d
			} else if d, ok := gsoDistStrippedMap[strippedName]; ok {
				matchedDist = &d
			} else {
				// Fuzzy: find best match by smallest length difference
				bestDiff := -1
				for gsoName, d := range gsoDistStrippedMap {
					if strings.Contains(strippedName, gsoName) || strings.Contains(gsoName, strippedName) {
						diff := len(strippedName) - len(gsoName)
						if diff < 0 {
							diff = -diff
						}
						if bestDiff < 0 || diff < bestDiff {
							bestDiff = diff
							matchedDist = &d
						}
					}
				}
			}

			if matchedDist == nil {
				unmatchedDistricts++
				continue
			}

			totalDistMappings++
			_, err := pool.Exec(ctx,
				`INSERT INTO provider_location_mappings (id, provider_id, level, internal_code, provider_location_code)
				 VALUES ($1, $2, 'district', $3, $4)
				 ON CONFLICT (provider_id, level, internal_code) DO UPDATE SET provider_location_code=$4`,
				nextMappingID(), providerId, fmt.Sprintf("%d", matchedDist.Code), fmt.Sprintf("%d", gd.DistrictId),
			)
			if err != nil {
				log.Printf("WARN: insert district mapping GSO=%d -> GHN=%d: %v", matchedDist.Code, gd.DistrictId, err)
			}

			// ── Step 6: Fetch GHN wards for this district and match ──
			ghnWards, err := fetchGHNWards(ghnToken, gd.DistrictId)
			if err != nil {
				log.Printf("WARN: %v", err)
				continue
			}

			// Build GSO ward lookup for this district
			gsoWardMap := make(map[string]GSOWard)
			gsoWardStrippedMap := make(map[string]GSOWard)
			for _, w := range matchedDist.Wards {
				gsoWardMap[normalize(w.Name)] = w
				gsoWardStrippedMap[stripPrefix(w.Name)] = w
			}

			for _, gw := range ghnWards {
				normWName := normalize(gw.WardName)
				strippedWName := stripPrefix(gw.WardName)

				var matchedWard *GSOWard

				if w, ok := gsoWardMap[normWName]; ok {
					matchedWard = &w
				} else if w, ok := gsoWardStrippedMap[strippedWName]; ok {
					matchedWard = &w
				} else {
					// Fuzzy: find best match by smallest length difference
					bestDiff := -1
					for gsoName, w := range gsoWardStrippedMap {
						if strings.Contains(strippedWName, gsoName) || strings.Contains(gsoName, strippedWName) {
							diff := len(strippedWName) - len(gsoName)
							if diff < 0 {
								diff = -diff
							}
							if bestDiff < 0 || diff < bestDiff {
								bestDiff = diff
								matchedWard = &w
							}
						}
					}
				}

				if matchedWard == nil {
					continue
				}

				_, err := pool.Exec(ctx,
					`INSERT INTO provider_location_mappings (id, provider_id, level, internal_code, provider_location_code)
					 VALUES ($1, $2, 'ward', $3, $4)
					 ON CONFLICT (provider_id, level, internal_code) DO UPDATE SET provider_location_code=$4`,
					nextMappingID(), providerId, fmt.Sprintf("%d", matchedWard.Code), gw.WardCode,
				)
				if err != nil {
					log.Printf("WARN: insert ward mapping GSO=%d -> GHN=%s: %v", matchedWard.Code, gw.WardCode, err)
				}
			}

			// Rate limit: GHN API has rate limits, small delay between requests
			time.Sleep(20 * time.Millisecond)
		}

		// Small delay between province batches
		time.Sleep(50 * time.Millisecond)
	}

	log.Printf("Inserted %d district mappings (unmatched: %d)", totalDistMappings, unmatchedDistricts)

	// ── Summary ──
	var provCount, distCount, wardCount int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM provider_location_mappings WHERE provider_id=$1 AND level='province'`, providerId).Scan(&provCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM provider_location_mappings WHERE provider_id=$1 AND level='district'`, providerId).Scan(&distCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM provider_location_mappings WHERE provider_id=$1 AND level='ward'`, providerId).Scan(&wardCount)

	log.Println("═══════════════════════════════════════════")
	log.Println("            SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	log.Printf("GSO Data:     %d provinces, %d districts, %d wards", len(gsoProvinces), totalDistricts, totalWards)
	log.Printf("GHN Mappings: %d provinces, %d districts, %d wards", provCount, distCount, wardCount)
	log.Println("═══════════════════════════════════════════")
}
