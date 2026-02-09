package db

type Job struct {
	ID         uint   `gorm:"primaryKey"`
	Status     string `gorm:"not null"` // "ongoing", "completed", "failed"
	Retries    int    `gorm:"default:0"`
	VisitCount int    `gorm:"not null"`
	Visits     []Visit
}

type Visit struct {
	ID       uint   `gorm:"primaryKey"`
	JobID    uint   `gorm:"not null"`
	StoreID  string `gorm:"not null"`
	Status   string // "pending", "processed", "failed"
	Images   []Image
}

type Image struct {
	ID        uint   `gorm:"primaryKey"`
	VisitID   uint   `gorm:"not null"`
	URL       string `gorm:"not null"`
	Perimeter int    `gorm:"default:0"`
	Status    string // "pending", "processed", "failed"
	Error     string `gorm:"default:null"`
}
