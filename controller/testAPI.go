package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func TestAPI(c *gin.Context) {
	//from := c.PostForm("from")
	//to := c.PostForm("to")
	c.JSON(http.StatusOK, gin.H{
		"from":      "from",
		"staffid":   "5502849",
		"staffname": "Chuang*Ki",
		"to":        "to",
		"amount":    16,
		"note":      "for ajax test",
		"bank":      "Fubon",
		"branch":    "Main Station",
		"acno":      "wage account",
	})
}
