package models

type Profile struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint
	Age    int    `json:"age"`
	Bio    string `json:"bio"`
}