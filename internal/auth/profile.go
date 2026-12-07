package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

type OAuthProfile struct {
	Name          string   `json:"name"`
	Authorization string   `json:"authorizationEndpoint"`
	Token         string   `json:"tokenEndpoint"`
	JWKS          string   `json:"jwksURL"`
	Issuer        string   `json:"issuer"`
	Audience      string   `json:"audience"`
	ClientID      string   `json:"clientID"`
	RedirectURI   string   `json:"redirectURI"`
	Scopes        []string `json:"scopes,omitempty"`
}

func (p OAuthProfile) Validate() error {
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.ClientID) == "" || strings.TrimSpace(p.RedirectURI) == "" {
		return fmt.Errorf("oauth profile name, clientID and redirectURI are required")
	}
	if p.Authorization == "" || p.Token == "" || p.Issuer == "" || p.Audience == "" {
		return fmt.Errorf("oauth profile endpoints and issuer/audience are required")
	}
	return nil
}

func (p OAuthProfile) Start(pkce PKCE) (string, error) {
	if err := p.Validate(); err != nil {
		return "", err
	}
	return pkce.AuthorizeURL(p.Authorization, p.ClientID, p.RedirectURI, p.Scopes)
}

func (p OAuthProfile) Exchange(ctx context.Context, client *http.Client, code string, pkce PKCE) (Token, error) {
	if err := p.Validate(); err != nil {
		return Token{}, err
	}
	return ExchangeCode(ctx, client, p.Token, p.ClientID, p.RedirectURI, code, pkce)
}

func (p OAuthProfile) VerifyIDToken(ctx context.Context, verifier *JWKSVerifier, raw string, nonce string) (IDClaims, error) {
	if err := p.Validate(); err != nil {
		return IDClaims{}, err
	}
	if verifier == nil {
		return IDClaims{}, fmt.Errorf("JWKS verifier required")
	}
	return verifier.VerifyIDToken(ctx, raw, p.JWKS, p.Issuer, p.Audience, nonce)
}
