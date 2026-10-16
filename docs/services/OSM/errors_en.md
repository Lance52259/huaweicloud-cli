# OSM (OSM) Error Codes

This file is the model error code table for all operations of the service OSM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| OSM.01010001 |  | Param validation fail. | Check the parameter information by referring to the API document. |
| OSM.01010002 |  | No operation permission. | No operation permission. |
| OSM.01010003 |  | Account and password not match. | Check the account or password. |
| OSM.01010004 |  | Frequent urging. Remind later. | Frequent urging. Remind later. |
| OSM.01010005 |  | Upload accessory size exceeded limit today. | Upload accessory size exceeded limit today. |
| OSM.01010006 |  | Severity Id not exists. | Severity Id not exists. |
| OSM.01010007 |  | This tenant has no role to create a case. | Refer to the error information or contact technical support. |
| OSM.01010008 |  | Carbon copy email not valid. | Carbon copy email not valid, check the length and format. |
| OSM.01010009 |  | Can't create case because of customer benefit not match rule. | Check whether the current user supports plan rights and whether a fault report ticket can be created. |
| OSM.01010010 |  | Verify not pass. | Refer to the error information or contact technical support. |
| OSM.01010011 |  | Can't get customer info from token. | Refer to the error information or contact technical support. |
| OSM.01010012 |  | The type must be 0 or 1. | The type must be 0 or 1. |
| OSM.01010013 |  | The operation must be cancel or close or press or delete. | The operation must be cancel or close or press or delete. |
| OSM.01010014 |  | Internal server error. | Contact technical support. |
| OSM.01010015 |  | This case does not exist. | Check the case id or contact technical support. |
| OSM.01010016 |  | The createFeedbacktypeReq's feedbackCreateInfos cannot be empty. | Refer to the error information or contact technical support. |
| OSM.01010017 |  | Internal server error. | Contact technical support. |
| OSM.01010018 |  | Auth operate type not support. | Refer to the error information or contact technical support. |
| OSM.01010019 |  | The operation is illegal. | Refer to the error information or contact technical support. |
| OSM.01010020 |  | The customerId is exist. | Check the customerId. |
| OSM.01010021 |  | Cbh operation failed. | Contact technical support. |
| OSM.01010022 |  | The case has just been created, please press the case later. | Refer to the error information. |
| OSM.01010024 |  | Verify code resend too frequently. | The verification code is valid for 5 minutes. The verification code is sent once within 1 minute. Please wait or contact technical support. |
| OSM.01010026 |  | Get bussinesType fail. | Contact technical support. |
| OSM.01010027 |  | The sourceId is not exist. | Check the sourceId or contact technical support. |
| OSM.01010028 |  | The bussinesTypeId is not exist. | Check the bussinesTypeId or contact technical support. |
| OSM.01010029 |  | Get caseType fail. | Contact technical support. |
| OSM.01010030 |  | The caseTypeId is not exist. | Check the caseTypeId or contact technical support. |
| OSM.01010031 |  | The type is invalid. | Check the type or contact technical support. |
| OSM.01010032 |  | The authorization detail id is not exist. | Check the authorization detail id or contact technical support. |
| OSM.01010033 |  | The regionId is not exist. | Check the regionId or contact technical support. |
| OSM.01010034 |  | The status is illegal for this operation. | Check the status or contact technical support. |
| OSM.01010035 |  | No group operation permission. | Add the group operation permission or contact technical support. |
| OSM.01010036 |  | Exceeded the number of times the verify code send. | Refer to the error information or contact technical support. |
| OSM.01010037 |  | Exceeded the number of times the case limit was created. | Refer to the error information or contact technical support. |
| OSM.01010038 |  | Exceeded the number of times the case limit was created per day. | Refer to the error information or contact technical support. |
| OSM.01010039 |  | The labelId is not exist. | Check the labelId. |
| OSM.01010040 |  | LabelName already exist. | Change the label name and submit it again. |
| OSM.01010041 |  | The same domainId labels should not be over 30. | Refer to the error information or contact technical support. |
| OSM.01010042 |  | The same caseId labels should not be over 5. | 删除标签数量到5个或以下 |
| OSM.01010043 |  | The same caseId relations should not be over 3. | Delete the relation cases number to 3 or fewer. |
| OSM.01010044 |  | The case can not bind itself. | Refer to the error information or contact technical support. |
| OSM.01010045 |  | The accessory is invalid. | Refer to the error information or contact technical support. |
| OSM.01010046 |  | Re-apply and withdraw and Reject and Agree only if the authorization is pending status. | Refer to the error information or contact technical support. |
| OSM.01010047 |  | Target host connect time out. | Refer to the error information or contact technical support. |
| OSM.01010048 |  | the cases don't belong to the same person | Refer to the error information or contact technical support. |
| OSM.01010049 |  | the cases don't belong to the same businessOwnShip | Refer to the error information or contact technical support. |
| OSM.01010050 |  | the isv cases can be transferred only one by one | Refer to the error information or contact technical support. |
| OSM.01010051 |  | the operator is the currentHandler | Refer to the error information or contact technical support. |
| OSM.01010052 |  | businessOwnShip is not supported | Refer to the error information or contact technical support. |
| OSM.01010053 |  | only fault cases can be transferred to BP | Refer to the error information or contact technical support. |
| OSM.01010054 |  | The selected handler do not have the operation permission. | Refer to the error information or contact technical support. |
| OSM.01010055 |  | The customer of the current case do not have associated partner. | Refer to the error information or contact technical support. |
| OSM.01010056 |  | The partner of the current case customer is not in the whitelist. | Refer to the error information or contact technical support. |
| OSM.01010057 |  | partner is not exist. | Refer to the error information or contact technical support. |
| OSM.01010058 |  | The selected handler is not matched the partner of the current case customer belongs. | Refer to the error information or contact technical support. |
| OSM.01010059 |  | The customer of the current case has purchased support plan. | Refer to the error information or contact technical support. |
| OSM.01010060 |  | cannot get customerInfo. | Refer to the error information or contact technical support. |
| OSM.01010061 |  | The current case can not be processed by partner. | Refer to the error information or contact technical support. |
| OSM.01010062 |  | workFlowNode not exists | Refer to the error information or contact technical support. |
| OSM.0001 |  | Parameter verification error. | Check parameters. |
| OSM.0002 |  | Unauthorized | Check whether the token has expired or obtain a new token |
| OSM.0003 |  | Forbidden | Forbidden |
| OSM.0004 |  | Internal Server Error | Contact technical support engineers. |

