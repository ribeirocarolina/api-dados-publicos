package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ribeirocarolina/api-dados-publicos/api"
)

func main() {

	server := api.Server{}
	server.Route = gin.New()

	server.Run()
}
