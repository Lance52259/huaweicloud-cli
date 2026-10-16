# Image (Image) Error Codes

This file is the model error code table for all operations of the service Image. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| AIS.0002 |  | The authentication token is abnormal. | Check whether the token is correct. |
| AIS.0003 |  | Failed to complete the request because of an internal service error. | Contact HUAWEI CLOUD technical support. Submit a service ticket. |
| AIS.0004 |  | The request is unauthorized. | The service has not been subscribed to. Subscribe to the service first. |
| AIS.0007 |  | The service has not been enabled yet. | Subscribe to the service. |
| AIS.0010 |  | The header is missing or left empty. | The HTTP request lacks mandatory header information. Check whether mandatory fields such as Content-type exist. |
| AIS.0011 |  | The request parameter is missing or left empty. | Check whether mandatory fields are missing in the request body. For details, see the request description of the corresponding API. |
| AIS.0012 |  | The request parameter is not supported. | Check whether the fields in the request are valid. For details, see the request description of the corresponding API. |
| AIS.0013 |  | The request method is not allowed. | Check the request method. |
| AIS.0014 |  | The JSON format of the input data is incorrect. | Check the JSON format of the input data. |
| AIS.0015 |  | Base_64 decoding of the input data is incorrect. | The Base_64 encoding of the image is incorrect. Check the Base_64 content. |
| AIS.0020 |  | The size of the request body exceeds the upper limit. | Check the request body size. |
| AIS.0021 |  | The requested file type is not supported. | Check the type of the requested file. |
| AIS.0022 |  | The URL is invalid. | Check the URL format. |
| AIS.0023 |  | The file stored on OBS is oversized. | Check whether the image format is supported. |
| AIS.0024 |  | Failed to obtain the file from OBS. The signature has expired or fails to pass the authentication. | The signature has expired or fails to pass the authentication. |
| AIS.0025 |  | The file stored on OBS is empty. | Upload the file to OBS first. |
| AIS.0026 |  | The token type is incorrect. The token of the project type must be used. | Use a token of the project type. |
| AIS.0027 |  | The account has been frozen. | Check whether the account is in arrears. |
| AIS.0028 |  | The job is not owned by the current user. | Check the current account. |
| AIS.0029 |  | Failed to download the file from the Internet. Check whether the URL of the file is correct and supported. | Check whether the URL of the file is correct and supported. |
| AIS.0030 |  | Failed to find the job. The job has expired or the passed job_id is incorrect. Check whether job_id is correct. | The task has expired and is cleared, or the job ID is incorrect. Check whether the job ID is correct. |
| AIS.0031 |  | The maximum number of uncompleted jobs has been reached. The submission of new jobs has been suspended. | The submission of new jobs has been suspended. |
| AIS.0032 |  | The monthly free calls have been used up. To continue to use the service, top up your account. | To continue to use the service, top up your account. |
| AIS.0201 |  | An exception occurred during the process of obtaining the input image. | Check the input image and obtain the image again. |
| AIS.0202 |  | The image format is not supported. | Check whether the image format is supported.  |
| AIS.0203 |  | The input parameter does not meet the requirements. | Check the parameter. |
| AIS.0204 |  | The color depth is not supported. | Check the configuration. |
| AIS.0205 |  | The resolution of the image exceeds the upper limit. | Check whether the image format is supported. |
| AIS.0206 |  | Algorithm calculation failed. | Check the configuration. Contact HUAWEI CLOUD technical support. Submit a service ticket. |
| AIS.0501 |  | The input parameter is invalid. | Check the parameter. |
| AIS.0502 |  | The image format is not supported. | Check whether the image format is supported.  |
| AIS.0503 |  | The image is damaged. | Check whether the image is damaged. If yes, re-upload an image file that meets the requirements. |
| AIS.0504 |  | The image size does not meet requirements. | Check whether the image size is supported.  |
| AIS.0505 |  | Failed to run the algorithm. | Contact HUAWEI CLOUD technical support. Submit a service ticket. |
| AIS.0506 |  | An internal error occurred. | Contact HUAWEI CLOUD technical support. Submit a service ticket. |
| APIG.0101 |  | The API does not exist or has not been published. | Check whether the entered API information is correct and whether the service is available in the corresponding region. Check whether the URL of the API is spelled correctly and whether the HTTP request method (such as POST and GET) is correct. Check whether the domain name and URI configured for service call are correct. |
| APIG.0201 |  | The request body is oversized. | Check whether the request body is oversized.   |
| APIG.0301 |  | 1. Incorrect IAM authentication information: Failed to decrypt the token. Check whether the entered token is complete.
2. The validity period of a token is 24 hours. If the token expires, obtain a new token and pass it.
3. The AK/SK authentication fails. Check whether the AK/SK is correct and whether the account is restricted due to arrears. | decrypt token fail: The token request authentication information of x-auth-token in the HTTP request header is incorrect. 
Check the sent request and token.token expires: The token expires. 
Obtain a new token and pass it.verify aksk signature fail: Check whether the AK and SK are correct and whether the account is in arrears. |
| APIG.0308 |  | The request is sent too fast and exceeds the default rate limit of the service. | The request is sent too fast and reaches the rate limit of the API. Reduce the request speed. If you have higher requirements on the request speed, submit a service ticket. |
| ModelArts.0203 |  | Invalid token. | Check whether the token is correct. |
| ModelArts.4101 |  | The token is empty. | The HTTP request header does not contain the token request authentication information of x-auth-token. Check the request. |
| ModelArts.4102 |  | Failed to parse the token. | The token request authentication information of x-auth-token in the HTTP request header is incorrect. Check the sent request and token. |
| ModelArts.4103 |  | The token is invalid. | The token request authentication information of x-auth-token in the HTTP request header is incorrect. Check the sent request and token. |
| ModelArts.4104 |  | The length of the request body is invalid. | Check the request body length. |
| ModelArts.4105 |  | The JSON format of the request body is incorrect. | Check the JSON format of the request body. |
| ModelArts.4106 |  | The account is restricted. | Check the user resource status. For details about the account restriction reason, see the description of the account center. |
| ModelArts.4107 |  | An exception occurred when obtaining the temporary AK/SK. | Contact HUAWEI CLOUD technical support and submit a service ticket. |
| ModelArts.4201 |  | The request URL does not contain the service ID. | Check the service ID in the request URL. |
| ModelArts.4202 |  | The request URL format is invalid. | Check the request URL format. |
| ModelArts.4203 |  | No access permission. | Check the access permission. |
| ModelArts.4204 |  | The API is not subscribed to. | Subscribe to this API. For details, see Subscribing to a Service. If the service has been subscribed to, check whether the region where the service is subscribed to is the same as the region where the service is called. If the region is correct, check whether the URL of the API is spelled correctly and whether the HTTP request method (such as POST and GET) is correct. |
| ModelArts.4601 |  | The external URL is invalid. | Check whether the entered URL is correct. |
| ModelArts.4603 |  | The file failed to be downloaded from the external URL. | Check whether the entered URL is correct. |
| ModelArts.4702 |  | The OBS agency failed to be queried. | Check whether the OBS agency has been enabled for the service. |
| ModelArts.4703 |  | The OBS URL is invalid. | Check the entered OBS URL. |
| ModelArts.4704 |  | Failed to obtain the OBS file. | Failed to download the OBS file. Check whether the file exists. |
| ModelArts.4705 |  | The OBS file is oversized. | Use a file that meets the service size limit as the input.  |
| ModelArts.4706 |  | The OBS file does not exist. | Failed to download the OBS file. Check whether the file exists. |
| AIP.0001 |  | The authentication token is abnormal. | Check whether the token is correct. |
| AIP.0500 |  | Failed to complete the request because of an internal service error. | Contact HUAWEI CLOUD technical support. Submit a service ticket. |
| AIP.0003 |  | The request is unauthorized. | Check the project ID in the request URL. |
| AIP.0004 |  | The service does not exist. | Check whether the service name or version is correct. |
| AIP.0005 |  | Lack Header or Header %s is empty. | Check the header. |
| AIP.0006 |  | Lack the request parameter, or the request parameter %s is empty. | Check the header. |
| AIP.0007 |  | The request parameter %s is incorrect. | Check the request parameters allowed by the service. |
| AIP.0008 |  | The request method %s is not allowed, allow is %s. | Check the request methods allowed by the service. |
| AIP.0009 |  | The JSON format of the input data is incorrect. | Check the JSON format of the input data. |
| AIP.0010 |  | The param:%s, val:%s , exceeds the range:[%s,%s]. | Check the correct range of parameters. |
| AIP.0011 |  | Service of %s has been subscribed. | Do not subscribe to the service repeatedly. |
| AIP.0012 |  | The input parameter is incorrect. | Checking Service Input Parameters |
| AIP.0013 |  | Lack the parameter %s, or the parameter is incorrect. | Checking Service Input Parameters |
| AIP.0014 |  | Data already exists. | Check the existing data. |
| AIP.0015 |  | Service of %s hasn't been subscribed. | Subscribe to the service first. |
| AIP.0016 |  | The request parameter is wrong. | Check the request parameters allowed by the service. |
| AIP.0017 |  | The task id %s not exist. | Check whether the task ID is correct or has expired. |
| AIP.0018 |  | Unable to get agency. | Check whether the agency function is enabled for the service. |
| AIP.0019 |  | Multi input is not supported in current service: [%s], version: [%s]. | Check whether the service supports multiple inputs. |

