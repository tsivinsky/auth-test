package auth

import (
	"context"
	"net/http"

	"golang.org/x/oauth2"
)

type auth struct {
	config oauth2.Config
	token  *oauth2.Token
}

func New(config oauth2.Config) *auth {
	return &auth{
		config: config,
	}
}

func (a *auth) Client(ctx context.Context) *http.Client {
	return a.config.Client(ctx, a.token)
}

func (a *auth) Redirect(w http.ResponseWriter, r *http.Request, state string, opts ...oauth2.AuthCodeOption) {
	http.Redirect(w, r, a.config.AuthCodeURL(state, opts...), http.StatusTemporaryRedirect)
}

func (a *auth) ExchangeToken(ctx context.Context, code string) error {
	var err error

	a.token, err = a.config.Exchange(context.Background(), code)
	if err != nil {
		return err
	}

	return nil
}
