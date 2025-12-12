package message

import (
	"go.uber.org/zap"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	NGAPMessage "source/skl6g/utils/ngap/message"
)

func SendRegistrationAccept(ue *models.AMFUe, accessType models.AccessType) {
	AMFHandler.Logger.Info("[NAS]Send Registration Accept")

	nasMsg, msgLen, err := BuildRegistrationAccept(ue, accessType)

	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
		return
	}

	if ue.UeContextRequest {
		NGAPMessage.SendInitialContextSetupRequest(ue.AMFRan, ue, accessType, nasMsg[0:msgLen])
	} else {
		//todo 发送DownLinkNasTransport
		AMFHandler.Logger.Error("[NAS]Unsuppoted without UeContextRequest")
	}

	//todo 各种Timer设置
}

func SendDLNasTransport(ue *models.AMFUe, messageType utils.MessageType, args ...interface{}) error {
	switch messageType {
	case utils.PDUSessionEstablishmentAccept:
		{
			data := args[0].([]byte)
			AMFHandler.Logger.Info("message/send.go[NAS]SendDLNasTransport", zap.String("messageType", string(messageType)))
			AMFHandler.Logger.Info("message/send.go[NAS]SendDLNasTransport", zap.String("data", string(data)))
			AMFHandler.Logger.Info("message/send.go[NAS]调用BuildDLNasTransport获得nasMsg")
			nasMsg, msgLen, err := BuildDLNasTransport(ue, messageType, data)
			if err != nil {
				AMFHandler.Logger.Error("[NAS]Send DL Nas Transport err", zap.Error(err))
				return err
			}
			AMFHandler.Logger.Info("message/send.go[NAS]调用SendPDUSessionResourceSetupRequest,传递参数nasMsg")
			NGAPMessage.SendPDUSessionResourceSetupRequest(ue.AMFRan, ue, nasMsg[0:msgLen]) //测试通过！！
		}
	}
	return nil
}

func SendAuthenticationRequest(ue *models.AMFUe, accessType models.AccessType) {
	AMFHandler.Logger.Info("[NAS] Send Authentication Request")
	if ue == nil {
		AMFHandler.Logger.Error("AmfUe is nil")
		return
	}
	nasMsg, msgLen, err := BuildAuthenticationRequest(ue, accessType)
	if err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}
	NGAPMessage.SendDownLinkNASTransport(ue.AMFRan, ue, nasMsg[0:msgLen])
	//todo T3560
}

func SendSecurityModeCommand(ue *models.AMFUe, accessType models.AccessType) {
	AMFHandler.Logger.Info("[NAS] Send Security Mode Command")
	if ue == nil {
		AMFHandler.Logger.Error("AmfUe is nil")
		return
	}
	nasMsg, msgLen, err := BuildSecurityModeCommand(ue, accessType)
	if err != nil {
		AMFHandler.Logger.Error(err.Error())
	}
	NGAPMessage.SendDownLinkNASTransport(ue.AMFRan, ue, nasMsg[0:msgLen])
}