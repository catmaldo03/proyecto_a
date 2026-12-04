package models

type User struct {
	Id       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"not null" json:"username"`
	Password string `gorm: "not null" json:"password"`
	//Country *string `json:"country" gorm:"not null"`
}
