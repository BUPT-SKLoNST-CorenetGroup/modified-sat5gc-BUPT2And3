#include"ngapMsg.h"

NGAP_PDU_t *
newNgapMsgPDU(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void *IEs[], int length) {

    void *desc = NULL;
    void *pduValue = NULL;
    pduValue = newDescFromMessageType(NgapPduType, procedureCode, msgType, &desc);

    int i;
    for (i = 0; i < length; i++) {
        addProtocolIE(pduValue, IEs[i], msgType); //IEs[] order must conform to ASN definition order
    }

    switch (NgapPduType) {
        case 0: {
            NGAP_PDU_t *pdu1 = (NGAP_PDU_t *) calloc(1, sizeof(NGAP_PDU_t));
            pdu1->present = NGAP_PDU_PR_initiatingMessage;
            pdu1->choice.initiatingMessage = (InitiatingMessage_t *) desc;
            return pdu1;
        }
        case 1: {
            NGAP_PDU_t *pdu2 = (NGAP_PDU_t *) calloc(1, sizeof(NGAP_PDU_t));
            pdu2->present = NGAP_PDU_PR_successfulOutcome;
            pdu2->choice.successfulOutcome = (SuccessfulOutcome_t *) desc;
            return pdu2;
        }
        case 2: {
            NGAP_PDU_t *pdu3 = (NGAP_PDU_t *) calloc(1, sizeof(NGAP_PDU_t));
            pdu3->present = NGAP_PDU_PR_unsuccessfulOutcome;
            pdu3->choice.unsuccessfulOutcome = (UnsuccessfulOutcome_t *) desc;
            return pdu3;
        }
        default:
            fprintf(stderr, "NGAP PDU TYPE err，unknown NGAP PDU TYPE\n");
            return NULL;
    }

}

void *
newDescFromMessageType(int NgapPduType, ProcedureCode_t procedureCode, enum NGAPMessageType msgType, void **pDesc) {
    assert(NgapPduType >= 0 && NgapPduType <= 2);

    if (NgapPduType == 0) {
        InitiatingMessage_t *desc = (InitiatingMessage_t *) calloc(1, sizeof(InitiatingMessage_t));
        desc->procedureCode = procedureCode;
        desc->criticality = getProcedureCriticality(NgapPduType, msgType);
        desc->value.present = (InitiatingMessage__value_PR) getProcedurePresent(NgapPduType, msgType);
        *pDesc = desc;
        switch (msgType) {
            case AMFConfigurationUpdate:
                return &desc->value.choice.AMFConfigurationUpdate;
            case HandoverCancel:
                return &desc->value.choice.HandoverCancel;
            case HandoverRequired:
                return &desc->value.choice.HandoverRequired;
            case HandoverRequest:
                return &desc->value.choice.HandoverRequest;
            case InitialContextSetupRequest:
                return &desc->value.choice.InitialContextSetupRequest;
            case NGReset:
                return &desc->value.choice.NGReset;
            case NGSetupRequest:
                return &desc->value.choice.NGSetupRequest;
            case PathSwitchRequest:
                return &desc->value.choice.PathSwitchRequest;
            case PDUSessionResourceModifyRequest:
                return &desc->value.choice.PDUSessionResourceModifyRequest;
            case PDUSessionResourceModifyIndication:
                return &desc->value.choice.PDUSessionResourceModifyIndication;
            case PDUSessionResourceReleaseCommand:
                return &desc->value.choice.PDUSessionResourceReleaseCommand;
            case PDUSessionResourceSetupRequest:
                return &desc->value.choice.PDUSessionResourceSetupRequest;
            case PWSCancelRequest:
                return &desc->value.choice.PWSCancelRequest;
            case RANConfigurationUpdate:
                return &desc->value.choice.RANConfigurationUpdate;
            case UEContextModificationRequest:
                return &desc->value.choice.UEContextModificationRequest;
            case UEContextReleaseCommand:
                return &desc->value.choice.UEContextReleaseCommand;
            case UEContextResumeRequest:
                return &desc->value.choice.UEContextResumeRequest;
            case UEContextSuspendRequest:
                return &desc->value.choice.UEContextSuspendRequest;
            case UERadioCapabilityCheckRequest:
                return &desc->value.choice.UERadioCapabilityCheckRequest;
            case UERadioCapabilityIDMappingRequest:
                return &desc->value.choice.UERadioCapabilityIDMappingRequest;
            case WriteReplaceWarningRequest:
                return &desc->value.choice.WriteReplaceWarningRequest;
            case AMFCPRelocationIndication:
                return &desc->value.choice.AMFCPRelocationIndication;
            case AMFStatusIndication:
                return &desc->value.choice.AMFStatusIndication;
            case ConnectionEstablishmentIndication:
                return &desc->value.choice.ConnectionEstablishmentIndication;
            case DeactivateTrace:
                return &desc->value.choice.DeactivateTrace;
            case DownlinkNASTransport:
                return &desc->value.choice.DownlinkNASTransport;
            case DownlinkNonUEAssociatedNRPPaTransport:
                return &desc->value.choice.DownlinkUEAssociatedNRPPaTransport;
            case DownlinkRANConfigurationTransfer:
                return &desc->value.choice.DownlinkRANConfigurationTransfer;
            case DownlinkRANEarlyStatusTransfer:
                return &desc->value.choice.DownlinkRANEarlyStatusTransfer;
            case DownlinkRANStatusTransfer:
                return &desc->value.choice.DownlinkRANStatusTransfer;
            case DownlinkRIMInformationTransfer:
                return &desc->value.choice.DownlinkRIMInformationTransfer;
            case DownlinkUEAssociatedNRPPaTransport:
                return &desc->value.choice.DownlinkUEAssociatedNRPPaTransport;
            case ErrorIndication:
                return &desc->value.choice.ErrorIndication;
            case HandoverNotify:
                return &desc->value.choice.HandoverNotify;
            case HandoverSuccess:
                return &desc->value.choice.HandoverSuccess;
            case InitialUEMessage:
                return &desc->value.choice.InitialUEMessage;
            case LocationReport:
                return &desc->value.choice.LocationReport;
            case LocationReportingControl:
                return &desc->value.choice.LocationReportingControl;
            case LocationReportingFailureIndication:
                return &desc->value.choice.LocationReportingFailureIndication;
            case NASNonDeliveryIndication:
                return &desc->value.choice.NASNonDeliveryIndication;
            case OverloadStart:
                return &desc->value.choice.OverloadStart;
            case OverloadStop:
                return &desc->value.choice.OverloadStop;
            case Paging:
                return &desc->value.choice.Paging;
            case PDUSessionResourceNotify:
                return &desc->value.choice.PDUSessionResourceNotify;
            case PrivateMessage:
                return &desc->value.choice.PrivateMessage;
            case PWSFailureIndication:
                return &desc->value.choice.PWSFailureIndication;
            case PWSRestartIndication:
                return &desc->value.choice.PWSRestartIndication;
            case RANCPRelocationIndication:
                return &desc->value.choice.RANCPRelocationIndication;
            case RerouteNASRequest:
                return &desc->value.choice.RerouteNASRequest;
            case RetrieveUEInformation:
                return &desc->value.choice.RetrieveUEInformation;
            case RRCInactiveTransitionReport:
                return &desc->value.choice.RRCInactiveTransitionReport;
            case SecondaryRATDataUsageReport:
                return &desc->value.choice.SecondaryRATDataUsageReport;
            case TraceFailureIndication:
                return &desc->value.choice.TraceFailureIndication;
            case TraceStart:
                return &desc->value.choice.TraceStart;
            case UEContextReleaseRequest:
                return &desc->value.choice.UEContextReleaseRequest;
            case UEInformationTransfer:
                return &desc->value.choice.UEInformationTransfer;
            case UERadioCapabilityInfoIndication:
                return &desc->value.choice.UERadioCapabilityInfoIndication;
            case UETNLABindingReleaseRequest:
                return &desc->value.choice.UETNLABindingReleaseRequest;
            case UplinkNASTransport:
                return &desc->value.choice.UplinkNASTransport;
            case UplinkNonUEAssociatedNRPPaTransport:
                return &desc->value.choice.UplinkNonUEAssociatedNRPPaTransport;
            case UplinkRANConfigurationTransfer:
                return &desc->value.choice.UplinkRANConfigurationTransfer;
            case UplinkRANEarlyStatusTransfer:
                return &desc->value.choice.UplinkRANEarlyStatusTransfer;
            case UplinkRANStatusTransfer:
                return &desc->value.choice.UplinkRANStatusTransfer;
            case UplinkRIMInformationTransfer:
                return &desc->value.choice.UplinkRIMInformationTransfer;
            case UplinkUEAssociatedNRPPaTransport:
                return &desc->value.choice.UplinkUEAssociatedNRPPaTransport;
            default:
                fprintf(stderr, "error NGAP massage type\n");
                return NULL;
        }
    } else if (NgapPduType == 1) {
        SuccessfulOutcome_t *desc = (SuccessfulOutcome_t *) calloc(1, sizeof(SuccessfulOutcome_t));
        desc->procedureCode = procedureCode;
        desc->criticality = getProcedureCriticality(NgapPduType, msgType);
        desc->value.present = (SuccessfulOutcome__value_PR) getProcedurePresent(NgapPduType, msgType);
        *pDesc = desc;
        switch (msgType) {
            case AMFConfigurationUpdateAcknowledge:
                return &desc->value.choice.AMFConfigurationUpdateAcknowledge;
            case HandoverCancelAcknowledge:
                return &desc->value.choice.HandoverCancelAcknowledge;
            case HandoverCommand:
                return &desc->value.choice.HandoverCommand;
            case HandoverRequestAcknowledge:
                return &desc->value.choice.HandoverRequestAcknowledge;
            case InitialContextSetupResponse:
                return &desc->value.choice.InitialContextSetupResponse;
            case NGResetAcknowledge:
                return &desc->value.choice.NGResetAcknowledge;
            case NGSetupResponse:
                return &desc->value.choice.NGSetupResponse;
            case PathSwitchRequestAcknowledge:
                return &desc->value.choice.PathSwitchRequestAcknowledge;
            case PDUSessionResourceModifyResponse:
                return &desc->value.choice.PDUSessionResourceModifyResponse;
            case PDUSessionResourceModifyConfirm:
                return &desc->value.choice.PDUSessionResourceModifyConfirm;
            case PDUSessionResourceReleaseResponse:
                return &desc->value.choice.PDUSessionResourceReleaseResponse;
            case PDUSessionResourceSetupResponse:
                return &desc->value.choice.PDUSessionResourceSetupResponse;
            case PWSCancelResponse:
                return &desc->value.choice.PWSCancelResponse;
            case RANConfigurationUpdateAcknowledge:
                return &desc->value.choice.RANConfigurationUpdateAcknowledge;
            case UEContextModificationResponse:
                return &desc->value.choice.UEContextModificationResponse;
            case UEContextReleaseComplete:
                return &desc->value.choice.UEContextReleaseComplete;
            case UEContextResumeResponse:
                return &desc->value.choice.UEContextResumeResponse;
            case UEContextSuspendResponse:
                return &desc->value.choice.UEContextSuspendResponse;
            case UERadioCapabilityCheckResponse:
                return &desc->value.choice.UERadioCapabilityCheckResponse;
            case UERadioCapabilityIDMappingResponse:
                return &desc->value.choice.UERadioCapabilityIDMappingResponse;
            case WriteReplaceWarningResponse:
                return &desc->value.choice.WriteReplaceWarningResponse;
            default:
                fprintf(stderr, "error NGAP massage type\n");
                return NULL;
        }
    } else if (NgapPduType == 2) {
        UnsuccessfulOutcome_t *desc = (UnsuccessfulOutcome_t *) calloc(1, sizeof(UnsuccessfulOutcome_t));
        desc->procedureCode = procedureCode;
        desc->criticality = getProcedureCriticality(NgapPduType, msgType);
        desc->value.present = (UnsuccessfulOutcome__value_PR) getProcedurePresent(NgapPduType, msgType);
        *pDesc = desc;
        switch (msgType) {
            case AMFConfigurationUpdateFailure:
                return &desc->value.choice.AMFConfigurationUpdateFailure;
            case HandoverPreparationFailure:
                return &desc->value.choice.HandoverPreparationFailure;
            case HandoverFailure:
                return &desc->value.choice.HandoverFailure;
            case InitialContextSetupFailure:
                return &desc->value.choice.InitialContextSetupFailure;
            case NGSetupFailure:
                return &desc->value.choice.NGSetupFailure;
            case PathSwitchRequestFailure:
                return &desc->value.choice.PathSwitchRequestFailure;
            case RANConfigurationUpdateFailure:
                return &desc->value.choice.RANConfigurationUpdateFailure;
            case UEContextModificationFailure:
                return &desc->value.choice.UEContextModificationFailure;
            case UEContextResumeFailure:
                return &desc->value.choice.UEContextResumeFailure;
            case UEContextSuspendFailure:
                return &desc->value.choice.UEContextSuspendFailure;
            default:
                fprintf(stderr, "error NGAP massage type\n");
                return NULL;
        }
    } else {
        fprintf(stderr, "error NGAP PDU TYPE\n");
        return NULL;
    }
}


