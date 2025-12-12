package services

import "source/skl6g/nf_services/smf/models"

var smContextStruct models.SmContextStruct

func Init() {
	smContextStruct.SmContextId = make(map[string]*models.SmContext)
	smContextStruct.PduSessionId = make(map[int32]string)
}
