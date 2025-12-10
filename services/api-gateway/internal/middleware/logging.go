package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Printf("Входящий запрос: Method=%s, Path=%s, ClientIP=%s\n", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		fmt.Println("Заголовки:")
		for name, values := range c.Request.Header {
			fmt.Printf("  %s: %v\n", name, values)
		}
		fmt.Println("---")

		c.Next()

		fmt.Printf("Статус ответа: %d\n", c.Writer.Status())
	}
}
