package view

type RegistrationRequest struct {
	Name     string `json:"name"     validate:"required,min=5,max=21"`
	Surname  string `json:"surname"  validate:"required,min=5,max=21"`
	Phone    string `json:"phone"    validate:"required,max=32"`
	Email    string `json:"email"    validate:"required,email,max=254"`
	Login    string `json:"login"    validate:"required,min=5,max=21"`
	Password string `json:"password" validate:"required,min=5,max=21"`
}

type AuthenticationRequest struct {
	Login    string `json:"login"    validate:"required,max=21"`
	Password string `json:"password" validate:"required,max=21"`
}

type TokenResponse struct {
	Token string
}

func NewTokenResponse(token string) TokenResponse {
	return TokenResponse{
		Token: token,
	}
}

type ResetRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
}
