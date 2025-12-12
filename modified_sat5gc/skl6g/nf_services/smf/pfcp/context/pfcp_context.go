package context

import (
	"fmt"
	"source/skl6g/nf_services/smf"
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

type PFCPSessionInitializationContext struct {
	PDRs       []*PDR
	FARs       []*FAR
	NodeID     string
	LocalSEID  uint64
	RemoteSEID uint64
}

func NewPFCPSessionInitializationContext(NodeID string, SEID uint64) (pfcpSessionInitializationContext *PFCPSessionInitializationContext) {
	//NodeID = smf.Cpaddr = "127.0.0.1"（smf ip）   SEID = 0
	pfcpSessionInitializationContext = new(PFCPSessionInitializationContext)
	pfcpSessionInitializationContext.NodeID = NodeID
	pfcpSessionInitializationContext.LocalSEID = SEID

	// ulPdr := NewULPDR(1)
	// dlPdr := NewDLPDR(2)

	ulclulPdr1 := NewULCLULPDR1(1)
	ulclulPdr2 := NewULCLULPDR2(2)

	ulcldlPdr1 := NewULCLDLPDR1(3)
	ulcldlPdr2 := NewULCLDLPDR2(4)

	ulcldlPdr11 := NewULCLDLPDR11(13)
	ulcldlPdr12 := NewULCLDLPDR12(14)

	psa1ulPdr := NewPSA1ULPDR(5)
	psa1dlPdr := NewPSA1DLPDR(6)
	psa1dlPdr16 := NewPSA1DLPDR16(16)

	psa2ulPdr := NewPSA2ULPDR(7)
	psa2dlPdr := NewPSA2DLPDR(8)
	psa2dlPdr18 := NewPSA2DLPDR18(18)

	ulPdr := NewULPDR(9)
	dlPdr := NewDLPDR(10)
	dlPdr13 := NewDLPDR13(20)

	// pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulPdr)
	// pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, dlPdr)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulclulPdr1)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulclulPdr2)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulcldlPdr1)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulcldlPdr2)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulcldlPdr11)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulcldlPdr12)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa1ulPdr)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa1dlPdr)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa2ulPdr)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa2dlPdr)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, ulPdr)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, dlPdr)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, dlPdr13)

	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa1dlPdr16)
	pfcpSessionInitializationContext.PDRs = append(pfcpSessionInitializationContext.PDRs, psa2dlPdr18)

	// ulFar := NewCommonFAR(1, 1, 1024, "", 0, 0)
	// dlFar := NewCommonFAR(2, 0, 256, "10.200.200.10", 2152, 1)

	ulclulFar1 := NewCommonFAR(1, 1, 256, "10.100.100.102", 0, 200)
	ulclulFar2 := NewCommonFAR(2, 1, 256, "10.110.110.102", 2152, 202)

	ulcldlFar1 := NewCommonFAR(3, 0, 256, "10.200.200.10", 0, 1)
	ulcldlFar2 := NewCommonFAR(4, 0, 256, "10.200.200.10", 2152, 1)

	ulcldlFar11 := NewCommonFAR(13, 0, 256, "10.200.200.10", 0, 2)
	ulcldlFar12 := NewCommonFAR(14, 0, 256, "10.200.200.10", 2152, 2)

	psa1ulFar := NewCommonFAR(5, 1, 1024, "20.20.20.2", 0, 300)
	psa1dlFar := NewCommonFAR(6, 1, 256, "10.100.100.101", 2152, 201)
	psa1dlFar1 := NewCommonFAR(16, 1, 256, "10.100.100.101", 2152, 211)

	psa2ulFar := NewCommonFAR(7, 1, 1024, "20.20.0.11", 0, 301)
	psa2dlFar := NewCommonFAR(8, 1, 256, "10.110.110.101", 2152, 203)
	psa2dlFar1 := NewCommonFAR(18, 1, 256, "10.110.110.101", 2152, 213)

	ulFar := NewCommonFAR(9, 1, 1024, "20.20.10.2", 0, 0)
	dlFar := NewCommonFAR(10, 0, 256, "10.200.200.10", 0, 1)
	dlFar13 := NewCommonFAR(20, 0, 256, "10.200.200.10", 0, 2)

	// fmt.Println(ulFar)
	// fmt.Println(dlFar)

	// pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulFar)
	// pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, dlFar)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulclulFar1)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulclulFar2)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulcldlFar1)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulcldlFar2)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulcldlFar11)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulcldlFar12)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa1ulFar)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa1dlFar)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa1dlFar1)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa2ulFar)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa2dlFar)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, psa2dlFar1)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, ulFar)
	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, dlFar)

	pfcpSessionInitializationContext.FARs = append(pfcpSessionInitializationContext.FARs, dlFar13)

	smContext := GetSMContextBySEID(pfcpSessionInitializationContext.LocalSEID)
	smContext.PFCPInitializationContext = make(map[string]*PFCPSessionInitializationContext)
	smContext.PFCPInitializationContext[NodeID] = pfcpSessionInitializationContext

	fmt.Println(pfcpSessionInitializationContext)
	fmt.Println(pfcpSessionInitializationContext.PDRs)
	fmt.Println(pfcpSessionInitializationContext.FARs)

	return pfcpSessionInitializationContext
}

