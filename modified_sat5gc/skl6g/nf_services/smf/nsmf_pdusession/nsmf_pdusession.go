package main

import (
	"github.com/labstack/echo"
	"source/skl6g/config"
	"source/skl6g/nf_services/smf/nsmf_pdusession/services"
)

func main() {
	e := echo.New()
	e.POST("/sm-contexts", services.PostSmContexts)
	services.Init()

	services.ServicesRouterRegistration(e.Group(""))
	e.Start(config.SmfIp + ":8084")
}
