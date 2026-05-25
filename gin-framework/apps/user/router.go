package user

import "github.com/gin-gonic/gin"

func LoadViews(r *gin.Engine) {
	r.GET("/login", Login)
}
