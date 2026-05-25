package main

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/index", func(c *gin.Context) {
		var data = gin.H{"msg": "hello world!"}
		c.JSON(200, data)
	})
	// 获取查询参数
	router.GET("/query", func(c *gin.Context) {
		res := c.Query("name")
		c.JSON(200, gin.H{"查询参数": res})
	})
	// 获取表单参数
	router.POST("/submit", func(c *gin.Context) {
		res := c.PostForm("name")
		c.JSON(200, gin.H{"表单参数": res})
	})
	// 获取JSON数据
	router.POST("/json", func(c *gin.Context) {
		res, err := c.GetRawData()
		var data map[string]interface{}
		if err == nil {
			err := json.Unmarshal(res, &data)
			if err == nil {
				fmt.Println(data)
				c.JSON(200, gin.H{"msg": "ok"})
			}
		}
	})
	// 获取路径参数
	router.GET("/path/:name", func(c *gin.Context) {
		res := c.Param("name")
		c.JSON(200, gin.H{"路径参数": res})
	})
	router.Run()
}
