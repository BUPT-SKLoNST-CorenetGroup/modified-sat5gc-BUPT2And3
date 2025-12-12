package pfcp

import (
	"fmt"
	"net"

	"github.com/wmnsk/go-pfcp/ie"
	"github.com/wmnsk/go-pfcp/message"
)

func (s *PFCPServer) dealWithSessionEstablishment(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) {
	_, cause, wrongType, rstSess, pdrIDLst := s.handleSessionEstablishmentRequest(ComingPFCP)
	fmt.Println(cause)
	fmt.Println(wrongType)
	seq := (*ComingPFCP).Sequence()
	s.updateRules()
	s.sendSessionEstablishmentResponse(conn, sender, seq, cause, wrongType, rstSess, pdrIDLst)
}

func (s *PFCPServer) handleSessionEstablishmentRequest(ComingPFCP *message.Message) (success bool, cause uint8, wrongType uint16, rst *PFCPSession, pdrIdLst []uint16) {
	s.sessionLock.Lock()
	defer s.sessionLock.Unlock()
	pfcpRequest, ok := (*ComingPFCP).(*message.SessionEstablishmentRequest)
	if !ok {
		return false, 64, 0, nil, nil
	}

	if pfcpRequest.NodeID == nil {
		return false, 66, ie.NodeID, nil, nil
	}
	if pfcpRequest.CPFSEID == nil {
		return false, 66, ie.FSEID, nil, nil
	}
	if pfcpRequest.CreatePDR == nil {
		return false, 66, ie.CreatePDR, nil, nil
	}
	if pfcpRequest.CreateFAR == nil {
		return false, 66, ie.CreateFAR, nil, nil
	}

	nodeId, err := pfcpRequest.NodeID.NodeID()
	if err != nil {
		return false, 69, ie.NodeID, nil, nil
	}
	ndInfo := nodeInfo{
		nodeId:   nodeId,
		nodeType: 0,
	}

	asso, ok := s.associations[ndInfo]
	if !ok {
		return false, 72, 0, nil, nil
	}

	//这块的逻辑是先检查fseid到session的映射，如果有的话就返回错误，如果没有的话就添加新的session
	fseid, err := pfcpRequest.CPFSEID.FSEID()
	if err != nil {
		return false, 69, ie.FSEID, nil, nil
	}
	_, sessionExist := s.associations[ndInfo].SessionCPSEIDToUPSEID[fseid.SEID]
	if sessionExist {
		return false, 69, ie.FSEID, nil, nil
	}
	newSession := PFCPSession{
		CPSEID: fseid,
	}
	//这里先init后添加到server的session列表里，中间出错直接扔就可以
	newSession.Init()
	//s.associations[ndInfo].AddSession(&newSession)

	//从报文中提取TrafficEndPoint并储存
	trafficEndpointRelatedIEs := pfcpRequest.CreateTrafficEndpoint
	for _, sgl := range trafficEndpointRelatedIEs {
		_, reason, wrongie, err := newSession.CreateTrafficEndpointByIE(sgl)
		if err != nil {
			return false, reason, wrongie, nil, nil
		}
	}

	//从报文中提取新的FAR并储存
	farRelatedIEs := pfcpRequest.CreateFAR
	for _, sgl := range farRelatedIEs {
		_, cause, wrongIEType, err := newSession.CreateFARByIE(sgl)
		if err != nil {
			return false, cause, wrongIEType, nil, nil
		}
	}
	//从报文中读取新的PDR并存储
	pdrIEs := pfcpRequest.CreatePDR
	var pdrLst []uint16
	for _, sgl := range pdrIEs {
		pdrid, cause, wrongIEType, err := newSession.CreatePDrByIE(sgl)
		if err == nil {
			pdrLst = append(pdrLst, pdrid)
		} else {
			return false, cause, wrongIEType, nil, nil
		}
	}

	newSession.UPSEID = new(ie.FSEIDFields)
	newSession.UPSEID.SEID = s.curUPSEID
	s.curUPSEID++
	if s.cpPlaneIPAddr.To4() != nil {
		newSession.UPSEID.IPv4Address = s.cpPlaneIPAddr.To4()
		newSession.UPSEID.Flags = 0b00000010
	} else {
		newSession.UPSEID.IPv6Address = s.cpPlaneIPAddr.To16()
		newSession.UPSEID.Flags = 0b00000001
	}
	asso.SessionCPSEIDToUPSEID[newSession.CPSEID.SEID] = newSession.UPSEID.SEID
	s.sessions[newSession.UPSEID.SEID] = &newSession

	return true, 1, 0, &newSession, pdrLst
}

func (s *PFCPServer) sendSessionEstablishmentResponse(conn *net.UDPConn, sender *net.UDPAddr, seq uint32, cause uint8, offendingType uint16, sess *PFCPSession, pdrIDLst []uint16) error {
	nodeID, err := s.generateNodeIDIE()
	if err != nil {
		return err
	}
	causeID := s.generateCauseIE(cause)
	var response *message.SessionEstablishmentResponse
	if cause != 1 {
		offendingIE := s.generateOffendingIE(offendingType)
		response = message.NewSessionEstablishmentResponse(0, 0, sess.CPSEID.SEID, seq, 0, nodeID, causeID, offendingIE)
	} else {
		upFSEID := s.generateFSEIDIE(sess.UPSEID)
		var inputIEs = []*ie.IE{
			nodeID,
			causeID,
			upFSEID,
		}
		for _, sgl := range pdrIDLst {
			//This could be simplified
			sglPdrIDIE := ie.NewPDRID(sgl)
			sglCreatedPdrIE := ie.NewCreatedPDR(sglPdrIDIE)
			inputIEs = append(inputIEs, sglCreatedPdrIE)
		}
		response = message.NewSessionEstablishmentResponse(0, 0, sess.CPSEID.SEID, seq, 0, inputIEs...)
	}
	rawPFCP, err := response.Marshal()
	if err != nil {
		return err
	}
	conn.WriteTo(rawPFCP, sender)
	return nil
}
