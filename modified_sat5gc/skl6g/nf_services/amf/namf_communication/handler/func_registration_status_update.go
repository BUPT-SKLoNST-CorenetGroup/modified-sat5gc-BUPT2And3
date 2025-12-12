package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

func ReleaseToReleaseSessionList(ToReleaseSessionList []int32) {

}

func ReleasePDUSession(UeContextId string, PduSessionId int32) {
	delete(AMFContext.Ue[UeContextId].SmContextList, PduSessionId)
}

func SendCompleteUEContext(ueContextTransferReqData *models2.UeContextTransferReqData) bool {
	if ueContextTransferReqData.Reason == models2.MOBI_REG && IntegrityCheck(ueContextTransferReqData) == nil {
		return true
	} else {
		return false
	}
}

func TerminateAMPolicyAssociationOrAndUEPolicyAssociation() {
}

func ReleaseUEContextResource(ueContextId string, AccessType models2.AccessType) {
}
