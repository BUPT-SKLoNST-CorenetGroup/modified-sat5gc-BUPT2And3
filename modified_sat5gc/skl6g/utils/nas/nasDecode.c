#include"nasDecode.h"


void nasMessageDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodebuffer){
    
    if(decodebuffer == NULL){
        decodebuffer = (struct DecodeStruct *)calloc(1, sizeof(struct DecodeStruct));
    }
    
    decodebuffer->extendedProtocolDiscriminator = (uint8_t)*(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    decodebuffer->securityHeader = (uint8_t)*(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    if(decodebuffer->securityHeader == NOT_PROTECTED){
        decodebuffer->messageType = (uint8_t)*(encodeBuffer->loc);
        
        //printf("%u", (uint8_t)decodebuffer->messageType);
        //(encodeBuffer->loc)--;
    }
    //  no cypher check, only Integrity Check
    else{
        
        if(!IA_5g128aes_Check(encodeBuffer->loc, encodeBuffer->len)){
            fprintf(stderr, "Integrity Check Blocked!\n");
        }
        (encodeBuffer->loc)+=4;
        decodebuffer-> seqNum = *(encodeBuffer->loc);
        (encodeBuffer->loc)++;
        (encodeBuffer->loc)+=2;
        decodebuffer->messageType = (uint8_t)*(encodeBuffer->loc);
    }

    
    switch((uint8_t)decodebuffer->messageType){
        case REGISTRATION_REQUEST:messageRegistrationRequestDecode(encodeBuffer,decodebuffer);break;
        case AUTHENTICATION_RESPONSE:messageAuthenticationResponseDecode(encodeBuffer,decodebuffer);break;
        case SECURITY_MODE_COMPLETE:messageSecurityModeCompleteDecode(encodeBuffer,decodebuffer);break;
        case REGISTRATION_COMPLETE:messageRegistrationCompleteDecode(encodeBuffer,decodebuffer);break;
        case UL_NAS_TRANSPORT:messageULNasTransportDecode(encodeBuffer,decodebuffer);break;
        default: fprintf(stderr, "MessageType Error! MessageType is %u\n" ,(uint8_t)decodebuffer->messageType);break;
        //default: printf("%u", (uint8_t)decodebuffer->messageType);break;
    }

}

void messageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationRequest == NULL){
        decodeBuffer->paramRegistrationRequest = (struct ParamRegistrationRequest *)calloc(1, sizeof(struct ParamRegistrationRequest));
    }

    decodeBuffer->paramRegistrationRequest->extendedProtocolDiscriminator = decodeBuffer->extendedProtocolDiscriminator;

    uint8_t securityType = decodeBuffer->securityHeader;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_REQUEST){
        fprintf(stderr, "Incompatible message type for REGISTRATION_REQUEST - %.2lx", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramRegistrationRequest->messageType = messageType;

    decodeBuffer->paramRegistrationRequest->ngKSI = (uint8_t)((*(encodeBuffer->loc) & 0xF0) >> 4);
    decodeBuffer->paramRegistrationRequest->fiveGSRegistrationType = (uint8_t)(*(encodeBuffer->loc) & 0x0F);
    (encodeBuffer->loc)++;
    //we assume that 5gsmobileidentity exists 
    ieFiveGSMobileIdentityDecode(&(encodeBuffer->loc), decodeBuffer);
    while(encodeBuffer->loc - start < encodeBuffer->len){
        ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}
void NewmessageRegistrationRequestDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationRequest == NULL){
        decodeBuffer->paramRegistrationRequest = (struct ParamRegistrationRequest *)calloc(1, sizeof(struct ParamRegistrationRequest));
    }

    decodeBuffer->paramRegistrationRequest->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    uint8_t securityType = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_REQUEST){
        fprintf(stderr, "Incompatible message type for REGISTRATION_REQUEST - %.2lx", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramRegistrationRequest->messageType = messageType;

    decodeBuffer->paramRegistrationRequest->ngKSI = (uint8_t)((*(encodeBuffer->loc) & 0xF0) >> 4);
    decodeBuffer->paramRegistrationRequest->fiveGSRegistrationType = (uint8_t)(*(encodeBuffer->loc) & 0x0F);
    (encodeBuffer->loc)++;
    //we assume that 5gsmobileidentity exists 
    ieFiveGSMobileIdentityDecode(&(encodeBuffer->loc), decodeBuffer);
    int flag = 0;
    while(encodeBuffer->loc - start < encodeBuffer->len && flag == 0){
        flag = ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}

void messageAuthenticationResponseDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramAuthenticationResponse == NULL){
        decodeBuffer->paramAuthenticationResponse = (struct ParamAuthenticationResponse *)calloc(1, sizeof(struct ParamAuthenticationResponse));
    }

    decodeBuffer->paramAuthenticationResponse->extendedProtocolDiscriminator = decodeBuffer->extendedProtocolDiscriminator;

    uint8_t securityType = decodeBuffer->securityHeader;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != AUTHENTICATION_RESPONSE){
        fprintf(stderr, "Incompatible message type for AUTHENTICATION_RESPONSE - %.2lx\n", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramAuthenticationResponse->messageType = messageType;


    uint8_t ieId = *(encodeBuffer->loc);
    if(ieId != (uint8_t)0x2D){
        fprintf(stderr, "No ieId for AuthenticationResponseParameter\n");
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }

    // don't care
    uint8_t paramLen = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES1), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;
    
    memcpy(&(decodeBuffer->paramAuthenticationResponse->RES2), encodeBuffer->loc, sizeof(uint64_t));
    (encodeBuffer->loc)+=8;

}

void messageSecurityModeCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramSecureModeComplete== NULL){
        decodeBuffer->paramSecureModeComplete = (struct ParamSecureModeComplete *)calloc(1, sizeof(struct ParamSecureModeComplete));
    }

    decodeBuffer->paramSecureModeComplete->extendedProtocolDiscriminator = decodeBuffer->extendedProtocolDiscriminator;

    uint8_t securityType = decodeBuffer->securityHeader;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != SECURITY_MODE_COMPLETE){
        fprintf(stderr, "Incompatible message type for SECURITY_MODE_COMPLETE - %.2lx\n", messageType);
        return;
    }
    (encodeBuffer->loc)++;
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramSecureModeComplete->messageType = messageType;

    uint8_t ieId = *(encodeBuffer->loc);
    if(ieId != (uint8_t)0x77){
        fprintf(stderr, "unexpected ieId for 5GS mobile Identiy of SECURITY_MODE_COMPLETE - %.2lx\n", ieId);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }

    uint16_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    len = len << 8 | *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    uint8_t idType = ((uint8_t)0x0F & *(encodeBuffer->loc));

    decodeBuffer->paramSecureModeComplete->imeiSV = (uint64_t)(((uint8_t)0xF0 & *(encodeBuffer->loc))>>4);
    (encodeBuffer->loc)++;
    
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;
    
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0xF0 & *(encodeBuffer->loc))>>4;
    (encodeBuffer->loc)++;

    decodeBuffer->paramSecureModeComplete->imeiSV = (decodeBuffer->paramSecureModeComplete->imeiSV) << 4 | (uint64_t)((uint8_t)0x0F & *(encodeBuffer->loc));
    (encodeBuffer->loc)++;

    // InsideContainer
    if(*(encodeBuffer->loc) != (uint8_t)0x71){
        fprintf(stderr, "unexpected ieId for Nas Message Container of SECURITY_MODE_COMPLETE - %.2lx\n", ieId);
        decodeBuffer->paramSecureModeComplete->hascontainer = false;
        return;
    }
    else{
        (encodeBuffer->loc)++;
        decodeBuffer->paramSecureModeComplete->hascontainer = true;
    }

    uint16_t containerLen = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;

    containerLen = (uint16_t)containerLen << 8 | *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    NewmessageRegistrationRequestDecode(encodeBuffer, decodeBuffer);
}


void messageRegistrationCompleteDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){

    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramRegistrationComplete== NULL){
        decodeBuffer->paramRegistrationComplete = (struct ParamRegistrationComplete *)calloc(1, sizeof(struct ParamRegistrationComplete));
    }

    decodeBuffer->paramRegistrationComplete->extendedProtocolDiscriminator = decodeBuffer->extendedProtocolDiscriminator;

    uint8_t securityType = decodeBuffer->securityHeader;
    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != REGISTRATION_COMPLETE){
        fprintf(stderr, "Incompatible message type for REGISTRATION_COMPLETE - %.2lx\n", messageType);
        return;
    }
}


void messageULNasTransportDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){

    char *start = &(encodeBuffer->buffer[0]);
    if(decodeBuffer->paramULNasTransport== NULL){
        decodeBuffer->paramULNasTransport = (struct ParamULNasTransport *)calloc(1, sizeof(struct ParamULNasTransport));
    }
    
    decodeBuffer->paramULNasTransport->extendedProtocolDiscriminator = decodeBuffer->extendedProtocolDiscriminator;

    uint8_t securityType = decodeBuffer->securityHeader;

    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != UL_NAS_TRANSPORT){
        fprintf(stderr, "Incompatible message type for UL_NAS_TRANSPORT - %.2lx\n", messageType);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }
    decodeBuffer->messageType = messageType;
    decodeBuffer->paramULNasTransport->messageType = messageType;

    decodeBuffer->paramULNasTransport->containerType = *(encodeBuffer->loc);
    // if(decodeBuffer->paramULNasTransport->containerType){
        
    // }
    
    (encodeBuffer->loc)++;

    messagePDUSessionEstablishmentDecode(encodeBuffer, decodeBuffer);

    while(encodeBuffer->loc - start < encodeBuffer->len){
        ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}


void messagePDUSessionEstablishmentDecode(struct EncodeBuffer *encodeBuffer, struct DecodeStruct *decodeBuffer){
    
    uint16_t len = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    len = len << 8 | *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    char *start = encodeBuffer->loc;
    if(decodeBuffer->paramPDUSessionEstablishmentRequst == NULL){
        decodeBuffer->paramPDUSessionEstablishmentRequst = (struct ParamPDUSessionEstablishmentRequst *)calloc(1, sizeof(struct ParamPDUSessionEstablishmentRequst));
    }

    decodeBuffer->paramPDUSessionEstablishmentRequst->extendedProtocolDiscriminator = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    decodeBuffer->paramPDUSessionEstablishmentRequst->pduSessionId = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    decodeBuffer->paramPDUSessionEstablishmentRequst->pti = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;


    uint8_t messageType = *(encodeBuffer->loc);
    if(messageType != PDU_SESSION_ESTABLISHMENT_REQUEST){
        fprintf(stderr, "Incompatible message type for PDU_SESSION_ESTABLISHMENT_REQUEST - %.2lx\n", messageType);
        return;
    }
    else{
        (encodeBuffer->loc)++;
    }
    
    decodeBuffer->paramPDUSessionEstablishmentRequst->integrityProtectionMaximumDataRateforUplink = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    decodeBuffer->paramPDUSessionEstablishmentRequst->integrityProtectionMaximumDataRateforDownlink = *(encodeBuffer->loc);
    (encodeBuffer->loc)++;
    
    while(encodeBuffer->loc - start < len){
        ieDecode(&(encodeBuffer->loc), decodeBuffer);
    }
}


int ieDecode(char** stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieType = **stream;
    switch((uint8_t)ieType){
        case (uint8_t)0x77:
            ieFiveGSMobileIdentityDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x10:
            ieFiveGMMCapabilityDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x2E:
            ieUESecurityCapabilityDecode(stream, decodeBuffer);break;

        case (uint8_t)0x2F:
            ieNSSAIDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x53:
            ieFiveGSUpdateTypeDecode(stream, decodeBuffer);break;

        case (uint8_t)0x28:
            ieFiveGSMCapabilityDecode(stream, decodeBuffer);break;

        case (uint8_t)0x7B:
            ieExtendedProtocolConfigurationOptionDecode(stream, decodeBuffer);break;
        
        case (uint8_t)0x12:
            iePDUSessionIdentity2Decode(stream, decodeBuffer);break;
        
        case (uint8_t)0x22:
            ieNSSAIDecode(stream, decodeBuffer);break;

        case (uint8_t)0x25:
            ieDNNDecode(stream, decodeBuffer);break;

        // Half octet ieId
        default:{
            uint8_t halfOctetIeId = ieType & (uint8_t)0xF0;

            switch(halfOctetIeId){
                case 0x90:
                    iePDUSessionTypeDecode(stream, decodeBuffer);break;

                case 0xA0:
                    ieSSCModeDecode(stream, decodeBuffer);break;

                case 0x80:
                    ieRequestTypeDecode(stream, decodeBuffer);break;
                
                default:
                    // fprintf(stderr, "ieId error - %.2lx\n", ieType);
                    return -1;
                    break;
            }
        }
    }
    return 0;
}

