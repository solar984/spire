package user

import (
	"fmt"
	"github.com/Akkadius/spire/internal/database"
	"github.com/Akkadius/spire/internal/models"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	gocache "github.com/patrickmn/go-cache"
	"strconv"
	"strings"
	"time"
)

type ContextMiddleware struct {
	signingKey []byte
	db         *database.Resolver
	cache      *gocache.Cache
}

func NewContextMiddleware(
	db *database.Resolver,
	cache *gocache.Cache,
	config spireconfig.Config,
) *ContextMiddleware {
	return &ContextMiddleware{
		signingKey: config.JWTSigningKey(),
		db:         db,
		cache:      cache,
	}
}

type jwtCustomClaims struct {
	Authorized bool   `json:"authorized"`
	UserId     string `json:"userId"`
	jwt.StandardClaims
}

func (m ContextMiddleware) HandleHeader() echo.MiddlewareFunc {
	return middleware.JWTWithConfig(middleware.JWTConfig{
		SuccessHandler: m.successHandler,
		Skipper:        m.skipperHeader,
		SigningKey:     m.signingKey,
		Claims:         &jwtCustomClaims{},
	})
}

func (m ContextMiddleware) HandleQuerystring() echo.MiddlewareFunc {
	return middleware.JWTWithConfig(middleware.JWTConfig{
		SuccessHandler: m.successHandler,
		TokenLookup:    "query:jwt",
		Skipper:        m.skipperQuery,
		SigningKey:     m.signingKey,
		Claims:         &jwtCustomClaims{},
	})
}

func (m ContextMiddleware) skipperHeader(c echo.Context) bool {
	// Skip JWT signature validation if authenticated with basic auth
	if strings.Contains(c.Request().Header.Get("Authorization"), "Basic") {
		return true
	}

	// If we send an authorization header then we will go through our JWT signature validation logic
	if c.Request().Header.Get("Authorization") != "" {
		return false
	}

	// When we don't send an authorization header, we assume that the request
	// is not an authenticated user we will simply use the local default
	// PEQ database instance

	return true
}

func (m ContextMiddleware) skipperQuery(c echo.Context) bool {
	// If we send a query param header then we will go through our JWT signature validation logic
	if c.QueryParam("jwt") != "" {
		return false
	}

	// When we don't send an authorization header, we assume that the request
	// is not an authenticated user we will simply use the local default
	// PEQ database instance

	return true
}

func (m ContextMiddleware) successHandler(c echo.Context) {
	// signature validation
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(*jwtCustomClaims)
	userId, err := strconv.Atoi(claims.UserId)
	c.Set("user", models.User{})
	if err != nil || userId <= 0 {
		return
	}

	// cache user context for 10 minutes to refrain from repeated DB hits
	userKey := fmt.Sprintf("user-%v", userId)
	cachedUser, found := m.cache.Get(userKey)
	if found {
		c.Set("user", cachedUser)
		return
	}

	// fetch user if not in cache and set in request context
	var dbUser models.User
	m.db.GetSpireDb().Where("id = ? AND provider = ?", userId, LoginProviderLocal).Find(&dbUser)
	if dbUser.ID > 0 {
		c.Set("user", dbUser)
		m.cache.Set(userKey, dbUser, 10*time.Minute)
	}
}
