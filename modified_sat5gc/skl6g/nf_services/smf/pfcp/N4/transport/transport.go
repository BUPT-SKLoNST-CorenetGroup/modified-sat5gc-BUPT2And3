package transport

import (
	"fmt"
	"log"
	"net"
	"source/skl6g/nf_services/smf"
	"source/skl6g/nf_services/smf/pfcp/N4/udp"
	"source/skl6g/nf_services/smf/pfcp/context"
	"time"

	"github.com/wmnsk/go-pfcp/ie"
	"github.com/wmnsk/go-pfcp/message"
)

//type Callback func(hbreq []byte, addr net.Addr)

func SendPfcpHeartbeatRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewHeartbeatRequest(
		seq,
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewSourceIPAddress(net.ParseIP(smf.Cpaddr), net.ParseIP("2001::1"), 0),
	).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpHeartbeatResponse(ipaddr string) {
	hbres, err := message.NewHeartbeatResponse(seq, ie.NewRecoveryTimeStamp(time.Now())).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpAssociationSetupRequest(ipaddr string) {
	hbreq, err := message.NewAssociationSetupRequest(seq,
		ie.NewNodeID(smf.Cpaddr, "", ""),
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewAlternativeSMFIPAddress(net.ParseIP(smf.Cpaddr), net.ParseIP("2001::1")),
		ie.NewSMFSetID("go-pfcp.epc.3gppnetwork.org"),
		ie.NewPFCPSessionRetentionInformation(
			ie.NewCPPFCPEntityIPAddress(net.ParseIP(smf.Cpaddr), nil),
		),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		)).Marshal()

	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpAssociationSetupResponse(ipaddr string) {
	hbres, err := message.NewAssociationSetupResponse(
		seq,
		ie.NewNodeID(smf.Upaddr, "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewAlternativeSMFIPAddress(net.ParseIP(smf.Cpaddr), net.ParseIP("2001::1")),
		ie.NewPFCPASRspFlags(0x01),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpSessionEstablishmentRequestByInitializationContext(ipaddr string, ctx *context.PFCPSessionInitializationContext) {
	creatFarIEs := make([]*ie.IE, 0)
	for _, sglFar := range ctx.FARs {
		fmt.Println(sglFar)
		newFar := ie.NewCreateFAR(
			ie.NewFARID(sglFar.FARID),
			ie.NewApplyAction(sglFar.ApplyAction),
			ie.NewForwardingParameters(
				ie.NewDestinationInterface(sglFar.ForwardingParameters.DestinationInterface),
				ie.NewOuterHeaderCreation(sglFar.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription, sglFar.ForwardingParameters.OuterHeaderCreation.Teid, sglFar.ForwardingParameters.OuterHeaderCreation.Ipv4Address, "", sglFar.ForwardingParameters.OuterHeaderCreation.PortNumber, 0, 0),
			),
		)
		creatFarIEs = append(creatFarIEs, newFar)
	}
	creatPdrIEs := make([]*ie.IE, 0)
	for _, sglPdr := range ctx.PDRs {
		newPdr := ie.NewCreatePDR(
			ie.NewPDRID(sglPdr.PDRID),
			ie.NewPrecedence(1),
			ie.NewOuterHeaderRemoval(sglPdr.OuterHeaderRemoval.Desc, sglPdr.OuterHeaderRemoval.Ext),
			ie.NewPDI(
				ie.NewSourceInterface(sglPdr.PDI.SourceInterface),
				ie.NewFTEID(0x01, sglPdr.PDI.LocalFTeid.Teid, net.IP(sglPdr.PDI.LocalFTeid.Ipv4Address), nil, 0),
				ie.NewUEIPAddress(0x02, sglPdr.PDI.UEIPAddress, "", 0, 0),
				ie.NewNetworkInstance(sglPdr.PDI.NetworkInstance),
			),
			ie.NewFARID(sglPdr.FAR.FARID),
		)
		creatPdrIEs = append(creatPdrIEs, newPdr)
	}
	subIes := make([]*ie.IE, 0)
	subIes = append(subIes, ie.NewNodeID(ctx.NodeID, "", "go-pfcp.epc.3gppnetwork.org"))
	subIes = append(subIes, ie.NewFSEID(ctx.LocalSEID, net.ParseIP(smf.Cpaddr), nil), ie.NewRecoveryTimeStamp(time.Now()), ie.NewPDNType(ie.PDNTypeIPv4))
	subIes = append(subIes, creatFarIEs...)
	subIes = append(subIes, creatPdrIEs...)
	var mp uint8 = 1
	var seid uint64 = 0
	var seq uint32 = 2
	hbreq, err := message.NewSessionEstablishmentRequest(
		mp, fo, seid, seq, pri, subIes...,
	).Marshal()

	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)

}

//-------------------------------------------------------, ctx *context.PFCPSessionContext

func SendPfcpSessionEstablishmentRequest(ipaddr string, ctx *context.PFCPSessionContext) {
	var mp uint8 = 1
	var seid uint64 = 0
	var seq uint32 = 2
	hbreq, err := message.NewSessionEstablishmentRequest(
		mp, fo, seid, seq, pri,
		ie.NewNodeID(ctx.NodeID, "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewFSEID(ctx.LocalSEID, net.ParseIP(smf.Cpaddr), nil),
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewCreatePDR(
			ie.NewPDRID(ctx.CPDRs.PDRID), //0xffff
			ie.NewPrecedence(ctx.CPDRs.Precedence),
			ie.NewPDI(
				ie.NewSourceInterface(ctx.CPDRs.PDI.SourceInterface),
				ie.NewFTEID(0x01, ctx.CPDRs.PDI.LocalFTeid.Teid, net.ParseIP(ctx.CPDRs.PDI.LocalFTeid.Ipv4Address), nil, 0),
				ie.NewNetworkInstance(ctx.CPDRs.PDI.NetworkInstance),
				ie.NewUEIPAddress(0x02, ctx.CPDRs.PDI.UEIPAddress, "", 0, 0),
				ie.NewApplicationID(ctx.CPDRs.PDI.ApplicationID),
				ie.NewEthernetPacketFilter(
					ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", ctx.CPDRs.PDI.SDFFilter),
				),
			),
			ie.NewOuterHeaderRemoval(ctx.CPDRs.OuterHeaderRemoval.Desc, ctx.CPDRs.OuterHeaderRemoval.Ext),
			ie.NewFARID(ctx.CPDRs.FAR.FARID),
		),
		ie.NewCreateFAR(
			ie.NewFARID(ctx.CPDRs.FAR.FARID),
			ie.NewApplyAction(ctx.CPDRs.FAR.ApplyAction),
			ie.NewForwardingParameters(
				ie.NewDestinationInterface(ctx.CPDRs.FAR.ForwardingParameters.DestinationInterface),
				ie.NewNetworkInstance(ctx.CPDRs.FAR.ForwardingParameters.NetworkInstance),
				ie.NewOuterHeaderCreation(ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription, ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.Teid, smf.Cpaddr, "", ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber, 0, 0),
				ie.NewForwardingPolicy(ctx.CPDRs.FAR.ForwardingParameters.ForwardingPolicyID),
			),
			ie.NewBARID(0xff),
		),
		ie.NewPDNType(ie.PDNTypeIPv4)).Marshal()

	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpSessionEstablishmentResponse(ipaddr string, ctx *context.PFCPSessionContext) {
	var mp uint8 = 1
	var seid uint64 = 1
	var seq uint32 = 2
	var pri uint8 = 12
	log.Printf("NodeId: %s", ctx.NodeID)
	hbres, err := message.NewSessionEstablishmentResponse(
		mp, fo, seid, seq, pri,
		ie.NewNodeID(smf.Upaddr, "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewFSEID(ctx.LocalSEID, net.ParseIP(smf.Upaddr), nil),
		ie.NewCreatedPDR(
			ie.NewPDRID(ctx.CPDRs.PDRID),
			ie.NewFTEID(0x01, ctx.CPDRs.PDI.LocalFTeid.Teid, net.ParseIP(ctx.CPDRs.PDI.LocalFTeid.Ipv4Address), nil, 0),
			ie.NewUEIPAddress(0x02, ctx.CPDRs.PDI.UEIPAddress, "", 0, 0),
			ie.NewNetworkInstance(ctx.CPDRs.PDI.NetworkInstance),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpSessionModificationRequest(ipaddr string, ctx *context.PFCPSessionContext) {
	var seq uint32 = 3
	var seid uint64 = 1
	var pri uint8 = 12
	hbreq, err := message.NewSessionModificationRequest(
		mp, fo, seid, seq, pri,
		ie.NewFSEID(ctx.LocalSEID, net.ParseIP(smf.Cpaddr), nil),
		ie.NewCreatePDR(
			ie.NewPDRID(ctx.CPDRs.PDRID),
			ie.NewPrecedence(ctx.CPDRs.Precedence),
			ie.NewPDI(
				ie.NewSourceInterface(ctx.CPDRs.PDI.SourceInterface),
				ie.NewFTEID(0x01, ctx.CPDRs.PDI.LocalFTeid.Teid, net.ParseIP(ctx.CPDRs.PDI.LocalFTeid.Ipv4Address), nil, 0),
				ie.NewNetworkInstance(ctx.CPDRs.PDI.NetworkInstance),
				ie.NewUEIPAddress(0x02, ctx.CPDRs.PDI.UEIPAddress, "", 0, 0),
				ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", ctx.CPDRs.PDI.SDFFilter),
				ie.NewApplicationID(ctx.CPDRs.PDI.ApplicationID),
			),
			ie.NewOuterHeaderRemoval(ctx.CPDRs.OuterHeaderRemoval.Desc, ctx.CPDRs.OuterHeaderRemoval.Ext),
			ie.NewFARID(ctx.CPDRs.FAR.FARID),
		),
		ie.NewCreateFAR(
			ie.NewFARID(ctx.CPDRs.FAR.FARID),
			ie.NewApplyAction(ctx.CPDRs.FAR.ApplyAction),
			ie.NewForwardingParameters(
				ie.NewDestinationInterface(ctx.CPDRs.FAR.ForwardingParameters.DestinationInterface),
				ie.NewNetworkInstance(ctx.CPDRs.FAR.ForwardingParameters.NetworkInstance),
				ie.NewOuterHeaderCreation(ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription, ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.Teid, smf.Cpaddr, "", ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber, 0, 0),
				ie.NewForwardingPolicy(ctx.CPDRs.FAR.ForwardingParameters.ForwardingPolicyID),
			),
			ie.NewBARID(0xff),
		),
		ie.NewUpdatePDR(
			ie.NewPDRID(ctx.UPDRs.PDRID),
			ie.NewOuterHeaderRemoval(ctx.UPDRs.OuterHeaderRemoval.Desc, ctx.UPDRs.OuterHeaderRemoval.Ext),
			ie.NewPrecedence(ctx.UPDRs.Precedence),
			ie.NewPDI(
				ie.NewSourceInterface(ctx.UPDRs.PDI.SourceInterface),
				ie.NewFTEID(0x01, ctx.UPDRs.PDI.LocalFTeid.Teid, net.ParseIP(ctx.CPDRs.PDI.LocalFTeid.Ipv4Address), nil, 0),
				ie.NewNetworkInstance(ctx.UPDRs.PDI.NetworkInstance),
				ie.NewUEIPAddress(0x02, ctx.UPDRs.PDI.UEIPAddress, "", 0, 0),
				ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", ctx.UPDRs.PDI.SDFFilter),
				ie.NewApplicationID(ctx.UPDRs.PDI.ApplicationID),
			),
			ie.NewFARID(ctx.UPDRs.FAR.FARID),
		),
		ie.NewUpdateFAR(
			ie.NewFARID(ctx.UPDRs.FAR.FARID),
			ie.NewApplyAction(ctx.UPDRs.FAR.ApplyAction),
			ie.NewUpdateForwardingParameters(
				ie.NewDestinationInterface(ctx.UPDRs.FAR.ForwardingParameters.DestinationInterface),
				ie.NewNetworkInstance(ctx.UPDRs.FAR.ForwardingParameters.NetworkInstance),
				ie.NewOuterHeaderCreation(ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription, ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.Teid, smf.Cpaddr, "", ctx.CPDRs.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber, 0, 0),
			),
			ie.NewBARID(0xff),
		),
		ie.NewNodeID(smf.Cpaddr, "", "go-pfcp.epc.3gppnetwork.org")).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpSessionModificationResponse(ipaddr string, ctx *context.PFCPSessionContext) {
	var seq uint32 = 3
	var seid uint64 = 1
	hbres, err := message.NewSessionModificationResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewCreatedPDR(
			ie.NewPDRID(ctx.CPDRs.PDRID),
			ie.NewFTEID(0x01, ctx.CPDRs.PDI.LocalFTeid.Teid, net.ParseIP(ctx.CPDRs.PDI.LocalFTeid.Ipv4Address), nil, 0),
			ie.NewUEIPAddress(0x02, ctx.CPDRs.PDI.UEIPAddress, "", 0, 0),
			ie.NewNetworkInstance(ctx.CPDRs.PDI.NetworkInstance),
		)).Marshal()

	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

//-----------------------------------------------------------

func SendPfcpAssociationUpdateRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewAssociationUpdateRequest(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewPFCPAssociationReleaseRequest(1, 1),
		ie.NewGracefulReleasePeriod(15*time.Minute),
		ie.NewPFCPAUReqFlags(0x01),
		ie.NewAlternativeSMFIPAddress(net.ParseIP(smf.Cpaddr), net.ParseIP("2001::1")),
		ie.NewClockDriftControlInformation(
			ie.NewRequestedClockDriftInformation(1, 1),
			ie.NewTSNTimeDomainNumber(255),
			ie.NewTimeOffsetThreshold(10*time.Second),
			ie.NewCumulativeRateRatioThreshold(0xffffffff),
		),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		),
		ie.NewGTPUPathQoSControlInformation(
			ie.NewRemoteGTPUPeer(0x0e, smf.Cpaddr, "", ie.DstInterfaceAccess, "some.instance.example"),
			ie.NewGTPUPathInterfaceType(1, 1),
			ie.NewQoSReportTrigger(1, 1, 1),
			ie.NewTransportLevelMarking(0x1111),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewAveragePacketDelay(10*time.Second),
			ie.NewMinimumPacketDelay(10*time.Second),
			ie.NewMaximumPacketDelay(10*time.Second),
			ie.NewTimer(20*time.Hour),
		),
		ie.NewUEIPAddressUsageInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewValidityTimer(10*time.Second),
			ie.NewNumberOfUEIPAddresses(0x01, 4, 0),
			ie.NewNetworkInstance("some.instance.example"),
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpAssociationUpdateResponse(ipaddr string) {
	//var seq uint32 = 1
	hbres, err := message.NewAssociationUpdateResponse(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpAssociationReleaseRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewAssociationReleaseRequest(
		seq, ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org")).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpAssociationReleaseResponse(ipaddr string) {
	var seq uint32 = 1
	hbres, err := message.NewAssociationReleaseResponse(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpSessionDeletionRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionDeletionRequest(mp, fo, seid, seq, pri).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpSessionDeletionResponse(ipaddr string) {
	//var seq uint32 = 1
	hbres, err := message.NewSessionDeletionResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewUsageReportWithinSessionDeletionResponse(
			ie.NewURRID(0xffffffff),
			ie.NewURSEQN(0xffffffff),
			ie.NewUsageReportTrigger(0xff, 0xff, 0xff),
			ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEndTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewVolumeMeasurement(0x3f, 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444, 0x5555555555555555, 0x6666666666666666),
			ie.NewDurationMeasurement(10*time.Second),
			ie.NewTimeOfFirstPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewTimeOfLastPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewUsageInformation(1, 1, 1, 1),
			ie.NewEthernetTrafficInformation(
				ie.NewMACAddressesDetected(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
				ie.NewMACAddressesRemoved(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
			),
		),
		ie.NewAdditionalUsageReportsInformation(0x00ff)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpSessionSetDeletionRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionSetDeletionRequest(
		seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewFQCSID(smf.Cpaddr, 1)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpSessionSetDeletionResponse(ipaddr string) {
	//var seq uint32 = 1
	hbres, err := message.NewSessionSetDeletionResponse(
		seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpSessionReportRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionReportRequest(
		mp, fo, seid, seq, pri,
		ie.NewReportType(1, 1, 1, 1),
		ie.NewDownlinkDataReport(
			ie.NewPDRID(0xffff),
			ie.NewDownlinkDataServiceInformation(true, true, 0xff, 0xff),
			ie.NewDLDataPacketsSize(0xffff),
		),
		ie.NewUsageReportWithinSessionReportRequest(
			ie.NewURRID(0xffffffff),
			ie.NewURSEQN(0xffffffff),
			ie.NewUsageReportTrigger(0xff, 0xff, 0xff),
			ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEndTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewVolumeMeasurement(0x3f, 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444, 0x5555555555555555, 0x6666666666666666),
			ie.NewDurationMeasurement(10*time.Second),
			ie.NewApplicationDetectionInformation(
				ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
				ie.NewApplicationInstanceID("go-pfcp"),
				ie.NewFlowInformation(ie.FlowDirectionDownlink, "go-pfcp"),
				ie.NewPDRID(0xffff),
			),
			ie.NewUEIPAddress(0x02, smf.Cpaddr, "", 0, 0),
			ie.NewTimeOfFirstPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewTimeOfLastPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewUsageInformation(1, 1, 1, 1),
			ie.NewQueryURRReference(0xffffffff),
			ie.NewEventTimeStamp(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEthernetTrafficInformation(
				ie.NewMACAddressesDetected(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
				ie.NewMACAddressesRemoved(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
			),
			ie.NewJoinIPMulticastInformationWithinUsageReport(
				ie.NewIPMulticastAddress(net.ParseIP(smf.Cpaddr), nil, net.ParseIP(smf.Cpaddr), nil),
				ie.NewSourceIPAddress(net.ParseIP(smf.Cpaddr), nil, 24),
			),
			ie.NewLeaveIPMulticastInformationWithinUsageReport(
				ie.NewIPMulticastAddress(net.ParseIP(smf.Cpaddr), nil, net.ParseIP(smf.Cpaddr), nil),
				ie.NewSourceIPAddress(net.ParseIP(smf.Cpaddr), nil, 24),
			),
		),
		ie.NewErrorIndicationReport(
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP(smf.Cpaddr), nil, 0),
		),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewAdditionalUsageReportsInformation(0x00ff),
		ie.NewPFCPSRReqFlags(0x01),
		ie.NewFSEID(0x1111111122222222, net.ParseIP(smf.Cpaddr), nil),
		ie.NewPacketRateStatusReport(
			ie.NewQERID(0xffffffff),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
		),
		ie.NewPortManagementInformationForTSCWithinSessionReportRequest(
			ie.NewPortManagementInformationContainer("go-pfcp"),
		),
		ie.NewSessionReport(
			ie.NewSRRID(255),
			ie.NewAccessAvailabilityControlInformation(
				ie.NewRequestedAccessAvailabilityInformation(1),
			),
			ie.NewQoSMonitoringReport(
				ie.NewQFI(0x01),
				ie.NewQoSMonitoringMeasurement(0x0f, 0x11111111, 0x22222222, 0x33333333),
				ie.NewEventTimeStamp(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
				ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
}

func SendPfcpSessionReportResponse(ipaddr string) {
	//var seq uint32 = 1
	hbres, err := message.NewSessionReportResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewUpdateBARWithinSessionReportResponse(
			ie.NewBARID(0xff),
			ie.NewDownlinkDataNotificationDelay(100*time.Millisecond),
			ie.NewDLBufferingDuration(30*time.Second),
			ie.NewDLBufferingSuggestedPacketCount(0xffff),
			ie.NewSuggestedBufferingPacketsCount(0x01),
		),
		ie.NewPFCPSRRspFlags(0x01),
		ie.NewFSEID(0x1111111122222222, net.ParseIP(smf.Cpaddr), nil),
		ie.NewFTEID(0x01, 0x11111111, net.ParseIP(smf.Cpaddr), nil, 0),
		ie.NewAlternativeSMFIPAddress(net.ParseIP(smf.Cpaddr), nil)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}

func SendPfcpPfdManagementRequest(ipaddr string) {
	//var seq uint32 = 1
	hbreq, err := message.NewPFDManagementRequest(seq,
		ie.NewApplicationIDsPFDs(
			ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
			ie.NewPFDContext(
				ie.NewPFDContents("aa", "bb", "cc", "dd", "ee", []string{"11", "22"}, []string{"33", "44"}, []string{"55", "66"}),
			),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbreq, addr)
	//straddress := &callback
	//strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	//fmt.Println("connection is", strPiniter)
	//intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	//var pointer *Callback
	//pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	//(Callback)(*pointer)(hbreq, addr)
}

func SendPfcpPfdManagementResponse(ipaddr string) {
	//var seq uint32 = 1
	hbres, err := message.NewPFDManagementResponse(
		seq,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	addr := &net.UDPAddr{
		IP:   net.ParseIP(ipaddr),
		Port: PFCP_PORT,
	}

	udp.SendPfcp(hbres, addr)
}