// 0x77
/*
    TODO:
    1. SUCI和GUTI的解码，可以参考Encode里面的编码
    2. SUCI编码位置 - 
    3. GUTI编码位置 - 
*/
void ieFiveGSMobileIdentityDecode(char** stream, struct DecodeStruct *decodeBuffer){
    
    if(**stream != (uint8_t)0x77){
        fprintf(stderr, "No ieId for FiveGSMobileIdentity\n");
    }
    else{
        (*stream)++;
    }
    
    uint16_t len = **stream;
    (*stream)++;
    
    len = (len << 8 )|(**stream);
    (*stream)++;
    len--;

    uint8_t typeIdentity = (**stream) & 0x0F;
    decodeBuffer->paramRegistrationRequest->identityType = typeIdentity;
    switch(typeIdentity){
        case SUCI:{
            uint8_t supiFormat = (**stream) & 0xF0;
            decodeBuffer->paramRegistrationRequest->supiFormat = supiFormat;
            switch (supiFormat)
            {
                case IMSI:{
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->mcc = **stream & 0x0F;
                    decodeBuffer->paramRegistrationRequest->mcc = decodeBuffer->paramRegistrationRequest->mcc << 4 | ( (**stream & 0xF0) >> 4);
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->mcc = decodeBuffer->paramRegistrationRequest->mcc << 4 | (**stream & 0x0F);
                    int mcc;
                    mcc = (int)decodeBuffer->paramRegistrationRequest->mcc & 0x0F;
                    
                    mcc = (int)((decodeBuffer->paramRegistrationRequest->mcc >> 4) & 0x0F )* 10 + mcc;
                    mcc = (decodeBuffer->paramRegistrationRequest->mcc >> 8) * 100 + mcc;
                    decodeBuffer->paramRegistrationRequest->mcc = mcc;
                    uint8_t mncjdg = (**stream) & 0xF0;
                    
                    (*stream)++;
                    len--;
                    
                    decodeBuffer->paramRegistrationRequest->mnc = **stream & 0x0F;
                    decodeBuffer->paramRegistrationRequest->mnc = decodeBuffer->paramRegistrationRequest->mnc << 4 | ( (**stream & 0xF0) >> 4);
                    if(mncjdg != 0xF0)
                        decodeBuffer->paramRegistrationRequest->mnc = decodeBuffer->paramRegistrationRequest->mnc << 4 | (mncjdg >> 4);
                    
                    int mnc;
                    mnc = (int)decodeBuffer->paramRegistrationRequest->mnc & 0x0F;
                    mnc = (int)((decodeBuffer->paramRegistrationRequest->mnc >> 4) & 0x0F )* 10 + mnc;
                    if(mncjdg != 0xF0)
                        mnc = mnc * 10 + (int)(mncjdg >> 4);
                    decodeBuffer->paramRegistrationRequest->mnc = mnc;
                    //Routing indicator digit
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->routingIndicator = **stream;
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->routingIndicator = (decodeBuffer->paramRegistrationRequest->routingIndicator << 8) | **stream;
                    //protection sheme id
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->protectionSchemeId = **stream & 0x0F;
                    //home network publick key identifier
                    (*stream)++;
                    len--;
                    decodeBuffer->paramRegistrationRequest->homeNetworkPKI = **stream;
                    //msin     
                    uint8_t msintemp;
                    (*stream)++;
                    decodeBuffer->paramRegistrationRequest->MSIN = 0x0;
                    while(len != 0){
                        msintemp = **stream & 0x0F;
                        msintemp = msintemp << 4 | ( (**stream & 0xF0) >> 4);
                        decodeBuffer->paramRegistrationRequest->MSIN = decodeBuffer->paramRegistrationRequest->MSIN << 8 | msintemp;
                        (*stream)++;
                        len--;
                    }
                }break;
                case NETWORK_SPECIFIC_IDENTIFIER:
                case GCI:
                case GLI:
                default:
                    break;
            }
        }break;
        case FIVEG_GUTI:{   

        }break;
        case IMEI:
        case FIVEG_S_TMSI:
        case IMEI_SV:
        case MAC_ADDRESS:
        default: fprintf(stderr, "FiveGSMobileIdentity - typeIdentity error: %.2lx\n", typeIdentity);break;
    }
}

