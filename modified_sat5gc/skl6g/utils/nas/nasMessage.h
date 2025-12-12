#ifndef __NAS_MESSAGE_H__
#define __NAS_MESSAGE_H__

#define MAX_BUFFER_SIZE 65535

#include<stdio.h>
#include<stdint.h>
#include<stdbool.h>

enum ExtendedProtocolDiscriminator{
    MOBILITY_MANAGEMENT_MESSAGES = 0b01111110,
    SESSION_MANAGEMENT_MESSAGES = 0b00101110,
};

enum SecurityHeaderType{
    // Plain NAS Message
    NOT_PROTECTED = 0b0000,

    // Security Protected NAS Message
    INTEGRITY_PROTECTED = 0b0001,
    INTEGRITY_PROTECTED_AND_CIPHERED = 0b0010,
    INTEGRITY_PROTECTED_WITH_NEW_SECURITY_CONTEXT = 0b0011,
    INTEGRITY_PROTECTED_AND_CIPHERED_WITH_NEW_SECURITY_CONTEXT = 0b0100,
};

enum MessageType{
    // 5GS MM(Mobility Management) Message
    REGISTRATION_REQUEST = 0b01000001,
    REGISTRATION_ACCEPT = 0b01000010,
    REGISTRATION_COMPLETE = 0b01000011,
    REGISTRATION_REJECT = 0b01000100,
    DEREGISTRATION_REQUEST_UE_ORIGINATING = 0b01000101,
    DEREGISTRATION_ACCEPT_UE_ORIGINATING = 0b01000110,
    DEREGISTRATION_REQUEST_UE_TERMINATED = 0b01000111,
    DEREGISTRATION_ACCEPT_UE_TERMINATED = 0b01001000,

    SERVICE_REQUEST = 0b01001100,
    SERVICE_REJECT = 0b01001101,
    SERVICE_ACCEPT = 0b01001110,
    CONTROL_PLANE_SERVICE_REQUEST = 0b01001111,

    NETWORK_SLICE_SPECIFIC_AUTHENTICATION_COMMAND = 0b01010000,
    NETWORK_SLICE_SPECIFIC_AUTHENTICATION_COMPLETE = 0b01010001,
    NETWORK_SLICE_SPECIFIC_AUTHENTICATION_RESULT = 0b01010010,
    CONFIGURATION_UPDATE_COMMAND = 0b01010100,
    CONFIGURATION_UPDATE_COMPLETE = 0b01010101,
    AUTHENTICATION_REQUEST = 0b01010110,
    AUTHENTICATION_RESPONSE = 0b01010111,
    AUTHENTICATION_REJECT = 0b01011000,
    AUTHENTICATION_FAILURE = 0b01011001,
    AUTHENTICATION_RESULT = 0b01011010,
    IDENTITY_REQUEST = 0b01011011,
    IDENTITY_RESPONSE = 0b01011100,
    SECURITY_MODE_COMMAND = 0b01011101,
    SECURITY_MODE_COMPLETE = 0b01011110,
    SECURITY_MODE_REJECT = 0b01011111,

    FIVEG_MM_STATUS = 0b01100100,
    NOTIFICATION = 0b01100101,
    NOTIFICATION_RESPONSE = 0b01100110,
    UL_NAS_TRANSPORT = 0b01100111,
    DL_NAS_TRANSPORT = 0b01101000,


    // 5GS SM(Session Management) Message
    PDU_SESSION_ESTABLISHMENT_REQUEST = 0b11000001,
    PDU_SESSION_ESTABLISHMENT_ACCEPT = 0b11000010,
    PDU_SESSION_ESTABLISHMENT_REJECT = 0b11000011,

    PDU_SESSION_AUTHENTICATION_COMMAND = 0b11000101,
    PDU_SESSION_AUTHENTICATION_COMPLETE = 0b11000110,
    PDU_SESSION_AUTHENTICATION_RESULT = 0b11000111,

    PDU_SESSION_MODIFICATION_REQUEST = 0b11001001,
    PDU_SESSION_MODIFICATION_REJECT = 0b11001010,
    PDU_SESSION_MODIFICATION_COMMAND = 0b11001011,
    PDU_SESSION_MODIFICATION_COMPLETE = 0b11001100,
    PDU_SESSION_MODIFICATION_COMMAND_REJECT = 0b11001101,

    PDU_SESSION_RELEASE_REQUEST = 0b11010001,
    PDU_SESSION_RELEASE_REJECT = 0b11010010,
    PDU_SESSION_RELEASE_COMMAND = 0b11010011,
    PDU_SESSION_RELEASE_COMPLETE = 0b11010100,

    FIVEG_SM_STATUS = 0b11010110,
};

// 不同业务下可能会有部分IEI重合，暂时先按业务分，需要解决啥新增啥，到期统一整理
// 部分IE不存在信元Id，如Registration Type, NAS Key Set Identifier等，暂不放在此处处理
enum NasInformationElementId{
    // Registration Request
    FIVEG_MM_CAPABILITY = 0x10,
    UE_SECUTIRY_CAPABILITY = 0x2E,
    REQUESTED_NSSAI = 0x2F,
    FIVEGS_UPDATE_TYPE = 0x53,

