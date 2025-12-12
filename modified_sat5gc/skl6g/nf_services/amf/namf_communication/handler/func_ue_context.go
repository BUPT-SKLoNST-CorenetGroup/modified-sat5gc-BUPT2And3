package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

func IntegrityCheck(ueContextTransferReqData *models2.UeContextTransferReqData) error { return nil }

func NonN2Relocation(ueContextTransferReqData *models2.UeContextTransferReqData) bool {
	return true
}
