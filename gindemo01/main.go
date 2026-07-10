package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default() // 创建一个默认的路由引擎
	// 注册一个GET请求的路由，路径为"/"，处理函数为匿名函数，返回一个简单的字符串响应
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "值：%v", "Hello, World!")
	})
	r.GET("/news", func(c *gin.Context) {
		c.String(200, "值：%v", "Hello, News!")
	})
	r.POST("/add", func(c *gin.Context) {
		c.String(200, "值：%v", "Hello, Add!")
	})
	r.PUT("/edit", func(c *gin.Context) {
		c.String(200, "put请求")
	})
	r.Run(":8080") // 启动服务器，监听8080端口
}
