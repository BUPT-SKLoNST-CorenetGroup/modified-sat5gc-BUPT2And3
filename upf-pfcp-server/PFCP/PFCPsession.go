package pfcp

import (
	"container/list"
	"errors"
	"fmt"
	"strings"
	"sync"
	far "upf-pfcp-server/PFCP/PFCPRule/FAR"
	pdr "upf-pfcp-server/PFCP/PFCPRule/PDR"

	"github.com/wmnsk/go-pfcp/ie"
)

//Precedence ordered structure.
//It provides a mapping to the index of the corresponding PDR.
type pdrOrderNode struct {
	PdrId      uint16
	Precedence uint32
}

type PFCPSession struct {
	CPSEID   *ie.FSEIDFields
	UPSEID   *ie.FSEIDFields
	NodeInfo nodeInfo

	//key是pdrID
	pDRs    map[uint16]*pdr.PDR
	PreList list.List
	pdrLock sync.RWMutex

	fars    map[uint32]*far.FAR
	farLock sync.RWMutex

	trafficEndPointInfo map[uint8]*pdr.TrafficEndPointInfo
	//traffiEndPointID到所有使用了该trafficendpoint的pdrid的映射
	teIDToAppliedPDRs map[uint8](map[uint16]bool)
	//因为有PDI直接指向teInfo，所以这里用一个读写锁
	teInfoLock sync.RWMutex
}

func (s *PFCPSession) Init() {
	s.pdrLock = sync.RWMutex{}
	s.farLock = sync.RWMutex{}
	s.teInfoLock = sync.RWMutex{}
	s.teIDToAppliedPDRs = make(map[uint8]map[uint16]bool)
	s.pDRs = make(map[uint16]*pdr.PDR)
	s.fars = make(map[uint32]*far.FAR)
}

//This function removes a PDR in the local storage.
//The return value indicates whether the remove operation is successful.
func (s *PFCPSession) RemovePdr(pdrId uint16) bool {
	s.pdrLock.Lock()
	defer s.pdrLock.Unlock()
	for e := s.PreList.Front(); e != nil; e = e.Next() {
		if e.Value.(pdrOrderNode).PdrId == pdrId {
			s.PreList.Remove(e)

			return true
		}
	}
	return false
}

//This function updates a PDR in local storage.
//The return value indicates whether the update operation is successful.
func (s *PFCPSession) UpdatePdr(newPdr *pdr.PDR) bool {
	s.pdrLock.Lock()
	defer s.pdrLock.Unlock()
	for e := s.PreList.Front(); e != nil; e = e.Next() {
		if e.Value.(pdrOrderNode).PdrId == newPdr.Id {
			//这里还需要做一个PDR覆盖范围检测，但是现在先不写
			aboutToUpdatePdrId := e.Value.(pdrOrderNode).PdrId
			s.pDRs[aboutToUpdatePdrId] = newPdr
			return true
		}
	}
	return false
}

//This function updates a FAR in the local storage
//The return value indicates whether the update operation is succussful
func (s *PFCPSession) UpdateFar(newFar *far.FAR) bool {
	s.farLock.Lock()
	defer s.farLock.Unlock()
	_, ok := s.fars[newFar.ID]
	if !ok {
		return false
	}
	s.fars[newFar.ID] = newFar
	return true
}

//This function removes a FAR in the local storage
//The return value indicates whether the remove operation is successful
func (s *PFCPSession) RemoveFar(farId uint32) bool {
	s.farLock.Lock()
	defer s.farLock.Unlock()
	_, ok := s.fars[farId]
	if !ok {
		return false
	}
	delete(s.fars, farId)
	return true
}

//This function removes a Traffic Endpoint in the local storage via the teid.
//And this function will removes the pdis which cite the removed Traffic Endpoint.
//The return value indicates that whether the operation is successful.
func (s *PFCPSession) RemoveTrafficEndPoint(teid uint8) bool {
	s.teInfoLock.Lock()
	defer s.teInfoLock.Unlock()
	if _, ok := s.trafficEndPointInfo[teid]; !ok {
		return false
	}
	aboutToDelPdIs := s.teIDToAppliedPDRs[teid]
	for k := range aboutToDelPdIs {
		s.RemovePdr(k)
	}
	delete(s.teIDToAppliedPDRs, teid)
	delete(s.trafficEndPointInfo, teid)
	return true
}