void addProtocolIE(void *pduValue, void *IE, enum NGAPMessageType msgType) {
    //IE fields must meet ASN definition order
    //todo: consider present to change the order automatically
    switch (msgType) {
        case InitialContextSetupRequest: {
            InitialContextSetupRequest_t *pduValue4 = (InitialContextSetupRequest_t *) pduValue;
            InitialContextSetupRequestIEs_t *ie4 = (InitialContextSetupRequestIEs_t *) IE;
            ASN_SEQUENCE_ADD(&pduValue4->protocolIEs.list, ie4);
            break;
        }
        case PDUSessionResourceSetupRequest: {
            PDUSessionResourceSetupRequest_t *pduValue11 = (PDUSessionResourceSetupRequest_t*)pduValue;
            PDUSessionResourceSetupRequestIEs_t * ie11 = (PDUSessionResourceSetupRequestIEs_t*) IE;
            ASN_SEQUENCE_ADD(&pduValue11->protocolIEs.list, ie11);
            break;
        }
        case DownlinkNASTransport: {
            NGSetupResponse_t *pduValue25 = (NGSetupResponse_t *) pduValue;
            NGSetupResponseIEs_t *ie25 = (NGSetupResponseIEs_t *) IE;
            ASN_SEQUENCE_ADD(&pduValue25->protocolIEs.list, ie25);
            break;
        }
        case NGSetupResponse: {
            NGSetupResponse_t *pduValue71 = (NGSetupResponse_t *) pduValue;
            NGSetupResponseIEs_t *ie71 = (NGSetupResponseIEs_t *) IE;
            ASN_SEQUENCE_ADD(&pduValue71->protocolIEs.list, ie71);
            break;
        }
            break;
        default:
            break;
    }
    return;
}

