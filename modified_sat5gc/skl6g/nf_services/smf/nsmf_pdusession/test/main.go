package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	models_amf "source/skl6g/nf_services/amf/models"
	"source/skl6g/nf_services/smf/models"
)

func main() {
	//testPostSmContexts()
	//testN1N2MessageTransfer()
	//testUpdateSmContexts()
	testModifySmContexts()
	//testSMContextStatusNotify()
}

func testPostSmContexts() {
	SmContextCreateData := models.SmContextCreateData{
		Supi:         "123456",
		RequestType:  models.RequestType(models.EXISTING_PDU_SESSION),
		Dnn:          "dnn-123456",
		AnType:       models.AccessType("3_GPP_ACCESS"),
		PduSessionId: 123,
	}
	SmContextCreateDataJson, _ := json.Marshal(SmContextCreateData)
	reader := bytes.NewReader(SmContextCreateDataJson)
	rsp, err := http.Post("http://127.0.0.1:8084/sm-contexts/",
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("http post err:", err)
	}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var SmContextCreatedData models.SmContextCreatedData
	err = json.Unmarshal(result, &SmContextCreatedData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("response data: " + string(result))
}

func testN1N2MessageTransfer() {
	SmContextCreateData := models.SmContextCreateData{
		Supi:         "123456",
		RequestType:  models.RequestType(models.EXISTING_PDU_SESSION),
		PduSessionId: 123,
	}
	SmContextCreateDataJson, _ := json.Marshal(SmContextCreateData)
	reader := bytes.NewReader(SmContextCreateDataJson)
	addr := fmt.Sprintf("http://%s:%s/sm-contexts/postTransfer", "127.0.0.1", "8084")
	rsp, err := http.Post(addr, "application/json;charset=utf-8", reader)
	if err != nil {
		fmt.Println("http post err:", err)
	}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var N1N2MessageTransferRspData models_amf.N1N2MessageTransferRspData
	err = json.Unmarshal(result, &N1N2MessageTransferRspData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("resp data: ", string(result))
}

func testUpdateSmContexts() {
	SmContextUpdateData := models.SmContextUpdateData{
		//RequestType: models.RequestType(models.INITIAL_REQUEST),
		N2SmInfo: models.RefToBinaryData{
			ContentId: "12345",
		},
	}
	SmContextUpdateDataJson, _ := json.Marshal(SmContextUpdateData)
	reader := bytes.NewReader(SmContextUpdateDataJson)
	amfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s", "127.0.0.1", "8084", "nsmf_comm/v1/update")
	rsp, err := http.Post(amfAddress,
		"application/json;charset=utf-8",
		reader)
	if err != nil {
		fmt.Println("http post err:", err)
	}
	defer rsp.Body.Close()
	result, _ := ioutil.ReadAll(rsp.Body)
	var SmContextUpdatedData models.SmContextUpdatedData
	err = json.Unmarshal(result, &SmContextUpdatedData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("response data: " + string(result))
}

func testModifySmContexts() {
	/*-----------------------------------request----------------------------------*/
	//空request
	var req []byte
	reader := bytes.NewReader(req)
	smfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s", "127.0.0.1", "8084", "nsmf_comm/v1/modify")
	rsp, err := http.Post(smfAddress, "application/json;charset=utf-8", reader)
	if err != nil {
		fmt.Println("http post err: ", err)
	}
	defer rsp.Body.Close()
	/*-----------------------------------response----------------------------------*/
	result, err := ioutil.ReadAll(rsp.Body)
	var SmContextUpdatedData models.SmContextUpdatedData
	err = json.Unmarshal(result, &SmContextUpdatedData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("response data: ", string(result))
	/*--------------------request from UpdateN1N2MessageTransfer-------------------*/
	result, err = ioutil.ReadAll(rsp.Body)
	var N1N2MessageTransferReqData models_amf.N1N2MessageTransferReqData
	err = json.Unmarshal(result, &N1N2MessageTransferReqData)
	if err != nil {
		fmt.Println("json.Unmarshal err:", err)
	}
	fmt.Println("request data: ", string(result))
	/*--------------------response from UpdateN1N2MessageTransfer-------------------*/
	rspN1N2Msg := "Msg Transfer Success"
	rspN1N2MsgJson, err := json.Marshal(rspN1N2Msg)
	if err != nil {
		fmt.Println("Marshal err: ", err)
	}
	reader = bytes.NewReader(rspN1N2MsgJson)
	rsp, err = http.Post(smfAddress, "application/json;charset=utf-8", reader)
	if err != nil {
		fmt.Println("http post err: ", err)
	}
	defer rsp.Body.Close()
}

func testSMContextStatusNotify() {
	//接受来自smf的response

}
