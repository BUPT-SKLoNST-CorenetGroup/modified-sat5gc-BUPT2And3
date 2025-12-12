package handler

/***************************
**         Abstract       **
**     Hnadle N2Message   **
****************************/

/***************************
**   Standard procedure   **
**        UE Reg step3    **
**  Registration request  **
**      RAN--->New AMF    **
****************************/

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config3 "source/skl6g/config"
	config2 "source/skl6g/config/cfginstance"
	models2 "source/skl6g/nf_services/amf/models"
)

func HandleN2Message(c echo.Context) error {
	var N2Message models2.N2Message
	var ProblemDetails models2.ProblemDetails
	var UEContextTransferRspData models2.UeContextTransferRspData
	var UeRegStatusUpdateReqData *models2.UeRegStatusUpdateReqData
	var RegStatusUpdateRspData models2.UeRegStatusUpdateRspData
	/*------------------------------ioutil------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(result, &N2Message); err != nil {
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	Logger.Info("[AMF]UE Registration step 3:Accept N2Message")

	/*------------------------------main logic------------------------------*/
	G5_GUTI := TransferG5_GUTI(N2Message.RegistrationRequest.G5_GUTI)
	if N2Message.RegistrationRequest.UseG5_GUTI == true &&
		GetAMFUe(G5_GUTI, N2Message.RegistrationRequest.AccessType) == nil {
		UEContextTransferReqData := generateUEContextTransferReqData(N2Message)

		UEContextTransferReqDataJson, err := json.Marshal(&UEContextTransferReqData)
		if err != nil {
			Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
		}

		reader := bytes.NewReader(UEContextTransferReqDataJson)
		client := &http.Client{Transport: config2.Transport}
		transferServiceAddress := fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer", config3.Ip, config3.OldAmf, G5_GUTI)
		resp, err := client.Post(transferServiceAddress,
			"application/json;charset=utf-8",
			reader)
		Logger.Info("[AMF]UE Registration step 4:Request UEContextTransfer Service")

		if err != nil {
			Logger.Error("[AMF]UE Registration step 4:Request UEContextTransfer Service Failed", zap.Error(err))
			return err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		}

		if resp.StatusCode == http.StatusForbidden {
			Logger.Debug("[AMF]"+string(body), zap.Int("http code", http.StatusForbidden))
		} else if resp.StatusCode == http.StatusNotFound {
			if err := json.Unmarshal(body, &ProblemDetails); err != nil {
				Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
			}
			Logger.Debug("[AMF]Io Util Read All Err", zap.String("problem details", ProblemDetails.Cause))
		}

		if err = json.Unmarshal(body, &UEContextTransferRspData); err != nil {
			Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
		}

		SaveUEContext(G5_GUTI, &UEContextTransferRspData.UeContext, UEContextTransferReqData.AccessType)
		Logger.Info("[AMF]UE Registration step 5:Receive UEContextTransfer Service Response")


		if resp.StatusCode == http.StatusOK {
			UeRegStatusUpdateReqData = generateUERegStatusUpdateReqData(models2.TRANSFERRED)
		} else {
			UeRegStatusUpdateReqData = generateUERegStatusUpdateReqData(models2.NOT_TRANSFERRED)
		}

		UeRegStatusUpdateReqDataJson, err := json.Marshal(UeRegStatusUpdateReqData)
		if err != nil {
			Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
		}

		reader = bytes.NewReader(UeRegStatusUpdateReqDataJson)
		transferUpdateServiceAddress := fmt.Sprintf("https://%s:%s/namf-comm/v1/ue-contexts/%s/transfer-update", config3.Ip, config3.OldAmf, G5_GUTI)
		resp, err = client.Post(transferUpdateServiceAddress,
			"application/json;charset=utf-8",
			reader)
		Logger.Info("[AMF]UE Registration step 5-1:Request RegistrationStatusUpdate Service")

		if err != nil {
			Logger.Error("[AMF]UE Registration step 5-1:Request RegistrationStatusUpdate Service Failed", zap.Error(err))
			return err
		}
		defer resp.Body.Close()
		body, err = ioutil.ReadAll(resp.Body)
		if err != nil {
			Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		}

		if resp.StatusCode == http.StatusForbidden {
			Logger.Debug("[AMF]"+string(body), zap.Int("http code", http.StatusForbidden))
		} else if resp.StatusCode == http.StatusNotFound {
			if err := json.Unmarshal(body, &ProblemDetails); err != nil {
				Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
			}
			Logger.Debug("[AMF]Io Util Read All Err", zap.String("problem details", ProblemDetails.Cause))
		}

		if err = json.Unmarshal(body, &RegStatusUpdateRspData); err != nil {
			Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
		}
		Logger.Info("[AMF]UE Registration step 5-2:Receive RegStatusUpdate Response")

	} else {
	}
	Logger.Info("[AMF]UE Registration Steps 6——20 Skip")
	SendUERegistrationAccept(N2Message.RegistrationRequest)
	return nil
}

func generateUEContextTransferReqData(N2Message models2.N2Message) *models2.UeContextTransferReqData {
	var UeContextTransferReqData models2.UeContextTransferReqData
	UeContextTransferReqData.Reason = N2Message.N2Parameters.EstablishmentCause
	UeContextTransferReqData.AccessType = N2Message.RegistrationRequest.AccessType
	UeContextTransferReqData.PlmnId = N2Message.N2Parameters.PlmnId
	UeContextTransferReqData.RegistrationRequest = N2Message.RegistrationRequest
	return &UeContextTransferReqData
}

func generateUERegStatusUpdateReqData(TransferStatus models2.UeContextTransferStatus) *models2.UeRegStatusUpdateReqData {
	var UeRegStatusUpdateReqData models2.UeRegStatusUpdateReqData
	UeRegStatusUpdateReqData.TransferStatus = TransferStatus
	return &UeRegStatusUpdateReqData
}
