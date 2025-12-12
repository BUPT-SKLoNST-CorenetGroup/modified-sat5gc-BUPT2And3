package nas

/*
#cgo LDFLAGS: -lnas
#include "nasMessage.h"
#include "nasDecode.h"

void genEncodeBuffer(struct EncodeBuffer *encodeBuffer, char * pdu, int len) {
	 if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }
	for(int i = 0; i < len; i++) {
		encodeBuffer->buffer[i] = *pdu;
		pdu++;
	}
	encodeBuffer->len = len;
}

*/
import "C"
import (
	"encoding/hex"
	"errors"
	"fmt"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/handler"
	"strconv"
	"unsafe"
)
import "source/skl6g/utils/nas/utils"

func HandleNAS(ue *models.AMFUe, procedureCode unsafe.Pointer, NASPDU []byte) {
	if ue == nil {
		AMFHandler.Logger.Error("[NAS]RanUe is nil")
		return
	}

	if NASPDU == nil {
		AMFHandler.Logger.Error("[NAS]NAS PDU is nil")
		return
	}

	var encodeBuffer *C.struct_EncodeBuffer
	encodeBuffer = (*C.struct_EncodeBuffer)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_EncodeBuffer)))

	C.genEncodeBuffer(encodeBuffer, (*C.char)(C.CBytes(NASPDU)), (C.int)(len(NASPDU)))

	var decodeStruct *C.struct_DecodeStruct
	decodeStruct = (*C.struct_DecodeStruct)(unsafe.Pointer(C.calloc(1, C.sizeof_struct_DecodeStruct)))

	fmt.Println("NAS BYTE PDU = " + hex.EncodeToString(NASPDU))
	fmt.Println("encodeBuffer.len = " + strconv.Itoa(int(encodeBuffer.len)))

	C.nasMessageDecode(encodeBuffer, decodeStruct)

	var accessType string
	if ue.AccessType["3GPP_ACCESS"] {
		accessType = "3GPP_ACCESS"
	} else {
		accessType = "NON_3GPP_ACCESS"
	}
	if err := Dispatch(ue, models.AccessType(accessType), procedureCode, unsafe.Pointer(decodeStruct)); err != nil {
		AMFHandler.Logger.Error("[NAS]" + err.Error())
	}
}

func Dispatch(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) error {
	plainMsg1 := (*C.struct_DecodeStruct)(plainMsg)
	msgType := utils.MessageType(plainMsg1.messageType)

	//TODO if received messages should not be handled in current UE state, raise errors.
	switch msgType {
	case utils.RegistrationRequest:
		if err := handler.HandleRegistrationRequest(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.AuthenticationResponse:
		handler.HandleAuthenticationResponse(ue, accessType, procedureCode, plainMsg)
	case utils.SecurityModeComplete:
		if err := handler.HandleSecurityModeComplete(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.ULNASTransport:
		handler.HandleULNASTransport(ue, accessType, procedureCode, plainMsg)
	case utils.RegistrationComplete:
		handler.HandleRegistrationComplete(ue, accessType, procedureCode, plainMsg)
	case utils.PDUSessionEstablishmentRequest:
		handler.HandlePDUSessionEstablishmentRequest(ue, accessType, procedureCode, plainMsg)
	default:
		AMFHandler.Logger.Error("[NAS]Unsupported message type")
		return errors.New("Unsupported message type")
	}
	return nil
}
