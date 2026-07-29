package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ribeirocarolina/api-dados-publicos/interfaces"
)

type socioeconomicoHandler struct {
	socioeconomico interfaces.SocioeconomicoUseCase
}

func NewSocioeconomicoHandler(s *gin.RouterGroup,
	socioeconomico interfaces.SocioeconomicoUseCase,
) {
	hand := &socioeconomicoHandler{
		socioeconomico: socioeconomico,
	}

	s.GET("/:codigoIBGE", hand.BuscaBeneficios)
}

func (s *socioeconomicoHandler) BuscaBeneficios(c *gin.Context) {

	codigoIBGE := c.Query("codigoIBGE")

	if codigoIBGE == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "codigoIBGE é obrigatório",
		})
		return
	}

	beneficios, err := s.socioeconomico.BuscarBolsaFamiliaCidade(codigoIBGE)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, beneficios)

}