//This function updates a Traffic Endpoint that is already in the local storage.
//The success return value indicates whether the operation is successful.
//The cause return value indicates the cause value that should be sent in the Cause IE.
func (s *PFCPSession) UpdateTrafficEndpoint(teid uint8, local_FTEID *ie.FTEIDFields, networkInstance string, ipAddr *ie.UEIPAddressFields) (success bool, cause int) {
	s.teInfoLock.Lock()
	defer s.teInfoLock.Unlock()
	if _, ok := s.trafficEndPointInfo[teid]; !ok {
		return false, 69
	}
	if local_FTEID != nil {
		s.trafficEndPointInfo[teid].Local_FTEID = local_FTEID
	}
	if strings.Compare(networkInstance, "") != 0 {
		s.trafficEndPointInfo[teid].NetworkInstance = networkInstance
	}
	if ipAddr != nil {
		s.trafficEndPointInfo[teid].UE_IP = ipAddr
	}
	return true, 1
}

func (s *PFCPSession) UpdateTrafficEndpointByIE(trafficEndpointRelatedIE *ie.IE) (success bool, cause uint8, wrongIEType uint16) {
	s.teInfoLock.Lock()
	defer s.teInfoLock.Unlock()
	teid, err := trafficEndpointRelatedIE.TrafficEndpointID()
	if err != nil {
		return false, 66, ie.TrafficEndpointID
	}
	te, ok := s.trafficEndPointInfo[teid]
	if !ok {
		return false, 69, ie.TrafficEndpointID
	}
	localFTEID, err := trafficEndpointRelatedIE.FTEID()
	if err == nil {
		te.Local_FTEID = localFTEID
	}
	networkInstance, err := trafficEndpointRelatedIE.NetworkInstance()
	if err == nil {
		te.NetworkInstance = networkInstance
	}
	ueipaddr, err := trafficEndpointRelatedIE.UEIPAddress()
	if err == nil {
		te.UE_IP = ueipaddr
	}
	return true, 1, 0
}

func (s *PFCPSession) UpdateFarByIE(farRelatedIE *ie.IE) (success bool, cause uint8, wrongIEType uint16) {
	s.farLock.Lock()
	defer s.farLock.Unlock()

	farid, err := farRelatedIE.FARID()
	if err != nil {
		return false, 66, ie.FARID
	}
	updatedFar, ok := s.fars[farid]
	if !ok {
		return false, 69, ie.FARID
	}

	applyAct, err := farRelatedIE.ApplyAction()
	if err == nil {
		updatedFar.ApplyAction = applyAct
	}

	fwdParamRelatedIEs, err := farRelatedIE.ForwardingParameters()
	if err == nil {
		updateFarFwdParamByIEs(updatedFar, fwdParamRelatedIEs)
	}

	dplctParamRelatedIEs, err := farRelatedIE.DuplicatingParameters()
	if err == nil {
		updateFarDplctParamByIEs(updatedFar, dplctParamRelatedIEs)
	}
	return true, 1, 0
}

