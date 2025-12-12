package models

// RspSMContextData - Data within Create SM Context Response by zyy
type RspSMContextData struct {
	SmContextId string    `json:"SmContextId,omitempty"`
	SmContext   SmContext `json:"sm_context,omitempty"`
}
