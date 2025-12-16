package handler

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

func ProxyTo(serviceURL string) gin.HandlerFunc {
	target, _ := url.Parse(serviceURL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Proxy error: %v", err)
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error": "service unavailable"}`))
	}

	return func(c *gin.Context) {
		if userID, exists := c.Get("user_id"); exists {
			c.Request.Header.Set("X-User-ID", userID.(string))
		}

		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				log.Println("Proxy: error reading body:", err)
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}
			c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			proxy.Director = func(req *http.Request) {
				req.URL.Scheme = target.Scheme
				req.URL.Host = target.Host
				req.URL.Path = c.Request.URL.Path
				req.URL.RawQuery = c.Request.URL.RawQuery
				req.Header = c.Request.Header
				req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
