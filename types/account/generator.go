package account

type Generators struct {
	Id     int64 `db:"id"`
	UserId int64 `db:"usr"`
	Credit int64 `db:"credit"`
	Pps    int64 `db:"pps"`
	Pow    int64 `db:"pow"`
	// autopayment
	AutoPay int64 `db:"autoPay"`
}

// a group of generator
type Rack struct {
	Credit int64 `db:"credit"`
	Pps    int64 `db:"pps"`
	Pow    int64 `db:"pow"`
	// autopayment
	AutoPay int64 `db:"autoPay"`
}
