package models

import "gorm.io/gorm"

type FavoriteBook struct {
	gorm.Model `json:"-"`
	ID         uint `gorm:"primaryKey"`
	UserID     uint `gorm:"index"`
	BookID     uint `gorm:"index"`
}
