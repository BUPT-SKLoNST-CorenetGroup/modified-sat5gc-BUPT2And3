# 参数表

## step 3——Nsmf_PDUSession_CreateSMContext Request

结构体名：SmContextCreateData

| 参数表       | 类型/值         |
| ------------ | --------------- |
| G5GUTI       | string          |
| Supi         | string          |
| Pei          | string          |
| PduSessionId | int32           |
| Dnn          | string          |
| SNssai       | snssai          |
| RequestType  | INITIAL_REQUEST |



## step 4—— Nsmf_PDUSession_CreateSMContext Response

结构体名：SmContextCreatedData

给AMF POST的时候需要在URL中带上**SmfId**参数

| 参数表       | 类型   |
| ------------ | ------ |
| PduSessionId | string |



## step 11——Namf_Communication_N1N2MessageTransfer

结构体名：N1N2MessageTransferReqData

给AMF POST的时候需要在URL中带上**UeContextId**参数



发送：

| 参数表             | 类型               |
| ------------------ | ------------------ |
| PduSessionId       | string             |
| SkipInd            | bool               |
| N1MessageContainer | N1MessageContainer |
| N2InfoContainer    | N2InfoContainer    |
| SmfId              | string             |



回复：

有错误返回错误，没有则返回一个cause

## step 15——Nsmf_PDUSession_UpdateSMContext Request

结构体名：SmContextUpdateData

| 参数表          | 类型/值         |
| --------------- | --------------- |
| RequestType     | INITIAL_REQUEST |
| N2SmInformation | N2SmInformation |





## step 17——Nsmf_PDUSession_UpdateSMContext Response

结构体名：SmContextUpdatedData

参数随意