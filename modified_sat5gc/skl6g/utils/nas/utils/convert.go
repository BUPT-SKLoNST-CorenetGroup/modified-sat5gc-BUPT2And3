package utils

import (
	"strconv"
)

func SetPlmn(MCC string, MNC string) []byte {
	MCCLen := len(MCC)
	MNCLen := len(MNC)
	var res = make([]byte, 3)
	if MCCLen == 3 {
		mcc1, _ := strconv.Atoi(MCC[0:1])
		res[0] = uint8(mcc1) //MCC digit 1
		mcc2, _ := strconv.Atoi(MCC[1:2])
		var tmp uint8 = uint8(mcc2)
		tmp = tmp << 4
		res[0] = res[0] | tmp //MCC digit 2
		mcc3, _ := strconv.Atoi(MCC[2:3])
		tmp = uint8(mcc3)
		res[1] = tmp //MCC digit 3
	}
	mnc1, _ := strconv.Atoi(MNC[0:1])
	var tmp uint8 = uint8(mnc1)
	res[2] = tmp //MNC digit 1
	mnc2, _ := strconv.Atoi(MNC[1:2])
	tmp = uint8(mnc2)
	tmp = tmp << 4
	res[2] = res[2] | tmp //MNC digit 2
	if MNCLen == 3 {
		mnc3, _ := strconv.Atoi(MNC[2:3])
		tmp = uint8(mnc3)
		tmp = tmp << 4
		res[1] = res[1] | tmp //MNC digit 3
	} else {
		tmp = 0xf0
		res[1] = res[1] | tmp
	}
	return res
}

func SetAMFRegionId(amfRegionid string) uint8 {
	id, _ := strconv.Atoi(amfRegionid)
	return uint8(id)
}

func SetAMFSetId(amfSetId string, amfPointer string) uint16 {
	id, _ := strconv.Atoi(amfSetId)
	res := uint16(id)
	res = res << 6
	pointer, _ := strconv.Atoi(amfPointer)
	tmp := uint16(pointer)
	res = res | tmp
	return res
}

func SetAMFPointer(amfPointer string, amfSetId string) uint8 {
	id, _ := strconv.Atoi(amfSetId)
	res := uint8(id)
	res = res << 6
	pointer, _ := strconv.Atoi(amfPointer)
	tmp := uint8(pointer)
	res = res | tmp
	return res
}

func SetTmsi(tmsi string) uint32 {
	res, _ := strconv.Atoi(tmsi)
	return uint32(res)
}

func SetMCC(mcc string, mnc string) uint16 {
	temp := SetPlmn(mcc, mnc)
	var res uint16 = 0
	res = uint16(temp[0])
	res = res << 8
	res = res | uint16(temp[1])
	return res
}

func SetMNC(mcc string, mnc string) uint16 {
	temp := SetPlmn(mcc, mnc)
	var res uint16 = 0
	res = uint16(temp[1])
	res = res << 8
	res = res | uint16(temp[2])
	return res
}
