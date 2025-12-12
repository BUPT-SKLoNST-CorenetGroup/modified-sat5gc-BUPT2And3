package pfcp

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/wmnsk/go-pfcp/ie"
	"github.com/wmnsk/go-pfcp/message"
)

//This function handles a coming PFCP Association Setup Request.
//It returns whether the operation is successful and if not the corresponding reason number.
//The meaning of reason can be found in TS129 244 V15.2.0 page 122

func (s *PFCPServer) dealWithAssociationSetup(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) {
	_, reason := s.handleAssociationSetup(conn, sender, ComingPFCP)
	seqNum := (*ComingPFCP).Sequence()
	s.sendAssociationSetUpResponse(conn, sender, seqNum, reason)
}

func (s *PFCPServer) handleAssociationSetup(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) (success bool, reason uint8) {
	pfcpSetupRequest := (*ComingPFCP).(*message.AssociationSetupRequest)
	fmt.Println(pfcpSetupRequest.NodeID)
	nodeId, err := pfcpSetupRequest.NodeID.NodeID()
	if err != nil {
		fmt.Println("node id does not exist")
		return false, 69
	}

	//Check if the CP node has already had an association.
	//If true, return false with the reason
	//If false, new an association and store the corresponding mapping.
	ndInfo := nodeInfo{
		nodeId:   nodeId,
		nodeType: 0,
	}
	_, ok := s.associations[ndInfo]
	if ok {
		return false, 64
	}

	asso := PFCPAssociation{
		NodeID:   nodeId,
		NodeType: 0,
	}
	asso.Init()

	s.associations[ndInfo] = &asso

	reTimeStamp, err := pfcpSetupRequest.RecoveryTimeStamp.RecoveryTimeStamp()
	if err != nil {
		fmt.Println("recovery timestamp does not exit")
		return false, 69
	}
	s.associations[ndInfo].RecoveryTimeStamp = reTimeStamp

	cpFuncs, err := pfcpSetupRequest.CPFunctionFeatures.CPFunctionFeatures()
	if err != nil {
		return false, 67
	}
	s.associations[ndInfo].CPFuncFeatures = cpFuncs

	return true, 1
}

func (s *PFCPServer) sendAssociationSetUpResponse(conn *net.UDPConn, sender *net.UDPAddr, seq uint32, cause uint8) error {
	nodeIdIE, err := s.generateNodeIDIE()
	if err != nil {
		return err
	}
	causeIE := s.generateCauseIE(cause)
	var response *message.AssociationSetupResponse
	if cause == 1 {

		recoveryTimeStampIE := ie.NewRecoveryTimeStamp(time.Now())
		upFunctionFeature := ie.NewUPFunctionFeatures(0x01, 0x02)
		cpFunctionFeatures := ie.NewCPFunctionFeatures(0x3f)
		altSMFIPAddress := ie.NewAlternativeSMFIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1"))
		pfcpASRspFlagsIE := ie.NewPFCPASRspFlags(0x01)
		ueIPAddressPoolInfo := ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		)

		response = message.NewAssociationSetupResponse(seq, nodeIdIE, causeIE, recoveryTimeStampIE, upFunctionFeature, cpFunctionFeatures, altSMFIPAddress, pfcpASRspFlagsIE, ueIPAddressPoolInfo)
	} else {
		response = message.NewAssociationSetupResponse(seq, nodeIdIE, causeIE)
	}
	rawPFCP, err := response.Marshal()
	if err != nil {
		log.Fatal(err)
	}
	conn.WriteTo(rawPFCP, sender)
	return nil
}
