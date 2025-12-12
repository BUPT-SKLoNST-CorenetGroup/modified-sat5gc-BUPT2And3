package handler

/***********************************
**             Abstract           **
**  Handle N2 Pdu Session Request **
************************************/

/********************************
**       Standard procedure    **
**   Pdu Session Establishment **
**           step 12           **
**     N2 Pdu Session Request  **
**           AMF--->RAN        **
*********************************/
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	"source/skl6g/nf_services/amf/models"
)

func HandleN2PduSession(N1N2MessageTransferReqData models.N1N2MessageTransferReqData, ueContextId string) {
	Logger.Info("[AMF]Send N2 Message Transfer Request")
	var N2PduSessionRequest = models.N2PduSessionRequest{
		N2SmInformation:    N1N2MessageTransferReqData.N2InfoContainer.SmInfo,
		N1MessageContainer: N1N2MessageTransferReqData.N1MessageContainer,
		PduSessionId:       N1N2MessageTransferReqData.PduSessionId,
	}
	N2PduSessionRequestJson, err := json.Marshal(N2PduSessionRequest)
	if err != nil {
		Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
	}
	gnbAddress := fmt.Sprintf("http://%s:%s/gnb/%s/N2PduSessionRequest", config2.Ip, config2.GnbPort, ueContextId)
	reader := bytes.NewReader(N2PduSessionRequestJson)
	resp, err := http.Post(gnbAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		Logger.Fatal("[AMF]Send N2 Pdu Session Request Failed", zap.Error(err))
	}
	result, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	Logger.Info("n2_pdu_session[AMF]" + string(result))
}
