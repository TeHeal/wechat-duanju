package httpx

import "github.com/gin-gonic/gin"

const userIDKey = "dj.user_id"

// SetUserID 由登录中间件在校验令牌后写入当前用户 ID。
func SetUserID(c *gin.Context, id string) { c.Set(userIDKey, id) }

// UserID 当前登录用户的 ID；需要登录的接口里一定有值（中间件已校验）。
func UserID(c *gin.Context) string { return c.GetString(userIDKey) }
