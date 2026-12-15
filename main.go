// povgame-git：封装内嵌 Gitea 的 REST，做权限翻译与流水线调度。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"service": "povgame-git"}})
	})
	_ = r.Run(":8082")
}