// type PDR struct {

// 	PDRID uint16
// 	Precedence         uint32
// 	PDI                *PDI
// 	OuterHeaderRemoval *OuterHeaderRemoval
// 	FAR *FAR

// }

// type FAR struct {

// 	FARID uint32
// 	ApplyAction          uint8
// 	ForwardingParameters *ForwardingParameters
// 	BAR *BAR

// }

func NewULPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)

	pdr.OuterHeaderRemoval.Ext = 0x02
	pdr.PDI = new(PDI)
	pdr.PDI.SourceInterface = 0
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 3
	pdr.PDI.UEIPAddress = "20.20.10.2"
	pdr.PDI.NetworkInstance = "20.20.10.2"
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 9
	return pdr
}

func NewDLPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.10"
	pdr.PDI.NetworkInstance = "20.20.10.2"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 10
	return pdr
}

func NewDLPDR13(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.NetworkInstance = "20.20.10.2"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 20
	return pdr
}

func NewULCLULPDR1(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)

	pdr.OuterHeaderRemoval.Ext = 0x02
	pdr.PDI = new(PDI)
	pdr.PDI.SourceInterface = 0
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 3
	pdr.PDI.LocalFTeid.Ipv4Address = smf.UPFaddr
	pdr.PDI.UEIPAddress = "20.20.20.2"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 1
	return pdr
}

func NewULCLULPDR2(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)

	pdr.OuterHeaderRemoval.Ext = 0x02
	pdr.PDI = new(PDI)
	pdr.PDI.SourceInterface = 0
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 3
	pdr.PDI.LocalFTeid.Ipv4Address = smf.UPFaddr
	pdr.PDI.UEIPAddress = "20.20.0.11"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 2
	return pdr
}

func NewULCLDLPDR1(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.10"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 201
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 3
	return pdr
}

func NewULCLDLPDR11(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 211
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 13
	return pdr
}

func NewULCLDLPDR2(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.10"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 203
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 4
	return pdr
}

func NewULCLDLPDR12(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 0
	pdr.PDI.SDFFilter = 0
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	// pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 213
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 14
	return pdr
}

func NewPSA1ULPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Ext = 0x02
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 1
	pdr.PDI.SDFFilter = 1
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "20.20.20.2"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 200
	pdr.PDI.LocalFTeid.Ipv4Address = smf.UPFaddr
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 5
	return pdr
}

func NewPSA1DLPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 1
	pdr.PDI.SDFFilter = 1
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.10"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 6
	return pdr
}

