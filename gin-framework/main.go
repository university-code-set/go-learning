package main

import (
	"gin-framework/apps/course"
	"gin-framework/apps/user"
	"github.com/gin-gonic/gin"
)

func main() {
	var router = gin.Default()
	course.LoadViews(router)
	user.LoadViews(router)
	router.Run()
}
