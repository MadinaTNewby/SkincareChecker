package health

import "github.com/gin-gonic/gin"

func HealthCheck(ctx *gin.Context) {
	ctx.JSON(200, "I am ok!")
}
