package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken covers every verification failure (bad signature, expired,
// malformed, missing or unknown role) so callers cannot leak the specific
// reason to clients.
var ErrInvalidToken = errors.New("invalid token")

// ErrUnknownRole is returned by Generate for a role outside RoleAdmin/RoleCustomer.
var ErrUnknownRole = errors.New("unknown role")

// Role is the "role" claim every token carries (specs/cpf-authentication/
// BR7, ADR-001): who the subject is, which decides the routes it may reach.
type Role string

const (
	// RoleAdmin is issued by the administrative login (sub = users.id).
	RoleAdmin Role = "admin"
	// RoleCustomer is issued by the CPF/CNPJ authentication function
	// (repository automotive-workshop-lambda-auth, sub = customers.id).
	RoleCustomer Role = "customer"
)

// ParseRole reports whether value is a known role.
func ParseRole(value string) (Role, bool) {
	switch Role(value) {
	case RoleAdmin, RoleCustomer:
		return Role(value), true
	default:
		return "", false
	}
}

// Claims is what a verified token says about its bearer.
type Claims struct {
	Subject string
	Role    Role
}

// jwtClaims is the wire format, shared with the authentication function:
// the registered claims plus "role". Changing it is a contract change with
// that repository (specs/cpf-authentication/design.md §2).
type jwtClaims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

type Manager struct {
	secret []byte
	ttl    time.Duration
}

func NewManager(secret string, ttl time.Duration) *Manager {
	return &Manager{secret: []byte(secret), ttl: ttl}
}

func (m *Manager) TTL() time.Duration { return m.ttl }

// Generate issues an HS256 JWT with sub=subject, role=role and exp=now+TTL
// (BR3 of specs/auth/, BR7 of specs/cpf-authentication/).
func (m *Manager) Generate(subject string, role Role) (string, error) {
	if _, ok := ParseRole(string(role)); !ok {
		return "", ErrUnknownRole
	}
	now := time.Now()
	claims := jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
		Role: string(role),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// Verify validates signature, expiration, subject and role, and returns the
// claims. A token without a role, or with a role this API does not know, is
// invalid (ADR-001): tokens issued before roles existed stop working.
func (m *Manager) Verify(tokenString string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(tokenString, &jwtClaims{},
		func(t *jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !parsed.Valid {
		return Claims{}, ErrInvalidToken
	}
	claims, ok := parsed.Claims.(*jwtClaims)
	if !ok || claims.Subject == "" {
		return Claims{}, ErrInvalidToken
	}
	role, ok := ParseRole(claims.Role)
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	return Claims{Subject: claims.Subject, Role: role}, nil
}
