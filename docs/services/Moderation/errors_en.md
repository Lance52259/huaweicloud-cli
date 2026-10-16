# Moderation (Moderation) Error Codes

This file is the model error code table for all operations of the service Moderation. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| AIS.0002 |  | The authentication token is abnormal. | Check whether the token is correct. |
| AIS.0003 |  | Failed to complete the request because of an internal service error. | Contact HUAWEI CLOUD technical support and submit a service ticket. |
| AIS.0004 |  | The request is unauthorized. | The service has not been subscribed to. |
| AIS.0005 |  | The service does not exist. | The service does not exist. |
| AIS.0007 |  | The service has not been enabled yet. | Subscribe to the service. |
| AIS.0010 |  | The header is missing or left empty. | The HTTP request lacks mandatory header information. Check whether mandatory fields such as Content-type exist. |
| AIS.0011 |  | The request parameter is missing or left empty. | Check whether mandatory fields are missing in the request body. For details, see the request description of the corresponding API. |
| AIS.0012 |  | The request parameter is not supported. | Check whether the fields in the request are valid. For details, see the request description of the corresponding API. |
| AIS.0013 |  | The request method is not allowed. | Check the request method. |
| AIS.0014 |  | The JSON format of the input data is incorrect. | Check the JSON format of the input data. |
| AIS.0015 |  | Base 64 decoding of the input data is incorrect. | The Base 64 encoding of the image is incorrect. Check the Base 64 content. |
| AIS.0020 |  | The size of the request body exceeds the upper limit. | Check the request body size. |
| AIS.0021 |  | The requested file type is not supported. | Check the type of the requested file. |
| AIS.0022 |  | The URL is invalid. | Check the URL format. |
| AIS.0023 |  | The file stored in OBS is oversized. | Check whether the image format is supported by the service. |
| AIS.0024 |  | Failed to obtain the file from OBS.  | The signature has expired or fails to pass the authentication. |
| AIS.0025 |  | The file stored in OBS is empty. | Upload the file to OBS first. |
| AIS.0026 |  | Incorrect token type. | Use a token of the project type. |
| AIS.0027 |  | The account has been frozen. | Check whether the account is in arrears. |
| AIS.0028 |  | The job is not owned by the current user. | Check the current account. |
| AIS.0029 |  | Failed to download the file from the Internet. | Check whether the URL of the file is correct and supported. |
| AIS.0030 |  | Failed to find the job.  | The task has expired and is cleared, or the job ID is incorrect. Check whether the job ID is correct. |
| AIS.0031 |  | The maximum number of uncompleted jobs has been reached. | The submission of new jobs has been suspended. |
| AIS.0032 |  | The monthly free calls have been used up.  | To continue to use the service, top up your account. |
| AIS.0039 |  | Repeated stream push and moderation job creation. | If the expected moderation result is not called back and a message is displayed indicating repeated stream push during the moderation job creation, you can close the moderation job and create another one for the stream. |
| AIS.0401 |  | The input parameter is incorrect. | Enter a correct parameter. |
| AIS.0402 |  | The image format is not supported. | Check whether the image format is supported by the service.  |
| AIS.0403 |  | The image file has been damaged. | Upload the image again. |
| AIS.0404 |  | An exception occurs in Content Moderation. | Contact HUAWEI CLOUD technical support and submit a service ticket. |
| AIS.0405 |  | An internal error occurs. | Contact HUAWEI CLOUD technical support and submit a service ticket. |
| AIS.0501 |  | Check whether the request JSON is abnormal. | The request body is not in JSON format. |
| AIS.0502 |  | Check whether the Base 64 encoding and URL of the image are correct. | Check whether the Base 64 encoding of the image is correct and whether the image format is supported by the service.  |
| AIS.0504 |  | The image size does not meet requirements. | Check whether the image size meets the service requirements. |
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

