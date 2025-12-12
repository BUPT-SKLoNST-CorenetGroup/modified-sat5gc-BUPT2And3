package handler
/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
 */
import "C"
import (
	"fmt"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/nasfunc"
	"source/skl6g/utils/nas/utils"
	"strconv"
	"unsafe"
)

func HandleULNASTransport(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) {
	AMFHandler.Logger.Info("HandleULNASTransport[NAS]handle Registration Request")

	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	ulNasTranportMeg := (*C.struct_ParamULNasTransport)(unsafe.Pointer(plainMsg1.paramULNasTransport))
	nasMessage := nasfunc.NasMessage{
		ContainerType:utils.PayloadContainer(ulNasTranportMeg.containerType),//1
		RequestType: utils.RequestType(ulNasTranportMeg.requestType),//129
		PduSessionId: int32(ulNasTranportMeg.pduSessionId),//1
		OldPduSessionId:int32(ulNasTranportMeg.pduSessionId2),//1
		Snssai:&models.Snssai{
			Sst: int32(ulNasTranportMeg.sst),
			Sd:strconv.FormatUint(uint64(ulNasTranportMeg.sd), 10),
		},
		Dnn: C.GoStringN(ulNasTranportMeg.dnn,C.int(ulNasTranportMeg.dnnLen)),//internet
	}
	fmt.Println(nasMessage)
	fmt.Println(nasMessage.Snssai.Sst,nasMessage.Snssai.Sd)
	fmt.Println(ue.NASFSM.Current())
	err := ue.NASFSM.Event("CommonProcedureReq",ue,ue.NASFSM.Current(),utils.ULNASTransport,&nasMessage,"0")
	if err != nil{
		fmt.Println(err)
	}
}