func updateFarFwdParamByIEs(updatedFar *far.FAR, fwdParamRelatedIEs []*ie.IE) {
	hasDestInterface := false
	hasNetworkInstance := false
	hasRedirectInfo := false
	hasOuterHeaderCreation := false
	hasTransportLevelMarking := false
	hasForwardingPolicy := false
	hasHeaderEnrichment := false
	hasLinkedTrafficEndpoint := false
	for _, fwdParamRelatedIE := range fwdParamRelatedIEs {
		if !hasDestInterface {
			destInterface, err := fwdParamRelatedIE.DestinationInterface()
			if err == nil {
				updatedFar.FwdParameter.DestInterface = destInterface
				hasDestInterface = true
			}
		}
		if !hasNetworkInstance {
			networkInstance, err := fwdParamRelatedIE.NetworkInstance()
			if err == nil {
				updatedFar.FwdParameter.NetworkInstance = networkInstance
				hasNetworkInstance = true
			}
		}
		if !hasRedirectInfo {
			redirectInfo, err := fwdParamRelatedIE.RedirectInformation()
			if err == nil {
				updatedFar.FwdParameter.RedirectInformation = redirectInfo
				hasRedirectInfo = true
			}
		}
		if !hasOuterHeaderCreation {
			outerHeaderCreation, err := fwdParamRelatedIE.OuterHeaderCreation()
			if err == nil {
				updatedFar.FwdParameter.OuterHeaderCreation = outerHeaderCreation
				hasOuterHeaderCreation = true
			}
		}
		if !hasTransportLevelMarking {
			transportLevelMarking, err := fwdParamRelatedIE.TransportLevelMarking()
			if err == nil {
				updatedFar.FwdParameter.TransPortLevelMarking = transportLevelMarking
				hasTransportLevelMarking = true
			}
		}
		if !hasForwardingPolicy {
			forwardingPolicy, err := fwdParamRelatedIE.ForwardingPolicy()
			if err == nil {
				updatedFar.FwdParameter.ForwardingPolicy = string(forwardingPolicy)
				hasForwardingPolicy = true
			}
		}
		if !hasHeaderEnrichment {
			headerEnchiment, err := fwdParamRelatedIE.HeaderEnrichment()
			if err == nil {
				updatedFar.FwdParameter.HeaderEnrichment = headerEnchiment
				hasHeaderEnrichment = true
			}
		}
		if !hasLinkedTrafficEndpoint {
			linkedTrafficEndpointID, err := fwdParamRelatedIE.TrafficEndpointID()
			if err == nil {
				updatedFar.FwdParameter.LinkedTrafficEndPointID = linkedTrafficEndpointID
				hasLinkedTrafficEndpoint = true
			}
		}
	}
}

func updateFarDplctParamByIEs(updatedFar *far.FAR, dplctParamRelatedIEs []*ie.IE) {
	hasDestInterface := false
	hasOuterHeaderCreation := false
	hasTransportLevelmarking := false
	hasForwardingPolicy := false
	for _, dplctParamRelatedIE := range dplctParamRelatedIEs {
		if !hasDestInterface {
			destInterface, err := dplctParamRelatedIE.DestinationInterface()
			if err == nil {
				updatedFar.DplctParameter.DestInterface = destInterface
				hasDestInterface = true
			}
		}
		if !hasOuterHeaderCreation {
			outerHeaderCreation, err := dplctParamRelatedIE.OuterHeaderCreation()
			if err == nil {
				updatedFar.DplctParameter.OuterHeaderCreation = outerHeaderCreation
				hasOuterHeaderCreation = true
			}
		}
		if !hasTransportLevelmarking {
			transportLevelMarking, err := dplctParamRelatedIE.TransportLevelMarking()
			if err == nil {
				updatedFar.DplctParameter.TransPortLevelMarking = transportLevelMarking
				hasTransportLevelmarking = true
			}
		}
		if !hasForwardingPolicy {
			forwardingPolicy, err := dplctParamRelatedIE.ForwardingPolicy()
			if err == nil {
				updatedFar.DplctParameter.ForwardingPolicy = string(forwardingPolicy)
				hasForwardingPolicy = true
			}
		}
	}
}

func (s *PFCPSession) UpdatePdrByIE(pdrRelatedIE *ie.IE) (success bool, cause uint8, wrongIEType uint16) {
	s.pdrLock.Lock()
	defer s.pdrLock.Unlock()

	pdrID, err := pdrRelatedIE.PDRID()
	if err != nil {
		return false, 66, ie.PDRID
	}
	updatedPdr, ok := s.pDRs[pdrID]
	if !ok {
		return false, 69, ie.PDRID
	}

	outerHeaderRemovalDescription, err := pdrRelatedIE.OuterHeaderRemovalDescription()
	if err == nil {
		updatedPdr.OuterHeaderRemovalDescription = outerHeaderRemovalDescription
	}

	precedence, err := pdrRelatedIE.Precedence()
	if err == nil {
		updatedPdr.Precedence = precedence
	}

	farid, err := pdrRelatedIE.FARID()
	if err == nil {
		s.farLock.Lock()
		defer s.farLock.Unlock()
		if _, ok := s.fars[farid]; !ok {
			return false, 69, ie.FARID
		}
		updatedPdr.FarId = farid
	}

	pdiRelatedIEs, err := pdrRelatedIE.PDI()
	if err != nil {
		suc, cause, wrongIEType := s.updatePDIByIEs(updatedPdr.Pdi, pdiRelatedIEs)
		if !suc {
			return false, cause, wrongIEType
		}
	}

	return true, 1, 0
}

