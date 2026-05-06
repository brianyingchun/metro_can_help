package main

import (
	"io"
	"log"
	"os"
	"metro_can_help/router"
	"github.com/gin-gonic/gin"
)

/*func main() {
	r := router.StartRouter()
	log.Fatal(autotls.Run(r, "projectd.sytes.net"))
}*/

func main() {
	// 打开或创建日志文件
	f, err := os.OpenFile("gin.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// 设置 Gin 的日志输出到文件
	gin.DefaultWriter = io.MultiWriter(f, os.Stdout)

	log.SetOutput(f)

	router := router.StartRouter()
	router.Run(":8080")
}