Criticality_t getProcedureCriticality(int NgapPduType, enum NGAPMessageType msgType) {
    switch (msgType) {
        case AMFConfigurationUpdate:
            return Criticality_reject;
        case HandoverCancel:
            return Criticality_reject;
        case HandoverRequired:
            return Criticality_reject;
        case HandoverRequest:
            return Criticality_reject;
        case InitialContextSetupRequest:
            return Criticality_reject;
        case NGReset:
            return Criticality_reject;
        case NGSetupRequest:
            return Criticality_reject;
        case PathSwitchRequest:
            return Criticality_reject;
        case PDUSessionResourceModifyRequest:
            return Criticality_reject;
        case PDUSessionResourceModifyIndication:
            return Criticality_reject;
        case PDUSessionResourceReleaseCommand:
            return Criticality_reject;
        case PDUSessionResourceSetupRequest:
            return Criticality_reject;
        case PWSCancelRequest:
            return Criticality_reject;
        case RANConfigurationUpdate:
            return Criticality_reject;
        case UEContextModificationRequest:
            return Criticality_reject;
        case UEContextReleaseCommand:
            return Criticality_reject;
        case UEContextResumeRequest:
            return Criticality_reject;
        case UEContextSuspendRequest:
            return Criticality_reject;
        case UERadioCapabilityCheckRequest:
            return Criticality_reject;
        case UERadioCapabilityIDMappingRequest:
            return Criticality_reject;
        case WriteReplaceWarningRequest:
            return Criticality_reject;
        case AMFCPRelocationIndication:
            return Criticality_reject;
        case AMFStatusIndication:
            return Criticality_ignore;
        case ConnectionEstablishmentIndication:
            return Criticality_reject;
        case DeactivateTrace:
            return Criticality_ignore;
        case DownlinkNASTransport:
            return Criticality_ignore;
        case DownlinkNonUEAssociatedNRPPaTransport:
            return Criticality_ignore;
        case DownlinkRANConfigurationTransfer:
            return Criticality_ignore;
        case DownlinkRANEarlyStatusTransfer:
            return Criticality_ignore;
        case DownlinkRANStatusTransfer:
            return Criticality_ignore;
        case DownlinkRIMInformationTransfer:
            return Criticality_ignore;
        case DownlinkUEAssociatedNRPPaTransport:
            return Criticality_ignore;
        case ErrorIndication:
            return Criticality_ignore;
        case HandoverNotify:
            return Criticality_ignore;
        case HandoverSuccess:
            return Criticality_ignore;
        case InitialUEMessage:
            return Criticality_ignore;
        case LocationReport:
            return Criticality_ignore;
        case LocationReportingControl:
            return Criticality_ignore;
        case LocationReportingFailureIndication:
            return Criticality_ignore;
        case NASNonDeliveryIndication:
            return Criticality_ignore;
        case OverloadStart:
            return Criticality_ignore;
        case OverloadStop:
            return Criticality_reject;
        case Paging:
            return Criticality_ignore;
        case PDUSessionResourceNotify:
            return Criticality_ignore;
        case PrivateMessage:
            return Criticality_reject;
        case PWSFailureIndication:
            return Criticality_ignore;
        case PWSRestartIndication:
            return Criticality_ignore;
        case RANCPRelocationIndication:
            return Criticality_reject;
        case RerouteNASRequest:
            return Criticality_reject;
        case RetrieveUEInformation:
            return Criticality_reject;
        case RRCInactiveTransitionReport:
            return Criticality_ignore;
        case SecondaryRATDataUsageReport:
            return Criticality_ignore;
        case TraceFailureIndication:
            return Criticality_ignore;
        case TraceStart:
            return Criticality_ignore;
        case UEContextReleaseRequest:
            return Criticality_ignore;
        case UEInformationTransfer:
            return Criticality_reject;
        case UERadioCapabilityInfoIndication:
            return Criticality_ignore;
        case UETNLABindingReleaseRequest:
            return Criticality_ignore;
        case UplinkNASTransport:
            return Criticality_ignore;
        case UplinkNonUEAssociatedNRPPaTransport:
            return Criticality_ignore;
        case UplinkRANConfigurationTransfer:
            return Criticality_ignore;
        case UplinkRANEarlyStatusTransfer:
            return Criticality_reject;
        case UplinkRANStatusTransfer:
            return Criticality_ignore;
        case UplinkRIMInformationTransfer:
            return Criticality_ignore;
        case UplinkUEAssociatedNRPPaTransport:
            return Criticality_ignore;

        case AMFConfigurationUpdateAcknowledge:
            return Criticality_reject;
        case HandoverCancelAcknowledge:
            return Criticality_reject;
        case HandoverCommand:
            return Criticality_reject;
        case HandoverRequestAcknowledge:
            return Criticality_reject;
        case InitialContextSetupResponse:
            return Criticality_reject;
        case NGResetAcknowledge:
            return Criticality_reject;
        case NGSetupResponse:
            return Criticality_reject;
        case PathSwitchRequestAcknowledge:
            return Criticality_reject;
        case PDUSessionResourceModifyResponse:
            return Criticality_reject;
        case PDUSessionResourceModifyConfirm:
            return Criticality_reject;
        case PDUSessionResourceReleaseResponse:
            return Criticality_reject;
        case PDUSessionResourceSetupResponse:
            return Criticality_reject;
        case PWSCancelResponse:
            return Criticality_reject;
        case RANConfigurationUpdateAcknowledge:
            return Criticality_reject;
        case UEContextModificationResponse:
            return Criticality_reject;
        case UEContextReleaseComplete:
            return Criticality_reject;
        case UEContextResumeResponse:
            return Criticality_reject;
        case UEContextSuspendResponse:
            return Criticality_reject;
        case UERadioCapabilityCheckResponse:
            return Criticality_reject;
        case UERadioCapabilityIDMappingResponse:
            return Criticality_reject;
        case WriteReplaceWarningResponse:
            return Criticality_reject;

        case AMFConfigurationUpdateFailure:
            return Criticality_reject;
        case HandoverPreparationFailure:
            return Criticality_reject;
        case HandoverFailure:
            return Criticality_reject;
        case InitialContextSetupFailure:
            return Criticality_reject;
        case NGSetupFailure:
            return Criticality_reject;
        case PathSwitchRequestFailure:
            return Criticality_reject;
        case RANConfigurationUpdateFailure:
            return Criticality_reject;
        case UEContextModificationFailure:
            return Criticality_reject;
        case UEContextResumeFailure:
            return Criticality_reject;
        case UEContextSuspendFailure:
            return Criticality_reject;
        default:
            return Criticality_notify;
    }
}


