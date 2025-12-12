package models

import "net"

type AMFRan struct {
	RanID       *GlobalRanNodeId
	RanNodeName string
	AnType      AccessType

	//sctp socket Connect
	Conn net.Conn

	//unused
	SupportedTAList []SupportedTAI

	RANUe map[int64]*AMFUe //RAN UE NGAP ID作为索引
}

type SupportedTAI struct {
	Tai        Tai
	SnssaiList []Snssai
}
