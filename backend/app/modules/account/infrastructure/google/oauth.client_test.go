package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func idToken(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	return "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString(b) + ".sig"
}

func TestExchangeChecksClaims(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	claims := map[string]any{"iss": "https://accounts.google.com", "aud": "client-1", "exp": now.Unix() + 600,
		"sub": "123", "email": "a@example.com", "email_verified": true, "name": "An", "nonce": "n1"}
	var form url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form = r.PostForm
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": idToken(claims)})
	}))
	defer srv.Close()
	c := &OAuthClient{clientID: "client-1", clientSecret: "s", redirectURI: "http://app/cb", tokenURL: srv.URL, http: srv.Client(), now: func() time.Time { return now }}

	id, err := c.Exchange(context.Background(), "code-1", "verifier-1")
	if err != nil {
		t.Fatal(err)
	}
	if id.Sub != "123" || id.Nonce != "n1" || !id.EmailVerified {
		t.Fatalf("identity = %+v", id)
	}
	if form.Get("code_verifier") != "verifier-1" || form.Get("redirect_uri") != "http://app/cb" {
		t.Fatalf("form = %v", form)
	}

	claims["aud"] = "someone-else"
	if _, err := c.Exchange(context.Background(), "code-1", "v"); err == nil || !strings.Contains(err.Error(), "audience") {
		t.Fatalf("wrong audience must fail: %v", err)
	}
	claims["aud"], claims["exp"] = "client-1", now.Unix()-1
	if _, err := c.Exchange(context.Background(), "code-1", "v"); err == nil {
		t.Fatal("expired token must fail")
	}
}

func TestAuthURLUsesPKCE(t *testing.T) {
	c := &OAuthClient{clientID: "client-1", redirectURI: "http://app/cb"}
	u, _ := url.Parse(c.AuthURL("st", "challenge", "nonce"))
	q := u.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("state") != "st" || q.Get("scope") != "openid email profile" {
		t.Fatalf("auth url = %s", u)
	}
}