int getProcedurePresent(int NgapPduType, enum NGAPMessageType msgType) {
    switch (msgType) {
        case AMFConfigurationUpdate:
            return InitiatingMessage__value_PR_AMFConfigurationUpdate;
        case HandoverCancel:
            return InitiatingMessage__value_PR_HandoverCancel;
        case HandoverRequired:
            return InitiatingMessage__value_PR_HandoverRequired;
        case HandoverRequest:
            return InitiatingMessage__value_PR_HandoverRequest;
        case InitialContextSetupRequest:
            return InitiatingMessage__value_PR_InitialContextSetupRequest;
        case NGReset:
            return InitiatingMessage__value_PR_NGReset;
        case NGSetupRequest:
            return InitiatingMessage__value_PR_NGSetupRequest;
        case PathSwitchRequest:
            return InitiatingMessage__value_PR_PathSwitchRequest;
        case PDUSessionResourceModifyRequest:
            return InitiatingMessage__value_PR_PDUSessionResourceModifyRequest;
        case PDUSessionResourceModifyIndication:
            return InitiatingMessage__value_PR_PDUSessionResourceModifyIndication;
        case PDUSessionResourceReleaseCommand:
            return InitiatingMessage__value_PR_PDUSessionResourceReleaseCommand;
        case PDUSessionResourceSetupRequest:
            return InitiatingMessage__value_PR_PDUSessionResourceSetupRequest;
        case PWSCancelRequest:
            return InitiatingMessage__value_PR_PWSCancelRequest;
        case RANConfigurationUpdate:
            return InitiatingMessage__value_PR_RANConfigurationUpdate;
        case UEContextModificationRequest:
            return InitiatingMessage__value_PR_UEContextModificationRequest;
        case UEContextReleaseCommand:
            return InitiatingMessage__value_PR_UEContextReleaseCommand;
        case UEContextResumeRequest:
            return InitiatingMessage__value_PR_UEContextResumeRequest;
        case UEContextSuspendRequest:
            return InitiatingMessage__value_PR_UEContextSuspendRequest;
        case UERadioCapabilityCheckRequest:
            return InitiatingMessage__value_PR_UERadioCapabilityCheckRequest;
        case UERadioCapabilityIDMappingRequest:
            return InitiatingMessage__value_PR_UERadioCapabilityIDMappingRequest;
        case WriteReplaceWarningRequest:
            return InitiatingMessage__value_PR_WriteReplaceWarningRequest;
        case AMFCPRelocationIndication:
            return InitiatingMessage__value_PR_AMFCPRelocationIndication;
        case AMFStatusIndication:
            return InitiatingMessage__value_PR_AMFStatusIndication;
        case ConnectionEstablishmentIndication:
            return InitiatingMessage__value_PR_ConnectionEstablishmentIndication;
        case DeactivateTrace:
            return InitiatingMessage__value_PR_DeactivateTrace;
        case DownlinkNASTransport:
            return InitiatingMessage__value_PR_DownlinkNASTransport;
        case DownlinkNonUEAssociatedNRPPaTransport:
            return InitiatingMessage__value_PR_DownlinkNonUEAssociatedNRPPaTransport;
        case DownlinkRANConfigurationTransfer:
            return InitiatingMessage__value_PR_DownlinkRANConfigurationTransfer;
        case DownlinkRANEarlyStatusTransfer:
            return InitiatingMessage__value_PR_DownlinkRANEarlyStatusTransfer;
        case DownlinkRANStatusTransfer:
            return InitiatingMessage__value_PR_DownlinkRANStatusTransfer;
        case DownlinkRIMInformationTransfer:
            return InitiatingMessage__value_PR_DownlinkRIMInformationTransfer;
        case DownlinkUEAssociatedNRPPaTransport:
            return InitiatingMessage__value_PR_DownlinkUEAssociatedNRPPaTransport;
        case ErrorIndication:
            return InitiatingMessage__value_PR_ErrorIndication;
        case HandoverNotify:
            return InitiatingMessage__value_PR_HandoverNotify;
        case HandoverSuccess:
            return InitiatingMessage__value_PR_HandoverSuccess;
        case InitialUEMessage:
            return InitiatingMessage__value_PR_InitialUEMessage;
        case LocationReport:
            return InitiatingMessage__value_PR_LocationReport;
        case LocationReportingControl:
            return InitiatingMessage__value_PR_LocationReportingControl;
        case LocationReportingFailureIndication:
            return InitiatingMessage__value_PR_LocationReportingFailureIndication;
        case NASNonDeliveryIndication:
            return InitiatingMessage__value_PR_NASNonDeliveryIndication;
        case OverloadStart:
            return InitiatingMessage__value_PR_OverloadStart;
        case OverloadStop:
            return InitiatingMessage__value_PR_OverloadStop;
        case Paging:
            return InitiatingMessage__value_PR_Paging;
        case PDUSessionResourceNotify:
            return InitiatingMessage__value_PR_PDUSessionResourceNotify;
        case PrivateMessage:
            return InitiatingMessage__value_PR_PrivateMessage;
        case PWSFailureIndication:
            return InitiatingMessage__value_PR_PWSFailureIndication;
        case PWSRestartIndication:
            return InitiatingMessage__value_PR_PWSRestartIndication;
        case RANCPRelocationIndication:
            return InitiatingMessage__value_PR_RANCPRelocationIndication;
        case RerouteNASRequest:
            return InitiatingMessage__value_PR_RerouteNASRequest;
        case RetrieveUEInformation:
            return InitiatingMessage__value_PR_RetrieveUEInformation;
        case RRCInactiveTransitionReport:
            return InitiatingMessage__value_PR_RRCInactiveTransitionReport;
        case SecondaryRATDataUsageReport:
            return InitiatingMessage__value_PR_SecondaryRATDataUsageReport;
        case TraceFailureIndication:
            return InitiatingMessage__value_PR_TraceFailureIndication;
        case TraceStart:
            return InitiatingMessage__value_PR_TraceStart;
        case UEContextReleaseRequest:
            return InitiatingMessage__value_PR_UEContextReleaseRequest;
        case UEInformationTransfer:
            return InitiatingMessage__value_PR_UEInformationTransfer;
        case UERadioCapabilityInfoIndication:
            return InitiatingMessage__value_PR_ErrorIndication;
        case UETNLABindingReleaseRequest:
            return InitiatingMessage__value_PR_UETNLABindingReleaseRequest;
        case UplinkNASTransport:
            return InitiatingMessage__value_PR_UplinkNASTransport;
        case UplinkNonUEAssociatedNRPPaTransport:
            return InitiatingMessage__value_PR_UplinkNonUEAssociatedNRPPaTransport;
        case UplinkRANConfigurationTransfer:
            return InitiatingMessage__value_PR_UplinkRANConfigurationTransfer;
        case UplinkRANEarlyStatusTransfer:
            return InitiatingMessage__value_PR_UplinkRANEarlyStatusTransfer;
        case UplinkRANStatusTransfer:
            return InitiatingMessage__value_PR_UplinkRANStatusTransfer;
        case UplinkRIMInformationTransfer:
            return InitiatingMessage__value_PR_UplinkRIMInformationTransfer;
        case UplinkUEAssociatedNRPPaTransport:
            return InitiatingMessage__value_PR_UplinkUEAssociatedNRPPaTransport;

        case AMFConfigurationUpdateAcknowledge:
            return SuccessfulOutcome__value_PR_AMFConfigurationUpdateAcknowledge;
        case HandoverCancelAcknowledge:
            return SuccessfulOutcome__value_PR_HandoverCancelAcknowledge;
        case HandoverCommand:
            return SuccessfulOutcome__value_PR_HandoverCommand;
        case HandoverRequestAcknowledge:
            return SuccessfulOutcome__value_PR_HandoverRequestAcknowledge;
        case InitialContextSetupResponse:
            return SuccessfulOutcome__value_PR_InitialContextSetupResponse;
        case NGResetAcknowledge:
            return SuccessfulOutcome__value_PR_NGResetAcknowledge;
        case NGSetupResponse:
            return SuccessfulOutcome__value_PR_NGSetupResponse;
        case PathSwitchRequestAcknowledge:
            return SuccessfulOutcome__value_PR_PathSwitchRequestAcknowledge;
        case PDUSessionResourceModifyResponse:
            return SuccessfulOutcome__value_PR_PDUSessionResourceModifyResponse;
        case PDUSessionResourceModifyConfirm:
            return SuccessfulOutcome__value_PR_PDUSessionResourceModifyConfirm;
        case PDUSessionResourceReleaseResponse:
            return SuccessfulOutcome__value_PR_PDUSessionResourceReleaseResponse;
        case PDUSessionResourceSetupResponse:
            return SuccessfulOutcome__value_PR_PDUSessionResourceSetupResponse;
        case PWSCancelResponse:
            return SuccessfulOutcome__value_PR_PWSCancelResponse;
        case RANConfigurationUpdateAcknowledge:
            return SuccessfulOutcome__value_PR_RANConfigurationUpdateAcknowledge;
        case UEContextModificationResponse:
            return SuccessfulOutcome__value_PR_UEContextModificationResponse;
        case UEContextReleaseComplete:
            return SuccessfulOutcome__value_PR_UEContextReleaseComplete;
        case UEContextResumeResponse:
            return SuccessfulOutcome__value_PR_UEContextResumeResponse;
        case UEContextSuspendResponse:
            return SuccessfulOutcome__value_PR_UEContextSuspendResponse;
        case UERadioCapabilityCheckResponse:
            return SuccessfulOutcome__value_PR_UERadioCapabilityCheckResponse;
        case UERadioCapabilityIDMappingResponse:
            return SuccessfulOutcome__value_PR_UERadioCapabilityIDMappingResponse;
        case WriteReplaceWarningResponse:
            return SuccessfulOutcome__value_PR_WriteReplaceWarningResponse;

        case AMFConfigurationUpdateFailure:
            return UnsuccessfulOutcome__value_PR_AMFConfigurationUpdateFailure;
        case HandoverPreparationFailure:
            return UnsuccessfulOutcome__value_PR_HandoverPreparationFailure;
        case HandoverFailure:
            return UnsuccessfulOutcome__value_PR_HandoverFailure;
        case InitialContextSetupFailure:
            return UnsuccessfulOutcome__value_PR_InitialContextSetupFailure;
        case NGSetupFailure:
            return UnsuccessfulOutcome__value_PR_NGSetupFailure;
        case PathSwitchRequestFailure:
            return UnsuccessfulOutcome__value_PR_PathSwitchRequestFailure;
        case RANConfigurationUpdateFailure:
            return UnsuccessfulOutcome__value_PR_RANConfigurationUpdateFailure;
        case UEContextModificationFailure:
            return UnsuccessfulOutcome__value_PR_UEContextModificationFailure;
        case UEContextResumeFailure:
            return UnsuccessfulOutcome__value_PR_UEContextResumeFailure;
        case UEContextSuspendFailure:
            return UnsuccessfulOutcome__value_PR_UEContextSuspendFailure;

        default:
            fprintf(stderr, "NGAP message type error\n");
            return -1;
    }
}

