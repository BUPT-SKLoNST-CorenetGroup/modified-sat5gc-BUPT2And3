#include"nasEncode.h"
#include"aes.h"

#include <stdio.h>
#include <stdint.h>
#include <string.h>
#include "security.h"

// Global variables
// uint32_t count = 0x00000000;
uint8_t direction = 0x01;


// message Encode
void messageRegistrationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationRequest *messageRegistrationRequeset){

    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        // printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageRegistrationRequeset->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
   
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageRegistrationRequeset->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
   
    *(encodeBuffer->loc) = (uint8_t)REGISTRATION_REQUEST;
    (encodeBuffer->loc)++;

    uint8_t octet3 = (messageRegistrationRequeset->ngKSI << 4) + messageRegistrationRequeset->fiveGSRegistrationType;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    
    if(messageRegistrationRequeset->fivegsMobileId)
        ieFiveGSMobileIdentityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fivegsMobileId);
 
    if(messageRegistrationRequeset->fiveGMMCapability)
        ieFiveGMMCapabilityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fiveGMMCapability);

    if(messageRegistrationRequeset->ueSecurityCapability)
        ieUESecurityCapabilityEncode(&(encodeBuffer->loc), messageRegistrationRequeset->ueSecurityCapability);
    
    if(messageRegistrationRequeset->requestedNSSAI)
        ieNSSAIEncode(&(encodeBuffer->loc), messageRegistrationRequeset->requestedNSSAI);
 
    if(messageRegistrationRequeset->fiveGSUpdateType)
        ieFiveGSUpdateTypeEncode(&(encodeBuffer->loc), messageRegistrationRequeset->fiveGSUpdateType);

    encodeBuffer->len = (uint32_t)((encodeBuffer->loc) - start);
}

void messageAuthenticationRequestEncode(struct EncodeBuffer *encodeBuffer, struct MessageAuthenticationRequest *messageAuthenticationRequest){
    
    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageAuthenticationRequest->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", encodeBuffer->buffer[0], encodeBuffer->loc);
    
    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageAuthenticationRequest->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[1], encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)AUTHENTICATION_REQUEST;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[2], encodeBuffer->loc);

    char octet3 = 0x00;
    octet3 = octet3 << 4 + messageAuthenticationRequest->ngKSI;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", encodeBuffer->buffer[3], encodeBuffer->loc);

    if(messageAuthenticationRequest->abba){
        ieABBAEncode(&(encodeBuffer->loc), messageAuthenticationRequest->abba);
    }

    if(messageAuthenticationRequest->authenticationParameterRAND){
        ieAuthenticationParameterRANDEncode(&(encodeBuffer->loc), messageAuthenticationRequest->authenticationParameterRAND);
    }

    if(messageAuthenticationRequest->authenticationParameterAUTN){
        ieAuthenticationParameterAUTNEncode(&(encodeBuffer->loc), messageAuthenticationRequest->authenticationParameterAUTN);
    }

    if(messageAuthenticationRequest->eapMessage){
        ieEAPMessageEncode(&(encodeBuffer->loc), messageAuthenticationRequest->eapMessage);
    }


    encodeBuffer->len = (uint32_t)((encodeBuffer->loc) - start);
}


void messageSecurityCommandEncode(struct EncodeBuffer *encodeBuffer, struct MessageSecurityModeCommand *messageSecurityModeCommand){

    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        printf("Buffer loc initialization!\n");
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageSecurityModeCommand->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageSecurityModeCommand->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)SECURITY_MODE_COMMAND;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    ieNasSecurityAlgorithmsEncode(&(encodeBuffer->loc), messageSecurityModeCommand->selectedNasSecurityAlgorithm);

    char octet3 = (uint8_t)0x00;
    octet3 = octet3 << 4 + messageSecurityModeCommand->ngSKI;
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    fprintf(stderr, "%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    ieUESecurityCapabilityEncode(&(encodeBuffer->loc), messageSecurityModeCommand->replayedUESecurityCapability);
    // printf("ieSecurityCapability encode\n");
    fprintf(stderr, "ieSecurityCapability encode\n");

    if(messageSecurityModeCommand->imeisvRequest){
        ieIMEISVEncode(&(encodeBuffer->loc), messageSecurityModeCommand->imeisvRequest);
        fprintf(stderr, "imeiSV encode\n");
    }

    if(messageSecurityModeCommand->additional5gSecurityInformation){
        ieAdditional5gSecurityInformationEncode(&(encodeBuffer->loc), messageSecurityModeCommand->additional5gSecurityInformation);
        fprintf(stderr, "addtionalSI encode\n");
    }
}


void messageRegistrationAcceptEncode(struct EncodeBuffer *encodeBuffer, struct MessageRegistrationAccept *messageRegistrationAccept){
    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        printf("Buffer loc initialization!\n");
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messageRegistrationAccept->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet2 = 0x00;
    octet2 = octet2 << 4 + messageRegistrationAccept->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)(messageRegistrationAccept->messageType);
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);


    ieFiveGSRegistrationResultEncode(&(encodeBuffer->loc), messageRegistrationAccept->fiveGSRegistrationResult);

    if(messageRegistrationAccept->fiveG_GUTI)
        ieFiveGSMobileIdentityEncode(&(encodeBuffer->loc), messageRegistrationAccept->fiveG_GUTI);

    if(messageRegistrationAccept->TAIlist)
        ieFiveGSTrackingAreaIdentityListEncode(&(encodeBuffer->loc), messageRegistrationAccept->TAIlist);
    
    if(messageRegistrationAccept->selecedNSSAI)
        ieNSSAIEncode(&(encodeBuffer->loc), messageRegistrationAccept->selecedNSSAI);

    if(messageRegistrationAccept->T3512)
        ieGPRSTimer2Encode(&(encodeBuffer->loc), messageRegistrationAccept->T3512);

    if(messageRegistrationAccept->T3502)
        ieGPRSTimer2Encode(&(encodeBuffer->loc), messageRegistrationAccept->T3502);
    
}

