package nasfunc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	"source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/amf/namf_communication/handler"
	models2 "source/skl6g/nf_services/smf/models"
	"source/skl6g/utils/nas/message"
	"source/skl6g/utils/nas/utils"

	"go.uber.org/zap"
)

type DLNASTransport struct {
	pduSessionId         int32
	payloadContainerType utils.PayloadContainer
	n1MessageContainer   models.N1MessageContainer
}

type NasMessage struct {
	ContainerType   utils.PayloadContainer
	RequestType     utils.RequestType
	PduSessionId    int32
	PduSessionType  models.PduSessionType
	OldPduSessionId int32
	Snssai          *models.Snssai
	Dnn             string
}

var flag int = 0 

func CommonProcedureULNASTransport(ue *models.AMFUe, nasMessage *NasMessage, fiveGSMMessage string) error {
	fmt.Println("CommonProcedureULNASTransport in ")
	switch nasMessage.ContainerType {
	case utils.N1SMInformation:
		{
			pduSession, ok := ue.SmContextList[nasMessage.PduSessionId]
			var smContextCreateData = models2.SmContextCreateData{}
			var smContext = models.SmContext{}
			//存储
			ue.SmContextList[nasMessage.PduSessionId] = &smContext
			smContext.SmfUri = SmfSelection()
			//发送
			smContextCreateData.N2SmInfo.ContentId = fiveGSMMessage
			smContextCreateData.PduSessionId = nasMessage.PduSessionId
			smContextCreateData.SNssai = models2.Snssai(*nasMessage.Snssai)
			smContextCreateData.Dnn = nasMessage.Dnn
			smContextCreateData.RequestType = models2.RequestType(models2.INITIAL_REQUEST)
			smContextCreateData.G5GUTI = handler.TransferG5_GUTI(ue.Guti)
			handler.AMFContext.Ue[smContextCreateData.G5GUTI] = ue
			//1) UL NAS TRANSPORT message中没有Old PDU session ID IE
			if nasMessage.OldPduSessionId == 0xff {
				//AMF从SMF处收到了重分配请求指示
				if amfReceivedReallocationFromSmf() == false {
					//todo AMF忽略重分配请求指示
				}
				//1)
				if ok == true && (nasMessage.RequestType == 0xff ||
					nasMessage.RequestType != utils.InitialRequest &&
						nasMessage.RequestType != utils.ExistingPDUSession &&
						nasMessage.RequestType != utils.InitialEmergencyRequest &&
						nasMessage.RequestType != utils.ExistingEmergencyPDUSession &&
						nasMessage.RequestType != utils.MAPDURequest) {
					//todo AMF应该推进5GSM message、PDU session ID IE给PDU上下文中SMF ID指明的SMF
				} else if ok == true && nasMessage.PduSessionType == models.Emergency_Request &&
					(nasMessage.RequestType == utils.ExistingPDUSession || nasMessage.RequestType == utils.MAPDURequest) &&
					SNSSAIAllowAccessType() == true {
					//todo AMF应该推进5GSM message、PDU session ID、S-NSSAI、mapped S-NSSAI（如果漫游可用）、DNN（如果收到）和 request type给PDU上下文的SMF ID标识的SMF
					smContextCreateData.SNssai = models2.Snssai(*nasMessage.Snssai)
					smContextCreateData.Dnn = nasMessage.Dnn
					smContextCreateData.RequestType = models2.RequestType(nasMessage.PduSessionType)
				} else if ok == false && (nasMessage.RequestType == utils.InitialRequest || nasMessage.RequestType == utils.MAPDURequest) {
					if SMFSelectedSuccessful() == false {
						/*
							if len(nasMessage.NasMessage.Snssai) == 0{
								if len(handler.AMFContext.AllowedNssai) == 1{
									//AMF应该使用这一个S-NSSAI作为S-NSSAI
									nasMessage.NasMessage.Snssai = append(nasMessage.NasMessage.Snssai,handler.AMFContext.AllowedNssai[0])
								}else if len(handler.AMFContext.AllowedNssai) > 1{
									AllowedNssaiFromUdm := getUserSubscriptionContextAllowedNssaiFromUdm()
									if len(AllowedNssaiFromUdm) == 1{
										//todo AMF应该使用allowed NSSAI中匹配默认S-NSSAI的S-NSSAI作为S-NSSAI
										nasMessage.NasMessage.Snssai = append(nasMessage.NasMessage.Snssai,handler.AMFContext.AllowedNssai[0])
									}else{
										//todo AMF应该基于operator policy从allowed NSSAI中选择一个S-NSSAI
										if len(nasMessage.NasMessage.Dnn) > 0{
											//todo AMF应该使用UE请求的DNN作为AMF确定的DNN

										}else{
											if len(getUserSubscriptionContextDnnFromUdm()) > 0{
												//todo AMF应该使用默认DNN作为AMF确定的DNN
												nasMessage.NasMessage.Dnn = handler.AMFContext.
											}else{
												//todo AMF应该使用本地配置的DNN作为AMF确定的DNN
											}
										}
									}

								}

							}
						*/
					} else {
						if getNetWorkSelectedDnn() == "LADN DNN" {
							determineUePresenceInLADNServiceArea(ue)
						}
					}
					//todo 1.AMF应该存储对应PDU会话ID和UE的PDU上下文
					ue.SmContextList[nasMessage.PduSessionId] = &smContext
					//todo 2.AMF应将存储的PDU上下文中的SMF ID设置为从UDM获取的用户订阅上下文中DNN对应的SMF ID
					smContext.SmfUri = SmfSelection()
					//todo 3.AMF应该推进5GSM message、PDU session ID、S-NSSAI、mapped S-NSSAI（如果漫游可用）、AMF确定的DNN、网络确定的
					//todo DNN（不同于AMF确定的DNN）、request type、MA PDU  session information、LADN服务域的UE存在性（如果收到的DNN对应
					//todo LADN DNN）给PDU上下文的SMF ID标识的SMF

				} else if ok == false && (nasMessage.RequestType == utils.ExistingPDUSession || nasMessage.RequestType == utils.MAPDURequest) {
					//todo 1.AMF通过匹配从UE收到的PDU会话ID检索SMF ID，否则通过匹配从UE收到的DNN来检索SMF ID，使得SMF ID包含对应于UE的HPLMN或当前PLMN的PLMN标识
					//todo 2.AMF应该存储对应PDU会话ID和UE的PDU上下文
					ue.SmContextList[nasMessage.PduSessionId] = &smContext
					//todo 3.AMF应该在PDU上下文中设置SMF ID为检索到的SMF ID
					smContext.SmfUri = SmfSelection()
					//todo 4.AMF应该推进5GSM message、PDU session ID、S-NSSAI、mapped S-NSSAI（如果漫游可用）、DNN（如果收到）、request type给PDU上下文的SMF ID标识的SMF

				} else if ok == false && nasMessage.RequestType == utils.InitialEmergencyRequest && getEmergencyPDUSessionFromUe(ue) == nil {
					if getEmergencyPDUSessionFromUe(ue) == nil {
						if SMFSelectedSuccessful() == false {
							//todo 1.如果已配置，则AMF应该使用AMF紧急配置数据里的紧急DNN作为DNN
							//todo 2.如果已配置，则AMF应该从紧急DNN中选择SMF或者使用AMF紧急配置数据里的静态配置的SMF
						} else {
							//todo 1.AMF应该存储对应PDU会话ID和UE的PDU上下文
							ue.SmContextList[nasMessage.PduSessionId] = &smContext
							//todo 2.AMF应该设置存储的PDU上下文的SMF ID为选择的SMF的SMF ID
							smContext.SmfUri = SmfSelection()
							//todo 3.AMF应该设置PDU上下文的标识为紧急PDU会话
							//skip
							//todo 4.AMF应该推进5GSM message、PDU session ID、S-NSSAI（如果AMF紧急配置数据已配置）、DNN（如果AMF紧急配置数据已配置）、request type给PDU上下文的SMF ID标识的SMF
							//skip
						}
					} else {
						//todo 1.AMF应该存储对应PDU会话ID和UE的PDU上下文
						ue.SmContextList[nasMessage.PduSessionId] = &smContext
						//todo 2.AMF应该设置已存储的PDU上下文的SMF ID为UE的另一个PDU上下文的SMF ID
						smContext.SmfUri = SmfSelection()
						//todo 3.AMF应该推进5GSM message、PDU session ID、S-NSSAI（如果AMF紧急配置数据已配置）、DNN（如果AMF紧急配置数据已配置）、request type给PDU上下文的SMF ID标识的SMF
						//skip
					}
				} else if ok == true && nasMessage.RequestType == utils.ExistingEmergencyPDUSession && pduSession.PduSessionType == models.Emergency_Request {
					//todo 1.AMF应该推进5GSM message、PDU session ID、S-NSSAI（如果AMF紧急配置数据已配置）、DNN（如果AMF紧急配置数据已配置）、request type给PDU上下文的SMF ID标识的SMF
				} else if ok == false && nasMessage.RequestType == utils.ExistingEmergencyPDUSession && AMFRetrievesAnSMFIDAssociatedWithEmergencyServices() {
					//todo 1.AMF应该存储对应PDU会话ID和UE的PDU上下文
					//todo 2.AMF应该设置存储的PDU上下文的SMF ID为检索到的SMF ID
					//todo 3.AMF应该推进5GSM message、PDU session ID、S-NSSAI（如果AMF紧急配置数据已配置）、DNN（如果AMF紧急配置数据已配置）、request type给PDU上下文的SMF ID标识的SMF
				}
			} else {
				oldPduSession, oldOk := ue.SmContextList[nasMessage.OldPduSessionId]
				if oldOk == true && ok == false && nasMessage.RequestType == utils.InitialRequest {
					if amfReceivedReallocationFromSmf() {
						//todo 1.AMF应该存储对应PDU会话ID和UE的PDU上下文
						//todo 2.AMF应该设置已存储的PDU上下文的SMF ID为old pdu会话ID和UE对应PDU上下文的SMF ID
						if oldPduSession.Dnn == "LADN DNN" {
							determineUePresenceInLADNServiceArea(ue)
						}
						//todo 3.AMF应该推进5GSM message、PDU session ID、old PDU session ID、S-NSSAI（如果收到）、mapped S-NSSAI（如果漫游可用）、
						//todo DNN、request type、LADN服务域的UE存在性（如果收到的DNN对应一个LADN DNN）给PDU上下文的SMF ID标识的SMF
					} else if amfReceivedReallocationFromSmf() {
						if SMFSelectedSuccessful() == false {
							if nasMessage.Snssai == nil {
								if len(handler.AMFContext.AllowedNssai) == 1 {
									//todo AMF应该使用allowed NSSAI的这一个S-NSSAI作为S-NSSAI
								} else if len(handler.AMFContext.AllowedNssai) > 1 {
									if len(getUserSubscriptionContextAllowedNssaiFromUdm()) == 1 {
										//todo AMF应使用与默认 S-NSSAI 匹配的allowed NSSAI 中的 S-NSSAI
									} else {
										//todo AMF应该基于operator policy 从allowed NSSAI中选择一个S-NSSAI
									}
								}
								if oldPduSession.Dnn == "LADN DNN" {
									determineUePresenceInLADNServiceArea(ue)
								}
							}
						} else {
							//todo 1.AMF应该存储对应PDU会话和UE的PDU上下文
							//todo 2.AMF应该设置PDU上下文的SMF ID为已选择SMF 的ID
							//todo 3.AMF应该推进5GSM message、PDU session ID、old PDU session ID、 S-NSSAI、mapped S-NSSAI（如果漫游可用）、
							//todo DNN、request type、MA PDU session information、LADN服务域的UE存在性（如果收到的）给PDU会话ID和UE确定的PDU上下文的SMF ID标识的SMF
						}
					}
				}
			}
			//message.SendDLNasTransport(ue,utils.PDUSessionEstablishmentAccept,0x01)//测试通过
			smContextCreateDataJson, err := json.Marshal(smContextCreateData)
			if err != nil {
				handler.Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
			}
			reader := bytes.NewReader(smContextCreateDataJson)
			resp, err := http.Post(SmfSelection()+"/1",
				"application/json;charset=utf-8",
				reader)

			// var resp *http.Response
			// if flag == 0 {
			// 	resp, err = http.Post(SmfSelection()+"/1",
			// 		"application/json;charset=utf-8",
			// 		reader)
			// 	flag = 1
			// }else if flag ==1{
			// 	resp, err = http.Post(SmfSelection()+"/2",
			// 		"application/json;charset=utf-8",
			// 		reader)

			// }

			handler.Logger.Info("nas/nasfunc[AMF]Pdu Session Establishment Step 3:Send Pdu Session Create SM Context Request")
			if err != nil {
				handler.Logger.Error("[AMF]Accept Pdu Session Create SM Context Response Failed!!!")
				return err
			}
			defer resp.Body.Close()
			body, err := ioutil.ReadAll(resp.Body)
			if err != nil {
				handler.Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
			}
			var smContextCreatedData models2.SmContextCreatedData
			if err = json.Unmarshal(body, &smContextCreatedData); err != nil {
				handler.Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
			}
			info := fmt.Sprintf("**PduSessionId is %d,SmContextId is %s", smContextCreatedData.PduSessionId,
				smContextCreatedData.SmContextId)
			handler.Logger.Info("nas/nasfunc[AMF]" + (string(body)) + info)

			//fmt.Println(string(body))
			//保存pdu session对应的smf id

			smContext.SmfID = smContextCreatedData.SmContextId

			//fmt.Printf("PduSessionId is %d,SmContextId is %s\ntest succeed\n",smContextCreatedData.PduSessionId,
			//	smContextCreatedData.SmContextId)
			return nil
		}
	}
	return nil
}

