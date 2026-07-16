package models

import (
	"time"
)

// Post merepresentasikan tabel 'posts' di database
type Post struct {
	Id          int       `gorm:"primaryKey;autoIncrement"` // Int, auto increment, primary key[cite: 2]
	Title       string    `gorm:"type:varchar(200)"`        // varchar(200)[cite: 2]
	Content     string    `gorm:"type:text"`                // Text[cite: 2]
	Category    string    `gorm:"type:varchar(100)"`        // varchar(100)[cite: 2]
	CreatedDate time.Time `gorm:"autoCreateTime"`           // Timestamp[cite: 2]
	UpdatedDate time.Time `gorm:"autoUpdateTime"`           // Timestamp[cite: 2]
	Status      string    `gorm:"type:varchar(100)"`        // Publish | Draft | Thrash[cite: 2]
}
