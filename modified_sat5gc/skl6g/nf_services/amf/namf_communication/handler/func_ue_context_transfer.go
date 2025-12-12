package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

func N2Relocation(Plmnid models2.PlmnId) bool {
	chinaMCC := "460"
	plmnid := Plmnid.Mcc + Plmnid.Mnc
	for _, MNC := range ChinaMobileMNC {
		if plmnid == chinaMCC+MNC {
			return true
		}
	}
	return false
}