//用于处理下行NAS传输的通用过程
func CommonProcedureDLNASTransport(ue *models.AMFUe, N1N2MessageTransferReqData models.N1N2MessageTransferReqData, transportType string) error {
	switch transportType {
	case "5GSM":
		{
			pduSessionId := N1N2MessageTransferReqData.PduSessionId
			payloadContainerType := utils.N1SMInformation
			n1MessageContainer := N1N2MessageTransferReqData.N1MessageContainer
			if err := message.SendDLNasTransport(ue, utils.DLNASTransport, pduSessionId, payloadContainerType, n1MessageContainer); err != nil {
				return err
			}
		}
	}
	return nil
}

//AMF收到了来自SMF的重分配请求指示表示SMF将被重新使用
//AMF收到了来自SMF的重分配请求指示表示SMF将被重新分配

// AMF 检索与紧急服务相关联的 SMF ID使得 SMF ID 包含与当前 PLMN 对应的PLMN identity
func AMFRetrievesAnSMFIDAssociatedWithEmergencyServices() bool {
	return false
}

// AMF没有此UE的另一个为emergency  PDU session的PDU上下文
func getEmergencyPDUSessionFromUe(ue *models.AMFUe) *models.PduSessionContext {
	return nil
}

// AMF确定LADN服务域的UE存在性
func determineUePresenceInLADNServiceArea(ue *models.AMFUe) bool {
	return false
}

// 网络选择的DNN是LADN DNN
func getNetWorkSelectedDnn() string {
	return "LADN DNN"
}

// 从UDM获得的用户订阅上下文包含对于S-NSSAI的默认DNN
func getUserSubscriptionContextDnnFromUdm() string {
	return ""
}

// 从 UDM 获取的用户订阅上下文的allowed NSSAI 中仅包含一个默认的 S-NSSAI
func getUserSubscriptionContextAllowedNssaiFromUdm() []models.Snssai {
	return []models.Snssai{}
}

// AMF从SMF处收到了重分配请求指示
func amfReceivedReallocationFromSmf() bool {
	return false
}

// PDU会话ID指明的PDU会话的S-NSSAI允许目标接入类型
func SNSSAIAllowAccessType() bool {
	return false
}

// SMF选择成功
func SMFSelectedSuccessful() bool {
	return false
}

// SmfSelection customized
// 功能:SMF选择
func SmfSelection() string {
	return fmt.Sprintf("http://%s:%s/sm-contexts", config2.SmfIp, config2.SmfPort)
}
