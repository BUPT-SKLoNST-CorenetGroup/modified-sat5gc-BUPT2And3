package handler
/*
#cgo LDFLAGS: -lnas
#include "../nasMessage.h"
*/
import "C"
import (
	"source/skl6g/nf_services/amf/models"
	"unsafe"
)

func HandleRegistrationComplete(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) {
	//todo stop timer 3550
}
