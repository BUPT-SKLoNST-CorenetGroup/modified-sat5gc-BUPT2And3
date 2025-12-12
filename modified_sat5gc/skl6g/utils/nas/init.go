package nas

import (
	"github.com/looplab/fsm"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/message"
	"source/skl6g/utils/nas/nasfunc"
	"source/skl6g/utils/nas/utils"
)

//Common Procedure not concluded Auth and SecurityMode

func InitUEFSM(ue *models.AMFUe) {
	ue.NASFSM = fsm.NewFSM(
		"Deregistered",
		fsm.Events{
			{Name: "Recive5GMMMessage", Src: []string{"Deregistered"}, Dst: "Deregistered"},
			{Name: "Recive5GMMMessage", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
			{Name: "Recive5GMMMessage", Src: []string{"Registered"}, Dst: "Registered"},
			{Name: "Recive5GMMMessage", Src: []string{"DeregisteredInitiated"}, Dst: "DeregisteredInitiated"},

			{Name: "InitRegistrationSuccess", Src: []string{"Deregistered", "CommonProcedureInitiated"}, Dst: "Registered"},
			{Name: "CommonProcedureReq", Src: []string{"Deregistered", "Registered"}, Dst: "CommonProcedureInitiated"},
			{Name: "CommonProcedureFail", Src: []string{"CommonProcedureInitiated"}, Dst: "Deregistered"},
			{Name: "LowerLayerFail", Src: []string{"CommonProcedureInitiated"}, Dst: "Deregistered"},
			{Name: "CommonProcedureSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "Registered"},
			{Name: "NWInitalDeregistrationReq", Src: []string{"Registered"}, Dst: "DeregisteredInitiated"},
			{Name: "DeregistrationAccept", Src: []string{"DeregisteredInitiated"}, Dst: "Deregistered"},
			{Name: "UEInitalDeregistrationReq", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "NonInitialRegistrationReject", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "SRReject", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "ImplicitDeregistration", Src: []string{"Registered"}, Dst: "Deregistered"},
			{Name: "StartAuth", Src: []string{"Deregistered"}, Dst: "CommonProcedureInitiated"},
			{Name: "AuthSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
			{Name: "StartSecurityMode", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
			{Name: "SecurityModeSuccess", Src: []string{"CommonProcedureInitiated"}, Dst: "CommonProcedureInitiated"},
		},
		fsm.Callbacks{
			"before_StartAuth":         beforeStartAuth,
			"StartAuth":                startAuth,
			"AuthSuccess":              AuthSuccess,
			"before_StartSecurityMode": beforeStartSecurityMode,
			"StartSecurityMode":        startSecurityMode,
			"SecurityModeSuccess":      securityModeSuccess,
			"InitRegistrationSuccess":  initRegistrationSuccess,

			"CommonProcedureReq":           commonProcedureReq,
			"CommonProcedureFail":          commonProcedureFail,
			"LowerLayerFail":               lowerLayerFail,
			"CommonProcedureSuccess":       commonProcedureSuccess,
			"NWInitalDeregistrationReq":    nwInitalDeregistrationReq,
			"DeregistrationAccept":         deregistrationAccept,
			"UEInitalDeregistrationReq":    ueInitalDeregistrationReq,
			"NonInitialRegistrationReject": nonInitialRegistrationReject,
			"SRReject":                     srReject,
			"ImplicitDeregistration":       ImplicitDeregistration,

			"Recive5GMMMessage": Recive5GMMMessage,
		})
}

func Recive5GMMMessage(event *fsm.Event) {

}

func beforeStartAuth(event *fsm.Event) {

}

func startAuth(event *fsm.Event) {
	ue := event.Args[0].(*models.AMFUe)
	// Check whether UE has SUCI and SUPI
	if ue.Supi != "" || len(ue.Suci) != 0 {
		AMFHandler.Logger.Debug("UE has SUCI / SUPI")
		if ue.SecurityContextIsValid() {
			AMFHandler.Logger.Debug("UE has a valid security context - skip the authentication procedure")
		}
	} else {
		// Request UE's SUCI by sending identity request
	}
	ue.ABBA = []uint8{0x00, 0x00} // set ABBA value as described at TS 33.501 Annex A.7.1
	if ue.AccessType[models.G3PP_ACCESS] {
		message.SendAuthenticationRequest(ue, models.G3PP_ACCESS)
	}
	
}

func beforeStartSecurityMode(event *fsm.Event) {
}

func startSecurityMode(event *fsm.Event) {
	AMFHandler.Logger.Debug("[NAS]start security mode")
	ue := event.Args[0].(*models.AMFUe)
	if ue.SecurityContextIsValid() {
		AMFHandler.Logger.Debug("UE has a valid security context - skip security mode control procedure")
		ue.NASFSM.Event("securityModeSuccess", ue, ue.NASFSM.Current())
	} else {
		// Select enc/int algorithm based on ue security capability & amf's policy,
		// Generate KnasEnc, KnasInt
		if ue.AccessType[models.G3PP_ACCESS] {
			message.SendSecurityModeCommand(ue, models.G3PP_ACCESS)
		}
	}
}

func securityModeSuccess(event *fsm.Event) {
	AMFHandler.Logger.Debug("securityModeSuccess")

}

func AuthSuccess(event *fsm.Event) {
	AMFHandler.Logger.Debug("[NAS]AuthSuccess")
}

func initRegistrationSuccess(event *fsm.Event) {
	var OK bool
	var ue *models.AMFUe
	if ue, OK = event.Args[0].(*models.AMFUe); !OK {
		AMFHandler.Logger.Error("[NAS]FSM获取ue context错误")
		return
	}

	//TODO set Timers
	if ue.AccessType[models.G3PP_ACCESS] {
		message.SendRegistrationAccept(ue, models.G3PP_ACCESS)
	}

}

func commonProcedureReq(event *fsm.Event) {
	ue := event.Args[0].(*models.AMFUe)
	messageType := event.Args[2].(utils.MessageType)
	switch messageType {
	case utils.ULNASTransport:
		{
			nasMessage := event.Args[3].(*nasfunc.NasMessage)
			fiveGSMMessage := event.Args[4].(string)
			nasfunc.CommonProcedureULNASTransport(ue, nasMessage, fiveGSMMessage)
		}
	case utils.DLNASTransport:
		{
			N1N2MessageTransferReqData := event.Args[3].(models.N1N2MessageTransferReqData)
			nasfunc.CommonProcedureDLNASTransport(ue, N1N2MessageTransferReqData, "5GSM")
		}
	}
}

func commonProcedureFail(event *fsm.Event) {

}

func lowerLayerFail(event *fsm.Event) {

}

func commonProcedureSuccess(event *fsm.Event) {

}

func nwInitalDeregistrationReq(event *fsm.Event) {

}

func deregistrationAccept(event *fsm.Event) {

}

func ueInitalDeregistrationReq(event *fsm.Event) {

}

func nonInitialRegistrationReject(event *fsm.Event) {

}

func srReject(event *fsm.Event) {

}

func ImplicitDeregistration(event *fsm.Event) {

}
