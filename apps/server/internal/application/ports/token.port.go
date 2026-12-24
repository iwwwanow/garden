package ports

type TokenService interface {
	Issue(userID int) (string, error)
	Verify(token string) (userID int, err error)
}