    // Authentication Request
    AUTHENTICATION_PARAMETER_RAND = 0x21,
    AUTHENTICATION_PARAMETER_AUTN = 0x20,
    EAP_MESSAGE = 0x78,

    // Authentication Response
    AUTHENTICATION_RESPONSE_PARAMETER = 0x2D,

    // Security Mode Command
    /* Short ! */
    IMEISV_REQUEST = 0x0E,
    EPS_NAS_SECURITY_ALGORITHMS = 0x57,
    ADDITIONAL_5G_SECURITY_INFORMATION = 0x36,
    MT_ABBA = 0x38,

    // Security Mode Complete
    FIVEGS_MOBILE_IDENTITY = 0x77,
    NAS_MESSAGE_CONTAINER = 0x71,

    // Registration Accept
    FIVEGS_TRACKING_AREA_IDENTITY_LIST = 0x54,
    ALLOWED_NSSAI = 0x15,
    T3512_VALUE = 0x5E,
    T3502_VALUE = 0x16,

    // Registration Complete

    // UL NAS Transport
    PDU_SESSION_ID = 0x12,
    /* Short ! */
    REQUESRT_TYPE = 0x80,
    S_NSSAI = 0x22,
    DNN = 0x25,

    // PDU Session Establishment Request
    /* Short ! */
    PDU_SESSION_TYPE = 0x90,
    /* Short ! */
    SSC_MODE = 0xA0,
    FIVEG_SM_CAPABILITY = 0x28,
    EXTENDED_PROTOCOL_CONFIGURATION_OPTIONS = 0x7B,

    // DL NAS Transport
    // PDU_SESSION_ID = 0x12,

    // PDU Session Establishment accept
    FIVEG_SM_CAUSE = 0x59,
    PDU_ADDRESS = 0x29,
    // S_NSSAI = 0x22,
    AUTHORIZED_QOS_FLOW_DESCRIPTIONS = 0x79,
    // EXTENDED_PROTOCOL_CONFIGURATION_OPTIONS = 0x7B,
    // DNN = 0x25,

};

enum FiveG_MMCause{
    MMC_ILLEGAL_UE = 0b00000011,
    MMC_PEI_NOT_ACCEPTED = 0b00000101,
    MMC_ILLEGAL_ME = 0b00000110,
    MMC_FIVEGS_SERVICES_NOT_ALLOWED = 0b00000111,
    MMC_UE_IDENTITY_CANNOT_BE_DERIVED_FROM_NETWORK = 0b00001001,
    MMC_IMPLICITY_DEREGISTERED = 0b00001010,
    MMC_PLMN_NOT_ALLOWED = 0b00001011,
    MMC_TRACKING_AREA_NOT_ALLOWED = 0b00001100,
    MMC_ROAMING_NOT_ALLOWED_IN_TA = 0b00001101,
    MMC_NO_SUITIBLE_CELLS_IN_TA = 0b00001111,
    MMC_MAC_FAILURE = 0b00010100,
    MMC_SYNCH_FAILURE = 0b00010101,
    MMC_CONGESTION = 0b00010110,
    MMC_UE_SECURITY_CAP_MISMATCH = 0b00010111,
    MMC_SECURITY_MODE_REJECTED_UNSPECIFIED = 0b00011000,
    MMC_NON_5G_AUTHENTICATION_UNACCEPTABLE = 0b00011010,
    MMC_N1_MODE_NOT_ALLOWED = 0b00011011,
    MMC_RESTRICTED_SERVICE_AREA = 0b00011100,
    MMC_REDIRECTION_TO_EPC_REQUIRED = 0b00011111,
    MMC_LADN_NOT_AVAILABLE = 0b00101011,
    MMC_NO_NETWORK_SLICES_AVAILABLE = 0b00111110,
    MMC_MAX_PDU_SESSIONS_REACHED = 0b01000001,
    MMC_INSUFFICIENT_RESOURCES_FOR_SLICE_AND_DNN = 0b01000011,
    MMC_INSUFFICIENT_RESOURCES_FOR_SLICE = 0b01000101,
    MMC_NGKSI_ALREADY_IN_USE = 0b01000111,
    MMC_NON_3GPP_ACCESS_TO_CN_NOT_ALLOWED = 0b01001000,
    MMC_SERVING_NETWORK_NOT_AUTHORIZED = 0b01001001,
    MMC_TEMPORARILY_NOT_ALLOWED_FOR_SNPN = 0b01001010,
    MMC_PERMANENTLY_NOT_ALLOWED_FOR_SNPN = 0b01001011,

