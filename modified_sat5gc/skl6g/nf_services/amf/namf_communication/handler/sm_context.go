package handler

/********************************
**       Standard procedure    **
**   Pdu Session Establishment **
**           step 5            **
*********************************/


/********************************************
**            Standard procedure           **
**        Pdu Session Establishment        **
**                 step 5                  **
**  Pdu Session Create SM Context Response **
**                 SMF--->AMF              **
********************************************/

import (
	"encoding/json"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	config2 "source/skl6g/config"
	models2 "source/skl6g/nf_services/amf/models"
	models3 "source/skl6g/nf_services/smf/models"
)

// HandleSmContextCreatedData customized
// 功能:处理SmContextCreatedData
func HandleSmContextCreatedData(c echo.Context) error {
	var smContextCreatedData models3.SmContextCreatedData
	ueContextId := c.Param("ueContextId")
	/*------------------------------ioutil------------------------------*/
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Io Util Read All Err", zap.Error(err))
	}
	if err = json.Unmarshal(result, &smContextCreatedData); err != nil {
		c.String(http.StatusInternalServerError, "AMF Accept SmContextCreatedData Failed")
		Logger.Fatal("[AMF]Json Unmarshal Err", zap.Error(err))
	}
	c.String(http.StatusOK, "AMF Accept SmContextCreatedData")
	Logger.Info("[AMF]Accept Pdu Session Establishment Create SM Context Response")

	smContext := models2.SmContext{
		SmfID:             smContextCreatedData.SmContextId,
		SmfUri:            config2.SmfIp + ":" + config2.SmfPort,
		UserLocation:      models2.UserLocation{},

	}
	AMFContext.Ue[ueContextId].SmContextList[smContextCreatedData.PduSessionId] = &smContext
	return nil
}