void messagePDUSessionEstablishmentAccept(struct EncodeBuffer *encodeBuffer, struct MessageDLNASTransport *messagePDUSessionEstablishmentAccept){
    if(encodeBuffer->loc == 0){
        memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
        printf("Buffer loc initialization!\n");
        
        encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    }
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char* start = encodeBuffer->loc;
    *(encodeBuffer->loc) = messagePDUSessionEstablishmentAccept->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("start: %ul\n", start);
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet2 = 0x00;
    octet2 = octet2 << 4 +messagePDUSessionEstablishmentAccept->securityHeaderType;
    *(encodeBuffer->loc) = octet2;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    *(encodeBuffer->loc) = (uint8_t)(messagePDUSessionEstablishmentAccept->messageType);
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    char octet3 = 0x00;
    octet3 = (uint8_t)(messagePDUSessionEstablishmentAccept->payloadContainerType);
    *(encodeBuffer->loc) = octet3;
    (encodeBuffer->loc)++;
    printf("%lx %ul\n", *(encodeBuffer->loc - 1), encodeBuffer->loc);

    iePayloadContainerEncode(&(encodeBuffer->loc), messagePDUSessionEstablishmentAccept->payloadContainer);
    iePDUSessionIdentityEncode(&(encodeBuffer->loc) , messagePDUSessionEstablishmentAccept->pduSessionIdentity);

}
// ieEncode

