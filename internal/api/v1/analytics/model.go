package analytics

import "time"

type PageVisit struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Path        string    `gorm:"type:varchar(255);not null;index:idx_page_visits_path_created,priority:1" json:"path"`
	VisitorHash string    `gorm:"type:varchar(64);not null;index:idx_page_visits_visitor_created,priority:1" json:"visitor_hash"`
	Referrer    string    `gorm:"type:varchar(255)" json:"referrer"`
	DeviceType  string    `gorm:"type:varchar(20);not null;default:'desktop'" json:"device_type"`
	CreatedAt   time.Time `gorm:"not null;default:now();index:idx_page_visits_created_at;index:idx_page_visits_path_created,priority:2;index:idx_page_visits_visitor_created,priority:2" json:"created_at"`
}

func (PageVisit) TableName() string {
	return "page_visits"
}

type RecordVisitPayload struct {
	Path     string `json:"path"`
	Referrer string `json:"referrer"`
}

type TopPageInfo struct {
	Path   string `json:"path"`
	Visits int64  `json:"visits"`
}

type SummaryOverview struct {
	TotalVisits         int64        `json:"totalVisits"`
	UniqueVisitors      int64        `json:"uniqueVisitors"`
	TodayVisits         int64        `json:"todayVisits"`
	TodayUniqueVisitors int64        `json:"todayUniqueVisitors"`
	TotalPages          int64        `json:"totalPages"`
	TopPage             *TopPageInfo `gorm:"-" json:"topPage"`
}

type DailyStat struct {
	Date           string `json:"date"`
	Visits         int64  `json:"visits"`
	UniqueVisitors int64  `json:"uniqueVisitors"`
}

type PageStat struct {
	Path           string    `json:"path"`
	Visits         int64     `json:"visits"`
	UniqueVisitors int64     `json:"uniqueVisitors"`
	LastVisitedAt  time.Time `json:"lastVisitedAt"`
}

type DeviceStat struct {
	DeviceType string `json:"deviceType"`
	Visits     int64  `json:"visits"`
}

type SummaryResponse struct {
	Days       int             `json:"days"`
	Overview   SummaryOverview `json:"overview"`
	DailyTrend []DailyStat     `json:"dailyTrend"`
	Pages      []PageStat      `json:"pages"`
	Devices    []DeviceStat    `json:"devices"`
}
