#include "utils.h"


void setOctetString(OCTET_STRING_t *result, const char *buf, int len) {
    if (OCTET_STRING_fromBuf(result, buf, len) != 0) {
        fprintf(stderr, "OCTET_STRING_fromBuf format error\n");
    }
}

void setBitString(BIT_STRING_t *result, const char *buf) {
    if (result->buf != NULL) {
        free(result->buf);
    }
    ssize_t len = strlen(buf);
    result->buf = (uint8_t *) calloc(strlen(buf), 1);
    memcpy(result->buf, buf, strlen(buf));
    result->size = strlen(buf);
    result->bits_unused = 0;
}

int setPlmnIdentity(OCTET_STRING_t *result, const char *MCC, size_t MCCLen, const char *MNC, size_t MNCLen) {
    int i = 0;
    int mnc[3] = {0, 0, 0};
    int mcc[3] = {0, 0, 0};
    uint8_t octet1 = 0;
    uint8_t octet2 = 0;
    uint8_t octet3 = 0;
    for (int i = 0; i < MNCLen; i++) {
        mnc[i] = (int) (MNC[i] - '0');
    }
    for (int i = 0; i < MCCLen; i++) {
        mcc[i] = (int) (MCC[i] - '0');
    }
    if (MNCLen == 3) {
        octet1 = mcc[0];
        octet1 = mcc[1] << 4 | octet1;
        octet2 = mcc[2];
        octet2 = mnc[0] << 4 | octet2;
        octet3 = mnc[1];
        octet3 = mnc[2] << 4 | octet3;
    } else if (MNCLen == 2) {
        octet1 = mcc[0];
        octet1 = mcc[1] << 4 | octet1;
        octet2 = mcc[2];
        octet2 = 15 << 4 | octet2;
        octet3 = mnc[0];
        octet3 = mnc[1] << 4 | octet3;
    } else {
        fprintf(stderr, "MNC error\n");
    }
    uint8_t buffer[3] = {octet1, octet2, octet3};
    if (OCTET_STRING_fromBuf(result, buffer, 3) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf failure\n");
    }
    return 1;
}

