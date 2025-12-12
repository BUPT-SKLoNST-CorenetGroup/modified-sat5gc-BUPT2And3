package pfcp

import (
	"log"
	"net"
	"sync"
	"time"

	"github.com/wmnsk/go-pfcp/message"
)

func (s *PFCPServer) handleComingPFCP(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) {
	msgType := (*ComingPFCP).MessageType()
	switch msgType {
	case message.MsgTypeAssociationSetupRequest:
		s.dealWithAssociationSetup(conn, sender, ComingPFCP)
	case message.MsgTypeHeartbeatRequest:
		s.dealWithHeartBeatRequest(conn, sender, ComingPFCP)
	case message.MsgTypeAssociationReleaseResponse:
		break
	case message.MsgTypeSessionEstablishmentRequest:
		s.dealWithSessionEstablishment(conn, sender, ComingPFCP)
	case message.MsgTypeSessionModificationRequest:
		s.dealWithSessionModification(conn, sender, ComingPFCP)
	}
}

func (s *PFCPServer) sendRequest(sender *net.UDPAddr, seqNumber int, messageTobeSent *message.Message) {
	var sendbuf []byte
	err := (*messageTobeSent).MarshalTo(sendbuf)
	if err != nil {
		log.Fatal("error happened when marshal the message to bytes")
	}
	conn, err := net.DialUDP("udp", nil, sender)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Write(sendbuf); err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ticker := time.NewTicker(s.resendDuration)
	s.reqGetResponse[seqNumber] = false
	s.reqGetResponseLock[seqNumber] = &sync.Mutex{}
	for {
		<-ticker.C
		s.reqGetResponseLock[seqNumber].Lock()
		if s.reqGetResponse[seqNumber] {
			break
		}
		s.reqGetResponseLock[seqNumber].Unlock()
		if _, err := conn.Write(sendbuf); err != nil {
			log.Fatal(err)
		}
	}
	s.reqGetResponseLock[seqNumber].Unlock()
}

func (s *PFCPServer) getResponse(seqNumber int) {
	s.reqGetResponseLock[seqNumber].Lock()
	defer s.reqGetResponseLock[seqNumber].Unlock()
	s.reqGetResponse[seqNumber] = true
}
