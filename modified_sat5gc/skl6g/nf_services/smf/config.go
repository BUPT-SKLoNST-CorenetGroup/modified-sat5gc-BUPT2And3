package smf

const (
	AmfIp    string = "127.0.0.1"
	SmfIp    string = "127.0.0.1"
	DestPort string = "8082"

	// UeIp    int32  = 0x0a2d0006 // 60.60.0.10
	// UeIpStr string = "10.45.0.6"

	UeIp    int32  = 0x3c3c000a // 60.60.0.10
	UeIpStr string = "60.60.0.10"

	UeIp2    int32  = 0x0a2d0005 // 60.60.0.11
	UeIpStr2 string = "10.45.0.5"

	Upaddr string = "127.0.0.8" // upf ip
	Cpaddr string = "127.0.0.1" // smf ip

	RANaddr string = "10.200.200.101"
	UPFaddr string = "10.200.200.101"

	SM_REJECT string = "SM_REJECT"
)

var IPnum int = 0