int setAmfRegionID(BIT_STRING_t *result, int amfRegionID) {
    result->buf = (uint8_t *) calloc(1, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | amfRegionID;
    result->size = 1;
    result->bits_unused = 0;
    return 1;
}

int setAmfSetID(BIT_STRING_t *result, int amfSetID) {
    result->buf = (uint8_t *) calloc(2, sizeof(uint8_t));
    result->buf[0] = result->buf[0] | (amfSetID >> 2);
    result->buf[1] = (result->buf[1] | (amfSetID & 3)) << 6;
    result->size = 2;
    result->bits_unused = 6;
    return 1;
}

int setAmfPointer(BIT_STRING_t *result, int amfPointer) {
    result->buf = (uint8_t *) calloc(1, sizeof(uint8_t));
    result->buf[0] = (result->buf[0] | amfPointer) << 2;
    result->size = 1;
    result->bits_unused = 2;
    return 1;
}

int setSd(OCTET_STRING_t *result, const char *sd, int sdLen) {
    if (sdLen != 6) {
        fprintf(stderr, "sd length error, should be 6\n");
    }
    uint8_t octet1 = 0;
    uint8_t octet2 = 0;
    uint8_t octet3 = 0;
    int tempSst[6];
    for (int i = 0; i < sdLen; i++) {
        if (sd[i] >= 'a' && sd[i] <= 'f') {
            tempSst[i] = sd[i] - 'a' + 10;
        } else if (sd[i] >= 'A' && sd[i] <= 'F') {
            tempSst[i] = sd[i] - 'A' + 10;
        } else if (sd[i] >= '0' && sd[i] <= '9') {
            tempSst[i] = sd[i] - '0';
        } else {
            fprintf(stderr, "error sd\n");
        }
    }
    octet1 = (tempSst[0] | octet1) << 4;
    octet1 = octet1 | tempSst[1];
    octet2 = (tempSst[2] | octet2) << 4;
    octet2 = octet2 | tempSst[3];
    octet3 = (tempSst[4] | octet3) << 4;
    octet3 = octet3 | tempSst[5];
    uint8_t buffer[3] = {octet1, octet2, octet3};
    if (OCTET_STRING_fromBuf(result, buffer, 3) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf failed\n");
    }
    return 1;
}

int setSst(OCTET_STRING_t *result, const char *sst, int sdLen) {
    if (sdLen != 2) {
        fprintf(stderr, "sst length error, should be 2\n");
    }
    uint8_t octet1 = 0;
    int tempSd[2];
    for (int i = 0; i < sdLen; i++) {
        if (sst[i] >= 'a' && sst[i] <= 'f') {
            tempSd[i] = sst[i] - 'a' + 10;
        } else if (sst[i] >= 'A' && sst[i] <= 'F') {
            tempSd[i] = sst[i] - 'A' + 10;
        } else if (sst[i] >= '0' && sst[i] <= '9') {
            tempSd[i] = sst[i] - '0';
        } else {
            fprintf(stderr, "error sst\n");
        }
    }
    octet1 = (tempSd[0] | octet1) << 4;
    octet1 = octet1 | tempSd[1];
    if (OCTET_STRING_fromBuf(result, &octet1, 1) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf failed\n");
    }
    return 2;
}

int long2INTEGER_t(INTEGER_t *result, int64_t value) {
    if (asn_long2INTEGER(result, value) != 0) {
        if (result->buf != NULL) {
            free(result->buf);
            result->buf = NULL;
        }
        result->size = 0;
    }
}

int setNREncryptionAlgorithms(BIT_STRING_t *result, int NEA1, int NEA2, int NEA3) {
    result->buf = (uint8_t *) calloc(2, sizeof(uint8_t));
    if (NEA1) {
        result->buf[0] = result->buf[0] | 0x80;
    }
    if (NEA2) {
        result->buf[0] = result->buf[0] | 0x40;
    }
    if (NEA3) {
        result->buf[0] = result->buf[0] | 0x20;
    }
    result->size = 2;
    result->bits_unused = 0;
    return 1;
}

int setNRIntegrityProtectionAlgorithms(BIT_STRING_t *result, int NIA1, int NIA2, int NIA3) {
    result->buf = (uint8_t *) calloc(2, sizeof(uint8_t));
    if (NIA1) {
        result->buf[0] = result->buf[0] | 0x80;
    }
    if (NIA2) {
        result->buf[0] = result->buf[0] | 0x40;
    }
    if (NIA3) {
        result->buf[0] = result->buf[0] | 0x20;
    }
    result->size = 2;
    result->bits_unused = 0;
    return 1;
}

int setEUTRAEncryptionAlgorithms(BIT_STRING_t *result, int EEA1, int EEA2, int EEA3) {
    result->buf = (uint8_t *) calloc(2, sizeof(uint8_t));
    if (EEA1) {
        result->buf[0] = result->buf[0] | 0x80;
    }
    if (EEA2) {
        result->buf[0] = result->buf[0] | 0x40;
    }
    if (EEA3) {
        result->buf[0] = result->buf[0] | 0x20;
    }
    result->size = 2;
    result->bits_unused = 0;
    return 1;
}

int setEUTRAIntegrityProtectionAlgorithms(BIT_STRING_t *result, int EIA1, int EIA2, int EIA3) {
    result->buf = (uint8_t *) calloc(2, sizeof(uint8_t));
    if (EIA1) {
        result->buf[0] = result->buf[0] | 0x80;
    }
    if (EIA2) {
        result->buf[0] = result->buf[0] | 0x40;
    }
    if (EIA3) {
        result->buf[0] = result->buf[0] | 0x20;
    }
    result->size = 2;
    result->bits_unused = 0;
    return 1;
}

int setSecurityKey(BIT_STRING_t *result, uint8_t *securitykey) {
    result->buf = (uint8_t *) calloc(32, sizeof(uint8_t));
    for(int i = 0; i < 32; i++) {
        result->buf[i] = securitykey[i];
    }
    result->size = 32;
    result->bits_unused = 0;
    return 1;
}

int setMaskedIMEISV(BIT_STRING_t *result, uint64_t MaskedIMEISV) {
    result->buf = (uint8_t *) calloc(8, sizeof(uint8_t));
    for(int i = 7; i >= 0; i--) {
        result->buf[i] = (MaskedIMEISV & 0xFF);
        MaskedIMEISV = MaskedIMEISV >> 8;
    }
    result->size = 8;
    result->bits_unused = 0;
    return 1;
}

int ipv42BIT_STRING_t(BIT_STRING_t *result, const uint8_t *ipv4) {
    result->buf = (uint8_t *) calloc(4, sizeof(uint8_t));
    for(int i = 0; i < 4; i++) {
        result->buf[i] = ipv4[i];
    }
    result->size = 4;
    result->bits_unused = 0;
    return 1;
}

ngap_PLMNIDENTITY* getPlmnIdentity(OCTET_STRING_t *result){
    int MCCLen = 3;
    int MNCLen;
    char *MCC = (char *)malloc((MCCLen+1) * sizeof(char));
    char *MNC;
    if(result->buf[1] >> 4 == 0x0f){
        MNCLen = 2;
    }else{
        MNCLen = 3;
    }
    MNC = (char *)malloc((MNCLen+1) * sizeof(char));    

    MCC[0] = '0' + (result->buf[0] & 0x0f);
    MCC[1] = '0' + ((result->buf[0] >> 4) & 0x0f);
    MCC[2] = '0' + (result->buf[1] & 0x0f);
    MCC[3] = '\0';

    if(MNCLen == 2){
        MNC[0] = '0' + (result->buf[2] & 0x0f);
        MNC[1] = '0' + ((result->buf[2] >> 4) & 0x0f);
        MNC[2] = '\0';
    }else{
        MNC[0] = '0' + ((result->buf[1] >> 4) & 0x0f);
        MNC[1] = '0' + (result->buf[2] & 0x0f);
        MNC[2] = '0' + ((result->buf[2] >> 4) & 0x0f);
        MNC[3] = '\0';
    }
    ngap_PLMNIDENTITY* x = (ngap_PLMNIDENTITY*)calloc(1,sizeof(ngap_PLMNIDENTITY));
    x->MCC = MCC;
    x->MNC = MNC;
    x->MCCLen = MCCLen;
    x->MNCLen = MNCLen;
    return x;
}

int setTransportLayerAddress(TransportLayerAddress_t *transportLayerAddress, const uint8_t *ipv4) {
    return ipv42BIT_STRING_t(transportLayerAddress, ipv4);
}

int setGTPTEID(OCTET_STRING_t *result, const uint8_t *gtpTEID, int len) {
    if(len != 4) {
        fprintf(stderr, "gtpTEID format error\n");
        return -1;
    }

    if(OCTET_STRING_fromBuf(result, gtpTEID, 4) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf failed");
    }
    return 1;
}

