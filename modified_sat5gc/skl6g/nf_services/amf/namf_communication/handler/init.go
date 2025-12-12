package handler

/***************************
**        Abstract        **
**      init AMF param    **
****************************/

/***************************************************
**           			func			          **
**  1.init AMF datastructure and global variables **
**  2.router reg							      **
**  3.if AMFContext is old then init an UEContext **
**  4.init logger								  **
*************************************************/
import (
	"errors"
	"math/rand"
	"net"
	"os"
	config2 "source/skl6g/config"
	"source/skl6g/nf_services/amf/models"
	models2 "source/skl6g/nf_services/smf/models"
	"strconv"

	"github.com/issue9/autoinc"
	"github.com/labstack/echo"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var AMFContext models.AMFContext
var ChinaMCC = "460"
var ChinaMobileMNC = []string{"00", "02", "04", "07", "08"}
var Logger *zap.Logger
var AMFUENGAPIDGenerator = autoinc.New(1, 1, 1)
var TMSIGenerator = autoinc.New(1, 1, 1)

func Init(e *echo.Group, port string) {
	var fileName string
	if port == config2.NewAmf {
		fileName = "new_amf.log"
	} else {
		fileName = "old_amf.log"
	}
	Logger = initLogger(fileName)
	initAMF()
	NewRouter(e)
	initUeContext(port)
}

func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}

func initLogger(fileName string) *zap.Logger {
	encoder := getEncoder()
	file, _ := os.Create(fileName)
	writeSyncer := zapcore.AddSync(file)
	core := zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel)
	logger := zap.New(core, zap.AddCaller())
	return logger
}

func initAMF() {
	AMFContext.Ue = make(map[string]*models.AMFUe)
	AMFContext.Ran = make(map[net.Conn]*models.AMFRan)

	AMFContext.Name = "BuptAmf"
	initPlmnSupportList() //208,93
	initServedGUAMIList() //208,93
	AMFContext.RelativeCapacity = 0xff

	AMFContext.AmfId = models.AmfId{
		AmfRegionId: "202",
		AmfSetId:    "1016",
		AmfPointer:  "0",
	}
	AMFContext.PlmnId = generateRandomPlmnId()
	AMFContext.AllowedNssai = make([]models.Snssai, 2)
	AMFContext.AllowedNssai[0].Sst = 1
	AMFContext.AllowedNssai[0].Sd = "010203"
	AMFContext.AllowedNssai[1].Sst = 1
	AMFContext.AllowedNssai[1].Sd = "112233"

	Logger.Info("[AMFContext]Initialization")
}

func initPlmnSupportList() {
	AMFContext.PlmnSupportList = make([]models.PlmnSupportItem, 0, models.MaxNumOfPLMNs)
	snssai := []models.Snssai{
		{
			Sst: 02,
			Sd:  "null",
		},
		{
			Sst: 02,
			Sd:  "112233",
		},
	}
	plmnSupportItem := models.PlmnSupportItem{
		PlmnId: models.PlmnId{
			Mcc: "460",
			Mnc: "00",
		},
		SNssaiList: snssai,
	}
	AMFContext.PlmnSupportList = append(AMFContext.PlmnSupportList, plmnSupportItem)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		plmnSupportItem := models.PlmnSupportItem{
			PlmnId: models.PlmnId{
				Mcc: ChinaMCC,
				Mnc: ChinaMobileMNC[i],
			},
			SNssaiList: snssai,
		}
		AMFContext.PlmnSupportList = append(AMFContext.PlmnSupportList, plmnSupportItem)
	}
	Logger.Info("initPlmnSupportList[AMF]")
}

func initServedGUAMIList() {
	AMFContext.ServedGUAMIList = make([]models.Guami, 0, models.MaxNumOfServedGuamiList)
	guami := models.Guami{
		PlmnId: models.PlmnIdNid{
			Mcc: "460",
			Mnc: "00",
		},
		AmfId: TransferAMFId(AMFContext.AmfId),
	}
	AMFContext.ServedGUAMIList = append(AMFContext.ServedGUAMIList, guami)
	for i := 0; i < len(ChinaMobileMNC); i++ {
		guami := models.Guami{
			PlmnId: models.PlmnIdNid{
				Mcc: ChinaMCC,
				Mnc: ChinaMobileMNC[i],
			},
			AmfId: TransferAMFId(AMFContext.AmfId),
		}
		AMFContext.ServedGUAMIList = append(AMFContext.ServedGUAMIList, guami)
	}
	Logger.Info("initServedGUAMIList[AMF]")
}