func (s *PFCPSession) updatePDIByIEs(updatedPDI *pdr.PDI, pdiRelatedIEs []*ie.IE) (success bool, cause uint8, wrongIEType uint16) {
	hasSourceInterface := false
	hasLocalFTEID := false
	hasNetworkInstance := false
	hasUEIPAddress := false
	hasTrafficEndpointID := false
	hasSDFFilter := false
	hasApplicationID := false
	hasEth_PDU_Session_Information := false
	for _, pdiRelatedIE := range pdiRelatedIEs {
		if !hasSourceInterface {
			sourceInterface, err := pdiRelatedIE.SourceInterface()
			if err == nil {
				updatedPDI.SourceInterface = sourceInterface
				hasSourceInterface = true
			}
		}
		if !hasLocalFTEID {
			localFTEID, err := pdiRelatedIE.FTEID()
			if err == nil {
				updatedPDI.Local_FTEID = localFTEID
				hasLocalFTEID = true
			}
		}
		if !hasNetworkInstance {
			networkInstance, err := pdiRelatedIE.NetworkInstance()
			if err == nil {
				updatedPDI.NetworkInstance = networkInstance
				hasNetworkInstance = true
			}
		}
		if !hasUEIPAddress {
			ueIPAddress, err := pdiRelatedIE.UEIPAddress()
			if err == nil {
				updatedPDI.UE_IP = ueIPAddress
				hasUEIPAddress = true
			}
		}
		if !hasSDFFilter {
			sdfFilter, err := pdiRelatedIE.SDFFilter()
			if err == nil {
				updatedPDI.SDFFilter = *sdfFilter
				hasSDFFilter = true
			}
		}
		if !hasApplicationID {
			applicationID, err := pdiRelatedIE.ApplicationID()
			if err == nil {
				updatedPDI.ApplicationId = applicationID
				hasApplicationID = true
			}
		}
		if !hasEth_PDU_Session_Information {
			ethPduSessionInformation, err := pdiRelatedIE.EthernetPDUSessionInformation()
			if err == nil {
				updatedPDI.Eth_PDU_Session_Information = ethPduSessionInformation
				hasEth_PDU_Session_Information = true
			}
		}
		if !hasTrafficEndpointID {
			trafficEndpointID, err := pdiRelatedIE.TrafficEndpointID()
			if err == nil {
				s.teInfoLock.Lock()
				defer s.teInfoLock.Unlock()
				if _, ok := s.trafficEndPointInfo[trafficEndpointID]; !ok {
					return false, 69, ie.TrafficEndpointID
				}
				updatedPDI.TrafficEndPointID = trafficEndpointID
				hasTrafficEndpointID = true
			}
		}
	}
	return true, 1, 0
}

