package router

import (
	"metro_can_help/controller"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func StartRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	//gin.SetMode(gin.DebugMode)
	//f, _ := os.Create("gin.log")
	//gin.DefaultWriter = io.MultiWriter(f)
	router := gin.Default()
	router.Use(gin.Logger())
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT"}
	corsConfig.AllowHeaders = []string{"Authorization", "Origin", "Content-Type"}
	corsConfig.AllowCredentials = true
	corsConfig.ExposeHeaders = []string{"Content-Length"}
	corsConfig.MaxAge = 12 * time.Hour
	router.Use(cors.New(corsConfig))

	//router.LoadHTMLGlob("template/*")
	//回傳json格式的圖片路徑
	router.GET("/controller/testapi", controller.TestAPI)

	return router
}
