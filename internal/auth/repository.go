package auth

type Repository struct{}

func (r *Repository) GetUser(email string) User {

	return User{
		ID: 1,
		Email: email,
		Password: "123",
	}
}