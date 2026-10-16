# IoTDM (IoTDM) Error Codes

This file is the model error code table for all operations of the service IoTDM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IOTDA.019527 | 403 | Operation not allowed. The instance flavor (%s) has been sold out. | Purchase instances of other specifications or contact Huawei technical support engineers. |
| IOTDA.019526 | 403 | Operation not allowed. The instance task cannot be retried. | Check whether the instance task is in the failed state. |
| IOTDA.019525 | 404 | The instance task does not exist. | Check whether the request parameters are correct or whether the instance task has been created. |
| IOTDA.019524 | 403 | The instance task does not exist. | contact customer service. |
| IOTDA.019523 | 403 | Insufficient account balance. Top up your account. | Top up your account. |
| IOTDA.019522 | 403 | Due to security reasons, your account has been restricted from purchasing certain pay-per-use cloud service resources according to the HUAWEI CLOUD Customer Agreement. If you have any questions, contact customer service. | contact customer service. |
| IOTDA.019521 | 403 | Operation not allowed. The basic instance end of marketing. | Complete the current transaction order of the instance. |
| IOTDA.019520 | 403 | Operation not allowed. The instance is Trading. | Please try again in 24 hours. |
| IOTDA.019519 | 403 | Operation not allowed. The number of operations on the instance has reached the daily limit. | Please try again in 24 hours. |
| IOTDA.019518 | 403 | Operation not allowed. Sub project is not allow to create instance. | Please use main project to create instance. |
| IOTDA.019517 | 403 | Operation not allowed. Please try again later. | Please try again later. |
| IOTDA.019516 | 403 | Operation not allowed. Please set the operation window first. | Set the operation window first. |
| IOTDA.019515 | 403 | Operation not allowed. The tag keys is duplicated. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.019514 | 403 | Operation not allowed. The number tag bind to this instance has reached the upper limit. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.019513 | 403 | Operation not allowed. The instance is not a post paid instance. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.019512 | 403 | Operation not allowed. The instance is frozen. | Check whether the instance has expired or is in arrears. |
| IOTDA.019511 | 403 | Operation not allowed. The instance is changing. | Please wait until the instance change is complete. |
| IOTDA.019510 | 403 | Operation not allowed. The instance is creating. | Please wait until the instance is created. |
| IOTDA.019509 | 400 | The current instance does not support external communication in a public network. Please enable SNAT function before trying again. | Please enable SNAT function before trying again. |
| IOTDA.019508 | 404 | The instance does not exist. | Check whether the request parameters are correct or whether the instance has been created. |
| IOTDA.019507 | 403 | Operation not allowed. The user does not have the permission of (%s). | Check the permissions of related cloud services. |
| IOTDA.019506 | 403 | The instance quota of the current flavor has reached the upper limit (%s). | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.019505 | 403 | Standard instance already sell out. | Contact Huawei technical support engineers. |
| IOTDA.019504 | 403 | The number of orders not paid exceeds the upper limit. | Contact Huawei technical support engineers. |
| IOTDA.019503 | 403 | The user account is restricted or frozen. | Check whether the user account is restricted or frozen. |
| IOTDA.019502 | 403 | This operation cannot be performed because real-name authentication has not been completed. | Check whether real-name authentication is complete for the account. |
| IOTDA.019501 | 400 | Invalid input. Project_id in token mismatches with project_id in url. | Check whether the value of project_id in the token is the same as that in the URL. |
| IOTDA.019500 | 400 | Invalid input. Project name of the token is invalid.List of supported projects is (%s). | Verify that the Project of the token is within the supported list. |
| IOTDA.000002 | 401 | Authentication failed. | Check whether the authentication parameters carried in the request are correct. |
| IOTDA.000001 | 500 | Internal server error. | Contact Huawei technical support engineers. |
| IOTDA.000020 | 500 | Decrypt IAM token failed. | Contact Huawei technical support engineers. |

