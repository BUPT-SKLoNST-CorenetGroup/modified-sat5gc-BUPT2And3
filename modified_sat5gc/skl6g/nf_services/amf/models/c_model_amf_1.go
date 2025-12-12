package models

import "net"

type AMFContext struct {
	Ue  map[string]*AMFUe
	Ran map[net.Conn]*AMFRan
	//NfId string

	//写死
	Name             string
	PlmnSupportList  []PlmnSupportItem
	ServedGUAMIList  []Guami
	RelativeCapacity int64
	AmfId            AmfId
	PlmnId           PlmnId
	/****/

	//Allowed Nssai
	AllowedNssai []Snssai
}