// 目前并不准确，仅仅是SUPI和GUTI的编码
// TODO 补充GUTI编码，可以和SUPI合并或者分开
void ieFiveGSMobileIdentityEncode(char** stream, struct FiveGSMobileIdentity *fivegsMobileId){
    // 如果ieId不为0，需要将其编码进来，此处暂时不存在
    **stream = fivegsMobileId->ieId;
    (*stream)++; 

    //length占两个字节，直接赋值会导致两个字节反序输入到stream，具体原因不清楚，所以暂时用这样的方法。
    **stream = 0x00;
    (*stream)++;
    
    **stream = *(fivegsMobileId->length);
    (*stream) ++;
    
    switch (fivegsMobileId->typeIdentity)
    {
    case FIVEG_GUTI:{

        char octet = 0x00;
        //协议上前四位全是1，但是free5gc中全是0，目前按照free5gc上的规则来
        octet += (uint8_t)0b00000;
        octet = (uint8_t)((octet << 5) + fivegsMobileId->typeIdentity);
        **stream = octet;
        (*stream)++;

        //mcc & mnc
        uint16_t tmpMcc = fivegsMobileId->mcc;
        uint16_t tmpMnc = fivegsMobileId->mnc;
      
        char mcc3 = (uint8_t)(0x000F & tmpMcc);
        char mcc2 = (uint8_t)((0xF000 & tmpMcc) >> 12);
        char mcc1 = (uint8_t)((0x0F00 & tmpMcc) >> 8);
        char mnc1 = (uint8_t)(0x000F & tmpMnc);
        char mnc2 = (uint8_t)((0x00F0 & tmpMnc) >> 4);
        char mnc3 = (uint8_t)((0xF000 & tmpMnc) >> 12);

        char octet2 = mcc2;
        octet2 = (uint8_t)(octet2 << 4) + mcc1;
        **stream = octet2;
        (*stream)++;
     
        char octet3 = mnc3;
        octet3 = (octet3 << 4) + mcc3;
        **stream = octet3;
        (*stream)++;

        char octet4 = mnc2;
        octet4 = (octet4 << 4) + mnc1;
        **stream = octet4;
        (*stream)++;
       
        //AMF Region ID
        char octet5 = fivegsMobileId->amfRegionID;
        **stream = octet5;
        (*stream)++;
        
        //AMF Set ID & AMF Pointer
        uint8_t setId = (uint8_t)((0xFF00 & fivegsMobileId->amfSetID) >> 8);
        uint8_t setId_continue = (uint8_t)(0xC0 & fivegsMobileId->amfPointer);
        uint8_t pointer = (uint8_t)(0x3F & fivegsMobileId->amfPointer);
        char octet6 = setId;
        **stream = octet6;
        (*stream)++;
       
        char octet7 = setId_continue;
        octet7 = (octet7 << 6) + pointer;
        **stream = octet7;
        (*stream)++;
       
        //5G TMSI
        char octet8 = (uint8_t)((0xFF000000 & fivegsMobileId->fivegTMSI) >> 24);
        **stream = octet8;
        (*stream)++;
       
        char octet9 = (uint8_t)((0x00FF0000 & fivegsMobileId->fivegTMSI) >> 16);
        **stream = octet9;
        (*stream)++;
        
        char octet10 = (uint8_t)((0x0000FF00 & fivegsMobileId->fivegTMSI) >> 8);
        **stream = octet10;
        (*stream)++;
       
        char octet11 = (uint8_t)(0x000000FF & fivegsMobileId->fivegTMSI);
        **stream = octet11;
        (*stream)++;       
        //*lenloc = (uint8_t)(*stream - lenloc) - 1;

        break;
    }
    case SUCI:{
        char suci_octet = 0x00;
        suci_octet += fivegsMobileId->supiFormat;
        suci_octet = (suci_octet << 4) + fivegsMobileId->typeIdentity;
        **stream = suci_octet;
        (*stream)++;
        // mcc && mnc
        uint32_t suci_tmpMcc = fivegsMobileId->mcc;
        uint32_t suci_tmpMnc = fivegsMobileId->mnc;

        char suci_mcc3 = (uint8_t)(0x000F & suci_tmpMcc);
        char suci_mcc2 = (uint8_t)((0xF000 & suci_tmpMcc) >> 12);
        char suci_mcc1 = (uint8_t)((0x0F00 & suci_tmpMcc) >> 8);
        char suci_mnc1 = (uint8_t)(0x000F & suci_tmpMnc);
        char suci_mnc2 = (uint8_t)((0x00F0 & suci_tmpMnc) >> 4);
        char suci_mnc3 = (uint8_t)((0xF000 & suci_tmpMnc) >> 12);

        char suci_octet2 = suci_mcc2;
        suci_octet2 = (uint8_t)(suci_octet2 << 4) + suci_mcc1;
        **stream = suci_octet2;
        (*stream)++;

        char suci_octet3 = suci_mnc3;
        suci_octet3 = (suci_octet3 << 4) + suci_mcc3;
        **stream = suci_octet3;
        (*stream)++;

        char suci_octet4 = suci_mnc2;
        suci_octet4 = (suci_octet4 << 4) + suci_mnc1;
        **stream = suci_octet4;
        (*stream)++;

        // Routing Indicator
        uint16_t tmpRi = fivegsMobileId->routingIndicator;
        char ri4 = (uint8_t)((0x00F0 & tmpRi) >> 4);
        char ri3 = (uint8_t)(0x000F & tmpRi);
        char ri2 = (uint8_t)((0xF000 & tmpRi) >> 12);
        char ri1 = (uint8_t)((0x0F00 & tmpRi) >> 8);

        char suci_octet5 = ri2;
        suci_octet5 = (suci_octet5 << 4) + ri1;
        **stream = suci_octet5;
        (*stream)++;

        char suci_octet6 = ri4;
        suci_octet6 = (suci_octet6 << 4) + ri3;
        **stream = suci_octet6;
        (*stream)++;

        // protection Scheme
        char suci_octet7 = 0x00;
        suci_octet7 = (suci_octet7 << 4) + fivegsMobileId->protectionSchemeId;
        **stream = suci_octet7;
        (*stream)++;
        **stream = fivegsMobileId->homeNetworkPKI;
        (*stream)++;

         // MSIN
        **stream = (uint8_t)((0x000000FF00000000 & fivegsMobileId->MSIN) >> 32);
        (*stream)++;

        **stream = (uint8_t)((0x00000000FF000000 & fivegsMobileId->MSIN) >> 24);
        (*stream)++;

        **stream = (uint8_t)((0x0000000000FF0000 & fivegsMobileId->MSIN) >> 16);
        (*stream)++;
    
        **stream = (uint8_t)((0x000000000000FF00 & fivegsMobileId->MSIN) >> 8);
        (*stream)++;

        **stream = (uint8_t)(0x00000000000000FF & fivegsMobileId->MSIN);
        (*stream)++;

        //*lenloc = (uint8_t)(*stream - lenloc) - 1;
        break;
    }
    default:
    {
        printf("FiveGSMobileIdentity Type Error: Encode Enrror!");
        break;
    }
    }

    
   
}

void ieFiveGMMCapabilityEncode(char** stream, struct FiveGMMCapability *fiveGMMCapability){
    **stream = FIVEG_MM_CAPABILITY;
    (*stream)++;

    uint8_t tmplen = *(fiveGMMCapability->length);
    **stream = tmplen;
    (*stream)++;
    
    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet1;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet2;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = fiveGMMCapability->capabilitySet3;
        (*stream)++;
    }
}

void ieUESecurityCapabilityEncode(char** stream, struct UESecurityCapability *ueSecurityCapability){
    if(ueSecurityCapability->ieId != (uint8_t)0x00){
        **stream = UE_SECUTIRY_CAPABILITY;
        (*stream)++;
    }

    uint8_t tmplen = *(ueSecurityCapability->length);
    **stream = tmplen;
    (*stream)++;
    
    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet1;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet2;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet3;
        (*stream)++;
        tmplen--;
    }

    if(tmplen){
        **stream = ueSecurityCapability->capabilitySet4;
        (*stream)++;
    }
}