    // Not Authorized for this CAG or only Authorized for CAG cells only
    MMC_CAG_AUTHORIZATION_ERROR = 0b01001100,
    MMC_WIRELESS_ACCESS_AREA_NOT_ALLOWED = 0b01001101,
    MMC_PAYLOAD_NOT_FORWARDED = 0b01011010,
    MMC_DNN_NOT_SUPPORTED_OR_NOT_SUBSCRIBED = 0b01011011,
    MMC_INSUFFICIENT_USER_PLANE_RESOURCES = 0b01011100,
    MMC_SEMANTICALLY_INCORRECT_MESSAGE = 0b01011111,
    MMC_INVALID_MANDATORY_INFORMATION = 0b01100000,
    MMC_MESSAGE_TYPE_NON_EXISTENT_OR_NOT_IMPLEMENTED = 0b01100001,
    MMC_MESSAGE_TYPE_NOT_COMPATIBLE_WITH_PROTOCOL_STATE = 0b01100010,
    MMC_INFORMATION_ELEMENT_NON_EXISTENT_OR_NOT_IMPLEMENTED = 0b01100011,
    MMC_CONDITIONAL_IE_ERROR = 0b01100100,
    MMC_MESSAGE_NOT_COMPATIBLE_WITH_PROTOCOL_STATE = 0b01100101,
    MMC_UNSPECIFIED_PROTOCOL_ERROR = 0b01101111,
};


enum FiveG_SMCause{
    SMC_OPERATOR_DETERMINED_BARRING = 0b00001000,
    SMC_INSUFFICIENT_RESOURCES = 0b00011010,
    SMC_MISSING_OR_UNKNOWN_DNN = 0b00011011,
    SMC_UNKNOWN_PDU_SESSION_TYPE = 0b00011100,
    SMC_USER_AUTHENTICATION_OR_AUTHORIZATION_FAILED = 0b00011101,
    SMC_REQUEST_REJECTED_UNSPECIFIED = 0b00011111,
    SMC_SERVICE_OPTION_NOT_SUPPORTED = 0b00100000,
    SMC_REQUESTED_SERVICE_OPTION_NOT_SUBSCRIBED = 0b00100001,
    SMC_PTI_ALREADY_IN_USE = 0b00100011,
    SMC_REGULAR_DEACTIVATION = 0b00100100,
    SMC_NETWORK_FAILURE = 0b00100110,
    SMC_REACTIVATION_REQUESTED = 0b00100111,

    SMC_SEMANTIC_ERROR_IN_TFT_OPERATION = 0b00101001,
    SMC_SYNTACTICAL_ERROR_IN_TFT_OPERATION = 0b00101010,


    SMC_INVALID_PDU_SESSION_IDENTITY = 0b00101011,
    SMC_SEMANTIC_ERRORS_IN_PACKET_FILTERS = 0b00101100,
    SMC_SYNTACTICAL_ERROR_IN_PACKET_FILTERS = 0b00101101,
    SMC_OUT_OF_LADN_SERVICE_AREA = 0b00100110,
    SMC_PTI_MISMATCH = 0b00101111,
    SMC_PDU_SESSION_TYPE_IPV4_ONLY_ALLOWED = 0b00110010,
    SMC_PDU_SESSION_TYPE_IPV6_ONLY_ALLOWED = 0b00110011,
    SMC_PDU_SESSION_DOES_NOT_EXIST = 0b00110110,

    SMC_PDU_SESSION_TYPE_IPV4V6_ONLY_ALLOWED = 0b00111001,
    SMC_PDU_SESSION_TYPE_UNSTRUCTURED_ONLY_ALLOWED = 0b00111010,
    SMC_UNSUPPORTED_5QI_VALUE = 0b00111011,
    SMC_PDU_SESSION_TYPE_ETHERNET_ONLY_ALLOWED = 0b00111101,

    SMC_INSUFFICIENT_RESOURCES_FOR_SLICE_AND_DNN = 0b01000011,
    SMC_NOT_SUPPORTED_SSC_MODE = 0b01000100,
    SMC_INSUFFICIENT_RESOURCES_FOR_SLICE = 0b01000101,
    SMC_MISSING_OR_UNKNOWN_DNN_IN_SLICE = 0b01000110,
    SMC_INVALID_PTI_VALUE = 0b01010001,
    SMC_MAXIMUM_DATA_RATE_PER_UE_FOR_USER_PLANE_INTEGRITY_PROTECTION_IS_TOO_LOW = 0b01010010,
    SMC_SEMANTIC_ERROR_IN_QOS_OPERATION = 0b01010011,
    SMC_SYNTACTICAL_ERROR_IN_QOS_OPERATION = 0b01010100,

    SMC_INVALID_MAPPED_EPS_BEARER_IDENTITY = 0b01010101,
    SMC_SEMANTICALLY_INCORRECT_MESSAGE = 0b01011111,
    SMC_INVALID_MANDATORY_INFORMATION = 0b01100000,
    SMC_MESSAGE_TYPE_NON_EXISTENT_OR_NOT_IMPLEMENTED = 0b01100001,
    SMC_MESSAGE_TYPE_NOT_COMPATIBLE_WITH_PROTOCOL_STATE = 0b01100010,
    SMC_INFORMATION_ELEMENT_NON_EXISTENT_OR_NOT_IMPLEMENTED = 0b01100011,
    SMC_CONDITIONAL_IE_ERROR = 0b01100100,
    SMC_MESSAGE_NOT_COMPATIBLE_WITH_THE_PROTOCOL_STATE = 0b01100101,
    SMC_PROTOCOL_ERROR_UNSPECIFIED = 0b01101111,

};


