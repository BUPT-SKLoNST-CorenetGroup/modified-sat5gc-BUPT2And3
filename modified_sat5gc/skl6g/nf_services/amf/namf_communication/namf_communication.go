package main

/*
#cgo LDFLAGS: -lssl -lcrypto
#include "libcmac.h"
*/
import "C"
import (
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"os"
	config2 "source/skl6g/config"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	communication2 "source/skl6g/nf_services/amf/namf_communication/services"
	ngap2 "source/skl6g/utils/ngap"
	service2 "source/skl6g/utils/ngap/service"
)

func main() {
	amfPort := "8082"
	e := echo.New()

	//Init AMF
	handler2.Init(e.Group(""), amfPort)

	communication2.NewRouter(e.Group(""))
	//open http server
	amfIP := ""
	AMFAddress := amfIP + ":" + amfPort
	handler2.Logger.Info("namf_communication[AMF]Bind IP Address",
		zap.String("ip", amfIP),
		zap.String("port", amfPort),
	)
	// update count for security
	countFilePath := "../../../config/count.txt"
	err := os.WriteFile(countFilePath, []byte("0"), 0644)
	if err != nil {
		handler2.Logger.Error("Failed to write count file", zap.Error(err))
	}
	//certFilePath := "./auth/cert.pem"
	//ketFilePath := "./auth/key.pem"
	//e.StartTLS(AMFAddress, certFilePath, ketFilePath)

	go e.Start(AMFAddress)

	//open ngap server
	service2.Run(config2.NgapIPList, 38412, ngap2.Dispatch)
}