func (s *PFCPSession) CreatePDrByIE(pdrRelatedIE *ie.IE) (pdrId uint16, cause uint8, wrongType uint16, err error) {
	s.pdrLock.Lock()
	defer s.pdrLock.Unlock()
	hasPDRID := false
	hasPrecedence := false
	hasPDI := false
	hasFarID := false
	ans := pdr.PDR{}

	pdrID, err := pdrRelatedIE.PDRID()
	if err == nil {
		hasPDRID = true
		ans.Id = pdrID
	}

	precedence, err := pdrRelatedIE.Precedence()
	if err == nil {
		hasPrecedence = true
		ans.Precedence = precedence
	}

	pdiRelatedIEs, err := pdrRelatedIE.PDI()
	if err == nil {
		pdi, cause, wrongIEType, err := s.createPDIByIEs(pdiRelatedIEs)
		if err == nil {
			hasPDI = true
			ans.Pdi = pdi
		} else {
			return 0, cause, wrongIEType, err
		}
	}

	outerHeaderRemoval, err := pdrRelatedIE.OuterHeaderRemovalDescription()
	if err == nil {
		ans.OuterHeaderRemovalDescription = outerHeaderRemoval
	}

	farid, err := pdrRelatedIE.FARID()
	s.farLock.RLock()
	defer s.farLock.RUnlock()
	if _, ok := s.fars[farid]; !ok {
		return 0, 69, ie.FARID, errors.New("farid does not exist")
	}
	if err == nil {
		hasFarID = true
		ans.FarId = farid
	}

	if !hasPDRID {
		return 0, 66, ie.PDRID, errors.New("no mandatory ie")
	}
	if !hasPrecedence {
		return 0, 66, ie.Precedence, errors.New("no mandatory ie")
	}
	if !hasPDI {
		return 0, 66, ie.PDI, errors.New("no mandatory ie")
	}
	if !hasFarID {
		return 0, 66, ie.FARID, errors.New("no mandatory ie")
	}

	_, ok := s.pDRs[ans.Id]
	if ok {
		return 0, 69, ie.PDRID, errors.New("same pdrid already existed")
	}

	curPdrOrder := pdrOrderNode{
		PdrId:      ans.Id,
		Precedence: ans.Precedence,
	}

	if ans.Pdi.UseTrafficEndPoint {
		s.teInfoLock.RLock()
		defer s.teInfoLock.RUnlock()
		if _, ok := s.trafficEndPointInfo[ans.Pdi.TrafficEndPointID]; !ok {
			return 0, 69, ie.TrafficEndpointID, errors.New("trafficendpoint id does not exist")
		}
		_, ok := s.teIDToAppliedPDRs[ans.Pdi.TrafficEndPointID]
		if !ok {
			s.teIDToAppliedPDRs[ans.Pdi.TrafficEndPointID] = make(map[uint16]bool)
		}
		s.teIDToAppliedPDRs[ans.Pdi.TrafficEndPointID][ans.Id] = true
	}

	for e := s.PreList.Front(); e != nil; e = e.Next() {
		if curPdrOrder.Precedence > e.Value.(pdrOrderNode).Precedence {
			s.PreList.InsertBefore(curPdrOrder, e)
			break
		}
	}
	s.pDRs[ans.Id] = &ans

	return ans.Id, 1, 0, nil
}

func (s *PFCPSession) createPDIByIEs(pdiRelatedIEs []*ie.IE) (rlt *pdr.PDI, cause uint8, wrongIEType uint16, err error) {
	hasSourceInterface := false
	hasLocalFtEID := false
	hasNetworkInstance := false
	hasUEIPAddress := false
	hasTrafficEndpointID := false
	hasSDFFilter := false
	hasApplicationID := false
	hasEthPDUSessionInformation := false

	ans := pdr.PDI{}

	for _, pdiRelatedIE := range pdiRelatedIEs {
		fmt.Println(pdiRelatedIE)
		if !hasSourceInterface {
			sourceInterface, err := pdiRelatedIE.SourceInterface()
			if err == nil {
				hasSourceInterface = true
				ans.SourceInterface = sourceInterface
			}
		}
		if !hasLocalFtEID {
			localFTEID, err := pdiRelatedIE.FTEID()
			if err == nil {
				fmt.Printf("has fteid")
				hasLocalFtEID = true
				ans.Local_FTEID = localFTEID
			}
		}
		if !hasNetworkInstance {
			networkInstance, err := pdiRelatedIE.NetworkInstance()
			if err == nil {
				hasNetworkInstance = true
				ans.NetworkInstance = networkInstance
			}
		}
		if !hasUEIPAddress {
			ueip, err := pdiRelatedIE.UEIPAddress()
			if err == nil {
				hasUEIPAddress = true
				ans.UE_IP = ueip
			}
		}
		if !hasSDFFilter {
			sdfFilter, err := pdiRelatedIE.SDFFilter()
			if err == nil {
				hasSDFFilter = true
				ans.SDFFilter = *sdfFilter
			}
		}
		if !hasApplicationID {
			applicationID, err := pdiRelatedIE.ApplicationID()
			if err == nil {
				hasApplicationID = true
				ans.ApplicationId = applicationID
			}
		}
		if !hasEthPDUSessionInformation {
			ethPDUSessionInformation, err := pdiRelatedIE.EthernetPDUSessionInformation()
			if err == nil {
				hasEthPDUSessionInformation = true
				ans.Eth_PDU_Session_Information = ethPDUSessionInformation
			}
		}
		if !hasTrafficEndpointID {
			trafficEndpointID, err := pdiRelatedIE.TrafficEndpointID()
			if err == nil {
				hasTrafficEndpointID = true
				ans.TrafficEndPointID = trafficEndpointID
			}
		}
	}

	if hasTrafficEndpointID {
		ans.UseTrafficEndPoint = true
	} else {
		ans.UseTrafficEndPoint = false
	}

	if !hasSourceInterface {
		return nil, 66, ie.SourceInterface, errors.New("no source interface")
	}
	return &ans, 1, 0, nil
}

