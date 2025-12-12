package pfcp

import "github.com/wmnsk/go-pfcp/ie"

type ForwardingParameter struct {
	DestInterface         uint8
	NetworkInstance       string
	RedirectInformation   *ie.RedirectInformationFields
	OuterHeaderCreation   *ie.OuterHeaderCreationFields
	TransPortLevelMarking uint16
	ForwardingPolicy      string
	//set only when header enrichment of the UL Traffic is supported
	HeaderEnrichment *ie.HeaderEnrichmentFields
	//set only when PDI optimisation is supported
	LinkedTrafficEndPointID uint8
	//Ethernet PDU feature
	Proxying uint8
}

type DuplicatingParameter struct {
	DestInterface         uint8
	OuterHeaderCreation   *ie.OuterHeaderCreationFields
	TransPortLevelMarking uint16
	ForwardingPolicy      string
}

type FAR struct {
	ID             uint32
	ApplyAction    uint8
	FwdParameter   *ForwardingParameter
	DplctParameter *DuplicatingParameter
	BarID          uint8
}