NGAP_PDU_t *newNGSetupResponse(ServedGUAMIItem_t *servedGuamiItem[], int servedGuamiLen, const char *AMFName,
                               RelativeAMFCapacity_t relativeAMFCapacity, PLMNSupportItem_t *PLMNSupportItem[],
                               int PLMNSupportLen) {
    //build id-AMFName
    NGSetupResponseIEs_t *ieAMFName = (NGSetupResponseIEs_t *) calloc(1, sizeof(NGSetupResponseIEs_t));
    ieAMFName->id = ProtocolIE_ID_id_AMFName;
    ieAMFName->criticality = Criticality_reject;
    ieAMFName->value.present = NGSetupResponseIEs__value_PR_AMFName;
    if (OCTET_STRING_fromString(&ieAMFName->value.choice.AMFName, AMFName) != 0) {
        fprintf(stderr, "OCTET_STRING_fromString error\n");
    }

    //build id-ServedGUAMIList
    NGSetupResponseIEs_t *ieServedGUAMUList = (NGSetupResponseIEs_t *) calloc(1, sizeof(NGSetupResponseIEs_t));
    ieServedGUAMUList->id = ProtocolIE_ID_id_ServedGUAMIList;
    ieServedGUAMUList->criticality = Criticality_reject;
    ieServedGUAMUList->value.present = NGSetupResponseIEs__value_PR_ServedGUAMIList;
    int i;
    for (i = 0; i < servedGuamiLen; i++) {
        ASN_SEQUENCE_ADD(&ieServedGUAMUList->value.choice.ServedGUAMIList.list, servedGuamiItem[i]);
    }

    //build id-RelativeAMFCapacity
    NGSetupResponseIEs_t *ieRelativeAMFCapacity = (NGSetupResponseIEs_t *) calloc(1, sizeof(NGSetupResponseIEs_t));
    ieRelativeAMFCapacity->id = ProtocolIE_ID_id_RelativeAMFCapacity;
    ieRelativeAMFCapacity->criticality = Criticality_ignore;
    ieRelativeAMFCapacity->value.present = NGSetupResponseIEs__value_PR_RelativeAMFCapacity;
    ieRelativeAMFCapacity->value.choice.RelativeAMFCapacity = relativeAMFCapacity;

    //build id-PLMNSupportList
    NGSetupResponseIEs_t *iePLMNSupportList = (NGSetupResponseIEs_t *) calloc(1, sizeof(NGSetupResponseIEs_t));
    iePLMNSupportList->id = ProtocolIE_ID_id_PLMNSupportList;
    iePLMNSupportList->criticality = Criticality_reject;
    iePLMNSupportList->value.present = NGSetupResponseIEs__value_PR_PLMNSupportList;
    for (i = 0; i < PLMNSupportLen; i++) {
        ASN_SEQUENCE_ADD(&iePLMNSupportList->value.choice.PLMNSupportList.list, PLMNSupportItem[i]);
    }

    void *p1 = ieAMFName;
    void *p2 = ieServedGUAMUList;
    void *p3 = ieRelativeAMFCapacity;
    void *p4 = iePLMNSupportList;
    void *IEs[4] = {p1, p2, p3, p4};
    NGAP_PDU_t *pdu = newNgapMsgPDU(1, ProcedureCode_id_NGSetup, NGSetupResponse, IEs, 4);
    return pdu;
}

NGAP_PDU_t *go_buildNGSetupResponse(const char *amfName,
                                    ngap_PLMNIDENTITY *guami_plmnidentity, int *guami_amfRegionID, int *guami_amfSetID,
                                    int *guami_amfPointer, int guamiLen,
                                    long relativeAMFCapacity,
                                    ngap_PLMNIDENTITY *plmnSupport_plmnidentity, int plmnSupportLen,
                                    const int *plmnSupport_sliceSupportLen, ngap_NSSAI *nssai) {
    //build id-ServedGUAMIList
    ServedGUAMIItem_t *servedGuamiItems[guamiLen];
    for (int i = 0; i < guamiLen; i++) {
        servedGuamiItems[i] = (ServedGUAMIItem_t *) calloc(1, sizeof(ServedGUAMIItem_t));
        ServedGUAMIItem_t *item = servedGuamiItems[i];
        setAmfRegionID(&item->gUAMI.aMFRegionID, guami_amfRegionID[i]);
        setAmfSetID(&item->gUAMI.aMFSetID, guami_amfSetID[i]);
        setAmfPointer(&item->gUAMI.aMFPointer, guami_amfPointer[i]);
        setPlmnIdentity(&item->gUAMI.pLMNIdentity, guami_plmnidentity[i].MCC, guami_plmnidentity[i].MCCLen,
                        guami_plmnidentity[i].MNC, guami_plmnidentity[i].MNCLen);
    }

    //build id-PLMNSupportList
    PLMNSupportItem_t *plmnSupportItems[plmnSupportLen];
    int sliceTotalLen = 0;
    for (int i = 0; i < plmnSupportLen; i++) {
        plmnSupportItems[i] = (PLMNSupportItem_t *) calloc(1, sizeof(PLMNSupportItem_t));
        PLMNSupportItem_t *item = plmnSupportItems[i];
        setPlmnIdentity(&item->pLMNIdentity, plmnSupport_plmnidentity[i].MCC,
                        plmnSupport_plmnidentity[i].MCCLen,
                        plmnSupport_plmnidentity[i].MNC, plmnSupport_plmnidentity[i].MNCLen);
        int sliceItemLen = plmnSupport_sliceSupportLen[i];
        for (int j = 0; j < sliceItemLen; j++) {
            SliceSupportItem_t *slice = (SliceSupportItem_t *) calloc(1, sizeof(SliceSupportItem_t));
            setSst(&slice->s_NSSAI.sST, nssai[j + sliceTotalLen].SST, nssai[j + sliceTotalLen].SSTLen);
            slice->s_NSSAI.sD = (SD_t *) calloc(1, sizeof(SD_t));
            setSd(slice->s_NSSAI.sD, nssai[j + sliceTotalLen].SD, nssai[j + sliceTotalLen].SDLen);
            ASN_SEQUENCE_ADD(&item->sliceSupportList, slice);
        }
        sliceTotalLen += sliceItemLen;
    }

    NGAP_PDU_t *NGSetupResponse;
    NGSetupResponse = newNGSetupResponse(servedGuamiItems, guamiLen, amfName, relativeAMFCapacity, plmnSupportItems,
                                         plmnSupportLen);
    return NGSetupResponse;
}

NGAP_PDU_t *
go_buildDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen) {
    NGAP_PDU_t *downlinkNasTransport;
    downlinkNasTransport = newDownlinkNASTransport(amfUeNgapId, ranUeNgapId, nasPdu, nasLen);
    return downlinkNasTransport;
}

