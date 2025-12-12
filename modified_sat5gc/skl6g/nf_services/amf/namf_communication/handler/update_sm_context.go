package handler

/********************************
**             Abstract        **
**   Pdu Session Establishment **
**            14、15、17        **
*********************************/

/********************************
**       Standard procedure    **
**   Pdu Session Establishment **
**           step 14           **
**    N2 Pdu Session Response  **
**           RAN--->AMF        **
*********************************/

/********************************
**       Standard procedure    **
**   Pdu Session Establishment **
**           step 15           **
**   Update SM Context Request **
**           AMF--->SMF        **
*********************************/

/********************************
**       Standard procedure    **
**   Pdu Session Establishment **
**           step 17           **
**  Update SM Context Response **
**           SMF--->AMF        **
*********************************/
import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models3 "source/skl6g/nf_services/amf/models"
	models2 "source/skl6g/nf_services/smf/models"
)

//HandleUpdateSMContext customized
//Pdu Session Establishment 14、15、17
func HandleUpdateSMContext(AMFUe models3.AMFUe, N2SmInfoType models2.N2SmInfoType, ContentId string, PduSessionId int32) error {

	/*------------------------------Pdu Session Establishment step15------------------------------*/
	var smContextUpdateData = models2.SmContextUpdateData{
		N2SmInfo: models2.RefToBinaryData{
			ContentId: ContentId,
		},
		N2SmInfoType: N2SmInfoType,
	}
	result, err := json.Marshal(smContextUpdateData)
	if err != nil {
		Logger.Fatal("[AMF]Json Marshal Err", zap.Error(err))
	}
	sender := bytes.NewReader(result)
	smfId := AMFContext.Ue[AMFUe.Supi].SmContextList[PduSessionId].SmfID
	smfAddress := fmt.Sprintf("http://%s:%s/sm-contexts/%s/modify", config2.SmfIp, config2.SmfPort, smfId)
	resp, err := http.Post(smfAddress,
		"application/json;charset=utf-8",
		sender)
	if err != nil {
		Logger.Error("[AMF]Send Pdu Session Update SM Context Request Failed", zap.Error(err))
		return err
	}
	result, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	Logger.Info("update_sm_context[AMF]Pdu Session Establishment Step 15:Send Pdu Session Update SM Context Request")
	return nil
}

func HandleUpdatedSMContext(c echo.Context) error {
	var SmContextUpdatedData models2.SmContextUpdatedData
	/*------------------------------ioutil------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
		return err
	}
	err = json.Unmarshal(result, &SmContextUpdatedData)
	if err != nil {
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
		return err
	}
	Logger.Info("[AMF]Pdu Session Establishment Step 17:Accept Update SMContext Response")
	/*------------------------------Pdu Session Establishment step17------------------------------*/
	return nil
}
