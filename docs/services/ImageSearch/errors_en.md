# ImageSearch (ImageSearch) Error Codes

This file is the model error code table for all operations of the service ImageSearch. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| MMS.0001 |  | Insufficient permissions. | The service has not been enabled. Enable the service and try again. |
| MMS.0002 |  | The current user does not have the permissions to perform this operation. | Check the permissions of the current account and authorize the account. |
| MMS.0003 |  | 1. Invalid input parameter.
2. The request parameter is missing or empty. | 1. Check whether the input parameter is correct.
2. Check whether mandatory fields are missing in the request body. For details, see the API request description. |
| MMS.1001 |  | The service instance does not exist. | Check whether the service instance exists. |
| MMS.1002 |  | The number of service instances exceeds the upper limit. | Contact Huawei Cloud technical support. |
| MMS.1003 |  | The length of the service description exceeds the upper limit. | Check whether the service description contains no more than 512 characters. |
| MMS.1004 |  | The instance name already exists. | Check whether the instance already exists. |
| MMS.1005 |  | The service type does not exist. | Check whether the service type is correct. |
| MMS.1006 |  | The user does not exist. | Check whether the username is correct. |
| MMS.1007 |  | The service type does not exist. | Check whether the service type is supported. |
| MMS.1008 |  | The service template does not exist. | Check whether the service template exists. |
| MMS.1009 |  | The plugin type does not exist. | Check whether the plugin type is supported. |
| MMS.1010 |  | The plugin type does not exist. | Check whether the plugin type exists. |
| MMS.1011 |  | No plugin template does not exist. | Check whether the plugin template exists. |
| MMS.1012 |  | The service template does not exist. | Check whether the service template exists. |
| MMS.1013 |  | The ES cluster does not exist. | Check whether the cluster name is correct. |
| MMS.1014 |  | Failed to build the service flow. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| MMS.1015 |  | Failed to import user data to the database. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| MMS.1016 |  | Failed to process the index. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| MMS.1018 |  | Failed to query the service instance. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| MMS.1019 |  | 1. The data already exists.
2. The data does not exist. | Check whether the data already exists. |
| MMS.1020 |  | The number of custom tags exceeds the upper limit. | Check whether the number of custom tags exceeds the upper limit of the service instance. |
| MMS.1021 |  | Invalid custom tag. | Enter a correct custom tag. |
| MMS.1022 |  | The custom tag is missing. | Check the custom tags. |
| MMS.1023 |  | The current service instance does not support the search type. | Check whether the search type is supported by the service instance. For details about the search type, see Search Type. |
| MMS.1024 |  | Incorrect configuration item. | Check whether the configuration items entered during instance creation are correct. |
| MMS.1025 |  | The current configuration item is not included in the service template. | Check whether the configuration item is correct. |
| MMS.1026 |  | Some configuration items are missing. | Check whether all configuration items are specified. |
| MMS.1027 |  | The custom tag is invalid. | Check whether the custom tag is correct. |
| MMS.1028 |  | The custom tag is missing. | Check the custom tags. |
| MMS.1029 |  | Duplicate custom tags. | Check the custom tags. |
| MMS.1031 |  | The account has been frozen due to suspicious activities. | Contact Huawei Cloud technical support to query the violation information and handle the account according to the instructions of the customer service personnel. |
| MMS.1032 |  | Account error. | 1. Check whether your account is in arrears. If the account is in arrears, top up your account and it will be automatically unfrozen.
2. If the account is not in arrears, contact Huawei Cloud technical support. |
| ModelArts.0203 |  | Invalid token. | Check whether the token is correct. |
| ModelArts.4101 |  | The token is empty. | The HTTP request header does not contain the token request authentication information of x-auth-token. Check the request. |
| ModelArts.4102 |  | Failed to parse the token. | The token request authentication information of x-auth-token in the HTTP request header is incorrect. Check the sent request and token. |
| ModelArts.4103 |  | Invalid token. | The token request authentication information of x-auth-token in the HTTP request header is incorrect. Check the sent request and token. |
| ModelArts.4104 |  | The size of the request body is invalid. | Check the length of the request body. The size of the request body after Base 64 encoding cannot exceed 10 MB. |
| ModelArts.4105 |  | The JSON format of the request body is incorrect. | Check the JSON format of the request body. |
| ModelArts.4106 |  | Your account has been suspended. | Check the user resource status. For details about the reason why an account is suspended, see Why is My Account Suspended? |
| ModelArts.4201 |  | The request URL does not contain a service ID. | Check whether the request URL contains the service ID. |
| ModelArts.4202 |  | The request URL format is incorrect. | Check whether the format of the request URL is valid. |
| ModelArts.4203 |  | You do not have the access permission. | Check whether the account has the access permission. |
| ModelArts.4204 |  | Failed to request the service. The service is not enabled. | 1. Go to the ImageSearch management console to enable the service.
2. If the service has been subscribed to, check whether the region (or account) where the service is subscribed to is the same as the region (or account) where the service is called. If they are the same, check whether the URL of the API is spelled correctly. |
| ModelArts.4302 |  | Failed to access the service. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| ModelArts.4401 |  | The maximum number of concurrent requests exceeds the upper limit. | Contact Huawei Cloud technical support. |
| ModelArts.4402 |  | Service processing timed out. | 1. Unstable network. Please try again later.
2. If the fault persists, contact Huawei Cloud technical support. |
| ModelArts.4702 |  | Failed to obtain the OBS agency. | Check whether the OBS agency has been enabled for the service. |
| ModelArts.4703 |  | The OBS URL is invalid. | Check whether the OBS URL is correct. |
| ModelArts.4704 |  | Failed to obtain the OBS file. | Check whether the OBS file exists. |
| ModelArts.4705 |  | The OBS file size exceeds the upper limit. | Check the size of the OBS file and ensure that the file does not exceed the size limit. |
| ModelArts.4706 |  | The OBS file does not exist. | Check whether the corresponding file exists. |
| APIG.0101 |  | The API to be accessed does not exist or has not been published in the environment. | 1.	Check whether the API URL is correct. For example, check whether the project ID is included in the URL.
2.	Check whether the region information in the URI corresponds to the 1.3 Endpoints configured for the invoked service.
3.	Check whether the HTTP request method (such as POST and GET) is correct.
4.	Check whether the URI information is correct. |
| APIG.0201 |  | Request timed out. | 1.	Check whether the original API call requests are excessively frequent. If so, check the return value in the code and resend the requests later (for example, 2 to 5 seconds later). You can also check whether the result of the previous request is returned at the backend. After the result of the previous request is returned, send the next request.
2.	Check whether the image is too large or the network delay is too long. If the image is too large, compress the image in proportion while ensuring the image definition. If the network delay is long, increase the network transmission speed. |
| APIG.0301 |  | The IAM authentication information is incorrect.
1.	decrypt token fail: The token fails to be parsed.
2.	token expires: The token has expired.
3.	verify aksk signature fail: The AK/SK authentication fails.
4.	x-auth-token not found: The x-auth-token parameter is not found. | 1.	If the token fails to be parsed, check the method for obtaining the token, whether the request body is correct, whether the token is correct, and whether the environment for obtaining the token is the same as the environment for calling the token.
2.	If the token expires, obtain a new token that is valid permanently.
3.	Check whether the AK/SK pair is correct. For example, the SK corresponding to the AK is incorrect; an extra space is entered in the AK/SK pair.
4.	AK/SK-based authentication errors occur frequently. If an AK/SK pair fails to be authenticated for more than five consecutive times, the AK/SK pair is locked for 5 minutes (the AK/SK-based authentication is considered as an abnormal authentication request within 5 minutes). After 5 minutes, the AK/SK pair is unlocked and re-authenticated.
5.	Check whether the account is in arrears or frozen.
6.	Check whether the spelling of X-Auth-Token in the request header is correct. |
| APIG.0308 |  | The number of requests exceeds the default traffic limit of the service. | 1.	Please try again later. Check the return value in the code. If a concurrency error occurs, wait for a short period of time (for example, 2 to 5 seconds) and resend the request.
2.	You can also check whether the result of the previous request is returned at the backend. After the result of the previous request is returned, send the next request. |

