package models

import (
	"time"

	"github.com/google/uuid"
)

type Queue struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID      *uuid.UUID `gorm:"type:uuid" json:"user_id"` // Pointer agar bisa null
	ServiceID   uuid.UUID  `gorm:"type:uuid;not null" json:"service_id"`
	QueueNumber int        `gorm:"not null" json:"queue_number"`
	DisplayNum  string     `gorm:"type:varchar(10);not null" json:"display_num"`
	Status      string     `gorm:"type:queue_status;default:waiting" json:"status"`
	CalledAt    *time.Time `json:"called_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Relasi (Belongs To)
	User    User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Service Service `gorm:"foreignKey:ServiceID" json:"service"`
}