func (s *PFCPSession) CreateTrafficEndpointByIE(trafficEndpoint *ie.IE) (teid uint8, cause uint8, wrongIEType uint16, err error) {
	s.teInfoLock.Lock()
	defer s.teInfoLock.Unlock()

	hasTrafficEndpointID := false
	ans := pdr.TrafficEndPointInfo{}
	trafficEndPointID, err := trafficEndpoint.TrafficEndpointID()
	if err == nil {
		hasTrafficEndpointID = true
		ans.ID = trafficEndPointID
	}
	localFTEID, err := trafficEndpoint.LocalFTEID()
	if err == nil {
		ans.Local_FTEID = localFTEID
	}
	networkInstance, err := trafficEndpoint.NetworkInstance()
	if err == nil {
		ans.NetworkInstance = networkInstance
	}
	ueipaddress, err := trafficEndpoint.UEIPAddress()
	if err == nil {
		ans.UE_IP = ueipaddress
	}
	if !hasTrafficEndpointID {
		return 0, 66, ie.TrafficEndpointID, errors.New("no traffic endpoint id")
	}

	if _, ok := s.trafficEndPointInfo[ans.ID]; ok {
		return 0, 69, ie.TrafficEndpointID, errors.New("same traffic endpoint id already existed")
	}
	s.trafficEndPointInfo[ans.ID] = &ans
	s.teIDToAppliedPDRs[ans.ID] = make(map[uint16]bool)

	return ans.ID, 1, 0, nil
}

func (s *PFCPSession) CreateFARByIE(farIE *ie.IE) (farid uint32, cause uint8, wrongIEType uint16, err error) {
	s.farLock.Lock()
	defer s.farLock.Unlock()

	hasFarID := false
	hasApplyAction := false
	hasForwardingParameters := false
	hasDuplicatingParameters := false
	hasBarID := false
	ans := far.FAR{}

	farID, err := farIE.FARID()
	if err == nil {
		hasFarID = true
		ans.ID = farID
	}

	applyAction, err := farIE.ApplyAction()
	if err == nil {
		hasApplyAction = true
		ans.ApplyAction = applyAction
	}

	fwdParamRelatedIEs, err := farIE.ForwardingParameters()
	if err == nil {
		fwdParam, cause, wrongIEType, err := s.createForwardingParameterByIEs(fwdParamRelatedIEs)
		if err == nil {
			hasForwardingParameters = true
			ans.FwdParameter = fwdParam
		} else {
			return 0, cause, wrongIEType, err
		}
	}

	dplctParamRelatedIEs, err := farIE.DuplicatingParameters()
	if err == nil {
		duplicateParam, cause, wrongIEType, err := s.createDuplicatingParameterByIEs(dplctParamRelatedIEs)
		if err == nil {
			hasDuplicatingParameters = true
			ans.DplctParameter = duplicateParam
		} else {
			return 0, cause, wrongIEType, err
		}
	}

	barID, err := farIE.BARID()
	if err == nil {
		hasBarID = true
		ans.BarID = barID
	}

	if (!hasFarID) || (!hasApplyAction) {
		return 0, 66, ie.FARID, errors.New("mandatory ie lost")
	}
	if (ans.ApplyAction&0b00010000 != 0) && !hasDuplicatingParameters {
		return 0, 67, ie.DuplicatingParameters, errors.New("mandatory ie lost")
	}
	if (ans.ApplyAction&0b00000100 != 0) && !hasBarID {
		return 0, 67, ie.BARID, errors.New("mandatory ie lost")
	}
	if (ans.ApplyAction&0b00000010 != 0) && !hasForwardingParameters {
		return 0, 67, ie.ForwardingParameters, errors.New("mandatory ie lost")
	}

	if _, ok := s.fars[ans.ID]; ok {
		return 0, 69, ie.FARID, errors.New("same farid already existed")
	}
	s.fars[ans.ID] = &ans
	//现在先不考虑创建失败的情况

	return ans.ID, 1, 0, nil
}

