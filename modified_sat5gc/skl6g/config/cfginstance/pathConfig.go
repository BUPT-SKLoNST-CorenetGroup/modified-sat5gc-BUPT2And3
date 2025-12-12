package config

import (
	"os"
)

type servicePath string

const (
	Namf_Communication servicePath = "/amf/namf-communication"
	//Namf_EventExposure servicePath = "/namf-eventexposure"
	//Namf_LocationTransfer servicePath = "/namf-locationtransfer"
	//Namf_MT servicePath = "/namf-mt"

	Nsmf_PDUSession servicePath = "/smf/nsmf-pdusession"
	//Nsmf_EventExposure servicePath = "/nsmf-eventexposure"
)

var workDir, _ = os.Getwd()
var WebLog = workDir + "/src/skl6g/logs/echo.log"

//var namf_communication_log	servicePath = workDir + "/src/skl6g/logs/namf_communication.log"
var Nsmf_pdusession_log = workDir + "/src/skl6g/logs/nsmf_pdusession.log"

//var namf_communication_cert	servicePath = workDir + "/src/skl6g/nf_services/amf/namf-communication/auth/cert.pem"
//var namf_communication_perm	servicePath = workDir + "/src/skl6g/nf_services/amf/namf-communication/auth/auth.log"
var Nsmf_pdusession_cert = workDir + "/src/skl6g/nf_services/smf/nsmf_pdusession/auth/cert.pem"
var Nsmf_pdusession_key = workDir + "/src/skl6g/nf_services/smf/nsmf_pdusession/auth/key.pem"
