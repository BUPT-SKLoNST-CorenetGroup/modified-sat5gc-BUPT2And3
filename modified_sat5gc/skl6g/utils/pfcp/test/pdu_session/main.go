package main

import (
	"source/skl6g/utils/pfcp/N4/dispatcher"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
)

func main() {
	udp.Run(dispatcher.Dispatch, "127.0.0.1:8805")
	cpNodeId := context.Cpaddr
	upNodeId := context.Upaddr
	var CpSeid uint64 = 1
	sm_context := context.NewSMContext(CpSeid)
	pfcpcontext := context.NewPfcpContext(cpNodeId, sm_context.LocalSEID)
	transport.SendPfcpSessionEstablishmentRequest(upNodeId, pfcpcontext)
}