func initUeContext(port string) {
	plmnId := models.PlmnId{
		Mcc: "460",
		Mnc: "00",
	}
	supi := models.Supi{
		PlmnId: plmnId,
		Msin:   "1357924680",
	}
	g5GUTI := models.G5_GUTI{
		PlmnId: plmnId,
		AmfId: models.AmfId{
			AmfRegionId: AMFContext.AmfId.AmfRegionId, //202
			AmfSetId:    AMFContext.AmfId.AmfSetId,    //1016
			AmfPointer:  AMFContext.AmfId.AmfPointer,  //0
		},
		Tmsi: "00000000",
	}
	tmsi := models.G5_S_Tmsi{
		AmfSetId:   AMFContext.AmfId.AmfSetId,
		AmfPointer: AMFContext.AmfId.AmfPointer,
		Tmsi:       "00000000",
	}
	ueContext := models.AMFUe{
		NASFSM: nil,

		PlmnId:              generateRandomPlmnId(),
		Supi:                TransferSupi(supi),
		Suci:                "",
		UnauthenticatedSupi: false,
		Gpsi:                "",
		Pei:                 config2.Pei,
		Tmsi:                tmsi,
		Guti:                g5GUTI,

		RanUeNgapId: 1,
		AmfUeNgapId: 1,

		Location:         models.UserLocation{},
		RegistrationArea: make([]models2.Tai, 0),

		UeContextRequest:     false,
		RRCEstalishmentCause: "",

		ServingAmfChanged:        false,
		UeContextTransferReqData: nil,

		AccessType:    map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false},
		SmContextList: make(map[int32]*models.SmContext),
		AMFRan:        nil,
		SeafData:      models.SeafData{},
	}
	if port == config2.OldAmf {
		AMFContext.Ue[TransferG5_GUTI(g5GUTI)] = &ueContext
	}
	Logger.Info("initUeContext[AMF]completed")
}

func generateRandomPlmnId() models.PlmnId {
	var plmnid models.PlmnId
	plmnid.Mcc = "460"
	plmnid.Mnc = ChinaMobileMNC[rand.Intn(len(ChinaMobileMNC))]
	return plmnid
}

func RANUEFindbyRANUENGAPID(ran *models.AMFRan, ranUENGAPID int64) *models.AMFUe {
	ue, ok := ran.RANUe[ranUENGAPID]
	if ok {
		return ue
	} else {
		return nil
	}

}

func NewRANUE(ran *models.AMFRan, ranuengapid int64) (*models.AMFUe, error) {
	ranUE := models.AMFUe{
		AccessType: map[models.AccessType]bool{models.G3PP_ACCESS: true, models.NON_3_GPP_ACCESS: false},
	}

	amfuengapid, ok := AMFUENGAPIDGenerator.ID()
	if ok == false {
		Logger.Error("[NGAP]Allocate AMF UE NGAP ID error")
		return nil, errors.New("Allocate AMF UE NGAP ID error")
	}
	ranUE.RanUeNgapId = ranuengapid
	ranUE.AmfUeNgapId = amfuengapid
	ranUE.AMFRan = ran
	ran.RANUe[ranuengapid] = &ranUE

	ranUE.Guti.AmfId.AmfSetId = AMFContext.AmfId.AmfSetId       // "1016"
	ranUE.Guti.AmfId.AmfPointer = AMFContext.AmfId.AmfPointer   // "0"
	ranUE.Guti.AmfId.AmfRegionId = AMFContext.AmfId.AmfRegionId // "202"
	ranUE.Guti.PlmnId.Mcc = "460"
	ranUE.Guti.PlmnId.Mnc = "00"
	ranUE.SmContextList = make(map[int32]*models.SmContext)

	ranUE.T3512Value = 6
	ranUE.T3502Value = 54
	ranUE.AllowedNssai.AccessType = "3GPP_ACCESS"

	tmsi, ok := TMSIGenerator.ID()
	if ok == false {
		Logger.Error("[NGAP]Allocate AMF UE NGAP ID error")
		return nil, errors.New("Allocate AMF UE NGAP ID error")
	}
	ranUE.Guti.Tmsi = strconv.FormatInt(tmsi, 10)

	return &ranUE, nil
}
