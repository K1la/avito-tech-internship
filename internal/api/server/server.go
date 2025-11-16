package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func New(addr string, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: router,
	}
}
