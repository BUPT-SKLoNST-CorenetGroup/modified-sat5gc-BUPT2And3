package handler

import (
	"strconv"
)

//createPfcpSessionContext - 把upf需要的信息传给pfcp
func createPfcpSessionContext() {
}

//CreateUeIp - 分配ip给ue
func CreateUeIp(ipNum int) string {
	ueIpList := []int{60, 60, 0, ipNum % 100}
	ueIp := strconv.Itoa(ueIpList[0]) + "." + strconv.Itoa(ueIpList[1]) + "." + strconv.Itoa(ueIpList[2]) + "." + strconv.Itoa(ueIpList[3])
	return ueIp
}
