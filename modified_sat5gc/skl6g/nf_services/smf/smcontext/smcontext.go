package smcontext

//
//import (
//	//models "../models"
//	"net"
//)
////SmContext - Sm Context transferred for SMF
//type SmContext struct {
//	Ref string `json:"ref,omitempty"`
//
//	LocalSEID uint64 `json:"local_seid,omitempty"`
//	RemoteSEID uint64 `json:"remote_seid,omitempty"`
//
//	UnauthenticatedSupi bool `json:"unauthenticated_supi,omitempty"`
//	//Supi or Pei
//	Supi string `json:"supi,omitempty"`
//	Pei string `json:"pei,omitempty"`
//	Identifier string `json:"identifier,omitempty"`
//	Gpsi string `json:"gpsi,omitempty"`
//	PduSessionId int32 `json:"pdu_session_id,omitempty"`
//	Dnn string `json:"dnn,omitempty"`
//	Snssai *models.Snssai `json:"snssai,omitempty"`
//	HplmnSnssai *models.Snssai `json:"hplmn_snssai,omitempty"`
//	ServingNetwork *models.PlmnId `json:"serving_network,omitempty"`
//	ServingNfId string `json:"serving_nf_id,omitempty"`
//
//	UpCnxState models.UpCnxState `json:"up_cnx_state,omitempty"`
//
//	AnType models.AccessType `json:"an_type,omitempty"`
//	RatType models.RatType `json:"rat_type,omitempty"`
//	PresenceInLadn models.PresenceState `json:"presence_in_ladn,omitempty"`
//	UeLocation *models.UserLocation `json:"ue_location,omitempty"`
//	UeTimeZone string `json:"ue_time_zone,omitempty"`
//	AddUeLocation *models.UserLocation `json:"add_ue_location,omitempty"`
//	OldPduSessionId int32 `json:"old_pdu_session_id,omitempty"`
//	HoState models.HoState `json:"ho_state,omitempty"`
//
//	PduAddress net.IP `json:"pdu_address,omitempty"`
//	SelectedPduSessionType uint8 `json:"selected_pdu_session_type,omitempty"`
//
//	//DnnConfiguration
//
//	//SMPolicyClient
//	//CommunicationClient
//
//	//NodeID(string form) to PFCP Session Context
//	PFCPContext                         map[string]*PFCPSessionContext `json:"pfcp_context,omitempty"`
//	SBIPFCPCommunicationChan            chan PFCPSessionResponseStatus `json:"sbipfcp_communication_chan,omitempty"`
//	PendingUPF                          PendingUPF `json:"pending_upf,omitempty"`
//	PDUSessionRelease_DUE_TO_DUP_PDU_ID bool `json:"pdu_session_release___due___to___dup___pdu___id,omitempty"`
//
//	// SM Policy related
//	PCCRules           map[string]*PCCRule `json:"pcc_rules,omitempty"`
//	SessionRules       map[string]*SessionRule `json:"session_rules,omitempty"`
//	TrafficControlPool map[string]*TrafficControlData `json:"traffic_control_pool,omitempty"`
//
//	// NAS
//	Pti uint8 `json:"pti,omitempty"`
//
//	//PCO Related
//	ProtocolConfigurationOptions *ProtocolConfigurationOptions `json:"protocol_configuration_options,omitempty"`
//
//}
