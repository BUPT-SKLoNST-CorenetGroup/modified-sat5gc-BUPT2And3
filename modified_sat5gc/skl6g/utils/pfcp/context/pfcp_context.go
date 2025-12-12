package context

import (
	"time"

	"github.com/wmnsk/go-pfcp/ie"
)

type PFCPSessionContext struct {
	CPDRs      *PDR //map[uint16]
	UPDRs      *PDR
	NodeID     string
	LocalSEID  uint64
	RemoteSEID uint64
}

//var pfcpMap map[*PFCPSessionContext]string /*创建集合 */
//var pdrMap map[uint16]*PDR

func FindPfcpcontextByNodeID(nodeId string, SEID uint64) (pfcp *PFCPSessionContext) {
	smcontext := GetSMContextBySEID(SEID)
	//pfcpMap := smcontext.PFCPContext
	//for nodeId := range pfcpMap {
	//	//fmt.Println(upfMap [upf])
	//	if pfcpMap[nodeId] == pfcp {
	//		return pfcp
	//	}
	//}

	//return pfcpMap[nodeId]
	return smcontext.PFCPContext[nodeId]
}

func NewPfcpContext(NodeId string, SEID uint64) (pfcpcontext *PFCPSessionContext) {
	pfcpcontext = new(PFCPSessionContext)
	pfcpcontext.NodeID = NodeId
	pfcpcontext.LocalSEID = SEID
	pfcpcontext.CPDRs = NewPdr(0x01)
	pfcpcontext.UPDRs = UpdatePdr(0x03)

	smcontext := GetSMContextBySEID(pfcpcontext.LocalSEID)
	smcontext.PFCPContext = make(map[string]*PFCPSessionContext)
	smcontext.PFCPContext[NodeId] = pfcpcontext

	return pfcpcontext
}

func NewPdr(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.Precedence = 0x01
	pdr.PDI = NewPdi()
	pdr.OuterHeaderRemoval = NewOuterHeaderRemoval()
	pdr.FAR = NewFar()
	return pdr
}

func NewOuterHeaderRemoval() (outerHeaderRemoval *OuterHeaderRemoval) {
	outerHeaderRemoval = new(OuterHeaderRemoval)
	outerHeaderRemoval.Desc = 0x01
	outerHeaderRemoval.Ext = 0x02
	return outerHeaderRemoval
}

func NewPdi() (pdi *PDI) {
	pdi = new(PDI)
	pdi.SourceInterface = ie.SrcInterfaceAccess
	pdi.LocalFTeid = newLocalFTeid()
	pdi.NetworkInstance = "epc"
	pdi.UEIPAddress = "60.60.0.10"
	// pdi.UEIPAddress = "60.60.0.11"
	pdi.SDFFilter = 0xffffffff
	pdi.ApplicationID = "https://github.com/wmnsk/go-pfcp/"
	return pdi
}

func newLocalFTeid() (FTeid *LocalFTeid) {
	FTeid = new(LocalFTeid)
	FTeid.Teid = 0x01
	FTeid.Ipv4Address = UPFaddr
	return FTeid
}
func NewFar() (far *FAR) {
	far = new(FAR)
	far.FARID = 0x02
	far.ApplyAction = 0x02
	far.ForwardingParameters = NewForwardingParameters()
	far.BAR = NewBar()
	return far
}

func NewForwardingParameters() (forwardingParameters *ForwardingParameters) {
	forwardingParameters = new(ForwardingParameters)
	forwardingParameters.DestinationInterface = ie.DstInterfaceCore
	forwardingParameters.NetworkInstance = "internet"
	forwardingParameters.OuterHeaderCreation = NewOuterHeaderCreation()
	forwardingParameters.ForwardingPolicyID = "go-pfcp"
	return forwardingParameters
}

func NewOuterHeaderCreation() (outerHeaderCreation *OuterHeaderCreation) {
	outerHeaderCreation = new(OuterHeaderCreation)
	outerHeaderCreation.OuterHeaderCreationDescription = 0x01
	outerHeaderCreation.Teid = 1
	outerHeaderCreation.PortNumber = 2152
	return outerHeaderCreation
}

func NewBar() (bar *BAR) {
	bar = new(BAR)
	bar.BARID = 0xff
	bar.DownlinkDataNotificationDelay = 100 * time.Millisecond
	return bar
}

//-------------Update-----------------

func UpdatePdr(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.Precedence = 0x02
	pdr.PDI = UpdatePdi()
	pdr.OuterHeaderRemoval = NewOuterHeaderRemoval()
	pdr.FAR = UpdateFar()
	return pdr
}

func UpdatePdi() (pdi *PDI) {
	pdi = new(PDI)
	pdi.SourceInterface = ie.SrcInterfaceCore
	pdi.LocalFTeid = newLocalFTeid()
	pdi.NetworkInstance = "internet"
	pdi.UEIPAddress = "60.60.0.10"
	// pdi.UEIPAddress = "60.60.0.11"
	pdi.SDFFilter = 0xffffffff
	pdi.ApplicationID = "https://github.com/wmnsk/go-pfcp/"
	return pdi
}

func UpdateFar() (far *FAR) {
	far = new(FAR)
	far.FARID = 0x04
	far.ApplyAction = 0x02
	far.ForwardingParameters = UpdateForwardingParameters()
	far.BAR = NewBar()
	return far
}

func UpdateForwardingParameters() (forwardingParameters *ForwardingParameters) {
	forwardingParameters = new(ForwardingParameters)
	forwardingParameters.DestinationInterface = ie.DstInterfaceAccess
	forwardingParameters.NetworkInstance = "epc"
	forwardingParameters.OuterHeaderCreation = UpdateOuterHeaderCreation()
	forwardingParameters.ForwardingPolicyID = "go-pfcp"
	return forwardingParameters
}

func UpdateOuterHeaderCreation() (outerHeaderCreation *OuterHeaderCreation) {
	outerHeaderCreation = new(OuterHeaderCreation)
	outerHeaderCreation.OuterHeaderCreationDescription = 0x01
	outerHeaderCreation.Teid = 1
	outerHeaderCreation.PortNumber = 2152
	return outerHeaderCreation
}
