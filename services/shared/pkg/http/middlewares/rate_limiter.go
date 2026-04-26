package middlewares

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RateLimiterConfig struct {
	MaxRequests int
	Window      time.Duration
}

type RateLimiterDependencies struct {
	Redis  *redis.Client
	Config RateLimiterConfig
}

func NewRateLimiter(deps RateLimiterDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		ctx := c.Request.Context()

		var key string
		md, ok := metadata.GetRequestMetadata(ctx)
		if !ok {
			key = strings.Join([]string{"ratelimit", "ip", c.ClientIP()}, ":")
		} else if md.UserId != uuid.Nil {
			key = strings.Join([]string{"ratelimit", "user", md.UserId.String()}, ":")
		} else {
			key = strings.Join([]string{"ratelimit", "ip", md.IP}, ":")
		}

		count, err := deps.Redis.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			deps.Redis.Expire(ctx, key, deps.Config.Window)
		}

		ttl, _ := deps.Redis.TTL(ctx, key).Result()

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.Itoa(deps.Config.MaxRequests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(max(0, deps.Config.MaxRequests-int(count))))

		if int(count) > deps.Config.MaxRequests {
			retryAfter := int(ttl.Seconds())
			if retryAfter <= 0 {
				retryAfter = int(deps.Config.Window.Seconds())
			}
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.Error(http.New().TooManyRequestsError("Bạn đã gửi quá nhiều yêu cầu. Vui lòng thử lại sau.").AsWarn().WithLoggerMessage(fmt.Sprintf("ip=%s userId=%s", md.IP, md.UserId)))
			return
		}

		c.Next()
	}
}
