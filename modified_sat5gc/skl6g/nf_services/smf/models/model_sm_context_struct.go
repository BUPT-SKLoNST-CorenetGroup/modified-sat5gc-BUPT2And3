package models

import "source/skl6g/nf_services/smf/smcontext"
//维护smf的数据结构
//created by zyy
type SmContextStruct struct {
	SmContextId map[string] *SmContext
	PduSessionId map[int32] string
	//LocalSEID map[uint64] *smcontext.SmContext
	NodeId map[string] *smcontext.PfcpContext
}
