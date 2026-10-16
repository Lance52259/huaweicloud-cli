# PanguLargeModels (PanguLargeModels) Error Codes

This file is the model error code table for all operations of the service PanguLargeModels. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| PANGU.0010 |  | The request parameter is incorrect. | Enter correct request parameters and try again. For details, see the API usage guide. |
| PANGU.0011 |  | Authentication failed. | Contact service O&M personnel for assistance. |
| PANGU.0012 |  | The permission verification information is lost. | Contact service O&M personnel for assistance. |
| PANGU.0031 |  | An internal service error occurs. | Contact service O&M personnel for assistance. |
| PANGU.3254 |  | The resource does not exist. | Check whether projectId and deploymentId are correct. |
| PANGU.3259 |  | The model instance status is abnormal. | Check whether deploymentId is correct. |
| PANGU.3267 |  | The QPS exceeds the limit. | Please reduce the request frequency. |
| PANGU.3278 |  | Request parameters are missing. | Check whether the request parameters are correct. |
| PANGU.3306 |  | The accessed API model does not match the instance model. | Check whether the value of depolymentId is correct or contact service O&M personnel for assistance. |
| PANGU.3307 |  | The API service is not enabled for the account. | Check whether the API service has been enabled. |
| PANGU.3308 |  | The accessed API does not match the enabled API service. | Check whether the invoked API is correct or whether the API service needs to be enabled. |
| PANGU.3315 |  | The API model instance is not disclosed. | Check whether the value of depolymentId is correct or contact service O&M personnel for assistance. |
| PANGU.3317 |  | The maximum number of tokens is invalid. | Check whether the max_tokens parameter meets the requirements. |
| PANGU.3320 |  | The parameter transferred by the non-streaming inference service must be 1 or 2. | Check whether the request parameter n is correct or contact service O&M personnel for assistance. |
| PANGU.3321 |  | The value of n must be 1. | The value of n for the streaming inference service can only be 1. |