struct PlainNasMessageCommon{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    enum SecurityHeaderType securityHeaderType;
    
    enum MessageType messageType;
    struct SimpleIEorContainer *IEs;
};


struct SecureNasMessage{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    enum SecurityHeaderType securityHeaderType;
    
    uint32_t messageAuthenticationCode;
    uint8_t sequenceNumber;

    enum MessageType messageType;
    void *plainNasMessage;
};

// TV & TLV & TLV-E
struct SimpleIEorContainer
{
    uint8_t informationElementId;
    uint8_t IElength;

    uint8_t *IEvalue;
    void *complexIEContainer;
};

// Registration Request

enum SupiFormat{
    IMSI = 0b000,
    NETWORK_SPECIFIC_IDENTIFIER = 0b001,
    GCI = 0b010,
    GLI = 0b011,
};

enum TypeIdentity{
    NO_IDENTITY = 0b000,
    SUCI = 0b001,
    FIVEG_GUTI = 0b010,
    IMEI = 0b011,
    FIVEG_S_TMSI = 0b100,
    IMEI_SV = 0b101,
    MAC_ADDRESS = 0b110,
    EUI_64 = 0b111,
};

enum SMSStatus{
    SMS_ALLOWED = 0b1,
    SMS_NOT_ALLOWED = 0b0,
};

enum ProtectionSchemeIdentity{
    NULL_SCHEME = 0b0000,
    ECIES_SCHEME_PROFILE_A = 0b0001,
    ECIES_SCHEME_PROFILE_B = 0b0010,
};


enum FiveGSTrackingAreaIdentityListElementType{
    NON_CONSECUTIVE_TAC_LIST_FOR_ONE_PLMN_OR_SNPN = 0b00,
    CONSECUTIVE_TAC_LISTlist_FOR_ONE_PLMN_OR_SNPN = 0b01,
    TAC_LIST_FOR_DIFFERENT_PLMN = 0b10,
};

enum PduSessionTypeValue{
    IPV4 = 0b001,
    IPV6 = 0b010,
    IPV4V6 = 0b011,
    UNSTRUCTRED = 0b100,
    ETHERNET = 0b101,
    //RESERVED = 0b111,
};
//SSCModeValue其余三个未定义，100，101，111依次定义为SSC1、2、3
enum SSCModeValue{
    SSC1 = 0b001,
    SSC2 = 0b010,
    SSC3 = 0b011,
};

struct FiveGSMobileIdentity
{
    uint8_t ieId;
    uint8_t *length;

    enum SupiFormat supiFormat;
    enum TypeIdentity typeIdentity;

    uint16_t mcc;
    uint16_t mnc;

    uint16_t routingIndicator;
    enum ProtectionSchemeIdentity protectionSchemeId;
    uint8_t homeNetworkPKI;

    uint8_t amfRegionID;
    uint16_t amfSetID;
    uint8_t amfPointer;

    uint32_t fivegTMSI;
    
    /*
    *   MSIN:Mobile Subscriber Identification Number 9-10位，其结构如下：
    *   CC+M0M1M2M3+ABCD
    */
    uint64_t MSIN;
};


struct FiveGMMCapability{

    uint8_t ieId;
    uint8_t *length;

    // SGC | 5G-IPHC-CP CIoT | N3 data | 5G-CP CIoT | RestrictEC | LPP | HO attach | S1 mode
    uint8_t capabilitySet1;
    // RACS | NSSAA | 5G-LCS | V2XCNPC5 | V2XCEPC5 | V2X | 5G-UP CIoT | 5GSRVCC
    uint8_t capabilitySet2;
    // 0 | 0 | 0 | 0 | 5G-EHC-CP CIoT | multipleUP | WUSA | CAG
    uint8_t capabilitySet3;
};


struct UESecurityCapability{
    uint8_t ieId;
    uint8_t *length;
 
    // 5G-EA0	128-5G-EA1	128-5G-EA2	128-5G-EA3	5G-EA4	5G-EA5	5G-EA6	5G-EA7
    uint8_t capabilitySet1;   
    // 5G-IA0	128-5G-IA1	128-5G-IA2	128-5G-IA3	5G-IA4	5G-IA5	5G-IA6	5G-IA7
    uint8_t capabilitySet2;
    // EEA0	128-EEA1	128-EEA2	128-EEA3	EEA4	EEA5	EEA6	EEA7
    uint8_t capabilitySet3;
    // EIA0	128-EIA1	128-EIA2	128-EIA3	EIA4	EIA5	EIA6	EIA7
    uint8_t capabilitySet4;
};

// 写的不准确，准确来说是一组SET
struct NSSAI{
    uint8_t ieId;
    uint8_t *length;

    uint32_t SSNASI;
    uint8_t S_length;
};

struct FiveGSUpdateType{
    uint8_t ieId;
    uint8_t *length;
    // Spare	Spare	EPS-PNB-CIoT	5GS-PNB-CIoT	NG-RAN-RCU	SMS requested
    uint8_t typeSet;
};

struct ABBA{
    uint8_t ieId;
    uint8_t *length;
    uint16_t abba;
};

