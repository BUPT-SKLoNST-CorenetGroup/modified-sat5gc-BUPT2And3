package handler
import "C"
import (
	"source/skl6g/nf_services/amf/models"
	"unsafe"
)

func HandlePDUSessionEstablishmentRequest(ue *models.AMFUe, accessType models.AccessType, procedureCode unsafe.Pointer, plainMsg unsafe.Pointer) {

}