NGAP_PDU_t *newDownlinkNASTransport(int64_t amfUeNgapId, uint64_t ranUeNgapId, const char *nasPdu, int nasLen) {
    //build id-AMF_UE_NGAP_ID
    DownlinkNASTransport_IEs_t *ieAmfUeNgapId = (DownlinkNASTransport_IEs_t *) calloc(1,
                                                                                      sizeof(DownlinkNASTransport_IEs_t));
    ieAmfUeNgapId->id = ProtocolIE_ID_id_AMF_UE_NGAP_ID;
    ieAmfUeNgapId->criticality = Criticality_reject;
    ieAmfUeNgapId->value.present = DownlinkNASTransport_IEs__value_PR_AMF_UE_NGAP_ID;
    long2INTEGER_t(&ieAmfUeNgapId->value.choice.AMF_UE_NGAP_ID, amfUeNgapId);

    //build id-RAN_UE_NGAP_ID
    DownlinkNASTransport_IEs_t *ieRanUeNgapId = (DownlinkNASTransport_IEs_t *) calloc(1,
                                                                                      sizeof(DownlinkNASTransport_IEs_t));
    ieRanUeNgapId->id = ProtocolIE_ID_id_RAN_UE_NGAP_ID;
    ieRanUeNgapId->criticality = Criticality_reject;
    ieRanUeNgapId->value.present = DownlinkNASTransport_IEs__value_PR_RAN_UE_NGAP_ID;
    ieRanUeNgapId->value.choice.RAN_UE_NGAP_ID = ranUeNgapId;

    //build id-NAS_PDU
    DownlinkNASTransport_IEs_t *ieNASPdu = (DownlinkNASTransport_IEs_t *) calloc(1, sizeof(DownlinkNASTransport_IEs_t));
    ieNASPdu->id = ProtocolIE_ID_id_NAS_PDU;
    ieNASPdu->criticality = Criticality_reject;
    ieNASPdu->value.present = DownlinkNASTransport_IEs__value_PR_NAS_PDU;
    setOctetString(&ieNASPdu->value.choice.NAS_PDU, nasPdu, nasLen);

    void *p1 = ieAmfUeNgapId;
    void *p2 = ieRanUeNgapId;
    void *p3 = ieNASPdu;
    void *IEs[3] = {p1, p2, p3};
    NGAP_PDU_t *pdu = newNgapMsgPDU(0, ProcedureCode_id_DownlinkNASTransport, DownlinkNASTransport, IEs, 3);
    return pdu;
}

NGAP_PDU_t *
go_buildInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                                   int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                                   ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3,
                                   int NIA1, int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2,
                                   int EIA3, uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN,
                                   uint64_t maskedIMEISV, const char *nasPdu, int nasLen) {
    NGAP_PDU_t *initialContextSetupRequest;
    initialContextSetupRequest = newInitialContextSetupRequest(amfUeNgapId,
                                                               ranUeNgapId,
                                                               guami_plmnidentity, guami_amfRegionID, guami_amfSetID,
                                                               guami_amfPointer,
                                                               AllowedNssai, AllowedNssaiLen,
                                                               NEA1, NEA2, NEA3, NIA1, NIA2, NIA3,
                                                               EEA1, EEA2, EEA3, EIA1, EIA2, EIA3,
                                                               securityKey,
                                                               servingPLMN,
                                                               maskedIMEISV,
                                                               nasPdu, nasLen);
    return initialContextSetupRequest;
}

NGAP_PDU_t *
newInitialContextSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, ngap_PLMNIDENTITY guami_plmnidentity,
                              int guami_amfRegionID, int guami_amfSetID, int guami_amfPointer,
                              ngap_NSSAI *AllowedNssai, int AllowedNssaiLen, int NEA1, int NEA2, int NEA3, int NIA1,
                              int NIA2, int NIA3, int EEA1, int EEA2, int EEA3, int EIA1, int EIA2, int EIA3,
                              uint8_t *securityKey, ngap_PLMNIDENTITY servingPLMN, uint64_t maskedIMEISV,
                              const char *nasPdu, int nasLen) {
    //build id-AMF_UE_NGAP_ID
    InitialContextSetupRequestIEs_t *ieAmfUeNgapId = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                sizeof(InitialContextSetupRequestIEs_t));
    ieAmfUeNgapId->id = ProtocolIE_ID_id_AMF_UE_NGAP_ID;
    ieAmfUeNgapId->criticality = Criticality_reject;
    ieAmfUeNgapId->value.present = InitialContextSetupRequestIEs__value_PR_AMF_UE_NGAP_ID;
    long2INTEGER_t(&ieAmfUeNgapId->value.choice.AMF_UE_NGAP_ID, amfUeNgapId);

    //build id-RAN_UE_NGAP_ID
    InitialContextSetupRequestIEs_t *ieRanUeNgapId = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                sizeof(InitialContextSetupRequestIEs_t));
    ieRanUeNgapId->id = ProtocolIE_ID_id_RAN_UE_NGAP_ID;
    ieRanUeNgapId->criticality = Criticality_reject;
    ieRanUeNgapId->value.present = InitialContextSetupRequestIEs__value_PR_RAN_UE_NGAP_ID;
    ieRanUeNgapId->value.choice.RAN_UE_NGAP_ID = ranUeNgapId;

    //build id-GUAMI
    InitialContextSetupRequestIEs_t *ieGuami = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                          sizeof(InitialContextSetupRequestIEs_t));
    ieGuami->id = ProtocolIE_ID_id_GUAMI;
    ieGuami->criticality = Criticality_reject;
    ieGuami->value.present = InitialContextSetupRequestIEs__value_PR_GUAMI;
    setPlmnIdentity(&ieGuami->value.choice.GUAMI.pLMNIdentity, guami_plmnidentity.MCC, guami_plmnidentity.MCCLen,
                    guami_plmnidentity.MNC, guami_plmnidentity.MNCLen);
    setAmfRegionID(&ieGuami->value.choice.GUAMI.aMFRegionID, guami_amfRegionID);
    setAmfPointer(&ieGuami->value.choice.GUAMI.aMFPointer, guami_amfPointer);
    setAmfSetID(&ieGuami->value.choice.GUAMI.aMFSetID, guami_amfSetID);

    //build id-AllowedNSSAI
    InitialContextSetupRequestIEs_t *ieAllowedNssai = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                 sizeof(InitialContextSetupRequestIEs_t));
    ieAllowedNssai->id = ProtocolIE_ID_id_AllowedNSSAI;
    ieAllowedNssai->criticality = Criticality_reject;
    ieAllowedNssai->value.present = InitialContextSetupRequestIEs__value_PR_AllowedNSSAI;
    for (int i = 0; i < AllowedNssaiLen; i++) {
        AllowedNSSAI_Item_t *allowedNssaiItem = (AllowedNSSAI_Item_t *) calloc(1, sizeof(AllowedNSSAI_Item_t));
        setSst(&allowedNssaiItem->s_NSSAI.sST, AllowedNssai[i].SST, AllowedNssai[i].SSTLen);
        allowedNssaiItem->s_NSSAI.sD = (SD_t *) calloc(1, sizeof(SD_t));
        setSd(allowedNssaiItem->s_NSSAI.sD, AllowedNssai[i].SD, AllowedNssai[i].SDLen);
        ASN_SEQUENCE_ADD(&ieAllowedNssai->value.choice.AllowedNSSAI.list, allowedNssaiItem);
    }

    //build id-UESecurityCapabilities
    InitialContextSetupRequestIEs_t *ieUESecurityCapabilities = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                           sizeof(InitialContextSetupRequestIEs_t));
    ieUESecurityCapabilities->id = ProtocolIE_ID_id_UESecurityCapabilities;
    ieUESecurityCapabilities->criticality = Criticality_reject;
    ieUESecurityCapabilities->value.present = InitialContextSetupRequestIEs__value_PR_UESecurityCapabilities;
    setNREncryptionAlgorithms(&ieUESecurityCapabilities->value.choice.UESecurityCapabilities.nRencryptionAlgorithms,
                              NEA1, NEA2, NEA3);
    setNRIntegrityProtectionAlgorithms(
            &ieUESecurityCapabilities->value.choice.UESecurityCapabilities.nRintegrityProtectionAlgorithms,
            NIA1, NIA2, NIA3);
    setEUTRAEncryptionAlgorithms(
            &ieUESecurityCapabilities->value.choice.UESecurityCapabilities.eUTRAencryptionAlgorithms,
            EEA1, EEA2, EEA3);
    setEUTRAIntegrityProtectionAlgorithms(
            &ieUESecurityCapabilities->value.choice.UESecurityCapabilities.eUTRAintegrityProtectionAlgorithms,
            EIA1, EIA2, EIA3);

    //build id-SecurityKey
    InitialContextSetupRequestIEs_t *ieSecurityKey = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                sizeof(InitialContextSetupRequestIEs_t));
    ieSecurityKey->id = ProtocolIE_ID_id_SecurityKey;
    ieSecurityKey->criticality = Criticality_reject;
    ieSecurityKey->value.present = InitialContextSetupRequestIEs__value_PR_SecurityKey;
    setSecurityKey(&ieSecurityKey->value.choice.SecurityKey, securityKey);

    //build id-MobilityRestrictionList
    InitialContextSetupRequestIEs_t *ieMobilityRestrictionList = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                            sizeof(InitialContextSetupRequestIEs_t));
    ieMobilityRestrictionList->id = ProtocolIE_ID_id_MobilityRestrictionList;
    ieMobilityRestrictionList->criticality = Criticality_ignore;
    ieMobilityRestrictionList->value.present = InitialContextSetupRequestIEs__value_PR_MobilityRestrictionList;
    setPlmnIdentity(&ieMobilityRestrictionList->value.choice.MobilityRestrictionList.servingPLMN,
                    servingPLMN.MCC, servingPLMN.MCCLen, servingPLMN.MNC, servingPLMN.MNCLen);

    //build id-MaskedIMEISV
    InitialContextSetupRequestIEs_t *ieMaskedIMEISV = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                                 sizeof(InitialContextSetupRequestIEs_t));
    ieMaskedIMEISV->id = ProtocolIE_ID_id_MaskedIMEISV;
    ieMaskedIMEISV->criticality = Criticality_ignore;
    ieMaskedIMEISV->value.present = InitialContextSetupRequestIEs__value_PR_MaskedIMEISV;
    setMaskedIMEISV(&ieMaskedIMEISV->value.choice.MaskedIMEISV, maskedIMEISV);


    //build id-NAS_PDU
    InitialContextSetupRequestIEs_t *ieNASPdu = (InitialContextSetupRequestIEs_t *) calloc(1,
                                                                                           sizeof(InitialContextSetupRequestIEs_t));
    ieNASPdu->id = ProtocolIE_ID_id_NAS_PDU;
    ieNASPdu->criticality = Criticality_ignore;
    ieNASPdu->value.present = InitialContextSetupRequestIEs__value_PR_NAS_PDU;
    setOctetString(&ieNASPdu->value.choice.NAS_PDU, nasPdu, nasLen);

    void *p1 = ieAmfUeNgapId;
    void *p2 = ieRanUeNgapId;
    void *p3 = ieGuami;
    void *p4 = ieAllowedNssai;
    void *p5 = ieUESecurityCapabilities;
    void *p6 = ieSecurityKey;
    void *p7 = ieMobilityRestrictionList;
    void *p8 = ieMaskedIMEISV;
    void *p9 = ieNASPdu;

    void *IEs[9] = {p1, p2, p3, p4, p5, p6, p7, p8, p9};
    NGAP_PDU_t *pdu = newNgapMsgPDU(0, ProcedureCode_id_InitialContextSetup, InitialContextSetupRequest, IEs, 9);
    return pdu;
}

