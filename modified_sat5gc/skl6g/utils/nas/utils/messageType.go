package utils

/*
#include "../nasMessage.h"
 */
import "C"

type MessageType uint8

const (
	RegistrationRequest                              MessageType = 65
	RegistrationAccept                               MessageType = 66
	RegistrationComplete                             MessageType = 67
	RegistrationReject                               MessageType = 68
	DeregistrationRequestUEOriginatingDeregistration MessageType = 69
	DeregistrationAcceptUEOriginatingDeregistration  MessageType = 70
	DeregistrationRequestUETerminatedDeregistration  MessageType = 71
	DeregistrationAcceptUETerminatedDeregistration   MessageType = 72
	ServiceRequest                                   MessageType = 76
	ServiceReject                                    MessageType = 77
    ServiceAccept                                    MessageType = 78
	ConfigurationUpdateCommand                       MessageType = 84
	ConfigurationUpdateComplete                      MessageType = 85
	AuthenticationRequest                            MessageType = 86
	AuthenticationResponse                           MessageType = 87
	AuthenticationReject                             MessageType = 88
	AuthenticationFailure                            MessageType = 89
	AuthenticationResult                             MessageType = 90
	IdentityRequest                                  MessageType = 91
	IdentityResponse                                 MessageType = 92
	SecurityModeCommand                              MessageType = 93
	SecurityModeComplete                             MessageType = 94
	SecurityModeReject                               MessageType = 95
	Status5GMM                                       MessageType = 100
	Notification                                     MessageType = 101
	NotificationResponse                             MessageType = 102
	ULNASTransport                                   MessageType = 103
	DLNASTransport                                   MessageType = 104

	PDUSessionEstablishmentRequest      MessageType = 193
	PDUSessionEstablishmentAccept       MessageType = 194
	PDUSessionEstablishmentReject       MessageType = 195
	PDUSessionAuthenticationCommand     MessageType = 197
	PDUSessionAuthenticationComplete    MessageType = 198
	PDUSessionAuthenticationResult      MessageType = 199
	PDUSessionModificationRequest       MessageType = 201
	PDUSessionModificationReject        MessageType = 202
	PDUSessionModificationCommand       MessageType = 203
	PDUSessionModificationComplete      MessageType = 204
	PDUSessionModificationCommandReject MessageType = 205
	PDUSessionReleaseRequest            MessageType = 209
	PDUSessionReleaseReject             MessageType = 210
	PDUSessionReleaseCommand            MessageType = 211
	PDUSessionReleaseComplete           MessageType = 212
	Status5GSM                          MessageType = 214
)
