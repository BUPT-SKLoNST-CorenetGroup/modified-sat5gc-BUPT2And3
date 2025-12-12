package dispatcher

import (
	"github.com/wmnsk/go-pfcp/message"
	"log"
	"net"
	"source/skl6g/nf_services/smf/pfcp/N4/handler"
)

//var tar string = "Association Setup Request"

func Dispatch(msg message.Message, addr *net.Addr) {
	switch msg.MessageTypeName() {
	case "Heartbeat Request":
		handler.HandlePfcpHeartbeatRequest(msg, addr)
	case "Heartbeat Response":
		handler.HandlePfcpHeartbeatResponse(msg, addr)
	case "PFD Management Request":
		handler.HandlePfcpPfdManagementRequest(msg, addr)
	case "PFD Management Response":
		handler.HandlePfcpPfdManagementResponse(msg, addr)
	case "Association Setup Request":
		handler.HandlePfcpAssociationSetupRequest(msg, addr)
	case "Association Setup Response":
		handler.HandlePfcpAssociationSetupResponse(msg, addr)
	case "Association Update Request":
		handler.HandlePfcpAssociationUpdateRequest(msg, addr)
	case "Association Update Response":
		handler.HandlePfcpAssociationUpdateResponse(msg, addr)
	case "Association Release Request":
		handler.HandlePfcpAssociationReleaseRequest(msg, addr)
	case "Association Release Response":
		handler.HandlePfcpAssociationReleaseResponse(msg, addr)
	case "Version Not Supported Response":
		handler.HandlePfcpVersionNotSupportedResponse(msg, addr)
	case "Node Report Request":
		handler.HandlePfcpNodeReportRequest(msg, addr)
	case "Node Report Response":
		handler.HandlePfcpNodeReportResponse(msg, addr)
	case "Session Set Deletion Request":
		handler.HandlePfcpSessionSetDeletionRequest(msg, addr)
	case "Session Set Deletion Response":
		handler.HandlePfcpSessionSetDeletionResponse(msg, addr)
	case "Session Establishment Request":
		handler.HandlePfcpSessionEstablishmentRequest(msg, addr)
	case "Session Establishment Response":
		handler.HandlePfcpSessionEstablishmentResponse(msg, addr)
	case "Session Modification Request":
		handler.HandlePfcpSessionModificationRequest(msg, addr)
	case "Session Modification Response":
		handler.HandlePfcpSessionModificationResponse(msg, addr)
	case "Session Deletion Request":
		handler.HandlePfcpSessionDeletionResquest(msg, addr)
	case "Session Deletion Response":
		handler.HandlePfcpSessionDeletionResponse(msg, addr)
	case "Session Report Request":
		handler.HandlePfcpSessionReportRequest(msg, addr)
	case "Session Report Response":
		handler.HandlePfcpSessionReportResponse(msg, addr)
	default:
		log.Printf("Unknown PFCP message type: %s", msg.MessageTypeName())
		return
	}
}
