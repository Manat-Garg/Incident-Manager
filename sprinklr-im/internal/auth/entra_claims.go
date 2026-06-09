package auth

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
)

type EntraClaims struct {
	OID             string
	Email           string
	Name            string
	PreferredUsername string
	Groups          []string
}

type rawClaims struct {
	OID             string   `json:"oid"`
	Email           string   `json:"email"`
	Name            string   `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	Groups          []string `json:"groups"`
	Scope           string   `json:"scp"`
}

var (
	oidcProvider *oidc.Provider
	providerMu   sync.Once
	verifier     *oidc.IDTokenVerifier
	verifierMu   sync.Once
)

// InitOIDCProvider initializes the OIDC provider at startup
// This should be called once at application startup to avoid latency and availability issues per request
func InitOIDCProvider(ctx context.Context) error {
	var initErr error
	providerMu.Do(func() {
		tenantID := os.Getenv("TEAMS_TENANT_ID")
		if tenantID == "" {
			initErr = fmt.Errorf("missing TEAMS_TENANT_ID")
			return
		}

		issuerURL := fmt.Sprintf(
			"https://login.microsoftonline.com/%s/v2.0",
			tenantID,
		)

		// Discover OpenID provider once at startup
		provider, err := oidc.NewProvider(ctx, issuerURL)
		if err != nil {
			initErr = fmt.Errorf("failed to discover oidc provider at startup: %w", err)
			return
		}
		oidcProvider = provider
		slog.Info("OIDC provider initialized", "issuer", issuerURL)
	})
	return initErr
}

// getVerifier lazily creates the verifier
func getVerifier() (*oidc.IDTokenVerifier, error) {
	var verifyErr error
	verifierMu.Do(func() {
		if oidcProvider == nil {
			verifyErr = fmt.Errorf("OIDC provider not initialized")
			return
		}

		clientID := os.Getenv("API_CLIENT_ID")
		if clientID == "" {
			verifyErr = fmt.Errorf("missing API_CLIENT_ID")
			return
		}

		verifier = oidcProvider.Verifier(&oidc.Config{
			ClientID: clientID,
		})
	})
	return verifier, verifyErr
}

// - ENTERPRISE-GRADE TOKEN VALIDATION (OIDC)
func ParseEntraClaims(tokenString string) (*EntraClaims, error) {
	if oidcProvider == nil {
		return nil, fmt.Errorf("OIDC provider not initialized — call InitOIDCProvider at startup")
	}

	ctx := context.Background()

	// Use pre-initialized verifier
	v, err := getVerifier()
	if err != nil {
		return nil, err
	}

	// - STEP 1: Verify token (signature + aud + iss)
	idToken, err := v.Verify(ctx, tokenString)
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	// - STEP 2: Extract claims
	var rc rawClaims
	if err := idToken.Claims(&rc); err != nil {
		return nil, fmt.Errorf("failed to extract claims: %w", err)
	}

	// - FIXED: scope validation (check for 'access' in space-delimited list)
	// Production Entra tokens have multiple scopes (e.g. "openid profile email access")
	// Must split on spaces and do exact element match to avoid "noaccess" / "fullaccess_denied" bypass
	scopes := strings.Fields(rc.Scope)
	hasAccessScope := false
	for _, scope := range scopes {
		// Accept either the bare scope "access" or a namespaced scope such as
		// "api://<client-id>/access" by matching the last path segment.
		seg := scope
		if strings.Contains(scope, "/") {
			parts := strings.Split(scope, "/")
			seg = parts[len(parts)-1]
		}
		if seg == "access" {
			hasAccessScope = true
			break
		}
	}
	if !hasAccessScope {
		return nil, fmt.Errorf("invalid scope: required 'access' not found in %s", rc.Scope)
	}

	// - STEP 3: Build safe claims object
	claims := &EntraClaims{
		OID:             rc.OID,
		Email:           rc.Email,
		Name:            rc.Name,
		PreferredUsername: rc.PreferredUsername,
		Groups:          rc.Groups,
	}

	return claims, nil
}
