package analytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	if db != nil {
		if err := db.AutoMigrate(&PageVisit{}); err != nil {
			log.Printf("warning: failed to auto-migrate page_visits: %v", err)
		}
	}
	return &Service{db: db}
}

// NormalizePath cleans a visited pathname and reports whether it should be tracked.
func NormalizePath(raw string) (string, bool) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", false
	}
	if idx := strings.IndexAny(p, "?#"); idx >= 0 {
		p = p[:idx]
	}
	if p == "" || !strings.HasPrefix(p, "/") {
		return "", false
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
		if p == "" {
			p = "/"
		}
	}
	lower := strings.ToLower(p)
	for _, skip := range []string{"/admin", "/api", "/_next", "/favicon", "/robots.txt", "/sitemap"} {
		if lower == skip || strings.HasPrefix(lower, skip+"/") {
			return "", false
		}
	}
	if len(p) > 255 {
		p = p[:255]
	}
	return p, true
}

func ClassifyDevice(ua string) string {
	lower := strings.ToLower(ua)
	if lower == "" {
		return "desktop"
	}
	for _, bot := range []string{"bot", "crawler", "spider", "slurp", "headless", "curl/", "wget/"} {
		if strings.Contains(lower, bot) {
			return "bot"
		}
	}
	if strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") {
		return "tablet"
	}
	if strings.Contains(lower, "mobile") || strings.Contains(lower, "android") || strings.Contains(lower, "iphone") {
		return "mobile"
	}
	return "desktop"
}

func HashVisitor(ip, ua string, now time.Time) string {
	day := now.UTC().Format("2006-01-02")
	sum := sha256.Sum256([]byte(ip + "|" + ua + "|" + day))
	return hex.EncodeToString(sum[:])
}

func (s *Service) RecordVisit(ctx context.Context, rawPath, referrer, ip, ua string) error {
	path, ok := NormalizePath(rawPath)
	if !ok {
		return nil
	}
	device := ClassifyDevice(ua)
	if device == "bot" {
		return nil
	}
	ref := strings.TrimSpace(referrer)
	if len(ref) > 255 {
		ref = ref[:255]
	}
	now := time.Now().UTC()
	visit := PageVisit{
		Path:        path,
		VisitorHash: HashVisitor(ip, ua, now),
		Referrer:    ref,
		DeviceType:  device,
		CreatedAt:   now,
	}
	return s.db.WithContext(ctx).Create(&visit).Error
}

func (s *Service) GetSummary(ctx context.Context, days int, search string) (*SummaryResponse, error) {
	if days < 1 {
		days = 30
	}
	if days > 365 {
		days = 365
	}

	now := time.Now()
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	periodStart := todayStart.AddDate(0, 0, -(days - 1))

	var periodCounts struct {
		TotalVisits    int64
		UniqueVisitors int64
		TotalPages     int64
	}
	if err := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", periodStart).
		Select("COUNT(*) AS total_visits, COUNT(DISTINCT visitor_hash) AS unique_visitors, COUNT(DISTINCT path) AS total_pages").
		Scan(&periodCounts).Error; err != nil {
		return nil, err
	}
	overview := SummaryOverview{
		TotalVisits:    periodCounts.TotalVisits,
		UniqueVisitors: periodCounts.UniqueVisitors,
		TotalPages:     periodCounts.TotalPages,
	}

	var todayCounts struct {
		TodayVisits         int64
		TodayUniqueVisitors int64
	}
	if err := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", todayStart).
		Select("COUNT(*) AS today_visits, COUNT(DISTINCT visitor_hash) AS today_unique_visitors").
		Scan(&todayCounts).Error; err != nil {
		return nil, err
	}
	overview.TodayVisits = todayCounts.TodayVisits
	overview.TodayUniqueVisitors = todayCounts.TodayUniqueVisitors

	var topPage TopPageInfo
	if err := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", periodStart).
		Select("path, COUNT(*) AS visits").
		Group("path").
		Order("visits DESC").
		Limit(1).
		Scan(&topPage).Error; err == nil && topPage.Path != "" {
		overview.TopPage = &topPage
	}

	// Daily trend
	type rawDaily struct {
		Day            string
		Visits         int64
		UniqueVisitors int64
	}
	var rawDailyRows []rawDaily
	if err := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", periodStart).
		Select("TO_CHAR(created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') AS day, COUNT(*) AS visits, COUNT(DISTINCT visitor_hash) AS unique_visitors").
		Group("day").
		Order("day ASC").
		Scan(&rawDailyRows).Error; err != nil {
		return nil, err
	}
	byDay := make(map[string]rawDaily, len(rawDailyRows))
	for _, r := range rawDailyRows {
		byDay[r.Day] = r
	}
	dailyTrend := make([]DailyStat, 0, days)
	for i := 0; i < days; i++ {
		d := periodStart.AddDate(0, 0, i).Format("2006-01-02")
		row := byDay[d]
		dailyTrend = append(dailyTrend, DailyStat{
			Date:           d,
			Visits:         row.Visits,
			UniqueVisitors: row.UniqueVisitors,
		})
	}

	// Per-page breakdown
	pagesQuery := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", periodStart)
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		pagesQuery = pagesQuery.Where("path ILIKE ?", "%"+trimmed+"%")
	}
	var pages []PageStat
	if err := pagesQuery.
		Select("path, COUNT(*) AS visits, COUNT(DISTINCT visitor_hash) AS unique_visitors, MAX(created_at) AS last_visited_at").
		Group("path").
		Order("visits DESC, path ASC").
		Limit(200).
		Scan(&pages).Error; err != nil {
		return nil, err
	}
	if pages == nil {
		pages = []PageStat{}
	}

	// Device breakdown
	var devices []DeviceStat
	if err := s.db.WithContext(ctx).
		Model(&PageVisit{}).
		Where("created_at >= ?", periodStart).
		Select("device_type, COUNT(*) AS visits").
		Group("device_type").
		Order("visits DESC").
		Scan(&devices).Error; err != nil {
		return nil, err
	}
	if devices == nil {
		devices = []DeviceStat{}
	}

	return &SummaryResponse{
		Days:       days,
		Overview:   overview,
		DailyTrend: dailyTrend,
		Pages:      pages,
		Devices:    devices,
	}, nil
}
