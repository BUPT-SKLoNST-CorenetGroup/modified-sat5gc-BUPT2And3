#include"nasMessage.h"
#include<string.h>
#include<stdlib.h>

// Features

bool IA_5g128aes_Check(char* data, uint32_t length);

// nasMessageDecode

void nasMessageDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodebuffer);

// PlainMessageDecode
void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void NewmessageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageAuthenticationResponseDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageSecurityModeCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageRegistrationCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messageULNasTransportDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);
void messagePDUSessionEstablishmentDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer);

// IE Decode
int ieDecode(char** stream, struct DecodeStruct *decodeBuffer);

void ieFiveGSMobileIdentityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGMMCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieUESecurityCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieNSSAIDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGSUpdateTypeDecode(char** stream, struct DecodeStruct *decodeBuffer);
void ieFiveGSMCapabilityDecode(char **stream, struct DecodeStruct *decodeBuffer);

void ieFiveGSMCapabilityDecode(char **stream, struct DecodeStruct *decodeBuffer);
void iePDUSessionIdentity2Decode(char **stream, struct DecodeStruct *decodeBuffer);
void ieExtendedProtocolConfigurationOptionDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieDNNDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieDNNDecode(char **stream, struct DecodeStruct *decodeBuffer);
void iePDUSessionTypeDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieSSCModeDecode(char **stream, struct DecodeStruct *decodeBuffer);
void ieRequestTypeDecode(char **stream, struct DecodeStruct *decodeBuffer);
 