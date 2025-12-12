package handler

import (
	models2 "source/skl6g/nf_services/amf/models"
)

func UpdateUEContext() {}

func StoreN1N2Information() {}

func UEIsUnReachable() bool { return false }

func InitCommunicationWithUE5GAN() {}

func AMFProvideURIInLocation() {}

func GetUEState(amfUe *models2.AMFUe, AccessType string) string { return "CM-IDLE" }

func InvokedAsynchronousTypeCommunication() bool { return false }

func PagingIssuedUEInCMIDLEReachableFor3GPPAccess() bool { return false }

func OnlyN1NASSMmessageWithoutAssociatedN2SMInformation(N1N2MessageTransferReqData models2.N1N2MessageTransferReqData) bool {
	//if N1N2MessageTransferReqData.N1MessageContainer != (models2.N1MessageContainer{}) &&
	//	N1N2MessageTransferReqData.N2InfoContainer.SmInfo == (models2.N2SmInformation{}) {
	//	return true
	//} else {
	//	return false
	//}
	return false
}

func GetCurrentPDUSessionAccessType() string { return "3GPP" }

func InitN1NASSMmessageVia3GPPAccess() {}

func ExecuteNASNotificationProcedure() bool { return false }

func StoreN1N2InformationRelatedTo3GPPAccess() {}

func StoreN1NASSMInformationRelatedToNon_3GPPaccess() {}

func UEResponseLOAPS() bool { return false }

func Non_3GPPPDUSessionOfN2InformationIsInTheList() bool { return false }

func InformSMFWhichInvokedTheServiceOperation() {}

func PagingHasFailed() bool { return false }

func NASNotificationHasFailed() bool { return false }

func GetNotificationURI() bool { return false }

func InformNFWhichInvokedTheServiceOperation() {}

func AlreadyExistOngoingHigherORSamePriorityPagingProcedure() bool { return false }

func ExistOngoingRegistrationProcedure() bool { return false }

func TransferN2PDUSessionResourceModifyRequestTo5GAN() bool { return false }

func TransferN2PDUSessionResourceReleaseCommandTo5GAN() bool { return false }

func ExistOngoingXnHandoverProcedure() bool { return false }

func ExistOngoingN2HandoverProcedure() bool { return false }

func AMFRejectsTheRequestDueToTheOngoingHandover() bool { return false }

func GetRatType() models2.RatType { return models2.NBIOT }

func GetUEActivePDUSessionsSum() int { return 1 }

func UEIsInNonAllowedArea() bool { return false }

func ServiceRequestIsNotForRegulatoryPrioritizedService() bool { return true }

func NFSendN1LPPMessageToUe() bool { return false }

func UESupportLPPInN1Mode() bool { return false }