void ieNSSAIEncode(char** stream, struct NSSAI *requestedNSSAI){
    **stream = requestedNSSAI->ieId;
    (*stream)++;

    char* lenloc = *stream;
    //(*stream)++;

    **stream = *(requestedNSSAI->length);
    (*stream)++;

    uint8_t snssai_length = requestedNSSAI->S_length;
    **stream = snssai_length;
    (*stream)++;
//SSNASI length is 4
    **stream = (uint8_t)((0xFF000000 & (requestedNSSAI->SSNASI)) >> 24);
    (*stream) ++;
    **stream = (uint8_t)((0x00FF0000 & (requestedNSSAI->SSNASI)) >> 16);
    (*stream) ++;
    **stream = (uint8_t)((0x0000FF00 & (requestedNSSAI->SSNASI)) >> 8);
    (*stream) ++;
    **stream = (uint8_t)(0x000000FF & (requestedNSSAI->SSNASI));
    (*stream) ++;
    *lenloc = *stream - lenloc - 1;
}

void ieFiveGSUpdateTypeEncode(char** stream, struct FiveGSUpdateType *fiveGSUpdateType){
    **stream = FIVEGS_UPDATE_TYPE;
    (*stream)++;

    uint8_t tmplen = *(fiveGSUpdateType->length);
    **stream = tmplen;
    (*stream)++;
    
    **stream = fiveGSUpdateType->typeSet;
    (*stream)++;
}


void ieABBAEncode(char** stream, struct ABBA *abba){
    if(abba->ieId != 0){
        **stream = MT_ABBA;
        (*stream)++;
    }

    if(abba->length){
        **stream = *(abba->length);
    }
    else{
        abba->length = calloc(1, sizeof(uint16_t));
        *(abba->length) = 2;
        **stream = *(abba->length);
    }
    (*stream)++;
    
    memcpy(*stream, &(abba->abba), sizeof(uint16_t));
    (*stream)+=2;
}


void ieAuthenticationParameterRANDEncode(char** stream, struct AuthenticationParameterRAND *authenticationParameterRAND){
    **stream = AUTHENTICATION_PARAMETER_RAND;
    (*stream)++;

    // rand1, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterRAND->rand1) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterRAND->rand1) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterRAND->rand1) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterRAND->rand1) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterRAND->rand1) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterRAND->rand1) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterRAND->rand1) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterRAND->rand1);
    (*stream)++;

    // rand2, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterRAND->rand2) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterRAND->rand2) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterRAND->rand2) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterRAND->rand2) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterRAND->rand2) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterRAND->rand2) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterRAND->rand2) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterRAND->rand2);
    (*stream)++;
}


void ieAuthenticationParameterAUTNEncode(char** stream, struct AuthenticationParameterAUTN *authenticationParameterAUTN){
    **stream = AUTHENTICATION_PARAMETER_AUTN;
    (*stream)++;

    **stream = *authenticationParameterAUTN->length;
    char* tmplen = *stream;
    **stream = *(authenticationParameterAUTN->length);
    (*stream)++;

    // sqnXorAk, 6 bytes
    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterAUTN->sqnXorAk) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterAUTN->sqnXorAk) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterAUTN->sqnXorAk) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterAUTN->sqnXorAk) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterAUTN->sqnXorAk) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterAUTN->sqnXorAk);
    (*stream)++;

    // AMF 2byte
    **stream = (uint8_t)((0xFF00 & authenticationParameterAUTN->amf) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00FF & authenticationParameterAUTN->amf);
    (*stream)++;

    // MAC, 8 bytes
    **stream = (uint8_t)((0xFF00000000000000 & authenticationParameterAUTN->mac) >> 56);
    (*stream)++;

    **stream = (uint8_t)((0x00FF000000000000 & authenticationParameterAUTN->mac) >> 48);
    (*stream)++;

    **stream = (uint8_t)((0x0000FF0000000000 & authenticationParameterAUTN->mac) >> 40);
    (*stream)++;

    **stream = (uint8_t)((0x000000FF00000000 & authenticationParameterAUTN->mac) >> 32);
    (*stream)++;

    **stream = (uint8_t)((0x00000000FF000000 & authenticationParameterAUTN->mac) >> 24);
    (*stream)++;

    **stream = (uint8_t)((0x0000000000FF0000 & authenticationParameterAUTN->mac) >> 16);
    (*stream)++;
    
    **stream = (uint8_t)((0x000000000000FF00 & authenticationParameterAUTN->mac) >> 8);
    (*stream)++;

    **stream = (uint8_t)(0x00000000000000FF & authenticationParameterAUTN->mac);
    (*stream)++;

    printf("Sqn Xor Ak: %lx\n", authenticationParameterAUTN->sqnXorAk);
}



void ieEAPMessageEncode(char** stream, struct EAPMessage *eapMessage){

}


void ieNasSecurityAlgorithmsEncode(char** stream, struct NasSecurityAlgorithms *nasSecurityAlgorithms){

    if(nasSecurityAlgorithms->ieId != (uint8_t)0x00){
        **stream = nasSecurityAlgorithms->ieId;
        (*stream)++;
    }

    char octet = nasSecurityAlgorithms->caAlgorithm;
    octet = (uint8_t)((octet << 4) + nasSecurityAlgorithms->iaAlgorithm);
    **stream = octet;
    (*stream)++;
}


void ieIMEISVEncode(char** stream, struct IMEISVRequest *imeiSV){
    char octet = IMEISV_REQUEST==0x0E ? IMEISV_REQUEST: 0x0E;
    octet = (uint8_t)(octet << 4) + imeiSV->requestContent;
    **stream = octet;
    (*stream)++;
}