func NewPSA1DLPDR16(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 1
	pdr.PDI.SDFFilter = 1
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.NetworkInstance = "20.20.20.2"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 16
	return pdr
}

func NewPSA2ULPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Ext = 0x02
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 2
	pdr.PDI.SDFFilter = 2
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "20.20.0.11"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 202
	pdr.PDI.LocalFTeid.Ipv4Address = smf.UPFaddr
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 7
	return pdr
}

func NewPSA2DLPDR(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 2
	pdr.PDI.SDFFilter = 2
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.10"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 8
	return pdr
}

func NewPSA2DLPDR18(pdrid uint16) (pdr *PDR) {
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.OuterHeaderRemoval = new(OuterHeaderRemoval)
	pdr.OuterHeaderRemoval.Desc = 2
	pdr.PDI = new(PDI)
	// pdr.PDI.SDFFilter = new(SDFFilterField)
	// pdr.PDI.SDFFilter.SDFFilterID = 2
	pdr.PDI.SDFFilter = 2
	pdr.PDI.SourceInterface = 1
	pdr.PDI.UEIPAddress = "60.60.0.11"
	pdr.PDI.NetworkInstance = "20.20.0.11"
	pdr.PDI.LocalFTeid = new(LocalFTeid)
	pdr.PDI.LocalFTeid.Teid = 0
	pdr.FAR = new(FAR)
	pdr.FAR.FARID = 18
	return pdr
}

// ulFar := NewCommonFAR(1, 1, 1024, "", 0, 0)
// dlFar := NewCommonFAR(2, 0, 256, "10.200.200.10", 2152, 1)
func NewCommonFAR(farid uint32, destInterrface uint8, outerheaderdesc uint16, ip4addr string, portnum uint16, teid uint32) (far *FAR) {
	far = new(FAR)
	far.FARID = farid
	far.ApplyAction = 1
	far.ForwardingParameters = new(ForwardingParameters)
	far.ForwardingParameters.DestinationInterface = destInterrface
	far.ForwardingParameters.OuterHeaderCreation = new(OuterHeaderCreation)
	far.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription = outerheaderdesc
	far.ForwardingParameters.OuterHeaderCreation.Ipv4Address = ip4addr
	far.ForwardingParameters.OuterHeaderCreation.PortNumber = portnum
	far.ForwardingParameters.OuterHeaderCreation.Teid = teid
	return far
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

// func NewPdi() (pdi *PDI) {
// 	pdi = new(PDI)
// 	pdi.SourceInterface = ie.SrcInterfaceAccess
// 	pdi.LocalFTeid = newLocalFTeid()
// 	pdi.NetworkInstance = "epc"
// 	pdi.UEIPAddress = "60.60.0.10"
// 	pdi.SDFFilter = 0xffffffff
// 	pdi.ApplicationID = "https://github.com/wmnsk/go-pfcp/"
// 	return pdi
// }

func NewPdi() (pdi *PDI) {
	pdi = new(PDI)
	pdi.SourceInterface = ie.SrcInterfaceAccess
	pdi.LocalFTeid = newLocalFTeid()
	pdi.NetworkInstance = "epc"
	pdi.UEIPAddress = "60.60.0.10"
	// pdi.UEIPAddress = "60.60.0.11"
	pdi.SDFFilter = 0xffffffff
	// pdi.SDFFilter = newSDFFilter()
	pdi.ApplicationID = "https://github.com/wmnsk/go-pfcp/"
	return pdi
}

// func newSDFFilter() (SDFFilter *SDFFilterField){
// 	SDFFilter = new(SDFFilterField)
// 	SDFFilter.SDFFilterID = 0
// 	return SDFFilter
// }

func newLocalFTeid() (FTeid *LocalFTeid) {
	FTeid = new(LocalFTeid)
	FTeid.Teid = 0x01
	FTeid.Ipv4Address = smf.UPFaddr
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
	// pdi.SDFFilter = newSDFFilter()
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
