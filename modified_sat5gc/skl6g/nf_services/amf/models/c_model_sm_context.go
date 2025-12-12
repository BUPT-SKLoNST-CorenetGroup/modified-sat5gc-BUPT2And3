package models

// SMF information
type SmContext struct {
	SmfID  string
	SmfUri string
	hSmfID string
	vSmfID string
	Dnn    string
	PduSessionId int32
	SmContextRef string
	AccessType   AccessType
	SNssai       Snssai
	UserLocation UserLocation
	PduSessionType PduSessionType
}
