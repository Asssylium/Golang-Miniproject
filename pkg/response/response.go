package response

import "github.com/gin-gonic/gin"

type Body struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Body{Success: true, Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(201, Body{Success: true, Data: data})
}

func Message(c *gin.Context, status int, msg string) {
	c.JSON(status, Body{Success: status < 400, Message: msg})
}

func Err(c *gin.Context, status int, err string) {
	c.JSON(status, Body{Success: false, Error: err})
}