struct AuthenticationParameterRAND{
    uint8_t ieId;
    uint64_t rand1;
    uint64_t rand2;
};

struct AuthenticationParameterAUTN{
    uint8_t ieId;
    uint8_t *length;
    uint64_t sqnXorAk;
    uint16_t amf;
    uint64_t mac;
};

struct EAPMessage{

};

// NAS security algorithms
struct NasSecurityAlgorithms{
    uint8_t ieId;

    uint8_t caAlgorithm;
    uint8_t iaAlgorithm;
};

// IMEISV request
struct IMEISVRequest{
    uint8_t ieId;
    uint8_t requestContent;
};
    
// Additional 5G security information
struct Additional5gSecurityInformation{
    uint8_t ieId;
    uint8_t *length;
    uint8_t RinmrAndHdp;
};

// Extended protocol discriminator
// Security header type
// Spare half octet
// Message type
// 5GS registration result

// 5GS mobile identity
// 5GS tracking area identity list
// NSSAI
// GPRS timer 3
// GPRS timer 2
struct FiveGSRegistrationResult{
    uint8_t ieId;
    uint8_t *length;

// Spare | Spare | Spare | Emergency registered | 
// NSSAA Performed | SMS allowed | 5GS registration result value
    enum SMSStatus smsstatus;
    uint8_t resultVal;
};

struct GPRSTimer2{
    uint8_t ieId;
    uint8_t *length;

    uint8_t val;
};

struct GPRSTimer3{

    uint8_t ieId;
    uint8_t *length;

    // 0 0 0 value is incremented in multiples of 10 minutes 
    // 0 0 1 value is incremented in multiples of 1 hour 
    // 0 1 0 value is incremented in multiples of 10 hours
    // 0 1 1 value is incremented in multiples of 2 seconds
    // 1 0 0 value is incremented in multiples of 30 seconds
    // 1 0 1 value is incremented in multiples of 1 minute
    // 1 1 0 value is incremented in multiples of 320 hours (NOTE 1)
    uint8_t unit;
    uint8_t val;
};

struct FiveGSTrackingAreaIdentityList{
    uint8_t ieId;
    uint8_t *length;

    // Spare | bit 7&6 - element type
    enum FiveGSTrackingAreaIdentityListElementType listElementType;
    // bit 5-1 number of elements, 5 bits in total
    uint8_t elementNum;

    uint32_t mcc;
    uint32_t mnc;
    uint32_t tai;
};