NGAP_PDU_t *newPDUSessionResourceSetupRequest(int64_t amfUeNgapId, uint64_t ranUeNgapId, long *pduSessionId,
                                              const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                              OCTET_STRING_t **pduSessionResourceSetupRequestTransfer,
                                              int PDUSessionResourceSetupRequestListSUReqLen) {
    //build id-AMF_UE_NGAP_ID
    PDUSessionResourceSetupRequestIEs_t *ieAmfUeNgapId = (PDUSessionResourceSetupRequestIEs_t *) calloc(1,
                                                                                                        sizeof(PDUSessionResourceSetupRequestIEs_t));
    ieAmfUeNgapId->id = ProtocolIE_ID_id_AMF_UE_NGAP_ID;
    ieAmfUeNgapId->criticality = Criticality_reject;
    ieAmfUeNgapId->value.present = PDUSessionResourceSetupRequestIEs__value_PR_AMF_UE_NGAP_ID;
    long2INTEGER_t(&ieAmfUeNgapId->value.choice.AMF_UE_NGAP_ID, amfUeNgapId);

    //build id-RAN_UE_NGAP_ID
    PDUSessionResourceSetupRequestIEs_t *ieRanUeNgapId = (PDUSessionResourceSetupRequestIEs_t *) calloc(1,
                                                                                                        sizeof(PDUSessionResourceSetupRequestIEs_t));
    ieRanUeNgapId->id = ProtocolIE_ID_id_RAN_UE_NGAP_ID;
    ieRanUeNgapId->criticality = Criticality_reject;
    ieRanUeNgapId->value.present = PDUSessionResourceSetupRequestIEs__value_PR_RAN_UE_NGAP_ID;
    ieRanUeNgapId->value.choice.RAN_UE_NGAP_ID = ranUeNgapId;

    //build id-PDUSessionResourceSetupListSUReq
    PDUSessionResourceSetupRequestIEs_t *iePDUSessionResourceSetupRequestListSUReq = (PDUSessionResourceSetupRequestIEs_t *) calloc(
            1,
            sizeof(PDUSessionResourceSetupRequestIEs_t));
    iePDUSessionResourceSetupRequestListSUReq->criticality = Criticality_reject;
    iePDUSessionResourceSetupRequestListSUReq->id = ProtocolIE_ID_id_PDUSessionResourceSetupListSUReq;
    iePDUSessionResourceSetupRequestListSUReq->value.present = PDUSessionResourceSetupRequestIEs__value_PR_PDUSessionResourceSetupListSUReq;
    iePDUSessionResourceSetupRequestListSUReq->value.choice.PDUSessionResourceSetupListSUReq; //这是个list


    for (int i = 0; i < PDUSessionResourceSetupRequestListSUReqLen; i++) {
        PDUSessionResourceSetupItemSUReq_t * item = (PDUSessionResourceSetupItemSUReq_t*) calloc(1, sizeof(PDUSessionResourceSetupItemSUReq_t));
        item->pDUSessionID = pduSessionId[i];
        item->pDUSessionNAS_PDU = (NAS_PDU_t*) calloc(1, sizeof(NAS_PDU_t));
        setOctetString(item->pDUSessionNAS_PDU, pDUSessionNAS_PDU[i], nasLen[i]);
        setSst(&item->s_NSSAI.sST, snssai[i].SST, snssai[i].SSTLen);
        item->s_NSSAI.sD = (SD_t*) calloc(1, sizeof(SD_t));
        setSd(item->s_NSSAI.sD, snssai[i].SD, snssai[i].SDLen);
        setOctetString(&item->pDUSessionResourceSetupRequestTransfer, pduSessionResourceSetupRequestTransfer[i]->buf, pduSessionResourceSetupRequestTransfer[i]->size); //可能有问题，要重写
        ASN_SEQUENCE_ADD(&iePDUSessionResourceSetupRequestListSUReq->value.choice.PDUSessionResourceSetupListSUReq.list, item);
    }

    void *p1 = ieAmfUeNgapId;
    void *p2 = ieRanUeNgapId;
    void *p3 = iePDUSessionResourceSetupRequestListSUReq;
    void *IEs[3] = {p1, p2, p3};
    NGAP_PDU_t *pdu = newNgapMsgPDU(0, ProcedureCode_id_PDUSessionResourceSetup, PDUSessionResourceSetupRequest, IEs, 3);
    return pdu;
}

