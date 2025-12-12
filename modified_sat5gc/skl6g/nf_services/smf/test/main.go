package main

import (
	"log"
	"source/skl6g/nf_services/smf/nsmf_pdusession/handler"
	"source/skl6g/utils/pfcp/N4/dispatcher"
	"source/skl6g/utils/pfcp/N4/transport"
	"source/skl6g/utils/pfcp/N4/udp"
	"source/skl6g/utils/pfcp/context"
	"time"
)

func main() {
	ueIpNum := 0
	log.Printf("Another thread beginning")
	udp.Run(dispatcher.Dispatch, "127.0.0.1:8805")
	nodeId := context.Upaddr
	upf := context.NewUPF(nodeId)
	transport.SendPfcpAssociationSetupRequest(nodeId)
	time.Sleep(time.Second * 5)
	if upf.UPFStatus == context.AssociatedSetUpSuccess {
		go func() {
			ticker := time.NewTicker(time.Second * 5)

			for {
				<-ticker.C
				transport.SendPfcpHeartbeatRequest(nodeId)
				time.Sleep(time.Second * 1)
				if upf.UPFStatus == context.HeartbeatSettingUp {
					log.Printf("heartbeat successful!")
				}
			}
		}()
	}
	time.Sleep(time.Second * 10)
	if upf.UPFStatus == context.HeartbeatSettingUp {
		cpNodeId := context.Cpaddr  // smf ip
		upNodeId := context.UPFaddr // upf ip
		//var CpSeid uint64 = 0
		var CpSeid uint64 = uint64(ueIpNum)
		sm_context := context.NewSMContext(CpSeid)
		pfcpcontext := context.NewPfcpContext(cpNodeId, sm_context.LocalSEID)
		log.Printf("pfcpcontext.NodeId = %s", pfcpcontext.NodeID)
		transport.SendPfcpSessionEstablishmentRequest(upNodeId, pfcpcontext)
		//transport.SendPfcpSessionEstablishmentRequest(nodeId)
		time.Sleep(time.Second * 3)
		if upf.UPFStatus == context.SessionEstablishSuccess {
			//pfcpcontext.CPDRs.PDI.UEIPAddress = "60.60.0.1"
			pfcpcontext.CPDRs.PDI.UEIPAddress = handler.CreateUeIp(ueIpNum)
			transport.SendPfcpSessionModificationRequest(nodeId, pfcpcontext)
		}
	}

	for {
		time.Sleep(time.Second * 1)
	}
}
