package main

import (
	pfcp "upf-pfcp-server/PFCP"
	//pfcp "upf-vpp/PFCP"
)

func main() {
	// Connect to VPP

	pfcpServer := pfcp.PFCPServer{}
	pfcpServer.Init()
	pfcpServer.Work()

	// conn, connEv, err := govpp.AsyncConnect(*sockAddr, core.DefaultMaxReconnectAttempts, core.DefaultReconnectInterval)
	// if err != nil {
	// 	log.Fatalln("ERROR:", err)
	// }
	// defer conn.Disconnect()
	// select {
	// case e := <-connEv:
	// 	if e.State != core.Connected {
	// 		log.Fatalln("ERROR: connecting to VPP failed:", e.Error)
	// 	}
	// }

	// // Open channel
	// ch, _ := conn.NewAPIChannel()
	// defer ch.Close()

	// // Prepare messages
	// req := &vpe.ShowVersion{}
	// reply := &vpe.ShowVersionReply{}

	// // Send the request
	// err = ch.SendRequest(req).ReceiveReply(reply)
	// if err != nil {
	// 	log.Fatal("ERROR: ", err)
	// }

	// log.Print("Version: ", reply.Version)
}