void ieAdditional5gSecurityInformationEncode(char** stream, struct Additional5gSecurityInformation *additional5gSecurityInformation){

    **stream = additional5gSecurityInformation->ieId;
    (*stream)++;

    **stream = *(additional5gSecurityInformation->length);
    (*stream)++;

    **stream = additional5gSecurityInformation->RinmrAndHdp;
    (*stream)++;
}


void ieFiveGSRegistrationResultEncode(char** stream, struct FiveGSRegistrationResult *fiveGSRegistrationResult){

    if(fiveGSRegistrationResult->ieId != 0x00){
        **stream = fiveGSRegistrationResult->ieId;
        (*stream)++;
    }

    **stream = *(fiveGSRegistrationResult->length);
    (*stream)++;

    // Spare | Spare | Spare | Emergency registered | 
    // NSSAA Performed | SMS allowed | 5GS registration result value
    char otet = 0x00;
    otet = (uint8_t)(fiveGSRegistrationResult->smsstatus); 
    otet = (uint8_t)((otet << 3) + fiveGSRegistrationResult->resultVal);
    **stream = otet;
    (*stream)++;

}


void ieFiveGSTrackingAreaIdentityListEncode(char** stream, struct FiveGSTrackingAreaIdentityList *fiveGSTrackingAreaIdentityList){

    if(fiveGSTrackingAreaIdentityList->ieId != 0x00){
        **stream = fiveGSTrackingAreaIdentityList->ieId;
        (*stream)++;
    }
    char *leloc = *stream;
    printf("fiveGSTrackingAreaIdentityList : length %u\n",*(fiveGSTrackingAreaIdentityList->length));
    **stream = (uint8_t)(*(fiveGSTrackingAreaIdentityList->length));
    (*stream)++;

    char octet = fiveGSTrackingAreaIdentityList->listElementType;
    octet = (octet << 5) + fiveGSTrackingAreaIdentityList->elementNum;
    **stream = octet;
    (*stream)++;

    switch(fiveGSTrackingAreaIdentityList->listElementType){
        case NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN:{
            // mcc && mnc
            uint32_t tmpMcc = fiveGSTrackingAreaIdentityList->mcc;
            uint32_t tmpMnc = fiveGSTrackingAreaIdentityList->mnc;

            char mcc3 = (uint8_t)(0x000F & tmpMcc);
            char mcc2 = (uint8_t)((0xF000 & tmpMcc) >> 12);
            char mcc1 = (uint8_t)((0x0F00 & tmpMcc) >> 8);
            char mnc1 = (uint8_t)(0x000F & tmpMnc);
            char mnc2 = (uint8_t)((0x00F0 & tmpMnc) >> 4);
            char mnc3 = (uint8_t)((0xF000 & tmpMnc) >> 12);
 
            char octet2 = mcc2;
            octet2 = (uint8_t)(octet2 << 4) + mcc1;
            **stream = octet2;
            (*stream)++;

            char octet3 = mnc3;
            octet3 = (octet3 << 4) + mcc3;
            **stream = octet3;
            (*stream)++;

            char octet4 = mnc2;
            octet4 = (octet4 << 4) + mnc1;
            **stream = octet4;
            (*stream)++;

            char octet5 = (uint8_t)((0x00FF0000 & fiveGSTrackingAreaIdentityList->tai) >> 16);
            **stream = octet5;
            (*stream)++;

            char octet6 = (uint8_t)((0x0000FF00 & fiveGSTrackingAreaIdentityList->tai) >> 8);
            **stream = octet6;
            (*stream)++;

            char octet7 = (uint8_t)(0x000000FF & fiveGSTrackingAreaIdentityList->tai) ;
            **stream = octet7;
            (*stream)++;

            *leloc = (uint8_t)(*stream - leloc) - 1;
            *(fiveGSTrackingAreaIdentityList->length) = *leloc;
            break;
        }
        case CONSECUTIVE_TAC_LISTlist_FOR_ONE_PLMN_OR_SNPN:
            break;
        case TAC_LIST_FOR_DIFFERENT_PLMN:
            break;
        default:
            perror("ieFiveGSTrackingAreaIdentityListEncode Error !\n");break;
    }
}


void ieGPRSTimer2Encode(char** stream, struct GPRSTimer2 *gprsTimer){

    if(gprsTimer->ieId != 0x00){
        **stream = gprsTimer->ieId;
        (*stream)++;
    }

    **stream = *(gprsTimer->length);
    (*stream)++;

    **stream = gprsTimer->val;
    (*stream)++;

}

