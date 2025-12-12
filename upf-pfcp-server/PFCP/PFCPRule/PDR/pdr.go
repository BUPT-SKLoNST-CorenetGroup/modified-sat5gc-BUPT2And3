package pfcp

import (
	"github.com/wmnsk/go-pfcp/ie"
)

//暂时没实现以太网的情况，以后要实现
type TrafficEndPointInfo struct {
	Local_FTEID     *ie.FTEIDFields
	NetworkInstance string
	UE_IP           *ie.UEIPAddressFields
	ID              uint8
}

type EthPacketFilter struct {
	Activated        bool
	EthernetFilterID uint32
	//if this is 1 then the EthPacketFilter is bidirectional
	EthernetFilterProperties uint8
	MacAddress               ie.MACAddressFields
	EtherType                uint16
	CTAG                     ie.CTAGFields
	STAG                     ie.STAGFields
	SDFFilter                ie.SDFFilterFields
}

type PDI struct {
	UseTrafficEndPoint          bool
	SourceInterface             uint8
	Local_FTEID                 *ie.FTEIDFields
	NetworkInstance             string
	UE_IP                       *ie.UEIPAddressFields
	TrafficEndPointID           uint8
	SDFFilter                   ie.SDFFilterFields
	ApplicationId               string
	Eth_PDU_Session_Information uint8
	//QFI not implemented
}

type PDR struct {
	Id                            uint16
	Precedence                    uint32
	OuterHeaderRemovalDescription uint8
	Pdi                           *PDI
	FarId                         uint32
}
