package api

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ribeirocarolina/api-dados-publicos/api/handler"
	"github.com/ribeirocarolina/api-dados-publicos/repository"
	usecase "github.com/ribeirocarolina/api-dados-publicos/useCase"
)

type Server struct {
	port         string
	Route        *gin.Engine
	RouteGroupV0 *gin.RouterGroup
	RouteGroupV1 *gin.RouterGroup
}

const (
	GROUPREQUEST = "/api"
)

func (s *Server) Run() {

	s.Route.Use(gin.Recovery())

	mux := http.NewServeMux()

	client := http.Client{}

	socioeconomicoRepository := repository.NewsocioeconomicoRepository(&client)
	socioeconomicoUseCase := usecase.NewSocioeconomicoUseCase(socioeconomicoRepository)

	s.RouteGroupV0 = s.Route.Group("/")
	s.RouteGroupV1 = s.Route.Group(GROUPREQUEST)

	handler.NewSocioeconomicoHandler(s.RouteGroupV1.Group("/bolsafamilia"), socioeconomicoUseCase)

	log.Printf("Servidor iniciado na porta %s\n", s.port)
	fmt.Println("Servidor iniciado na porta %s\n", s.port)

	err := http.ListenAndServe(":"+s.port, mux)
	if err != nil {
		log.Printf("Erro ao iniciar o servidor %s\n", s.port)
		os.Exit(1)

	}
}
