// models/jadwal.go
package models

import "time"

type Jadwal struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Film      string    `json:"film"`
    Tanggal   string    `json:"tanggal"`
    Jam       string    `json:"jam"`
    Studio    string    `json:"studio"`
    CreatedAt time.Time
    UpdatedAt time.Time
}
