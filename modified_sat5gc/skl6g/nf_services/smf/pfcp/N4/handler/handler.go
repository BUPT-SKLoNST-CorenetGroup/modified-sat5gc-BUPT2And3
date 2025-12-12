package handler

import (
	"fmt"
	"log"
	"net"
	"source/skl6g/nf_services/smf"
	"source/skl6g/nf_services/smf/pfcp/N4/transport"
	"source/skl6g/nf_services/smf/pfcp/context"
	"strconv"

	"github.com/wmnsk/go-pfcp/message"
)

var flag int = 0

func HandlePfcpHeartbeatRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.HeartbeatRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("[smf-heartbeat-resquest]got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("[smf-heartbeat-resquest]got: %s with TS: %s", ty, ts)
	}

	transport.SendPfcpHeartbeatResponse(smf.Cpaddr)
}

func HandlePfcpHeartbeatResponse(msg message.Message, addr *net.Addr) {
	hbres, ok := msg.(*message.HeartbeatResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbres.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("[smf-heartbeat-response]got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("[smf-heartbeat-response]got: %s with TS: %s", ty, ts)
	}
	upf := context.RetrieveUPFNodeByNodeID(smf.Upaddr)
	upf.UPFStatus = context.HeartbeatSettingUp
}

// Association set up
func HandlePfcpAssociationSetupRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.AssociationSetupRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	nodeId, err := hbreq.NodeID.NodeID()
	//log.Printf("type the Node ID: %s with the same IP: %d", nodeId, &addr)

	transport.SendPfcpAssociationSetupResponse(nodeId)
}

func HandlePfcpAssociationSetupResponse(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.AssociationSetupResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("[smf-got-association-response]got: %s with TS: %s", ty, ts)
	}

	nodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s", err)
	}
	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.AssociatedSetUpSuccess
}

// Session establishment
func HandlePfcpSessionEstablishmentRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.SessionEstablishmentRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	ts, err := hbreq.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
	if err != nil {
		log.Printf("got: %s with invalid TS: %s", ty, err)
	} else {
		log.Printf("got: %s with TS: %s", ty, ts)
	}

	//deal with the request message
	CpNodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s", err)
	}

	SmfSeid := hbreq.SEID()
	//SmfSmContext := context.GetSMContextBySEID(SmfSeid)

	UpNodeIp := "nodeId"
	var UpfSeid uint64 = 1
	sm_context := context.NewSMContext(UpfSeid)
	pfcpcontext := context.NewPfcpContext(UpNodeIp, sm_context.LocalSEID)

	pfcpcontext.NodeID = UpNodeIp
	pfcpcontext.LocalSEID = UpfSeid
	pfcpcontext.RemoteSEID = SmfSeid

	pfcpcontext.CPDRs.PDRID = 0x05
	pfcpcontext.CPDRs.PDI.LocalFTeid.Teid = 0x02
	pfcpcontext.CPDRs.PDI.LocalFTeid.Ipv4Address = smf.Upaddr
	if flag == 0 {
		pfcpcontext.CPDRs.PDI.UEIPAddress = smf.UeIpStr
		flag = 1
	}else if flag == 1 {
		pfcpcontext.CPDRs.PDI.UEIPAddress = smf.UeIpStr2
	}

	// pfcpcontext.CPDRs.PDI.UEIPAddress = smf.UeIpStr

	transport.SendPfcpSessionEstablishmentResponse(CpNodeId, pfcpcontext)
}

func HandlePfcpSessionEstablishmentResponse(msg message.Message, addr *net.Addr) {
	hbres, ok := msg.(*message.SessionEstablishmentResponse) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}
	ty := msg.MessageTypeName()
	log.Printf("smf/pfcp/N4/handler.go[smf]got: %s", ty)

	nodeId, err := hbres.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s", err)
	}

	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.SessionEstablishSuccess
}