func (s *PFCPSession) createForwardingParameterByIEs(fwdParams []*ie.IE) (rlt *far.ForwardingParameter, cause uint8, wrongIEType uint16, err error) {
	hasDestInterface := false
	hasNetworkInstance := false
	hasRedirectInformation := false
	hasOuterHeaderCreation := false
	hasTransPortLevelMarking := false
	hasForwardingPolicy := false
	hasHeaderEnrichment := false
	hasLinkedTrafficEndPointID := false
	hasProxying := false
	ans := far.ForwardingParameter{}

	for _, fwdParam := range fwdParams {
		if !hasDestInterface {
			destInterface, err := fwdParam.DestinationInterface()
			if err == nil {
				hasDestInterface = true
				ans.DestInterface = destInterface
			}
		}
		if !hasNetworkInstance {
			networkInterface, err := fwdParam.NetworkInstance()
			if err == nil {
				hasNetworkInstance = true
				ans.NetworkInstance = networkInterface
			}
		}
		if !hasRedirectInformation {
			redirectInfo, err := fwdParam.RedirectInformation()
			if err == nil {
				hasRedirectInformation = true
				ans.RedirectInformation = redirectInfo
			}
		}
		if !hasOuterHeaderCreation {
			outerHeaderCreation, err := fwdParam.OuterHeaderCreation()
			if err == nil {
				hasOuterHeaderCreation = true
				ans.OuterHeaderCreation = outerHeaderCreation
			}
		}
		if !hasTransPortLevelMarking {
			tansportLevelMarking, err := fwdParam.TransportLevelMarking()
			if err == nil {
				hasTransPortLevelMarking = true
				ans.TransPortLevelMarking = tansportLevelMarking
			}
		}
		//这里存在问题，详见文档
		if !hasForwardingPolicy {
			fwdPolicy, err := fwdParam.ForwardingPolicy()
			if err == nil {
				hasForwardingPolicy = true
				ans.ForwardingPolicy = string(fwdPolicy)
			}
		}
		if !hasHeaderEnrichment {
			headerEnrichment, err := fwdParam.HeaderEnrichment()
			if err == nil {
				hasHeaderEnrichment = true
				ans.HeaderEnrichment = headerEnrichment
			}
		}
		if !hasLinkedTrafficEndPointID {
			linkedTrafficEndPoint, err := fwdParam.TrafficEndpointID()
			if err == nil {
				hasLinkedTrafficEndPointID = true
				ans.LinkedTrafficEndPointID = linkedTrafficEndPoint
			}
		}
		if !hasProxying {
			proxying, err := fwdParam.TrafficEndpointID()
			if err == nil {
				hasProxying = true
				ans.Proxying = proxying
			}
		}
	}
	if !hasDestInterface {
		return nil, 66, ie.DestinationInterface, errors.New("no destination interface")
	}
	return &ans, 1, 0, nil
}

func (s *PFCPSession) createDuplicatingParameterByIEs(dplctParams []*ie.IE) (rlt *far.DuplicatingParameter, cause uint8, wrongIEType uint16, err error) {
	hasDestInterface := false
	hasOuterHeaderCreation := false
	hasTransPortLevelMarking := false
	hasForwardingPolicy := false
	ans := far.DuplicatingParameter{}

	for _, dplctParam := range dplctParams {
		if !hasDestInterface {
			destInterface, err := dplctParam.DestinationInterface()
			if err == nil {
				hasDestInterface = true
				ans.DestInterface = destInterface
			}
		}
		if !hasOuterHeaderCreation {
			outerHeaderCreation, err := dplctParam.OuterHeaderCreation()
			if err == nil {
				hasOuterHeaderCreation = true
				ans.OuterHeaderCreation = outerHeaderCreation
			}
		}
		if !hasTransPortLevelMarking {
			transportLevelMarking, err := dplctParam.TransportLevelMarking()
			if err == nil {
				hasTransPortLevelMarking = true
				ans.TransPortLevelMarking = transportLevelMarking
			}
		}
		if !hasForwardingPolicy {
			forwardingPolicy, err := dplctParam.ForwardingPolicy()
			if err == nil {
				hasForwardingPolicy = true
				ans.ForwardingPolicy = string(forwardingPolicy)
			}
		}
	}
	if !hasDestInterface {
		return nil, 66, ie.DestinationInterface, errors.New("no destination interface")
	}
	return &ans, 1, 0, nil
}