// 0x10
void ieFiveGMMCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x10){
        fprintf(stderr, "No ieId for FiveGMMCapability\n");
    }
    else{
        (*stream)++;
    }
    
    decodeBuffer->paramRegistrationRequest->mmCapabilityNum = **stream;
    (*stream)++;

    if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)1){
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;
    }
    else if(decodeBuffer->paramRegistrationRequest->mmCapabilityNum == (uint8_t)2){
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet2 = **stream;
        (*stream)++;
    }
    else{
        decodeBuffer->paramRegistrationRequest->mmCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet2 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->mmCapabilitySet3 = **stream;
        (*stream)++;
    }
    
}

// 0x2E
void ieUESecurityCapabilityDecode(char** stream, struct DecodeStruct *decodeBuffer){
    
    if(**stream != (uint8_t)0x2E){
        fprintf(stderr, "No ieId for UESecurityCapability\n");
    }
    else{
        (*stream)++;
    }
    decodeBuffer->paramRegistrationRequest->ueSecurityCapabilityNum = **stream;
    (*stream)++;
    
    if(decodeBuffer->paramRegistrationRequest->ueSecurityCapabilityNum == (uint8_t)2){
        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet2 = **stream;
        (*stream)++;
    }
    else if(decodeBuffer->paramRegistrationRequest->ueSecurityCapabilityNum == (uint8_t)4){
        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet1 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet2 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet3 = **stream;
        (*stream)++;

        decodeBuffer->paramRegistrationRequest->ueSecurityCapabilitySet4 = **stream;
        (*stream)++;
    }
    
}

// 0x2F && 0x22
void ieNSSAIDecode(char** stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieType = **stream;
    if(**stream != (uint8_t)0x2F && **stream != (uint8_t)0x22){
        fprintf(stderr, "No ieId for NSSAI\n");
    }
    else{
        (*stream)++;
    }

    uint8_t len = **stream;
    (*stream)++;

    if(ieType == 0x2F){
        if(len == (uint8_t)5){ //mark
            uint8_t length = **stream;
            (*stream)++;
            decodeBuffer->paramRegistrationRequest->SST = **stream;
            (*stream)++;

            uint32_t sd = **stream;
            
            while(length != 2){
                length--;
                (*stream)++;
                sd = sd << 8 | **stream;
            }
            decodeBuffer->paramRegistrationRequest->SD = sd;
            (*stream)++;
            //printf("slice differentiator = %d\n", sd);
        }
        else{
            fprintf(stderr, "multiple NSSAI, TODO\n");
            while(len--){
                (*stream)++;
            }
        }
    }
    else{
        if(len == (uint8_t)4){
            decodeBuffer->paramULNasTransport->sst = **stream;
            (*stream)++;

            uint32_t sd = **stream;
            (*stream)++;

            sd = sd << 8 | **stream;
            (*stream)++;

            sd = sd << 8 | **stream;
            (*stream)++;

            decodeBuffer->paramULNasTransport->sd = sd;
        }
        else{
            fprintf(stderr, "multiple NSSAI, TODO\n");
            while(len--){
                (*stream)+=5;
            }
        }
    }
}

// 0x53
void ieFiveGSUpdateTypeDecode(char** stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x53){
        fprintf(stderr, "No ieId for FiveGSUpdateType\n");
    }
    else{
        (*stream)++;
    }

    // 不关心length
    (*stream)++;

    decodeBuffer->paramRegistrationRequest->typeSet = **stream;
    (*stream)++;
}

// // Half octet ieId
// uint8_t halfOctetIeId = ieType & (uint8_t)0xF0;

// switch(halfOctetIeId){
//     case 0xA0:
//         ieSSCModeDecode(stream, decodeBuffer);break;

//     case 0x80:
//         ieRequestType(stream, decodeBuffer);break;
    