//PDU Session Establishment Accept
void iePayloadContainerEncode(char** stream, struct PayloadContainer *payloadContainer){
    if(payloadContainer->IEI != 0x00){
        **stream = payloadContainer->IEI;
        (*stream)++;
    }
    **stream = 0x00;
    (*stream)++;
    **stream = payloadContainer->length;
    (*stream)++;
   

    ieContainerPDUSessionEstablishmentAcceptEncode(stream, payloadContainer->containerPDUSessionEstablishmentAccept);

}
void ieContainerPDUSessionEstablishmentAcceptEncode(char** stream, struct MessagePDUSessionEstablishmentAccept *containerPDUSessionEstablishmentAccept){
    **stream = (uint8_t)(containerPDUSessionEstablishmentAccept->extendedProtocolDiscriminator);
    (*stream)++;

    **stream = containerPDUSessionEstablishmentAccept->pduSessionID;
    (*stream)++;

    **stream = containerPDUSessionEstablishmentAccept->pti;
    (*stream)++;

    **stream = (uint8_t)(containerPDUSessionEstablishmentAccept->messageType);
    (*stream)++;

    **stream = (uint8_t)(containerPDUSessionEstablishmentAccept->sscModeValue) << 4;

    iePDUSessionTypeEncode(stream, containerPDUSessionEstablishmentAccept->pduSessionType);
    ieAuthorizedQoSRulesEncode(stream, containerPDUSessionEstablishmentAccept->authorizedQoSRules);
    ieSessionAMBREncode(stream, containerPDUSessionEstablishmentAccept->sessionAMBR);
    ieFiveGSMCauseEncode(stream, containerPDUSessionEstablishmentAccept->fivegsmcause);
    iePDUAddressEncode(stream, containerPDUSessionEstablishmentAccept->pduAddress);
    ieSNSSAIEncode(stream, containerPDUSessionEstablishmentAccept->snssai);
    ieQoSFlowDescriptionEncode(stream, containerPDUSessionEstablishmentAccept->qosFlowDescription);
    ieExtendedProtocolConfigurationOptionsEncode(stream, containerPDUSessionEstablishmentAccept->protocolConfigurationOptions);
    ieDNNEncode(stream, containerPDUSessionEstablishmentAccept->dnn);

}

void iePDUSessionTypeEncode(char** stream , struct PDUSessionType *pduSessionType){
    if(pduSessionType->pduSessionTypeIEI != 0x00){
        **stream = ((pduSessionType->pduSessionTypeIEI) << 3) + (uint8_t)(pduSessionType->pduSessionTypeValue);
    }else{
        **stream += (uint8_t)(pduSessionType->pduSessionTypeValue);
    }
    
    (*stream)++;
}

void ieAuthorizedQoSRulesEncode(char** stream ,  struct AuthorizedQoSRules *authorizedQoSRules){
    **stream = 0x00;
    (*stream)++;
    **stream = authorizedQoSRules->length;
    (*stream)++;

    ieQoSRulesEncode(stream , authorizedQoSRules->qosRules);
}
void ieQoSRulesEncode(char** stream , struct QoSRules *qosRules){
    **stream = qosRules->qosRuleIdentifier;
    (*stream)++;
    **stream = 0x00;
    (*stream)++;
    **stream = qosRules->length;
    (*stream)++;
    char octet1=(uint8_t)(qosRules->ruleOperationCode);
    octet1 = (uint8_t)(octet1 << 1)+(uint8_t)(qosRules->dqr);
    octet1 = (uint8_t)(octet1 << 4) + qosRules->numberPacketFilters;
    **stream = octet1;
    (*stream)++;
    iePacketFilterEncode(stream , qosRules->packetfilter);
    **stream = qosRules->QoSRulePrecedence;
    (*stream)++;
    char octet2=(uint8_t)(qosRules->segeretion);
    octet2 = (uint8_t)(octet2 << 6)+(uint8_t)(qosRules->qfi);
    **stream = octet2;
    (*stream)++;

}
void iePacketFilterEncode(char** stream , struct PacketFilter *packetfilter){
    char octet1=(uint8_t)(packetfilter->packetFilterDirection);
    octet1 = (uint8_t)(octet1 << 4)+packetfilter->packetFilterIdentifier;
    **stream = octet1;
    (*stream)++;
    **stream = packetfilter->length;
    (*stream)++;
    **stream = (uint8_t)(packetfilter->packetFilterComponent);
    (*stream)++;
}

void ieSessionAMBREncode(char** stream , struct SessionAMBR *sessionAMBR){
    if(sessionAMBR->sessionAMBRIEI != 0x00){
        **stream = sessionAMBR->sessionAMBRIEI;
        (*stream)++;
    }
    **stream = sessionAMBR->length;
    (*stream)++;
    **stream = (uint8_t)(sessionAMBR->unitDownlink);
    (*stream)++;
    **stream = (uint8_t)((sessionAMBR->sessionAMBRDownlink)>>8 & 0x00FF);
    (*stream)++;
    **stream = (uint8_t)(sessionAMBR->sessionAMBRDownlink & 0x00FF);
    (*stream)++;
    **stream = (uint8_t)(sessionAMBR->unitUplink);
    (*stream)++;
    **stream = (uint8_t)((sessionAMBR->sessionAMBRUplink)>>8 & 0x00FF);
    (*stream)++;
    **stream = (uint8_t)(sessionAMBR->sessionAMBRUplink & 0x00FF);
    (*stream)++;
}

void ieFiveGSMCauseEncode(char** stream , struct FiveGSMCause *fivegsmcause){
    **stream = fivegsmcause->fiveGSMCIEI;
    (*stream)++;
    **stream = (uint8_t)(fivegsmcause->fiveG_SMCause);
    (*stream)++;
}