func (s *PFCPSession) RemovePdrByIEs(removePdrs []*ie.IE) (cause uint8, wrongIEType uint16, err error) {
	s.pdrLock.Lock()
	s.teInfoLock.Lock()
	defer s.teInfoLock.Unlock()
	defer s.pdrLock.Unlock()
	for _, sgl := range removePdrs {
		pdrId, err := sgl.PDRID()
		if err != nil {
			return 69, ie.RemovePDR, errors.New("wrong pdrID in RemovePDR ie")
		}
		aboutToRemovePdr, ok := s.pDRs[pdrId]
		if !ok {
			return 69, ie.RemovePDR, errors.New("wrong pdrID in RemovePDR ie")
		}
		if aboutToRemovePdr.Pdi.UseTrafficEndPoint {
			_, ok := s.trafficEndPointInfo[aboutToRemovePdr.Pdi.TrafficEndPointID]
			if !ok {
				return 69, ie.RemovePDR, errors.New("wrong pdrID in RemovePDR ie")
			}
			delete(s.teIDToAppliedPDRs[aboutToRemovePdr.Pdi.TrafficEndPointID], aboutToRemovePdr.Id)
		}
		delete(s.pDRs, pdrId)
	}
	return 1, 0, nil
}

func (s *PFCPSession) RemoveFARByIEs(removeFars []*ie.IE) (cause uint8, wrongIEType uint16, err error) {
	s.farLock.Lock()
	defer s.farLock.Unlock()
	for _, sgl := range removeFars {
		farId, err := sgl.FARID()
		if err != nil {
			return 69, ie.RemoveFAR, errors.New("wrong FarID in RemoveFAR ie")
		}
		if _, ok := s.fars[farId]; !ok {
			return 69, ie.RemoveFAR, errors.New("wrong FarID in RemoveFAR ie")
		}
		delete(s.fars, farId)
	}
	return 1, 0, nil
}

func (s *PFCPSession) RemoveTrafficEndPoitByIEs(removeTrafficEndpoints []*ie.IE) (cause uint8, wrongIETye uint16, err error) {
	s.teInfoLock.Lock()
	s.pdrLock.Lock()
	defer s.pdrLock.Unlock()
	defer s.teInfoLock.Unlock()
	for _, sgl := range removeTrafficEndpoints {
		trafficEndpointID, err := sgl.TrafficEndpointID()
		if err != nil {
			return 69, ie.RemoveTrafficEndpoint, errors.New("wrong TrafficEndpointID in RemoveTrafficEndpoint ie")
		}
		if _, ok := s.trafficEndPointInfo[trafficEndpointID]; !ok {
			return 69, ie.RemoveTrafficEndpoint, errors.New("wrong TrafficEndpointID in RemoveTrafficEndpoint ie")
		}
		for k := range s.teIDToAppliedPDRs[trafficEndpointID] {
			if _, ok := s.pDRs[k]; !ok {
				return 69, ie.RemoveTrafficEndpoint, errors.New("corresponding pdr not exist")
			}
			delete(s.pDRs, k)
		}
		delete(s.teIDToAppliedPDRs, trafficEndpointID)
		delete(s.trafficEndPointInfo, trafficEndpointID)

	}
	return 1, 0, nil
}

func (s *PFCPSession) GetPdrsAndFars() ([]*pdr.PDR, []*far.FAR) {
	pdrs := make([]*pdr.PDR, 0)
	fars := make([]*far.FAR, 0)
	for _, sgl := range s.fars {
		fars = append(fars, sgl)
	}
	for _, sgl := range s.pDRs {
		pdrs = append(pdrs, sgl)
	}
	return pdrs, fars
}
