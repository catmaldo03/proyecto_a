package models

type User struct {
	Id       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"size:100;uniqueIndex;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
	Rol      string `gorm:"not null" json:"rol"`
}
