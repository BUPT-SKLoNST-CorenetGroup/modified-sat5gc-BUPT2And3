package pfcp

import (
	"log"
	"net"
	"time"

	"github.com/wmnsk/go-pfcp/ie"
	"github.com/wmnsk/go-pfcp/message"
)

func (s *PFCPServer) dealWithHeartBeatRequest(conn *net.UDPConn, sender *net.UDPAddr, ComingPFCP *message.Message) {
	seqNum := (*ComingPFCP).Sequence()
	s.sendHeartBeatResponse(conn, sender, seqNum)
}

func (s *PFCPServer) sendHeartBeatResponse(conn *net.UDPConn, sender *net.UDPAddr, seqNum uint32) error {
	heartBeatResponse := message.NewHeartbeatResponse(seqNum, ie.NewRecoveryTimeStamp(time.Now()))
	rawPFCP, err := heartBeatResponse.Marshal()
	if err != nil {
		log.Fatal(err)
	}
	conn.WriteTo(rawPFCP, sender)
	return nil
}
