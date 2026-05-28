package actor

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"invent-web-app/internal/api/response"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/pkg/auth"
	"invent-web-app/internal/pkg/session"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type contextKey string

const actorKey contextKey = "current_actor"

const (
	RoleUser             = "user"
	RoleLaborant         = "laborant"
	RoleInventoryManager = "inventory_manager"
	RoleAdmin            = "admin"
)

const accessCookieName = "access_token"

func cookieSecure() bool {
	v := strings.ToLower(os.Getenv("COOKIE_SECURE"))
	return v == "1" || v == "true" || v == "yes"
}

func cookieSameSite() http.SameSite {
	switch strings.ToLower(os.Getenv("COOKIE_SAMESITE")) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

// Authenticate пытается определить актера из JWT (cookie или заголовка Authorization)
// и проверяет существование его сессии в Redis. Если токен отсутствует или недействителен,
// просто продолжает выполнение без актера (для публичных эндпоинтов).
func Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Для разработки/тестирования: позволяем переопределять актера через заголовки.
		// Если заголовок задан — пропускаем JWT/Redis.
		if hdrRole := ctx.GetHeader("X-Actor-Role"); hdrRole != "" {
			var id uint64 = 1
			if hdrID := ctx.GetHeader("X-Actor-Id"); hdrID != "" {
				if v, err := strconv.ParseUint(hdrID, 10, 64); err == nil {
					id = v
				}
			}
			a := &ds.User{
				ID:       uint(id),
				Username: ctx.GetHeader("X-Actor-Username"),
				Email:    ctx.GetHeader("X-Actor-Email"),
				Role:     hdrRole,
			}
			ctx.Set(string(actorKey), a)
			ctx.Next()
			return
		}

		tokenString := ""
		if authHeader := ctx.GetHeader("Authorization"); strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			tokenString = strings.TrimSpace(authHeader[7:])
		}
		if tokenString == "" {
			if v, err := ctx.Cookie(accessCookieName); err == nil {
				tokenString = v
			}
		}
		if tokenString == "" {
			// Попытка доступа без токена к защищённым маршрутам будет поймана в RequireAuth/RequireRoles.
			ctx.Next()
			return
		}

		claims, err := auth.ParseAccessToken(tokenString)
		if err != nil || claims == nil {
			ctx.Next()
			return
		}
		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
			ctx.Next()
			return
		}
		if claims.ID == "" || claims.Subject == "" {
			ctx.Next()
			return
		}

		// Проверка сессии в Redis (отзыв).
		_, ok, err := session.GetUserID(ctx, claims.ID)
		if err != nil || !ok {
			ctx.Next()
			return
		}

		uid, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || uid == 0 {
			ctx.Next()
			return
		}
		ctx.Set(string(actorKey), &ds.User{
			ID:   uint(uid),
			Role: claims.Role,
		})

		ctx.Next()
	}
}

func Get(ctx *gin.Context) *ds.User {
	if v, ok := ctx.Get(string(actorKey)); ok {
		if a, ok := v.(*ds.User); ok && a != nil {
			return a
		}
	}
	return nil
}

func HasRole(userRole string, allowed ...string) bool {
	if userRole == RoleAdmin {
		return true
	}
	for _, r := range allowed {
		if userRole == r {
			return true
		}
	}
	return false
}

func RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		a := Get(ctx)
		if a == nil || a.ID == 0 {
			logrus.WithFields(logrus.Fields{
				"http_method": ctx.Request.Method,
				"path":        ctx.Request.URL.Path,
				"status":      http.StatusUnauthorized,
				"client_ip":   ctx.ClientIP(),
			}).Warn("auth_missing_token_or_session")
			response.Unauthorized(ctx, http.StatusText(http.StatusUnauthorized))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

func RequireRoles(allowed ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		a := Get(ctx)
		if a == nil || !HasRole(a.Role, allowed...) {
			fields := logrus.Fields{
				"http_method": ctx.Request.Method,
				"path":        ctx.Request.URL.Path,
				"status":      http.StatusForbidden,
				"client_ip":   ctx.ClientIP(),
			}
			if a != nil {
				fields["actor_id"] = a.ID
				fields["actor_role"] = a.Role
			}
			logrus.WithFields(fields).Warn("access_denied")
			response.Forbidden(ctx, http.StatusText(http.StatusForbidden))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

func SetAccessCookie(ctx *gin.Context, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	ctx.SetSameSite(cookieSameSite())
	ctx.SetCookie(accessCookieName, token, maxAge, "/", "", cookieSecure(), true)
}

func ClearAccessCookie(ctx *gin.Context) {
	ctx.SetSameSite(cookieSameSite())
	ctx.SetCookie(accessCookieName, "", -1, "/", "", cookieSecure(), true)
}
