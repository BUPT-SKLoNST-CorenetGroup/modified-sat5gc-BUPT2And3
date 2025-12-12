package test

import (
	"fmt"
	"source/skl6g/nf_services/amf/namf_communication/handler"
)

func Test1() {
	handler.Logger.Info("123")
	fmt.Println(handler.AMFContext.AmfId)
	test()
}
func test() {
	handler.Logger.Info("456")
}
