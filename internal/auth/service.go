package auth

type Service struct {
	Repo *Repository
}

func (s *Service) Login(email, password string) (User, bool) {

	user := s.Repo.GetUser(email)

	if user.Password == password {
		return user, true
	}

	return user, false
}