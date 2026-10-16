# NLP (NLP) Error Codes

This file is the model error code table for all operations of the service NLP. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| NLP.0000 |  | You do not have the OBT permission. | Apply for open beta test permission as prompted. |
| NLP.0101 |  | Authentication failed. | Correct the token ID and try again. |
| NLP.0102 |  | Authentication information is missing. | Add the authentication information and try again. |
| NLP.0103 |  | Cannot obtain the authentication information. | Correct the token ID and try again. |
| NLP.0301 |  | Request parameters are incorrect. | Correct the field names in the request parameters and try again. |
| NLP.0303 |  | The HTTP request method is not supported. | Check and modify the request method, and try again. |
| NLP.0304 |  | Failed to read HTTP message. | Check and modify the request message format, and try again. |
| NLP.0305 |  | The HTTP MIME type is not supported. | Check and modify the MIME type of the request, and try again. |
| NLP.0306 |  | The HTTP request timed out. | The background error occurs. Contact technical support. |
| NLP.0201 |  | Internal service error. | The background error occurs. Contact technical support. |
| NLP.0401 |  | The OBS Client is empty. | The background error occurs. Contact technical support. |
| NLP.0402 |  | Failed to close the OBS Client. | The background error occurs. Contact technical support. |
| NLP.0403 |  | Failed to upload files to OBS. | The background error occurs. Contact technical support. |
| NLP.0405 |  | Failed to download files from OBS. | The background error occurs. Contact technical support. |
| NLP.1101 |  | Failed to deliver the service. | The background error occurs. Contact technical support. |
| NLP.1102 |  | The returned parameter parsing error occurs. | The background error occurs. Contact technical support. |
| NLP.1201 |  | Failed to purchase a package. | The background error occurs. Contact technical support. |
| NLP.1202 |  | The product cannot be subscribed to. | The product cannot be subscribed to currently. Please subscribe to other products. |
| NLP.1203 |  | The account is in arrears. | Top up the account and try again. |
| NLP.1204 |  | The tenant resource is frozen. | The user resource is frozen. Check whether the account violates regulations or is in arrears. |
| NLP.1205 |  | Repeated purchase is not allowed. | The resource cannot be purchased repeatedly. |
| NLP.1206 |  | The username is unreal. | The username is unreal. Please use the real name and use/purchase the product again. |
| NLP.1207 |  | No purchase permission. | You do not have the purchase permission. Contact technical support. |
| NLP.3201 |  | Incorrect parameter. | The background error occurs. Contact technical support. |
| NLP.3202 |  | Failed to parse the template. | The background error occurs. Contact technical support. |
| NLP.3203 |  | Incorrect formula. | The background error occurs. Contact technical support. |
| NLP.3204 |  | The template resource does not exist. | The background error occurs. Contact technical support. |
| NLP.4101 |  | The file is empty or does not exist. | The background error occurs. Contact technical support. |
| NLP.4201 |  | An exception occurred when calling internal services of NLPU. | The background error occurs. Contact technical support. |
| NLP.4302 |  | An error occurred during internal data parsing. | The background error occurs. Contact technical support. |
| NLP.6101 |  | Internal error in the MT service. | Contact the service administrator. |
| NLP.6302 |  | Access reaches the upper limit. | Try again later. |
| NLP.6303 |  | Failed to obtain files from the OBS bucket. | Check whether the OBS bucket is in the public-read status. |
| NLP.6304 |  | The job does not exist. | Check whether the entered job ID is incorrect or the job has expired. |
| NLP.6305 |  | The document format is not supported. | Check whether the document format in the type field is correct. |
| NLP.6306 |  | Invalid file. | Check whether the file is empty or the file size is 0 bytes. |
| NLP.6307 |  | The number of document pages exceeds the upper limit. | Reduce the number of pages in the document for a single request. The upper limit is 250. |
| NLP.6308 |  | The job timed out. | Try again. |
| ModelArts.0203 |  | Invalid token. | Generate a new token and try again. |

