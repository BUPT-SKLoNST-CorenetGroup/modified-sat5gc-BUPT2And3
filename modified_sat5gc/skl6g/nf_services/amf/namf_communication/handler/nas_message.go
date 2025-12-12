package handler

/******************************
**           Abstract        **
**       Handle NasMessage   **
*******************************/

/****************************************
**           Standard procedure        **
**        Pdu Session Establishment    **
**                  step1              **
**   Pdu Session Establishment Request **
**                RAN--->AMF           **
****************************************/

/********************************************
**           Standard procedure            **
**        Pdu Session Establishment        **
**                  step3                  **
**   Pdu Session Create SM Context Request **
**                 AMF--->SMF              **
********************************************/

/********************************************
**           Standard procedure            **
**        Pdu Session Establishment        **
**                  step5                  **
**  Pdu Session Create SM Context Response **
**                 SMF--->AMF              **
********************************************/
import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models3 "source/skl6g/nf_services/amf/models"
	models2 "source/skl6g/nf_services/smf/models"
	"github.com/labstack/echo"
	"go.uber.org/zap"
)

func HandleNasMessage(c echo.Context) error {
	var NasMessage models3.NasMessage
	var smContextCreatedData models2.SmContextCreatedData
	ueContextId := c.Param("ueContextId")

	/*------------------------------ioutil------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept NasMessage Failed")
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}

	if err = json.Unmarshal(result, &NasMessage); err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept NasMessage Failed")
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	c.String(http.StatusInternalServerError, "AMF Accept NasMessage Succeed")
	Logger.Info("[AMF]*********NasMessage is " + string(result))
	Logger.Info("[AMF]Pdu Session Establishment Step 1:Accept Pdu Session Establishment Request")
	// fmt.Println("*****NasMessage:",NasMessage)
	/*------------------------------Pdu Session Establishment Step 1------------------------------*/
	amfUe := GetAMFUe(ueContextId, NasMessage.AccessType)
	if NasMessage.PduSessionType == models3.Initial_Request {

		for _, y := range amfUe.SmContextList {
			if y.PduSessionId == NasMessage.PduSessionId {
				problemDetails := models3.ProblemDetails{
					Cause: "PDU Session ID Existed",
				}
				problemDetailsJson, err := json.Marshal(problemDetails)
				if err != nil {
					fmt.Println("json marshal err", err)
					return err
				}
				return c.JSON(http.StatusForbidden, problemDetailsJson)
			}
		}
	}

	if len(NasMessage.Snssai) == 0 {
		NasMessage.Snssai = append(NasMessage.Snssai, GetSnssai())
	}

	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].SNssai = NasMessage.Snssai[0]

	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].AccessType = NasMessage.AccessType
	/*------------------------------Pdu Session Establishment Step 3------------------------------*/
	smfAddress := SmfSelection()
	smContextCreateData := models2.SmContextCreateData{
		G5GUTI:       ueContextId,
		Supi:         amfUe.Supi,
		Pei:          amfUe.Pei,
		PduSessionId: NasMessage.PduSessionId,
		Dnn:          NasMessage.Dnn,
		SNssai:       models2.Snssai(NasMessage.Snssai[0]),
		RequestType:  models2.RequestType(models2.INITIAL_REQUEST),
	}
	smContextCreateDataJson, err := json.Marshal(smContextCreateData)
	if err != nil {
		Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
	}
	reader := bytes.NewReader(smContextCreateDataJson)
	resp, err := http.Post(smfAddress,
		"application/json;charset=utf-8",
		reader)
	Logger.Info("*[AMF]Pdu Session Establishment Step 3:Send Pdu Session Create SM Context Request")

	/*------------------------------Pdu Session Establishment Step 5------------------------------*/
	if err != nil {
		Logger.Error("[AMF]Accept Pdu Session Create SM Context Response Failed")
		return err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(body, &smContextCreatedData); err != nil {
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}

	info := fmt.Sprintf("PduSessionId is %d,SmContextId is %s", smContextCreatedData.PduSessionId,
		smContextCreatedData.SmContextId)
	Logger.Info("[AMF]" + (string(body)) + info)

	AMFContext.Ue[ueContextId].SmContextList[NasMessage.PduSessionId].SmfID = smContextCreatedData.SmContextId

	return nil
}

func SmfSelection() string {
	return fmt.Sprintf("http://%s:%s/sm-contexts", config2.SmfIp, config2.SmfPort)
}
