#include"nasMessage.h"
#include<string.h>
#include<stdlib.h>


extern uint32_t count;

// Features
uint32_t IA_5g128aes_Calculate(char* data, uint32_t length, char* kint);


// PlainMessageEncode
void messageRegistrationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset);
void messageAuthenticationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageAuthenticationRequest *messageAuthenticationRequest);
void messageSecurityCommandEncode(struct EncodeBuffer *encodeBuffer, struct MessageSecurityModeCommand *messageSecurityModeCommand);
void messageRegistrationAcceptEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationAccept *messageRegistrationAccept);
void messagePDUSessionEstablishmentAccept(struct EncodeBuffer *encodeBuffer, struct MessageDLNASTransport *messagePDUSessionEstablishmentAccept);

// SecurityMessageEncode
void secureMessageEncode(struct EncodeBuffer *encodeBuffer, struct SecureNasMessage *secureNasMessage, char* key);

// IE Encode
void ieFiveGSMobileIdentityEncode(char** stream, struct FiveGSMobileIdentity *fivegsMobileId);
void ieFiveGMMCapabilityEncode(char** stream, struct FiveGMMCapability *fiveGMMCapability);
void ieUESecurityCapabilityEncode(char** stream, struct UESecurityCapability *ueSecurityCapability);
void ieNSSAIEncode(char** stream, struct NSSAI *requestedNSSAI);
void ieFiveGSUpdateTypeEncode(char** stream, struct FiveGSUpdateType *fiveGSUpdateType);

void ieABBAEncode(char** stream, struct ABBA *abba);
void ieAuthenticationParameterRANDEncode(char** stream, struct AuthenticationParameterRAND *authenticationParameterRAND);
void ieAuthenticationParameterAUTNEncode(char** stream, struct AuthenticationParameterAUTN *authenticationParameterAUTN);
void ieEAPMessageEncode(char** stream, struct EAPMessage *eapMessage);
void ieNasSecurityAlgorithmsEncode(char **stream, struct NasSecurityAlgorithms *nasSecurityAlgorithms);
void ieIMEISVEncode(char** stream, struct IMEISVRequest *imeiSV);
void ieAdditional5gSecurityInformationEncode(char **stream, struct Additional5gSecurityInformation *additional5gSecurityInformation);

void ieFiveGSRegistrationResultEncode(char** stream, struct FiveGSRegistrationResult *fiveGSRegistrationResult);
void ieFiveGSTrackingAreaIdentityListEncode(char** stream, struct FiveGSTrackingAreaIdentityList *fiveGSTrackingAreaIdentityList);
void ieGPRSTimer2Encode(char** stream, struct GPRSTimer2 *gprsTimer);

//PDU Session Establishment Accept
void iePayloadContainerEncode(char** stream, struct PayloadContainer *payloadContainer);
void ieContainerPDUSessionEstablishmentAcceptEncode(char** stream, struct MessagePDUSessionEstablishmentAccept *containerPDUSessionEstablishmentAccept);
void iePDUSessionTypeEncode(char** stream , struct PDUSessionType *pduSessionType);
void ieAuthorizedQoSRulesEncode(char** stream ,  struct AuthorizedQoSRules *authorizedQoSRules);
void ieQoSRulesEncode(char** stream , struct QoSRules *qosRules);
void iePacketFilterEncode(char** stream , struct PacketFilter *packetfilter);
void ieSessionAMBREncode(char** stream , struct SessionAMBR *sessionAMBR);
void ieFiveGSMCauseEncode(char** stream , struct FiveGSMCause *fivegsmcause);
void iePDUAddressEncode(char** stream , struct PDUAddress *pduAddress);
void ieSNSSAIEncode(char** stream , struct SNSSAI *snssai);
void ieQoSFlowDescriptionEncode(char** stream , struct QoSFlowDescription *qosFlowDescription);
void ieQoSFlowDescriptionUnitEncode(char** stream , struct QoSFlowDescriptionUnit *qosFlowDescriptionUnit);
void ieParameterListEncode(char** stream , struct ParameterList *parameterList);
void ieExtendedProtocolConfigurationOptionsEncode(char** stream , struct ExtendedProtocolConfigurationOptions *protocolConfigurationOptions);
void ieDNNEncode(char** stream , struct DNN *dnn);

void iePDUSessionIdentityEncode(char** stream , struct PDUSessionIdentity *pduSessionIdentity);


