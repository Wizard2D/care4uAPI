package data

type User struct {
	User_Id  int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Email    string `json:"email" gorm:"unique;not null"`
	Plan     int    `json:"plan"`
	Password string `json:"password"`
	Answers  string `json:"answers"`
}