void iePDUAddressEncode(char** stream , struct PDUAddress *pduAddress){
    **stream = pduAddress->pduAddressIEI;
    (*stream)++;
    **stream = pduAddress->length;
    (*stream)++;
    **stream = (uint8_t)(pduAddress->pduSessionType);
    (*stream)++;
    **stream = (uint8_t)((pduAddress->pduAddressInformation)>>24 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((pduAddress->pduAddressInformation)>>16 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((pduAddress->pduAddressInformation)>>8 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((pduAddress->pduAddressInformation) & 0x000000FF);
    (*stream)++;
}

void ieSNSSAIEncode(char** stream , struct SNSSAI *snssai){
    **stream = snssai->snssaiIEI;
    (*stream)++;
    **stream = snssai->lengthofSNNASI;
    (*stream)++;
    **stream = (uint8_t)((snssai->sstValue)>>24 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((snssai->sstValue)>>16 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((snssai->sstValue)>>8 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((snssai->sstValue) & 0x000000FF);
    (*stream)++;
}

void ieQoSFlowDescriptionEncode(char** stream , struct QoSFlowDescription *qosFlowDescription){
    **stream = qosFlowDescription->qosFlowDescriptionIEI;
    (*stream)++;
    **stream = (uint8_t)((qosFlowDescription->length)>>8 & 0x00FF);
    (*stream)++;
    **stream = (uint8_t)((qosFlowDescription->length) & 0x00FF);
    (*stream)++;
    ieQoSFlowDescriptionUnitEncode(stream, qosFlowDescription->qosFlowDescriptionUnit);
}
void ieQoSFlowDescriptionUnitEncode(char** stream , struct QoSFlowDescriptionUnit *qosFlowDescriptionUnit){
    **stream = (uint8_t)(qosFlowDescriptionUnit->qfi);
    (*stream)++;
    **stream = (uint8_t)((uint8_t)(qosFlowDescriptionUnit->operationcode) << 5);
    (*stream)++;
    char octet1 = (uint8_t)(qosFlowDescriptionUnit->evalue);
    octet1 = (uint8_t)(octet1 << 6) + qosFlowDescriptionUnit->parameterNumber;
    **stream = octet1;
    (*stream)++;
    ieParameterListEncode(stream , qosFlowDescriptionUnit->parameterList);
}
void ieParameterListEncode(char** stream , struct ParameterList *parameterList){
    **stream = parameterList->parameterIdentifier;
    (*stream)++;
    **stream = parameterList->length;
    (*stream)++;
    **stream = *(parameterList->parameterContent);
    (*stream)+=parameterList->length;
}

void ieExtendedProtocolConfigurationOptionsEncode(char** stream , struct ExtendedProtocolConfigurationOptions *protocolConfigurationOptions){
    **stream = protocolConfigurationOptions->IEI;
    (*stream)++;
    **stream = (uint8_t)((protocolConfigurationOptions->length)>>8 & 0x00FF);
    (*stream)++;
     **stream = (uint8_t)((protocolConfigurationOptions->length) & 0x00FF);
    (*stream)++;
    **stream = (uint8_t)(0b10000000) + (uint8_t)(protocolConfigurationOptions->configurationProtocol);
    (*stream)++;
     **stream = (uint8_t)((protocolConfigurationOptions->protocolID)>>8 & 0x00FF);
    (*stream)++;
     **stream = (uint8_t)((protocolConfigurationOptions->protocolID) & 0x00FF);
    (*stream)++;
    **stream = protocolConfigurationOptions->idLength;
    (*stream)++;
    **stream = (uint8_t)((protocolConfigurationOptions->idContent)>>24 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((protocolConfigurationOptions->idContent)>>16 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((protocolConfigurationOptions->idContent)>>8 & 0x000000FF);
    (*stream)++;
    **stream = (uint8_t)((protocolConfigurationOptions->idContent) & 0x000000FF);
    (*stream)++;

}

void ieDNNEncode(char** stream , struct DNN *dnn){
    **stream = dnn->DNNIEI;
    (*stream)++;
    **stream = dnn->DNNLength;
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>56 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>48 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>40 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>32 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>24 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>16 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue)>>8 & 0x00000000000000FF);
    (*stream)++;
    **stream = (uint8_t)((dnn->DNNValue) & 0x00000000000000FF);
    (*stream)++;
    **stream = dnn->DNNValueLast;
    (*stream)++;
}

void iePDUSessionIdentityEncode(char** stream , struct PDUSessionIdentity *pduSessionIdentity){
    **stream = pduSessionIdentity->PDUSessionIEI;
    (*stream)++;
    **stream = pduSessionIdentity->PDUSessionValue;
    (*stream)++;
}

void hexStringToByteArray(const char* hexString, uint8_t* byteArray, size_t byteArraySize) {
    for (size_t i = 0; i < byteArraySize; i++) {
        sscanf(hexString + 2 * i, "%2hhx", &byteArray[i]);
    }
}
// feature
/*
    TODO：
    实现参见UERANSIM
*/
uint32_t IA_5g128aes_Calculate(char* data, uint32_t length, char* kint){
    // int NIA2(uint8_t key[16], uint32_t count, uint8_t bearer, uint8_t direction, uint8_t *msg, size_t msg_len, uint8_t *mac);
    uint8_t key[16];
    hexStringToByteArray(kint, key, 16);
    // uint8_t key[] = {0x75, 0x76, 0x07, 0x42, 0x57, 0x65, 0xad, 0xd1, 0x83, 0xf3, 0xf5, 0x51, 0xfe, 0x79, 0xe2, 0xdb};
    uint8_t bearer = 0x01;
    uint8_t direction = 0x01;
    // uint8_t msg[] = {0x00, 0x7e, 0x00, 0x5d, 0x02, 0x00, 0x04, 0xf0, 0xf0, 0xf0, 0xf0, 0xe1, 0x36, 0x01, 0x00};
    // uint8_t msg[length];
    
    // uint8_t mac[16];
    size_t mac_len;
    uint32_t hexMac;

    uint8_t* msg = (uint8_t*)data;
    uint32_t msg_len = (uint32_t)sizeof(msg);
    uint8_t m[msg_len + 8];
    
    //return 0xf20f114a;
    //return 0x43b81cd7;
    // return 0xad1943be;
    uint8_t count;
    FILE *file = fopen("../../../config/count.txt", "r");
    if (file != NULL) {
        fscanf(file, "%hhu", &count);
        fclose(file);
        // Use the value of count here
    } else {
        printf("count.txt not found\n");
    }
    printf("count: %hhu\n", count);

    // Print current directory
    char cwd[PATH_MAX];
    if (getcwd(cwd, sizeof(cwd)) != NULL) {
        printf("Current directory: %s\n", cwd);
    } else {
        printf("Failed to get current directory\n");
    }
    
    printf("============In IA_5g128aes_Calculate ==================\n");
    printf("kint: %s\n", kint);
    printf("data: %s\n", data);
    printf("key: ");
    for (int i = 0; i < 16; i++) {
        printf("%02x ", key[i]);
    }
    printf("\n");
    printf("msg_len: %d\n", msg_len);
    printf("msg: ");
    for (int i = 0; i < length; i++) {
        printf("%02x ", msg[i]);
    }
    printf("\n");
    printf("=========================================================\n");
    hexMac = CalculateCMAC(key, count, bearer, direction, msg, length);
    count++;
    file = fopen("../../../config/count.txt", "w");
    if (file != NULL) {
        fprintf(file, "%hhu", count);
        fclose(file);
    } else {
        printf("count.txt not found\n");
    }
    // CalculateCMAC(key, count, bearer, direction, (uint8_t*)data, length);
    return hexMac;
}

/*
    TODO：
    补充case
*/
void secureMessageEncode(struct EncodeBuffer *encodeBuffer, struct SecureNasMessage *secureNasMessage, char *key){
    printf("start printf secureNasMessage\n");
    memset(encodeBuffer->buffer, '\0', MAX_BUFFER_SIZE);
    encodeBuffer->loc = &(encodeBuffer->buffer[0]);
    char *start = encodeBuffer->loc;

    *(encodeBuffer->loc) = secureNasMessage->extendedProtocolDiscriminator;
    (encodeBuffer->loc)++;
    printf("%lx ", *(encodeBuffer->loc - 1));

    char octet = (uint8_t)(secureNasMessage->securityHeaderType);
    *(encodeBuffer->loc) = octet;
    (encodeBuffer->loc)++;
   printf("%lx ", *(encodeBuffer->loc - 1));

    char* messageAuthenticationCodeOctet = encodeBuffer->loc;
    (encodeBuffer->loc)+=4;
    printf("%lx ", *(encodeBuffer->loc - 4));

    *(encodeBuffer->loc) = secureNasMessage->sequenceNumber;
    (encodeBuffer->loc)++;
    printf("%lx \n", *(encodeBuffer->loc - 1));
     
    char* subMessageStart = encodeBuffer->loc - 1;
    switch(secureNasMessage->messageType){
        case SECURITY_MODE_COMMAND:
            messageSecurityCommandEncode(encodeBuffer, (struct MessageSecurityModeCommand*)(secureNasMessage->plainNasMessage));break;
        case REGISTRATION_ACCEPT:
            messageRegistrationAcceptEncode(encodeBuffer, (struct MessageRegistrationAccept*)(secureNasMessage->plainNasMessage));break;
        case PDU_SESSION_ESTABLISHMENT_ACCEPT:
            messagePDUSessionEstablishmentAccept(encodeBuffer,(struct MessageDLNASTransport*)(secureNasMessage->plainNasMessage));break;
        default:
            perror("Error MessageType!\n");break;
    }
    encodeBuffer->len = (uint32_t)(encodeBuffer->loc - start);
    uint32_t subMessageLen = (uint32_t)(encodeBuffer->loc - subMessageStart);

    // 打印从 subMessageStart 起的 subMessageLen 个字节
    printf("-----------------------------------------\n");
    printf("SubMessage Content: ");
    for (uint32_t i = 0; i < subMessageLen; i++) {
        printf("%02x ", (unsigned char)subMessageStart[i]);
    }
    printf("\n");
    printf("subMessageStart: %s\n", subMessageStart);
    printf("key: %s", key);
    printf("\n-----------------------------------------\n");
    
    uint32_t authenticationCode = IA_5g128aes_Calculate(subMessageStart, subMessageLen,key);
    // count++;
    printf("authenticationCode : %lx\n", authenticationCode);
    
    *messageAuthenticationCodeOctet = (uint8_t)((0xFF000000 & authenticationCode) >> 24);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)((0x00FF0000 & authenticationCode) >> 16);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)((0x0000FF00 & authenticationCode) >> 8);
    messageAuthenticationCodeOctet++;

    *messageAuthenticationCodeOctet = (uint8_t)(0x000000FF & authenticationCode);
}