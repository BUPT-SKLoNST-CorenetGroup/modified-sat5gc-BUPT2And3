package handler

import "source/skl6g/nf_services/amf/models"



func GetAMFUe(UEContextId string, AccessType models.AccessType) *models.AMFUe {
	ue := AMFContext.Ue[UEContextId]
	if ue != nil && ue.AccessType[AccessType] == true {
		return ue
	}
	return nil
}


func TransferG5_GUTI(G5_GUTI models.G5_GUTI) string {
	return G5_GUTI.PlmnId.Mcc + G5_GUTI.PlmnId.Mnc + G5_GUTI.AmfId.AmfRegionId +
		G5_GUTI.AmfId.AmfSetId + G5_GUTI.AmfId.AmfPointer + G5_GUTI.Tmsi
}


func TransferSupi(supi models.Supi) string {
	return supi.PlmnId.Mcc + supi.PlmnId.Mnc + supi.Msin
}

func TransferAMFId(id models.AmfId) string {
	return id.AmfRegionId + id.AmfSetId + id.AmfPointer
}

func TransferAMFUe2UEContext(amfUe *models.AMFUe) *models.UeContext {
	return &models.UeContext{
		Supi:               amfUe.Supi,
		SupiUnauthInd:      amfUe.UnauthenticatedSupi,
		GpsiList:           []string{amfUe.Gpsi},
		Pei:                amfUe.Pei,
		SeafData:           amfUe.SeafData,
		SessionContextList: GetPduSessionList(amfUe),
	}
}

func GetUESuci(ueContext *models.UeContext) string {
	return ""
}

func SaveUEContext(ueContextID string, ueContext *models.UeContext, accessType models.AccessType) {
}

func GetPduSessionList(amfUe *models.AMFUe) []models.PduSessionContext {
	pduSessionContext := make([]models.PduSessionContext, 0)
	if amfUe == nil || amfUe.SmContextList == nil {
		return nil
	}
	for _, y := range amfUe.SmContextList {
		temp := models.PduSessionContext{
			PduSessionId: y.PduSessionId,
			SNssai:y.SNssai,
			Dnn: y.Dnn,
			AccessType:y.AccessType,
		}
		pduSessionContext = append(pduSessionContext, temp)
	}
	return pduSessionContext
}

func GetSnssai() models.Snssai {
	return AMFContext.AllowedNssai[0]
}