enum Segeretion{
    SEGERETION_NOT_REQUESTED = 0b0,
    SEGERETION_REQUESTED = 0b1,
};
enum QFI{
    NO_QoS_FLOW_IDENTIFIER_ASSIGNED = 0b000000,
    QFI1 = 0b000001,
    QFI2 = 0b000010,
    QFI3 = 0b000011,
    QFI4 = 0b000100,
    QFI5 = 0b000101,
    QFI6 = 0b000110,
    QFI7 = 0b000111,
    QFI8 = 0b001000,
    QFI9 = 0b001001,
    QFI10 = 0b001010,
    QFI11 = 0b001011,
    QFI12 = 0b001100,
    QFI13 = 0b001101,
    QFI14 = 0b001110,
    QFI15 = 0b001111,
    QFI16 = 0b010000,
    QFI17 = 0b010001,
    QFI18 = 0b010010,
    QFI19 = 0b010011,
    QFI20 = 0b010100,
    QFI21 = 0b010101,
    QFI22 = 0b010110,
    QFI23 = 0b010111,
    QFI24 = 0b011000,
    QFI25 = 0b011001,
    QFI26 = 0b011010,
    QFI27 = 0b011011,
    QFI28 = 0b011100,
    QFI29 = 0b011101,
    QFI30 = 0b011110,
    QFI31 = 0b011111,
    QFI32 = 0b100000,
    QFI33 = 0b100001,
    QFI34 = 0b100010,
    QFI35 = 0b100011,
    QFI36 = 0b100100,
    QFI37 = 0b100101,
    QFI38 = 0b100110,
    QFI39 = 0b100111,
    QFI40 = 0b101000,
    QFI41 = 0b101001,
    QFI42 = 0b101010,
    QFI43 = 0b101011,
    QFI44 = 0b101100,
    QFI45 = 0b101101,
    QFI46 = 0b101110,
    QFI47 = 0b101111,
    QFI48 = 0b110000,
    QFI49 = 0b110001,
    QFI50 = 0b110010,
    QFI51 = 0b110011,
    QFI52 = 0b110100,
    QFI53 = 0b110101,
    QFI54 = 0b110110,
    QFI55 = 0b110111,
    QFI56 = 0b111000,
    QFI57 = 0b111001,
    QFI58 = 0b111010,
    QFI59 = 0b111011,
    QFI60 = 0b111100,
    QFI61 = 0b111101,
    QFI62 = 0b111110,
    QFI63 = 0b111111,
};
enum DQR{
    NOT_THE_DEFAULT_QoS_RULE = 0b0,
    THE_DEFAULT_QoS_RULE = 0b1,
};
enum RuleOperationCode{
    //RESERVED = 0b000,
    RULE_OPERATION_CODE_RESERVED = 0b000,
    CREATE_NEW_QoS_RULE = 0b001,
    DELETE_EXISTING_QoS_RULE = 0b010,
    MODIFY_EXISTING_QoS_RULE_AND_ADD_PACKET_FILTERS = 0b011,
    MODIFY_EXISTING_QoS_RULE_AND_REPLACE_PACKET_FILTERS = 0b100,
    MODIFY_EXISTING_QoS_RULE_AND_DELETE_PACKET_FILTERS = 0b101,
    MODIFY_EXISTING_QoS_RULE_WITHOUT_MODIFYING_PACKET_FILTERS = 0b110,
    //RESERVED = 0b111,
};
enum OperationCode{
    CREATE_NEW_QoS_FLOW_DESCRIPTION = 0b001,
    DELETE_EXISTING_QoS_FLOW_DESCRIPTION = 0b010,
    MODIFY_EXISTING_QoS_FLOW_DESCRIPTION = 0b011,
};
enum PacketFilterDirection{
    //RESERVED = 0b00,
    PACKET_FILTER_DIRECTION_RESERVED = 0b00,
    DOWNLINK_ONLY = 0b01,
    UPLINK_ONLY = 0b10,
    BIDIRECTIONAL = 0b11,
};
enum PacketFilterComponent{
    MATCH_ALL_TYPE = 0b00000001,
    IPV4_REMOTE_ADDRESS_TYPE = 0b00010000,
    IPV4_LOCAL_ADDRESS_TYPE = 0b00010001,
    IPV6_REMOTE_ADDRESS_LENGTH_TYPE = 0b00100001,
    IPV6_LOCAL_ADDRESS_LENGTH_TYPE = 0b00100011,
    PROTOCOL_IDENTIFIER_HEADER_TYPE = 0b00110000,
    SINGLE_LOCAL_PORT_TYPE = 0b01000000,
    LOCAL_PORT_RANGE_TYPE = 0b01000001,
    SINGLE_REMOTE_PORT_TYPE = 0b01010000,
    REMOTE_PORT_RANGE_TYPE = 0b01010001,
    SECURITY_PARAMETER_INDEX_TYPE = 0b01100000,
    TYPE_OF_SERVICE_CLASS_TYPE = 0b01110000,
    FLOW_LABEL_TYPE = 0b10000000,
    DESTINATION_MAC_ASSRESS_TYPE = 0b10000001,
    SOURCE_MAC_ADDRESS_TYPE = 0b10000010,
    QC_TAG_VID_TYPE = 0b10000011,
    OS_TAG_VID_TYPE = 0b10000100,
    QC_TAG_PCP_TYPE = 0b10000101,
    QS_TAG_PCP_TYPE = 0b10000110,
    ETHERTYPE_TYPE = 0b10000111, 
};
enum UNITforAMBR{
    VALUE_IS_NOT_USED = 0b00000000,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1KBPS = 0b00000001,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_4KBPS = 0b00000010,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_16KBPS = 0b00000011,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_64KBPS = 0b00000100,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_256KBPS = 0b00000101,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1MBPS = 0b00000110,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_4MBPS = 0b00000111,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_16MBPS = 0b00001000,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_64MBPS = 0b00001001,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_256MBPS = 0b00001010,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1GBPS = 0b00001011,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_4GBPS = 0b00001100,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_16GBPS = 0b00001101,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_64GBPS = 0b00001110,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_256GBPS = 0b00001111,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1TBPS = 0b00010000,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_4TBPS = 0b00010001,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_16TBPS = 0b00010010,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_64TBPS = 0b00010011,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_256TBPS = 0b00010100,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_1PBPS = 0b00010101,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_4PBPS = 0b00010110,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_16PBPS = 0b00010111,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_64PBPS = 0b00011000,
    VALUE_IS_INCREMENTED_IN_MULTIPLES_OF_256PBPS = 0b00011001,
};
enum LengthOfSNNASI{
    SST = 0b00000001,
    SST_AND_MAPPED_HPLMN_SST = 0b00000010,
    SST_AND_SD = 0b00000100,
    SST_AND_SD_AND_MAPPED_HPLMN_SST = 0b00000101,
    SST_AND_SD_AND_MAPPED_HPLMN_SST_SD = 0b00001000,
};
enum EValue{
    RESERVED_IN_CREATE_AND_DELETE_OR_EXTENSION_IN_MODIFY = 0b0,
    INCLUDED_OR_NOT_INCLUDED_IN_CREATE_AND_DELETE_OR_REPLACEMENT_IN_MODIFY = 0b1,
};
enum PayloadContainerType{
    N1_SM_INFORMATION = 0b0001,
    SMS = 0b0010,
    LTE_POSITIONING_PROTOCOL_MESSAGE_CONTAINER = 0b0011,
    SOR_TRANSPARENT_CONTAINER = 0b0100,
    UE_POLICY_CONTAINER = 0b0101,
    UE_PARAMETERS_UPDATE_TRANSPARENT_CONTAINER = 0b0110,
    MULTIPLE_PAYLOADS = 0b1111,

};
struct PacketFilter{
    enum PacketFilterDirection packetFilterDirection;
    uint8_t packetFilterIdentifier;
    uint8_t length;
    enum PacketFilterComponent packetFilterComponent;
};
struct AuthorizedQoSRules
{
    uint8_t length;
    struct QoSRules *qosRules;
};

