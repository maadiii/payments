package util

import (
	"context"
	"net/http"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa/errors"
)

// The gateway server set X-User-Id as authenticated user id by authorzie middleware
func CheckUserIdHeader(c context.Context, rc *app.RequestContext) {
	userId := string(rc.GetHeader(userIdHeader))
	if len(userId) != 0 {
		rc.Next(context.WithValue(c, UserIDCtxKey{}, userId))

		return
	}

	_ = rc.AbortWithError(http.StatusUnauthorized, errors.WrapCK(nil, errors.CodeInternal, emptyUserIdHeader))
}

func Authorize(jwt *gojwt.JwtPublic) app.HandlerFunc {
	return func(c context.Context, rc *app.RequestContext) {
		scheme, token, found := strings.Cut(string(rc.GetHeader(authorization)), " ")
		if !found || token == "" || !strings.EqualFold(scheme, bearer) {
			rc.Header(authenticateResponseHeader, bearer)
			_ = rc.AbortWithError(http.StatusUnauthorized, errors.Unauthorized(invalidAuthorizationHeader))

			return
		}

		claims, err := jwt.ValidateAccess(c, token)
		if err != nil {
			rc.Header(authenticateResponseHeader, bearer)
			_ = rc.AbortWithError(http.StatusUnauthorized, errors.Unauthorized(invalidToken))

			return
		}

		rc.Request.Header.Del(userIdHeader)
		rc.Request.SetHeader(userIdHeader, claims.Subject)
	}
}

const (
	authorization              = "Authorization"
	bearer                     = "Bearer"
	authenticateResponseHeader = "WWW-Authenticate"
	userIdHeader               = "X-User-Id"

	emptyUserIdHeader          = "empty user id header"
	invalidAuthorizationHeader = "invalid authorization header"
	invalidToken               = "invalid token"
)

type UserIDCtxKey struct{}
