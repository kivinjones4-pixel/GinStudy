package main

import (
	"encoding/xml"
	"fmt"

	"github.com/gin-gonic/gin"
)

type UserInfo struct {
	Username string `form:"username" json:"username"`
	Password string `form:"password" json:"password"`
}
type Article struct {
	// 结构体字段必须大写开头（导出），并加上 xml 标签
	XMLName xml.Name `xml:"Article"`
	Title   string   `xml:"Title"`
	Content string   `xml:"Content"`
}

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		username := c.Query("username")
		age := c.Query("age")
		// 获取查询参数，如果参数不存在，则使用默认值
		message := c.DefaultQuery("message", "hello world")
		c.JSON(200, gin.H{
			"username": username,
			"age":      age,
			"message":  message,
		})
	})
	r.GET("getUser", func(c *gin.Context) {
		user := &UserInfo{}
		err := c.ShouldBind(&user)
		if err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(200, user)
	})
	r.POST("/login", func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		age := c.DefaultPostForm("age", "20")
		fmt.Println(username, password, age)
		c.JSON(200, gin.H{
			"username": username,
			"password": password,
			"age":      age,
		})
	})
	r.POST("/xml", func(c *gin.Context) {
		var article Article

		// 直接使用 Gin 内置的 XML 绑定方法
		if err := c.ShouldBindXML(&article); err == nil {
			// 成功解析，返回 XML
			c.XML(200, article)
		} else {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
		}
	})
	r.Run(":8080")
}
