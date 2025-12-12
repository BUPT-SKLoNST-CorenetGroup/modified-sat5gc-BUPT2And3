package context

import (
	"time"
)

type PDR struct {
	PDRID uint16

	Precedence         uint32
	PDI                *PDI
	OuterHeaderRemoval *OuterHeaderRemoval

	FAR *FAR
}

type OuterHeaderRemoval struct { //golang 结构体里的字段首字母大写才是“可导出”字段
	Desc uint8
	Ext  uint8
}

type PDI struct {
	SourceInterface uint8
	LocalFTeid      *LocalFTeid
	NetworkInstance string
	UEIPAddress     string
	SDFFilter       uint32
	ApplicationID   string
}

type FAR struct {
	FARID uint32

	ApplyAction          uint8
	ForwardingParameters *ForwardingParameters

	BAR *BAR
	//State RuleState
}

type ForwardingParameters struct {
	DestinationInterface uint8
	NetworkInstance      string
	OuterHeaderCreation  *OuterHeaderCreation
	ForwardingPolicyID   string
}

type LocalFTeid struct {
	Teid        uint32
	Ipv4Address string
}

type BAR struct {
	BARID uint8

	DownlinkDataNotificationDelay time.Duration
	//SuggestedBufferingPacketsCount pfcpType.SuggestedBufferingPacketsCount
}

type OuterHeaderCreation struct {
	OuterHeaderCreationDescription uint16
	Teid                           uint32
	Ipv4Address                    string
	Ipv6Address                    string
	PortNumber                     uint16
}

type QER struct {
}

type URR struct {
}

type Config struct {
	AddBashPath string `json:"add_bash_path"`
	DelBashPath string `json:"del_bash_path"`
	DN_CIDR     string `json:"DN_CIDR"`
	DN_IP       string `json:"DN_IP"`
	OsPassword  string `json:"os_password"`
	ToolsPath   string `json:"tools_path"`
}