int
buildPDUSessionResourceSetupRequestTransfer(OCTET_STRING_t *result, const uint8_t *transportLayerAddress,
                                            const uint8_t *gtpTEID, PDUSessionType_t pduSessionType,
                                            QosFlowIdentifier_t *qosFlowIdentifier, FiveQI_t *fiveQI,
                                            PriorityLevelARP_t *priorityLevelArp,
                                            Pre_emptionCapability_t *preEmptionCapability,
                                            Pre_emptionVulnerability_t *preEmptionVulnerability,
                                            int qosFlowSetupRequestLen) {
    //build id-UL-NGU-UP-TNLInformation
    PDUSessionResourceSetupRequestTransferIEs_t * ieULNGUUPTNLInformation = (PDUSessionResourceSetupRequestTransferIEs_t *) calloc(1,
                                                                                                                                   sizeof(PDUSessionResourceSetupRequestTransferIEs_t));
    ieULNGUUPTNLInformation->id = ProtocolIE_ID_id_UL_NGU_UP_TNLInformation;
    ieULNGUUPTNLInformation->criticality = Criticality_reject;
    ieULNGUUPTNLInformation->value.present = PDUSessionResourceSetupRequestTransferIEs__value_PR_UPTransportLayerInformation;
    ieULNGUUPTNLInformation->value.choice.UPTransportLayerInformation.present = UPTransportLayerInformation_PR_gTPTunnel;

    GTPTunnel_t * gtpTunnel = (GTPTunnel_t *)calloc(1, sizeof(GTPTunnel_t));
    setTransportLayerAddress(&gtpTunnel->transportLayerAddress, transportLayerAddress);
    setGTPTEID(&gtpTunnel->gTP_TEID, gtpTEID, 4);
    ieULNGUUPTNLInformation->value.choice.UPTransportLayerInformation.choice.gTPTunnel = gtpTunnel;

    //build id-PDUSessionType
    PDUSessionResourceSetupRequestTransferIEs_t * iePDUSessionType = (PDUSessionResourceSetupRequestTransferIEs_t *) calloc(1, sizeof(PDUSessionResourceSetupRequestTransferIEs_t));
    iePDUSessionType->id = ProtocolIE_ID_id_PDUSessionType;
    iePDUSessionType->criticality = Criticality_reject;
    iePDUSessionType->value.present = PDUSessionResourceSetupRequestTransferIEs__value_PR_PDUSessionType;
    iePDUSessionType->value.choice.PDUSessionType = pduSessionType;

    //build id-QosFlowSetupRequestList
    PDUSessionResourceSetupRequestTransferIEs_t * ieQosFlowSetupRequestList = (PDUSessionResourceSetupRequestTransferIEs_t *) calloc(1,
                                                                                                                                     sizeof(PDUSessionResourceSetupRequestTransferIEs_t));
    ieQosFlowSetupRequestList->id = ProtocolIE_ID_id_QosFlowSetupRequestList;
    ieQosFlowSetupRequestList->criticality = Criticality_reject;
    ieQosFlowSetupRequestList->value.present = PDUSessionResourceSetupRequestTransferIEs__value_PR_QosFlowSetupRequestList;

    for(int i = 0; i < qosFlowSetupRequestLen; i++) {
        QosFlowSetupRequestItem_t *item = (QosFlowSetupRequestItem_t *) calloc(1, sizeof(QosFlowSetupRequestItem_t));
        item->qosFlowIdentifier = qosFlowIdentifier[i];
        item->qosFlowLevelQosParameters.qosCharacteristics.present = QosCharacteristics_PR_nonDynamic5QI;
        NonDynamic5QIDescriptor_t * nonDynamic5QI = (NonDynamic5QIDescriptor_t *) calloc(1, sizeof(NonDynamic5QIDescriptor_t));
        item->qosFlowLevelQosParameters.qosCharacteristics.choice.nonDynamic5QI = nonDynamic5QI;
        item->qosFlowLevelQosParameters.qosCharacteristics.choice.nonDynamic5QI->fiveQI = fiveQI[i];
        item->qosFlowLevelQosParameters.allocationAndRetentionPriority.priorityLevelARP = priorityLevelArp[i];
        item->qosFlowLevelQosParameters.allocationAndRetentionPriority.pre_emptionCapability = preEmptionCapability[i];
        item->qosFlowLevelQosParameters.allocationAndRetentionPriority.pre_emptionVulnerability = preEmptionVulnerability[i];
        ASN_SEQUENCE_ADD(&ieQosFlowSetupRequestList->value.choice.QosFlowSetupRequestList.list, item);
    }

    //add IEs to pduSessionResourceSetupRequestTransfer
    PDUSessionResourceSetupRequestTransfer_t * pduSessionResourceSetupRequestTransfer = (PDUSessionResourceSetupRequestTransfer_t *) calloc(1, sizeof(PDUSessionResourceSetupRequestTransfer_t));
    ASN_SEQUENCE_ADD(&pduSessionResourceSetupRequestTransfer->protocolIEs.list, ieULNGUUPTNLInformation);
    ASN_SEQUENCE_ADD(&pduSessionResourceSetupRequestTransfer->protocolIEs.list, iePDUSessionType);
    ASN_SEQUENCE_ADD(&pduSessionResourceSetupRequestTransfer->protocolIEs.list, ieQosFlowSetupRequestList);

    ssize_t * len = (ssize_t*) calloc(1, sizeof(ssize_t));
    uint8_t *buffer = EncodeWithLen(asn_DEF_PDUSessionResourceSetupRequestTransfer, pduSessionResourceSetupRequestTransfer, len);

    if (OCTET_STRING_fromBuf(result,(char *)buffer, *len) == -1) {
        fprintf(stderr, "OCTET_STRING_fromBuf faild\n");
        return -1;
    }
    return 1;
}

NGAP_PDU_t *go_buildPDUSessionResourceSetupRequest(long amfUeNgapId, unsigned long ranUeNgapId, long *pduSessionId,
                                                   const char **pDUSessionNAS_PDU, int *nasLen, ngap_NSSAI *snssai,
                                                   const uint8_t **transportLayerAddress, const uint8_t **gtpTEID,
                                                   long *pduSessionType, long **qosFlowIdentifier, long **fiveQI,
                                                   long **priorityLevelArp, long **preEmptionCapability,
                                                   long **preEmptionVulnerability, int *qosFlowSetupRequestLen,
                                                   int PDUSessionResourceSetupRequestListSUReqLen) {
    NGAP_PDU_t *PDUSessionResourceSetupRequest;
    OCTET_STRING_t *pduSessionResourceSetupRequestTransfer[PDUSessionResourceSetupRequestListSUReqLen];
    for (int i = 0; i < PDUSessionResourceSetupRequestListSUReqLen; i++) {
        OCTET_STRING_t *item = (OCTET_STRING_t *) calloc(1, sizeof(OCTET_STRING_t));
        if (buildPDUSessionResourceSetupRequestTransfer(item, transportLayerAddress[i], gtpTEID[i],
                                                        pduSessionType[i],
                                                        qosFlowIdentifier[i],
                                                        fiveQI[i],
                                                        priorityLevelArp[i],
                                                        preEmptionCapability[i],
                                                        preEmptionVulnerability[i],
                                                        qosFlowSetupRequestLen[i]) == -1) {
            fprintf(stderr, "buildPDUSessionResourceSetupRequestTransfer failed\n");
        }
        pduSessionResourceSetupRequestTransfer[i] = item;
    }
    PDUSessionResourceSetupRequest = newPDUSessionResourceSetupRequest(amfUeNgapId, ranUeNgapId, pduSessionId,
                                                                       pDUSessionNAS_PDU, nasLen, snssai,
                                                                       pduSessionResourceSetupRequestTransfer,
                                                                       PDUSessionResourceSetupRequestListSUReqLen);
    return PDUSessionResourceSetupRequest;
}
