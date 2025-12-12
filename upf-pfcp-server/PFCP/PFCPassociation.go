package pfcp

import (
	"net"
	"time"

	"github.com/wmnsk/go-pfcp/ie"
	_ "github.com/wmnsk/go-pfcp/message"
)

type PFCPAssociation struct {
	NodeType            uint8
	NodeID              string
	RecoveryTimeStamp   time.Time
	userplaneIPResource ie.UserPlaneIPResourceInformationFields
	CPIPAddress         *net.IPAddr

	//key是CP-SEID，value是UP-SEID
	SessionCPSEIDToUPSEID map[uint64]uint64

	//these are masks.
	CPFuncFeatures uint8
	UPFuncFeatures uint16
}

func (asso *PFCPAssociation) Init() {
	asso.SessionCPSEIDToUPSEID = make(map[uint64]uint64)
}
