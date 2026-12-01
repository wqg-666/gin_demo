package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func func5(context *gin.Context) {
	fmt.Printf("func5\n")
	value, ok := context.Get("name")
	if ok {
		vStr := value.(string) //类型转换
		fmt.Println(vStr)
	}
}

func func4(context *gin.Context) {
	fmt.Printf("func4\n")
	context.Set("name", "qiqi")
}

func func3(context *gin.Context) {
	fmt.Printf("func3\n")
	//context.Abort()
}

func func2(context *gin.Context) {
	fmt.Printf("func2 before\n")
	context.Next()
	fmt.Printf("func2 after\n")
}

func func1(context *gin.Context) {
	fmt.Printf("func1\n")
}
func main() {
	r := gin.Default()
	r.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	//中间件
	//用Group生成一个路由组，针对当前的路由组使用func1,func2中间件
	shopGroup := r.Group("/shop", func1, func2) // 组前缀 /shop
	shopGroup.Use(func3)                        //再调用Use添加中间件func3

	shopGroup.GET("/index", func4, func5) // 拼接后：/shop/index

	//http://127.0.0.1:8080/shop/index
	//1.func3中无c.Abort()
	//func1
	//func2 before
	//func3
	//func4
	//func5
	//func2 after

	//2.func3中有c.Abort()

	//func1
	//func2 before
	//func3
	//func2 after

	//3.func4 Set, func5 Get，func3中无c.Abort()

	//func1
	//func2 before
	//func3
	//func4
	//func5
	//qiqi  // func5 Get到func4 Set的信息
	//func2 after
	r.Run(":8080")
}
