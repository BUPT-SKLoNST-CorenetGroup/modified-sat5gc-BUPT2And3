package pfcp

import (
	"errors"
	"strings"

	"github.com/wmnsk/go-pfcp/ie"
)

func (s *PFCPServer) generateNodeIDIE() (*ie.IE, error) {
	sat5gc := true
	if sat5gc {
		return ie.NewNodeID("127.0.0.8", "", ""), nil
	}
	if strings.Compare(s.fqdn, "") != 0 {
		return ie.NewNodeID("", "", s.fqdn), nil
	}
	if s.n4Addr.To4() != nil {
		return ie.NewNodeID(s.n4Addr.String(), "", ""), nil
	}
	if s.n4Addr.To16() != nil {
		return ie.NewNodeID("", s.n4Addr.String(), ""), nil
	}
	return nil, errors.New("no available Node ID info")
}

func (s *PFCPServer) generateCauseIE(info uint8) *ie.IE {
	return ie.NewCause(info)
}

func (s *PFCPServer) generateUPFunctionFeaturesIE() *ie.IE {
	var firstOctet uint8 = uint8(s.upFunctionFeatures & 255)
	var secondOctet uint8 = uint8(s.upFunctionFeatures / 256)
	return ie.NewUPFunctionFeatures(firstOctet, secondOctet)
}

func (s *PFCPServer) generateUserPlaneIPResourceInformation() *ie.IE {
	v4Flag := (s.userPlaneIPAddr.To4() != nil)
	v6Flag := (s.userPlaneIPAddr.To16() != nil)
	var v4, v6, ni string
	if v4Flag {
		v4 = s.userPlaneIPAddr.String()
		v6 = ""
	} else {
		v4 = ""
		v6 = s.userPlaneIPAddr.String()
	}
	var flags uint8 = 0
	if v4Flag {
		flags = flags | 0x01
	}
	if v6Flag {
		flags = flags | (0x01 << 1)
	}
	if s.supportedNetworkInstanceSpecified {
		ni = s.supportedNetworkInstance
		flags = flags | (0x01 << 5)
	}
	var si uint8
	if s.supportedSourceInterfaceSpecified {
		si = s.supportedSourceInterface
		flags = flags | (0x01 << 6)
	}
	var cnt int = 0
	var tmpTEIDRange uint8 = s.teidRange
	for tmpTEIDRange != 0 {
		tmpTEIDRange = tmpTEIDRange >> 1
		cnt++
	}
	if (cnt & 0b001) != 0 {
		flags = flags | (0b01 << 2)
	}
	if (cnt & 0b010) != 0 {
		flags = flags | (0b01 << 3)
	}
	if (cnt & 0b100) != 0 {
		flags = flags | (0b01 << 4)
	}
	//把新生成的userplaneipresourcefields给pfcpassociation
	return ie.NewUserPlaneIPResourceInformation(flags, s.teidRange, v4, v6, ni, si)
}

func (s *PFCPServer) generateOffendingIE(offendingType uint16) *ie.IE {
	return ie.NewOffendingIE(offendingType)
}

func (s *PFCPServer) generateFSEIDIE(fseid *ie.FSEIDFields) *ie.IE {
	return ie.NewFSEID(fseid.SEID, fseid.IPv4Address, fseid.IPv6Address)
}

func (s *PFCPServer) generateCreatedPDRIEs(createdPDRIDs []uint16) []*ie.IE {
	var ans []*ie.IE
	for _, sgl := range createdPDRIDs {
		pdrIdIE := ie.NewPDRID(sgl)
		newCreatedPDRID := ie.NewCreatedPDR(pdrIdIE)
		ans = append(ans, newCreatedPDRID)
	}
	return ans
}

func (s *PFCPServer) generateCreatedTrafficEndpointIEs(trafficEndpointList []uint8) []*ie.IE {
	var ans []*ie.IE
	for _, sgl := range trafficEndpointList {
		trafficEndpointID := ie.NewTrafficEndpointID(sgl)
		newCreatedTrafficEndpoint := ie.NewCreatedTrafficEndpoint(trafficEndpointID)
		ans = append(ans, newCreatedTrafficEndpoint)
	}
	return ans
}
