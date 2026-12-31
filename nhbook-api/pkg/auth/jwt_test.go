package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/golang-jwt/jwt/v5"
)

const (
	secret = "test-secret"
	userID = "0b0e7c1e-5a44-4c52-9a35-6f1f6f2f8a11"
)

func generate(t *testing.T, tokenType auth.TokenType, ttl time.Duration) string {
	t.Helper()
	token, err := auth.GenerateJWT(tokenType, userID, "CUSTOMER", secret, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestGenerateAndParse(t *testing.T) {
	for _, tokenType := range []auth.TokenType{auth.AccessToken, auth.RefreshToken} {
		t.Run(string(tokenType), func(t *testing.T) {
			claims, err := auth.ParseJWT(generate(t, tokenType, time.Minute), secret, tokenType)
			if err != nil {
				t.Fatal(err)
			}
			if claims.Type != tokenType || claims.Subject != userID || claims.Role != "CUSTOMER" {
				t.Errorf("got typ=%s sub=%s role=%s", claims.Type, claims.Subject, claims.Role)
			}
			if claims.ID == "" {
				t.Error("jti is empty")
			}
			if claims.IssuedAt == nil || time.Since(claims.IssuedAt.Time).Abs() > 5*time.Second {
				t.Errorf("iat = %v, want about now", claims.IssuedAt)
			}
		})
	}
}

func TestEachTokenHasItsOwnID(t *testing.T) {
	first, err := auth.ParseJWT(generate(t, auth.RefreshToken, time.Minute), secret, auth.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	second, err := auth.ParseJWT(generate(t, auth.RefreshToken, time.Minute), secret, auth.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Errorf("two tokens share jti %s", first.ID)
	}
}

func TestParseRejects(t *testing.T) {
	// Valid claims except for what each case changes.
	claims := func(remove ...string) jwt.MapClaims {
		c := jwt.MapClaims{"typ": "access", "sub": userID, "role": "ADMIN", "exp": time.Now().Add(time.Minute).Unix()}
		for _, key := range remove {
			delete(c, key)
		}
		return c
	}
	// The hand-made claims must be accepted as they are, or the cases below prove nothing.
	if _, err := auth.ParseJWT(sign(t, jwt.SigningMethodHS256, []byte(secret), claims()), secret, auth.AccessToken); err != nil {
		t.Fatalf("baseline token rejected: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		want    auth.TokenType
		wantErr error
	}{
		{"refresh used as access", generate(t, auth.RefreshToken, time.Minute), auth.AccessToken, auth.ErrWrongTokenType},
		{"access used as refresh", generate(t, auth.AccessToken, time.Minute), auth.RefreshToken, auth.ErrWrongTokenType},
		{"no typ", sign(t, jwt.SigningMethodHS256, []byte(secret), claims("typ")), auth.AccessToken, auth.ErrWrongTokenType},
		{"expired", generate(t, auth.AccessToken, -time.Minute), auth.AccessToken, jwt.ErrTokenExpired},
		{"no exp", sign(t, jwt.SigningMethodHS256, []byte(secret), claims("exp")), auth.AccessToken, jwt.ErrTokenRequiredClaimMissing},
		{"wrong secret", sign(t, jwt.SigningMethodHS256, []byte("other"), claims()), auth.AccessToken, jwt.ErrTokenSignatureInvalid},
		{"alg HS512", sign(t, jwt.SigningMethodHS512, []byte(secret), claims()), auth.AccessToken, jwt.ErrTokenSignatureInvalid},
		{"alg none", sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, claims()), auth.AccessToken, jwt.ErrTokenSignatureInvalid},
		{"not a token", "abc", auth.AccessToken, jwt.ErrTokenMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := auth.ParseJWT(tt.token, secret, tt.want)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("claims = %+v, want nil", got)
			}
		})
	}
}
