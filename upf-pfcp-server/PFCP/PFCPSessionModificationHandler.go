package pfcp

import (
	"net"

	"github.com/wmnsk/go-pfcp/ie"
	"github.com/wmnsk/go-pfcp/message"
)

func (s *PFCPServer) dealWithSessionModification(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) {
	_, cause, wrongType, sess, pdrLst, _, teLst := s.handleSessionModificationRequest(ComingPFCP)
	seq := (*ComingPFCP).Sequence()
	s.sendSessionModificationResponse(conn, sender, seq, cause, wrongType, sess, pdrLst, teLst)
}

func (s *PFCPServer) handleSessionModificationRequest(ComingPFCP *message.Message) (success bool, reason uint8, wrongType uint16, rst *PFCPSession, pdrIdLst []uint16, farIDLst []uint32, trafficEndpointIDLst []uint8) {
	s.sessionLock.Lock()
	defer s.sessionLock.Unlock()
	pfcpRequest, ok := (*ComingPFCP).(*message.SessionModificationRequest)
	if !ok {
		//deal with the failure
		return false, 64, 0, nil, nil, nil, nil
	}
	upseid := pfcpRequest.SEID()
	session, ok := s.sessions[upseid]
	if !ok {
		//deal with the failure
		return false, 65, 0, nil, nil, nil, nil
	}
	_, ok = s.associations[session.NodeInfo]
	if !ok {
		//deal with the failure
		return false, 65, 0, nil, nil, nil, nil
	}
	cpfseid, err := pfcpRequest.CPFSEID.FSEID()
	if err == nil {
		session.CPSEID = cpfseid
	}

	var createdPdrLst []uint16
	var createdFarLst []uint32
	var createdupdatedTrafficEndpointLst []uint8

	createTrafficEndpointIEs := pfcpRequest.CreateTrafficEndpoint
	for _, sgl := range createTrafficEndpointIEs {
		id, reason, wrongIEType, err := session.CreateTrafficEndpointByIE(sgl)
		if err == nil {
			createdupdatedTrafficEndpointLst = append(createdupdatedTrafficEndpointLst, id)
		} else {
			return false, reason, wrongIEType, nil, nil, nil, nil
		}
	}

	createFARIEs := pfcpRequest.CreateFAR
	for _, sgl := range createFARIEs {
		farid, cause, wrongType, err := session.CreateFARByIE(sgl)
		if err == nil {
			createdFarLst = append(createdFarLst, farid)
		} else {
			return false, cause, wrongType, nil, nil, nil, nil
		}
	}

	createPDRIEs := pfcpRequest.CreatePDR
	for _, sgl := range createPDRIEs {
		pdrID, cause, wrongType, err := session.CreatePDrByIE(sgl)
		if err == nil {
			createdPdrLst = append(createdPdrLst, pdrID)
		} else {
			return false, cause, wrongType, nil, nil, nil, nil
		}
	}

	updateTrafficEndpoitIEs := pfcpRequest.UpdateTrafficEndpoint
	for _, sgl := range updateTrafficEndpoitIEs {
		suc, cause, wrongIEType := session.UpdateTrafficEndpointByIE(sgl)
		if !suc {
			return false, cause, wrongIEType, nil, nil, nil, nil
		} else {
			updatedID, _ := sgl.TrafficEndpointID()
			createdupdatedTrafficEndpointLst = append(createdupdatedTrafficEndpointLst, updatedID)
		}
	}

	updateFARIEs := pfcpRequest.UpdateFAR
	for _, sgl := range updateFARIEs {
		suc, cause, wrongIEType := session.UpdateFarByIE(sgl)
		if !suc {
			return false, cause, wrongIEType, nil, nil, nil, nil
		}
	}

	updatePDRIEs := pfcpRequest.UpdatePDR
	for _, sgl := range updatePDRIEs {
		suc, cause, wrongIEType := session.UpdatePdrByIE(sgl)
		if !suc {
			return false, cause, wrongIEType, nil, nil, nil, nil
		}
	}

	removePdr := pfcpRequest.RemovePDR
	cause, wrongIEType, err := session.RemovePdrByIEs(removePdr)
	if err != nil {
		return false, cause, wrongIEType, nil, nil, nil, nil
	}

	removeFar := pfcpRequest.RemoveFAR
	cause, wrongIEType, err = session.RemoveFARByIEs(removeFar)
	if err != nil {
		return false, cause, wrongIEType, nil, nil, nil, nil
	}

	removeTrafficEndpoint := pfcpRequest.RemoveTrafficEndpoint
	cause, wrongIEType, err = session.RemoveTrafficEndPoitByIEs(removeTrafficEndpoint)
	if err != nil {
		return false, cause, wrongIEType, nil, nil, nil, nil
	}

	return true, 1, 0, session, createdPdrLst, createdFarLst, createdupdatedTrafficEndpointLst
}

func (s *PFCPServer) sendSessionModificationResponse(conn *net.UDPConn, sender *net.UDPAddr, seq uint32, cause uint8, offendingType uint16, sess *PFCPSession, pdrIDLst []uint16, teIDLst []uint8) error {
	causeIE := s.generateCauseIE(cause)
	var response *message.SessionModificationResponse
	if cause != 1 {
		offendingIE := s.generateOffendingIE(offendingType)
		response = message.NewSessionModificationResponse(0, 0, sess.CPSEID.SEID, seq, 0, causeIE, offendingIE)
	} else {
		createdPdrIEs := s.generateCreatedPDRIEs(pdrIDLst)
		createdUpdatedTEIEs := s.generateCreatedTrafficEndpointIEs(teIDLst)
		var ieLst []*ie.IE
		ieLst = append(ieLst, causeIE)
		ieLst = append(ieLst, createdPdrIEs...)
		ieLst = append(ieLst, createdUpdatedTEIEs...)
		response = message.NewSessionModificationResponse(0, 0, sess.CPSEID.SEID, seq, 0, ieLst...)
	}
	rawPFCP, err := response.Marshal()
	if err != nil {
		return err
	}
	conn.WriteTo(rawPFCP, sender)
	return nil
}
