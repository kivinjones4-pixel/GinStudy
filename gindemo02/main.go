package main

import "github.com/gin-gonic/gin"

type UserList struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	r := gin.Default()
	r.LoadHTMLGlob("template/*") // 加载模板文件 写在路由上面
	r.GET("/", func(c *gin.Context) {
		c.String(200, "Hello, World!")
	})
	// json
	r.GET("json", func(c *gin.Context) {
		// type H map[string]any
		c.JSON(200, gin.H{
			"message": "Hello, World!",
		})
	})
	r.GET("userlist", func(c *gin.Context) {
		var userList []UserList
		userList = append(userList, UserList{Name: "Alice", Age: 25})
		userList = append(userList, UserList{Name: "Bob", Age: 30})
		c.JSON(200, userList)
	})
	// jsonp 可以传递回调函数 主要处理跨域问题
	r.GET("jsonp", func(c *gin.Context) {
		u := &UserList{Name: "Alice", Age: 25}
		c.JSONP(200, u)
	})
	// xml
	r.GET("xml", func(c *gin.Context) {
		u := &UserList{Name: "Alice", Age: 25}
		c.XML(200, u)
	})
	//html
	r.GET("news", func(c *gin.Context) {
		c.HTML(200, "news.html", gin.H{
			"title": "Hello, news!",
		})
	})
	r.GET("goods", func(c *gin.Context) {
		c.HTML(200, "goods.html", gin.H{
			"title": "Hello, goods!",
		})
	})
	r.Run(":8080")
}
