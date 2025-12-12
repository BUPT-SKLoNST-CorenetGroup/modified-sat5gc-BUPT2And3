package service

import (
	"encoding/hex"
	"io"
	"log"
	"net"
	models2 "source/skl6g/nf_services/amf/models"
	handler2 "source/skl6g/nf_services/amf/namf_communication/handler"
	"strconv"
	"sync"

	"github.com/ishidawataru/sctp"
)

const NGAP_PPID uint32 = 0x3c000000
const readBufSize uint32 = 8192

type Handler func(conn net.Conn, msg []byte)

var sctpListener *sctp.SCTPListener
var connections sync.Map

func Run(addresses []string, port int, handler Handler) {
	ips := []net.IPAddr{}
	for _, addr := range addresses {
		if a, err := net.ResolveIPAddr("ip", addr); err == nil {
			handler2.Logger.Info("[SCTP]Resolved address '" + addr + "' to " + a.String())
			ips = append(ips, *a)
		} else {
			handler2.Logger.Error("[SCTP]Error resolving address '" + addr + "' : " + err.Error())
		}
	}

	addr := &sctp.SCTPAddr{
		IPAddrs: ips,
		Port:    port,
	}
	log.Printf("raw addr: %+v\n", addr.ToRawSockAddrBuf())

	go ListenAndServe(addr, handler)

	for true {
	}
}

func ListenAndServe(addr *sctp.SCTPAddr, handler Handler) {
	initMsg := sctp.InitMsg{NumOstreams: 3, MaxInstreams: 5, MaxAttempts: 4, MaxInitTimeout: 8}

	if listener, err := sctp.ListenSCTPExt("sctp", addr, initMsg); err != nil {
		handler2.Logger.Info("[SCTP]Failed to accept: " + err.Error())
		return
	} else {
		sctpListener = listener
	}

	handler2.Logger.Info("[SCTP]Listen on " + sctpListener.Addr().String())

	for {
		var conn *sctp.SCTPConn
		if tmpConn, err := sctpListener.AcceptSCTP(); err != nil {
			handler2.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			continue
		} else {
			conn = tmpConn
		}

		var rcvInfo *sctp.SndRcvInfo
		if tmpInfo, err := conn.GetDefaultSentParam(); err != nil {
			handler2.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				handler2.Logger.Error("[SCTP]error to close: " + err.Error())
			}
		} else {
			rcvInfo = tmpInfo
		}

		rcvInfo.PPID = NGAP_PPID // NGAP_PPID is 0x3c000000

		if err := conn.SetDefaultSentParam(rcvInfo); err != nil {
			handler2.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				handler2.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			handler2.Logger.Info("[SCTP]Set default sent param successfully")
		}

		if err := conn.SubscribeEvents(sctp.SCTP_EVENT_DATA_IO); err != nil {
			handler2.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				handler2.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			handler2.Logger.Info("[SCTP]Subscribe SCTP event DATA_IO successfully")
		}

		if err := conn.SetReadBuffer(int(readBufSize)); err != nil {
			handler2.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				handler2.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			handler2.Logger.Info("[SCTP]Set read buffer to " + strconv.Itoa(int(readBufSize)) + " bytes")
		}

		handler2.Logger.Info("[SCTP] SCTP Accept from: " + conn.RemoteAddr().String())

		connections.Store(conn, conn)

		go func() {
			for {
				buf := make([]byte, readBufSize)

				// 调用conn.SCTPRead(buf)方法从SCTP连接中读取数据。这个方法返回读取的字节数n、接收信息rcvInfo以及可能的错误err
				n, rcvInfo, err := conn.SCTPRead(buf)
				if err != nil {
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						handler2.Logger.Info("[SCTP]Read EOF from client")
						break
					} else {
						handler2.Logger.Error("[SCTP]read from connection[addr: " + conn.RemoteAddr().String() + "] error: " + err.Error())
						break
					}
				}

				if rcvInfo == nil || rcvInfo.PPID != NGAP_PPID {
					handler2.Logger.Error("[SCTP]Received SCTP PPID != 60, discard this packet")
					continue
				}
				handler2.Logger.Debug("utils/ngap/service.go[SCTP]Read " + strconv.Itoa(n) + " bytes")
				handler2.Logger.Debug("utils/ngap/service.go[SCTP]Packet content: " + hex.Dump(buf[:n]))

				handler(conn, buf[0:n])
			}
			if err := conn.Close(); err != nil && err.Error() != "bad file descriptor" {
				handler2.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			connections.Delete(conn)
		}()

	}

}

func Terminate() {
	handler2.Logger.Info("[SCTP]Close SCTP server")
	if err := sctpListener.Close(); err != nil {
		handler2.Logger.Error("[SCTP]SCTP server close error: " + err.Error())
	}

	connections.Range(func(key, value interface{}) bool {
		conn := value.(net.Conn)
		if err := conn.Close(); err != nil {
			handler2.Logger.Error("Conn close error: " + err.Error())
		}
		return true
	})

	handler2.Logger.Info("[SCTP]SCTP server closed")
}

func Send2RAN(ran *models2.AMFRan, msg []byte) {
	if ran == nil {
		handler2.Logger.Error("[AMF]ran is nil")
		return
	}
	if len(msg) == 0 {
		handler2.Logger.Error("[AMF]msg is nil")
		return
	}

	if length, err := ran.Conn.Write(msg); err != nil {
		handler2.Logger.Error("[AMF]send to ran err: " + err.Error())
		return
	} else {
		handler2.Logger.Debug("send " + strconv.Itoa(length) + " bytes")
	}
	return
}
