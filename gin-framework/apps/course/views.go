package course

import "github.com/gin-gonic/gin"

func QueryCourse(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "查询课程信息"})
}
