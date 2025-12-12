package models

type AMFInfo struct {
	ListOfG3PPUe    map[string]*UeContext
	ListOfNon3GPPUe map[string]*UeContext
	AmfId           AmfId
	PlmnId          PlmnId
	//用于Old AMF保存UEContextTransfer服务中传入的UeContextTransferReqData
	ListOfUeContextTransferReqData map[string]*UeContextTransferReqData
	//Pdu会话对应的UE
	ListOfPduSessionUE map[int32]string
	//Pdu会话列表
	ListOfPduSessionContext map[int32]*PduSessionContext
	//Pdu会话对应的snssai
	ListOfPduSessionSnssai map[int32]*Snssai
	//Allowed Nssai
	AllowedNssai []Snssai
	//Pdu session 对应的smfid
	ListOfSmfId map[int32]string
	//Pdu session 对应的接入类型
	ListOfPduAccessType map[int32]AccessType
}