struct QoSRules{
    //u=m+2类型
    uint8_t qosRuleIdentifier;
    uint8_t length;
    enum RuleOperationCode ruleOperationCode;
    enum DQR dqr;
    uint8_t numberPacketFilters;
    struct PacketFilter *packetfilter;
    uint8_t QoSRulePrecedence;
    enum Segeretion segeretion;
    enum QFI qfi;
};

struct SessionAMBR{
    uint8_t sessionAMBRIEI;
    uint8_t length;
    enum UNITforAMBR unitDownlink;
    uint16_t sessionAMBRDownlink;
    enum UNITforAMBR unitUplink;
    uint16_t sessionAMBRUplink;
};
//5GS_CAUSE
struct FiveGSMCause{
    uint8_t fiveGSMCIEI;
    enum FiveG_SMCause fiveG_SMCause;
};

//PDU Address
struct PDUAddress{
    uint8_t pduAddressIEI;
    uint8_t length;
    enum PduSessionTypeValue pduSessionType;
    uint32_t pduAddressInformation;
};

//S-NSSAI
struct SNSSAI{
    uint8_t snssaiIEI;
    uint8_t lengthofSNNASI;
    uint32_t sstValue;
   
};
struct ParameterList{
    uint8_t parameterIdentifier;
    uint8_t length;
    uint8_t *parameterContent;
};
struct QoSFlowDescriptionUnit{
    enum QFI qfi;
    enum OperationCode operationcode;
    enum EValue evalue;
    uint8_t parameterNumber;
    struct ParameterList *parameterList;
};
struct QoSFlowDescription{
    uint8_t qosFlowDescriptionIEI;
    uint16_t length;
    struct QoSFlowDescriptionUnit *qosFlowDescriptionUnit;
};

//不准确，需要参考24.008
enum ConfigurationProtocol{
    FOR_USE_WITH_IP = 0b000,
    FOR_USE_WITH_OSP = 0b001,
};
struct ExtendedProtocolConfigurationOptions{
    uint8_t IEI;
    uint16_t length;
    enum ConfigurationProtocol configurationProtocol;
    uint16_t protocolID;
    uint8_t idLength;
    uint32_t idContent;
};

struct DNN{
    uint8_t DNNIEI;
    uint8_t DNNLength;
    uint64_t DNNValue;
    uint8_t DNNValueLast;
};

struct PayloadContainer
{
    uint8_t IEI;
    uint8_t length;
    struct MessagePDUSessionEstablishmentAccept *containerPDUSessionEstablishmentAccept;
};
struct PDUSessionIdentity{
    uint8_t PDUSessionIEI;
    uint8_t PDUSessionValue;
};
struct PDUSessionType{
    uint8_t pduSessionTypeIEI;
    enum PduSessionTypeValue pduSessionTypeValue;
};


struct MessageDLNASTransport
{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    enum SecurityHeaderType securityHeaderType;
    enum MessageType messageType;
    enum PayloadContainerType payloadContainerType;
    struct PayloadContainer *payloadContainer;
    struct PDUSessionIdentity *pduSessionIdentity;
};

struct MessagePDUSessionEstablishmentAccept{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    
    uint8_t pduSessionID;
    uint8_t pti;
    enum MessageType messageType;
    enum SSCModeValue sscModeValue;

    struct PDUSessionType *pduSessionType;
    struct AuthorizedQoSRules *authorizedQoSRules;
    struct SessionAMBR *sessionAMBR;
    struct FiveGSMCause *fivegsmcause;
    struct PDUAddress *pduAddress;
    struct SNSSAI *snssai;
    struct QoSFlowDescription *qosFlowDescription;
    struct ExtendedProtocolConfigurationOptions *protocolConfigurationOptions;
    struct DNN *dnn;
};

struct MessageRegistrationRequest{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    enum SecurityHeaderType securityHeaderType;
    enum MessageType messageType;

    uint8_t fiveGSRegistrationType;
    uint8_t ngKSI;
    
    struct FiveGSMobileIdentity *fivegsMobileId;
    struct FiveGMMCapability *fiveGMMCapability;
    struct UESecurityCapability *ueSecurityCapability;
    struct NSSAI *requestedNSSAI;
    struct FiveGSUpdateType *fiveGSUpdateType;
};


    // FIVEG_MM_CAPABILITY = 0x10,
    // UE_SECUTIRY_CAPABILITY = 0x2E,
    // REQUESTED_NSSAI = 0x2F,
    // FIVEGS_UPDATE_TYPE = 0x53,

struct MessageAuthenticationRequest{
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;
    enum SecurityHeaderType securityHeaderType;
    enum MessageType messageType;

    uint8_t ngKSI;
    struct ABBA *abba;

    struct AuthenticationParameterRAND *authenticationParameterRAND;
    struct AuthenticationParameterAUTN *authenticationParameterAUTN;
    struct EAPMessage *eapMessage;
};


