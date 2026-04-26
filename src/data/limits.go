package data

type UserLimits struct {
	User_Id         int   `json:"id" gorm:"primaryKey;autoIncrement"`
	CB_UsedInHour   int   `json:"cb_ratelimit"`
	CB_WhenLimitHit int64 `json:"cb_whenlimited"`
}
