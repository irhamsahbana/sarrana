package oauth2google

type Oauth2googleIntegrationContract interface {
}

type ouath2googleIntegration struct {
}

func NewOauth2googleIntegration() Oauth2googleIntegrationContract {
	return &ouath2googleIntegration{}
}
