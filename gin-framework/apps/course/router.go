package course

import "github.com/gin-gonic/gin"

func LoadViews(r *gin.Engine) {
	r.GET("/course", QueryCourse)
}
