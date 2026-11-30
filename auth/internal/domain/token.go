package domain

const BearerType = "Bearer"

type TokenPair struct {
	Type string

	AccessToken string
}

func NewBearerTokenPair(access string) TokenPair {
	return TokenPair{
		Type:        BearerType,
		AccessToken: access,
	}
}
