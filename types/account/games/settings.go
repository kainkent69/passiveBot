package account_games

// dectate the gamplay by settings
type Settings struct {
	// Risk : Lower the star higher the risk means there is always a chance not to get
	// anyting
	Risk int
	// attack power
	Attack int // levels of attack means mana and power is multiplied
	//
	Autoclick bool
	// frequnecy of mana
	manaUseFreqncy int
}

type Inventory struct {
	UsrId  int64 `db:"usr"`
	Id     int64 `db:"id"`
	Coins  int64 `db:"coins"`
	Ore    int64 `db:"ore"`
	Shards int64 `db:"shards"`

	// energy to use
	Power  int64 `db:"pow"`
	Curse  int64 `db:"curse"`
	Energy int64 `db:"energy"`
	// timestamps
	UpdatedAt int64 `db:"up"`
	CreatedAt int64 `db:"crt"`
}
