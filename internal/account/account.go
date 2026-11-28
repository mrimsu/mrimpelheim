package account

type baseAccount struct {
	Login    string `db:"login"`
	Password string `db:"password"`
}

type Account struct {
	baseAccount
	ID int `db:"id"`
}

type AccountDTO struct {
	baseAccount
}