func HandlePfcpSessionModificationRequest(msg message.Message, addr *net.Addr) {
	hbreq, ok := msg.(*message.SessionModificationRequest) // get the parsed message data's heartbeat
	if !ok {
		log.Printf("got unexpected message: %s", msg.MessageTypeName())
	}

	ty := msg.MessageTypeName()
	log.Printf("got: %s", ty)

	nodeId, err := hbreq.NodeID.NodeID()
	if err != nil {
		log.Printf("type the err: %s", err)
	}

	SmfSeid := hbreq.SEID()
	fmt.Println(SmfSeid)

	//SmfSmContext := context.GetSMContextBySEID(SmfSeid)
	//Smfpfcpcontext := SmfSmContext.PFCPContext[nodeId]

	//Smfpfcpcontext := context.FindPfcpcontextByNodeID(nodeId, SmfSeid)

	ueaddr := createUeIp(smf.IPnum)
	smf.IPnum++
	Smfpfcpcontext := context.NewPfcpContext(nodeId, 1)
	Smfpfcpcontext.CPDRs.PDI.LocalFTeid.Ipv4Address = smf.RANaddr
	Smfpfcpcontext.CPDRs.PDI.LocalFTeid.Teid = 1
	Smfpfcpcontext.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.Teid = 0x01
	Smfpfcpcontext.CPDRs.PDI.UEIPAddress = ueaddr
	fmt.Println(Smfpfcpcontext.CPDRs.PDI.UEIPAddress)

	UpNodeIp := smf.Upaddr
	var UpfSeid uint64 = 1
	sm_context := context.NewSMContext(UpfSeid)
	pfcpcontext := context.NewPfcpContext(UpNodeIp, sm_context.LocalSEID)
	pfcpcontext.CPDRs.PDI.UEIPAddress = ueaddr

	//sm_context := context.GetSMContextBySEID(UpfSeid)
	//pfcpcontext := sm_context.PFCPContext[UpNodeIp]
	fmt.Println(pfcpcontext.CPDRs.PDI.UEIPAddress)

	transport.SendPfcpSessionModificationResponse(nodeId, pfcpcontext)
}

func HandlePfcpSessionModificationResponse(msg message.Message, addr *net.Addr) {
	ty := msg.MessageTypeName()
	log.Printf("got: %s", ty)

	nodeId := smf.Upaddr
	upf := context.RetrieveUPFNodeByNodeID(nodeId)
	upf.UPFStatus = context.SessionModifiedSuccess
}

func createUeIp(ipNum int) string {
	//ueIpList := []string{strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(100)),
	//	strconv.Itoa(rand.Intn(100)), strconv.Itoa(rand.Intn(10)),}
	//ueIp := ueIpList[0] + "." + ueIpList[1] + "." + ueIpList[2] + "." + ueIpList[3]
	ueIpList := []int{60, 60, 0 + ipNum/100, ipNum % 100}
	ueIp := strconv.Itoa(ueIpList[0]) + "." + strconv.Itoa(ueIpList[1]) + "." + strconv.Itoa(ueIpList[2]) + "." + strconv.Itoa(ueIpList[3])
	return ueIp
}

// ----------------------
func HandlePfcpPfdManagementRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpPfdManagementResponse(smf.Cpaddr)
}

func HandlePfcpPfdManagementResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP PFD Management Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationUpdateRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpAssociationUpdateResponse(smf.Cpaddr)
}

func HandlePfcpAssociationUpdateResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpAssociationReleaseRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpAssociationReleaseResponse(smf.Cpaddr)
}

func HandlePfcpAssociationReleaseResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionDeletionResquest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionDeletionResponse(smf.Cpaddr)
}

func HandlePfcpSessionDeletionResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Association Update Response handling is not implemented") // modify
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionSetDeletionRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionSetDeletionResponse(smf.Cpaddr)
}

func HandlePfcpSessionSetDeletionResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Session Set Deletion Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpSessionReportRequest(msg message.Message, addr *net.Addr) {
	log.Printf("type the message: %s", msg.MessageTypeName())
	transport.SendPfcpSessionReportResponse(smf.Cpaddr)
}

func HandlePfcpSessionReportResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Session Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpVersionNotSupportedResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Version Not Support Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportRequest(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Node Report Request handling is not implemented")
	tmp := []byte{1}
	return tmp
}

func HandlePfcpNodeReportResponse(msg message.Message, addr *net.Addr) []byte {
	log.Printf("PFCP Node Report Response handling is not implemented")
	tmp := []byte{1}
	return tmp
}
