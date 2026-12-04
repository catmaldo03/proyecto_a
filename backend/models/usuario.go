package models

type User struct {
	Id       uint   `gorm:"primaryKey" json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	//Country *string `json:"country" gorm:"not null"`
}