struct MessageSecurityModeCommand{
    // Extended protocol discriminator
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;

    // Security header type
    enum SecurityHeaderType securityHeaderType;

    // Spare half octet
    // Message type
    enum MessageType messageType;

    // NAS security algorithms
    struct NasSecurityAlgorithms *selectedNasSecurityAlgorithm;

    // NAS key set identifier
    uint8_t ngSKI;


    // Spare half octet
    // UE security capability
    struct UESecurityCapability *replayedUESecurityCapability;

    // IMEISV request
    struct IMEISVRequest *imeisvRequest;

    // Additional 5G security information
    struct Additional5gSecurityInformation *additional5gSecurityInformation;


    // EPS NAS security algorithms
    // EAP message
    // ABBA
    // S1 UE security capability
};


struct MessageRegistrationAccept{
    // Extended protocol discriminator
    enum ExtendedProtocolDiscriminator extendedProtocolDiscriminator;

    // Security header type
    enum SecurityHeaderType securityHeaderType;

    // Spare half octet
    // Message type
    enum MessageType messageType;

    struct FiveGSRegistrationResult *fiveGSRegistrationResult;
    
    struct FiveGSMobileIdentity *fiveG_GUTI;

    struct FiveGSTrackingAreaIdentityList *TAIlist;

    struct NSSAI *selecedNSSAI;

    struct GPRSTimer2 *T3502;
    struct GPRSTimer2 *T3512;
};


struct EncodeBuffer
{
    char buffer[MAX_BUFFER_SIZE];
    char* loc;
    uint32_t len;
};


struct DecodeStruct{
    uint8_t extendedProtocolDiscriminator;
    uint8_t securityHeader;
    uint8_t seqNum;
    uint8_t messageType;

    struct ParamRegistrationRequest *paramRegistrationRequest;
    struct ParamAuthenticationResponse *paramAuthenticationResponse;
    struct ParamSecureModeComplete *paramSecureModeComplete;
    struct ParamRegistrationComplete *paramRegistrationComplete;
    struct ParamULNasTransport *paramULNasTransport;
    struct ParamPDUSessionEstablishmentRequst *paramPDUSessionEstablishmentRequst;
};


struct ParamRegistrationRequest{
    uint8_t extendedProtocolDiscriminator;
    uint8_t messageType;

    uint8_t fiveGSRegistrationType;
    uint8_t ngKSI;
    
    // struct FiveGSMobileIdentity *fivegsMobileId; 这里似乎有问题，suciFormat? SchemeOutput?
    uint8_t supiFormat;
    uint8_t identityType;
    uint32_t mcc;
    uint32_t mnc;
    uint64_t MSIN;
    uint64_t imeiSV;

    uint32_t routingIndicator;
    uint8_t protectionSchemeId;
    uint8_t homeNetworkPKI;

    // struct FiveGMMCapability *fiveGMMCapability
    uint8_t mmCapabilityNum;
    uint8_t mmCapabilitySet1;
    uint8_t mmCapabilitySet2;
    uint8_t mmCapabilitySet3;

    // struct UESecurityCapability *ueSecurityCapability;
    uint8_t ueSecurityCapabilityNum;
    uint8_t ueSecurityCapabilitySet1;
    uint8_t ueSecurityCapabilitySet2;
    uint8_t ueSecurityCapabilitySet3;
    uint8_t ueSecurityCapabilitySet4;


    // struct NSSAI *requestedNSSAI;
    uint8_t SST;
    uint32_t SD;

    // struct FiveGSUpdateType *fiveGSUpdateType;
    uint8_t typeSet;
};

struct ParamAuthenticationResponse{
    // 24d63ca4b368300f8f731601042cb439
    uint8_t extendedProtocolDiscriminator;
    uint8_t messageType;

    uint64_t RES1;
    uint64_t RES2;
};


struct ParamSecureModeComplete{
    // 4370816125816151
    uint8_t extendedProtocolDiscriminator;
    uint8_t messageType;

    uint64_t imeiSV;
    bool hascontainer;
};


struct ParamRegistrationComplete{
    // 4370816125816151
    uint8_t extendedProtocolDiscriminator;
    uint8_t messageType;
};


struct ParamULNasTransport{
    uint8_t extendedProtocolDiscriminator;
    uint8_t messageType;

    uint8_t containerType;

    uint8_t pduSessionId;
    uint8_t pduSessionId2;
    uint8_t requestType;

    // S-NSSAI
    uint8_t sst;
    uint32_t sd;

    // DNN
    uint8_t dnnLen;
    char* dnn;
};

struct ParamPDUSessionEstablishmentRequst{
    uint8_t extendedProtocolDiscriminator;
    uint8_t pduSessionId;
    uint8_t pti;
    uint8_t messageType;

    uint8_t integrityProtectionMaximumDataRateforUplink;
    uint8_t integrityProtectionMaximumDataRateforDownlink;

    uint8_t pduSessionType;
    uint8_t sscMode;
    uint8_t fiveGSMCapability;

    uint8_t extendedProtocolConfiguration;
    uint16_t ipAllocationViaNasLen;
    uint16_t dnsServerLen;
};


#endif