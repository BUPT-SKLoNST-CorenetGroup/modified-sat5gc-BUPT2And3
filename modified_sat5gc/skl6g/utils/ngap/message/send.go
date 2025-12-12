package message

import (
	"encoding/hex"
	models "source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	service "source/skl6g/utils/ngap/service"

	"go.uber.org/zap"
)

func SendNGSetupResponse(ran *models.AMFRan) {
	handler.Logger.Info("[NGAP]send NGSetupResponse to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildNGSetupResponse()
	if err != nil {
		handler.Logger.Error("[NGAP]build NGSetupResponse error: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

func SendInitialContextSetupRequest(ran *models.AMFRan, ue *models.AMFUe, accessType models.AccessType, nasMsg []byte) {
	handler.Logger.Info("[NGAP]send NGSetupResponse to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildInitialContextSetupRequest(ue, accessType, nasMsg)
	if err != nil {
		handler.Logger.Error("[NGAP]build NGSetupResponse error: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

func SendDownLinkNASTransport(ran *models.AMFRan, ue *models.AMFUe, nasMsg []byte) {
	handler.Logger.Info("[NGAP]send DownLink NAS Transport to " + ran.Conn.RemoteAddr().String())
	pdu, err := BuildDownLinkNasTransport(ue, nasMsg)
	if err != nil {
		handler.Logger.Error("[NGAP]build DownLink NAS Transport err: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}

func SendPDUSessionResourceSetupRequest(ran *models.AMFRan, ue *models.AMFUe, nasMsg []byte) {
	handler.Logger.Info("message/send.go[NGAP]send PDUSessionResourceSetupRequest to " + ran.Conn.RemoteAddr().String())
	handler.Logger.Info("message/send.go[NGAP]正在SendPDUSessionResourceSetupRequest,准备调用BuildPDUSessionResourceSetupRequest,nasMsg is " + hex.EncodeToString(nasMsg))
	pdu, err := BuildPDUSessionResourceSetupRequest(ue, nasMsg)
	handler.Logger.Info("message/send.go[NGAP]amf->ran, PDUSessionResourceSetupRequest is  ", zap.String("pdu", hex.EncodeToString(pdu)))
	if err != nil {
		handler.Logger.Error("[NGAP]build DL Nas Transport err: " + err.Error())
		return
	}
	service.Send2RAN(ran, pdu)
}
