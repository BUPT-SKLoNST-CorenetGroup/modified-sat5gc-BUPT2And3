package main

import (
	"fmt"
	"source/skl6g/utils/pfcp/N4/dispatcher"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
	"time"
)

func main() {
	fmt.Println("main executed")
	addrsid := context.Upaddr + ":8805"
	udp.Run(dispatcher.Dispatch, addrsid)
	time.Sleep(time.Second * 100)
}
