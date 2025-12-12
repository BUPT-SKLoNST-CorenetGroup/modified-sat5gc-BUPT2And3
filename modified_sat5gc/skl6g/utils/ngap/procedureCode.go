package ngap

import "C"

const (
	ProcedureCodeAMFConfigurationUpdate                C.long = 0
	ProcedureCodeAMFStatusIndication                   C.long = 1
	ProcedureCodeCellTrafficTrace                      C.long = 2
	ProcedureCodeDeactivateTrace                       C.long = 3
	ProcedureCodeDownlinkNASTransport                  C.long = 4
	ProcedureCodeDownlinkNonUEAssociatedNRPPaTransport C.long = 5
	ProcedureCodeDownlinkRANConfigurationTransfer      C.long = 6
	ProcedureCodeDownlinkRANStatusTransfer             C.long = 7
	ProcedureCodeDownlinkUEAssociatedNRPPaTransport    C.long = 8
	ProcedureCodeErrorIndication                       C.long = 9
	ProcedureCodeHandoverCancel                        C.long = 10
	ProcedureCodeHandoverNotification                  C.long = 11
	ProcedureCodeHandoverPreparation                   C.long = 12
	ProcedureCodeHandoverResourceAllocation            C.long = 13
	ProcedureCodeInitialContextSetup                   C.long = 14
	ProcedureCodeInitialUEMessage                      C.long = 15
	ProcedureCodeLocationReportingControl              C.long = 16
	ProcedureCodeLocationReportingFailureIndication    C.long = 17
	ProcedureCodeLocationReport                        C.long = 18
	ProcedureCodeNASNonDeliveryIndication              C.long = 19
	ProcedureCodeNGReset                               C.long = 20
	ProcedureCodeNGSetup                               C.long = 21
	ProcedureCodeOverloadStart                         C.long = 22
	ProcedureCodeOverloadStop                          C.long = 23
	ProcedureCodePaging                                C.long = 24
	ProcedureCodePathSwitchRequest                     C.long = 25
	ProcedureCodePDUSessionResourceModify              C.long = 26
	ProcedureCodePDUSessionResourceModifyIndication    C.long = 27
	ProcedureCodePDUSessionResourceRelease             C.long = 28
	ProcedureCodePDUSessionResourceSetup               C.long = 29
	ProcedureCodePDUSessionResourceNotify              C.long = 30
	ProcedureCodePrivateMessage                        C.long = 31
	ProcedureCodePWSCancel                             C.long = 32
	ProcedureCodePWSFailureIndication                  C.long = 33
	ProcedureCodePWSRestartIndication                  C.long = 34
	ProcedureCodeRANConfigurationUpdate                C.long = 35
	ProcedureCodeRerouteNASRequest                     C.long = 36
	ProcedureCodeRRCInactiveTransitionReport           C.long = 37
	ProcedureCodeTraceFailureIndication                C.long = 38
	ProcedureCodeTraceStart                            C.long = 39
	ProcedureCodeUEContextModification                 C.long = 40
	ProcedureCodeUEContextRelease                      C.long = 41
	ProcedureCodeUEContextReleaseRequest               C.long = 42
	ProcedureCodeUERadioCapabilityCheck                C.long = 43
	ProcedureCodeUERadioCapabilityInfoIndication       C.long = 44
	ProcedureCodeUETNLABindingRelease                  C.long = 45
	ProcedureCodeUplinkNASTransport                    C.long = 46
	ProcedureCodeUplinkNonUEAssociatedNRPPaTransport   C.long = 47
	ProcedureCodeUplinkRANConfigurationTransfer        C.long = 48
	ProcedureCodeUplinkRANStatusTransfer               C.long = 49
	ProcedureCodeUplinkUEAssociatedNRPPaTransport      C.long = 50
	ProcedureCodeWriteReplaceWarning                   C.long = 51
)
