package service

import (
	"log"
	"net/http"
	"rest-api-example/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// We are assuming the JWT token is a Bearer token
const authPrefix = "Bearer "

func Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.Request.Header.Get("Authorization")
		log.Println("Auth header received: ", authHeader)
		if len(authHeader) == 0 || !strings.HasPrefix(authHeader, authPrefix) {
			log.Println("Authorization header not present or invalid: ", authHeader)
			// stop downstream handlers
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not Authorized."})
			return
		}
		token := strings.TrimPrefix(authHeader, authPrefix)
		log.Println("Token found: ", token)
		if utils.IsValidToken(ctx, token) != nil {
			log.Println("Token is not valid!")
			// stop downstream handlers
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not Authorized."})
			return
		}
		log.Println("Valid token found!")
		ctx.Next()
	}
}