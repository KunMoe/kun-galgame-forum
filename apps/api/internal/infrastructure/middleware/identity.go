package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type IdentityOutcome int

const (
	IdentityAnonymous IdentityOutcome = iota
	IdentitySessionMissing
	IdentitySessionStoreError
	IdentitySessionRefreshDead
	IdentitySessionRefreshTransient
	IdentityBanned
	IdentitySessionInternalError
	IdentitySessionOK
	IdentityBearerOK
	IdentityBearerInvalid
	IdentityBearerKeysUnavailable
	IdentityBearerProvisioningFailed
)

func (o IdentityOutcome) String() string {
	switch o {
	case IdentityAnonymous:
		return "anonymous"
	case IdentitySessionMissing:
		return "session missing"
	case IdentitySessionStoreError:
		return "session store error"
	case IdentitySessionRefreshDead:
		return "session refresh dead"
	case IdentitySessionRefreshTransient:
		return "session refresh transient"
	case IdentityBanned:
		return "banned"
	case IdentitySessionInternalError:
		return "session internal error"
	case IdentitySessionOK:
		return "session ok"
	case IdentityBearerOK:
		return "bearer ok"
	case IdentityBearerInvalid:
		return "bearer invalid"
	case IdentityBearerKeysUnavailable:
		return "bearer keys unavailable"
	case IdentityBearerProvisioningFailed:
		return "bearer provisioning failed"
	default:
		return fmt.Sprintf("IdentityOutcome(%d)", int(o))
	}
}

type Identity struct {
	Outcome     IdentityOutcome
	User        *UserInfo
	AccessToken string
	// Session is the token of the web session, empty for a Bearer request.
	Session string
	Err     error
}

func (id Identity) OK() bool {
	return id.Outcome == IdentitySessionOK || id.Outcome == IdentityBearerOK
}

type identityKey struct{}

// WithIdentity carries who is asking, and the token they asked with.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

func GetUser(ctx context.Context) *UserInfo {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id.User
}

func GetAccessToken(ctx context.Context) string {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id.AccessToken
}

// GetSession is the key of the caller's web session.
func GetSession(ctx context.Context) string {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id.Session
}

// ResolveIdentity reads the credential of r. It writes a renewed session cookie
// to w, and nothing else.
func (a *Authenticator) ResolveIdentity(w http.ResponseWriter, r *http.Request) Identity {
	if token, ok := bearerToken(r); ok {
		return a.bearer.resolve(r.Context(), token)
	}
	return a.resolveSession(w, r)
}

func (a *Authenticator) resolveSession(w http.ResponseWriter, r *http.Request) Identity {
	rdb, oauthClient := a.rdb, a.oauthClient

	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		return Identity{Outcome: IdentityAnonymous}
	}
	token := cookie.Value

	ctx := r.Context()
	val, err := rdb.Get(ctx, SessionKey(token)).Result()
	if err != nil {
		if err == redis.Nil {
			return Identity{Outcome: IdentitySessionMissing, Err: err}
		}
		return Identity{Outcome: IdentitySessionStoreError, Err: err}
	}

	var session SessionData
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		return Identity{Outcome: IdentitySessionMissing, Err: err}
	}

	const refreshSkew = 30 * time.Second
	needsRefresh := session.OAuthExpiresAt > 0 &&
		time.Now().Add(refreshSkew).Unix() > session.OAuthExpiresAt
	if needsRefresh {
		lockKey := "refresh_lock:" + token
		locked, _ := rdb.SetNX(ctx, lockKey, "1", 15*time.Second).Result()
		if locked {
			outcome, rerr := refreshSession(ctx, rdb, oauthClient, token, &session, a.marshal)
			rdb.Del(ctx, lockKey)
			if outcome != IdentitySessionOK {
				return Identity{Outcome: outcome, Err: rerr}
			}
		} else if outcome, werr := waitForRefresh(ctx, rdb, lockKey, token, &session); outcome != IdentitySessionOK {
			return Identity{Outcome: outcome, Err: werr}
		}
	}

	renewSlidingSession(ctx, w, rdb, token)
	return Identity{
		Outcome:     IdentitySessionOK,
		User:        &session.UserInfo,
		AccessToken: session.OAuthAccessToken,
		Session:     token,
	}
}
