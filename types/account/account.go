package account

import "time"

type Account struct {
	Id    int64  `db:"id"`
	Uname string `db:"uname"`
	Email string `db:"email"`

	Passwd    string    `db:"passwd"`
	UpdatedAt time.Time `db:"up"`
	CreatedAt time.Time `db:"crt"`
}
