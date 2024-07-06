package integration

type Oauth2googleIntegrationContract interface {
}

type ouath2google struct {
}

func NewOauth2googleIntegration() Oauth2googleIntegrationContract {
	return &ouath2google{}
}