//     default:
//         fprintf(stderr, "ieId error - %.2lx\n", ieType);
// }

// 0x28
void ieFiveGSMCapabilityDecode(char **stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x28){
        fprintf(stderr, "No ieId for FiveGSMCapability\n");
    }
    else{
        (*stream)++;
    }

    uint8_t len = **stream;
    (*stream)++;

    decodeBuffer->paramPDUSessionEstablishmentRequst->fiveGSMCapability = **stream;
    (*stream)++;
}

// 0x7B
void ieExtendedProtocolConfigurationOptionDecode(char **stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x7B){
        fprintf(stderr, "No ieId for ExtendedProtocolConfigurationOption\n");
    }
    else{
        (*stream)++;
    }

    uint16_t len = **stream;
    (*stream)++;
    len = len << 8 | **stream;
    (*stream)++;

    if(len != (uint16_t)7){
        fprintf(stderr, "ExtendedProtocolConfigurationOption length error\n");
    }

    // don't care
    (*stream)++;

    uint16_t protocolContainerId1 = **stream;
    (*stream)++;
    protocolContainerId1 = protocolContainerId1 << 8 | **stream;
    (*stream)++;
    
    if(protocolContainerId1 == 0x000a){
        decodeBuffer->paramPDUSessionEstablishmentRequst->ipAllocationViaNasLen = **stream;
        (*stream)++;
    }
    else{
        fprintf(stderr, "protocolContainerId error - %.4lx\n", protocolContainerId1);
    }

    uint16_t protocolContainerId2 = **stream;
    (*stream)++;
    protocolContainerId2 = protocolContainerId2 << 8 | **stream;
    (*stream)++;

    if(protocolContainerId2 == 0x000d){
        decodeBuffer->paramPDUSessionEstablishmentRequst->dnsServerLen = **stream;
        (*stream)++;
    }
    else{
        fprintf(stderr, "protocolContainerId2 error - %.4lx\n", protocolContainerId2);
    }

}

// 0x12
void iePDUSessionIdentity2Decode(char **stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x12){
        fprintf(stderr, "No ieId for EPDUSessionIdentity2\n");
    }
    else{
        (*stream)++;
    }

    decodeBuffer->paramULNasTransport->pduSessionId = **stream;
    (*stream)++;
    
}

// 0x25
void ieDNNDecode(char **stream, struct DecodeStruct *decodeBuffer){
    if(**stream != (uint8_t)0x25){
        fprintf(stderr, "No ieId for DNN\n");
    }
    else{
        (*stream)++;
    }

    uint8_t len = **stream;
    decodeBuffer->paramULNasTransport->dnnLen = **stream;
    (*stream)++;

    decodeBuffer->paramULNasTransport->dnn = (char* )calloc(len, sizeof(uint8_t));
    memcpy(decodeBuffer->paramULNasTransport->dnn, *stream, len);
    (*stream)+=len;
}

// 0x9~
void iePDUSessionTypeDecode(char **stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieId = (**stream) & (uint8_t)0xF0;

    if(ieId != 0x90){
        fprintf(stderr, "ieId error for PDUSessionType\n");
    }

    decodeBuffer->paramPDUSessionEstablishmentRequst->pduSessionType = **(stream) &(uint8_t)0x07;
    (*stream)++;
}

// 0xA~
void ieSSCModeDecode(char **stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieId = (**stream) & (uint8_t)0xF0;

    if(ieId != 0xa0){
        fprintf(stderr, "ieId error for SSCMode\n");
    }

    decodeBuffer->paramPDUSessionEstablishmentRequst->sscMode = **(stream) &(uint8_t)0x07;
    (*stream)++;
}

// 0x8~
void ieRequestTypeDecode(char **stream, struct DecodeStruct *decodeBuffer){
    uint8_t ieId = (**stream) & (uint8_t)0xF0;

    if(ieId != 0x80){
        fprintf(stderr, "ieId error for RequestType\n");
    }

    decodeBuffer->paramULNasTransport->requestType = **(stream) &(uint8_t)0x07;
    (*stream)++;
}


/*
    TODO:
    1. Integrity Check
*/
bool IA_5g128aes_Check(char* data, uint32_t length){
    return true;
}
