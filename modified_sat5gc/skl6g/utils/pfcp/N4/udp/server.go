package udp

import (
	"log"
	"net"

	"github.com/wmnsk/go-pfcp/message"
)

var conn *net.UDPConn

// var smContexts map[smContextId]smContext;
// var pfcpSession

// smContextId -> smContext

func Run(Dispatch func(message.Message, *net.Addr), addrs string) {
	laddr, err := net.ResolveUDPAddr("udp", addrs) // get listen address
	if err != nil {
		log.Fatal(err)
	}

	conn, err = net.ListenUDP("udp", laddr) // connect with the laddress
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("utils/pfcp/N4/udp/server[smf]Listen on the local IP: %s", conn.LocalAddr().String())

	go func() {
		buf := make([]byte, 3500)
		for {
			//log.Printf("waiting for messages to come on: %s", laddr)
			n, addr, err := conn.ReadFrom(buf) // read the data from the client; data contains (message data;address)
			if err != nil {
				log.Fatal(err)
			}

			msg, err := message.Parse(buf[:n]) // parse the message data
			if err != nil {
				log.Printf("ignored undecodable message: %x, error: %s", buf[:n], err)
				continue
			}
			go Dispatch(msg, &addr)
		}
	}()
}

func SendPfcp(hbreq []byte, addrs *net.UDPAddr) {
	if _, err := conn.WriteTo(hbreq, addrs); err != nil {
		log.Fatal(err)
	}

	msgtyp, err := message.Parse(hbreq)
	if err != nil {
		log.Printf("ignored undecodable message: %x, error: %s", hbreq, err)
	}
	log.Printf("[utils/N4/udp/server]sent: %s to: %s", msgtyp.MessageTypeName(), addrs)

	//if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
	//	log.Fatal(err)
	//}
}
