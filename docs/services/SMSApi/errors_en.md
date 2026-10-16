# SMSApi (SMSApi) Error Codes

This file is the model error code table for all operations of the service SMSApi. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| E000000 | 400 | The system is abnormal. Typically, this means SMS platform cannot parse the request format because the format is incorrect. | Check the SMS template and make sure that {} (curly braces) are used for variables, not regular parenthesis. Apply for a new template.
 Check whether the quotation marks in the value of templateParas are properly used. Refer to the code examples for reference.
 When calling the SMS Sending API, set templateParas to a character string. The value of templateParas and those of template variables require quotation marks. Use escape characters, single quotation marks, or double quotation marks properly.
 Example: templateParas='["3","'Gate of People's Park"]'
 When calling the Batch SMS Sending API, set templateParas to a character string array. The value of templateParas does not require quotation marks, but the value of each template variable does.
 Example: templateParas=["3","'Gate of People's Park"] |
| E000001 | 401 | Authentication fails. Check whether the authentication request is correct. | Check whether the HTTP message header contains the Authorization field. |
| E000002 | 400 | realm not contained in Authorization. | Check whether the Authorization field contains the realm attribute. |
| E000003 | 400 | profile not contained in Authorization. | Check whether the Authorization field contains the profile attribute. |
| E000004 | 400 | The value of realm in Authorization must be SDP. | Check whether the value of realm in the Authorization field is SDP. |
| E000005 | 400 | The value of profile in Authorization must be UsernameToken. | Check whether the value of profile in the Authorization field is UsernameToken. |
| E000006 | 400 | The value of type in Authorization must be Appkey. | Check whether the value of type in the Authorization field is Appkey. |
| E000007 | 400 | type not contained in Authorization. | Check whether the Authorization field contains the type attribute. |
| E000008 | 400 | WSSE not contained in Authorization. | Check whether the Authorization field contains WSSE. |
| E000020 | 400 | X-WSSE not contained in the HTTP header. | Check whether the HTTP message header contains the X-WSSE field. |
| E000021 | 400 | UserName not contained in X-WSSE. | Check whether the X-WSSE field contains the UserName attribute. |
| E000022 | 400 | Nonce not contained in X-WSSE. | Check whether the X-WSSE field contains the Nonce attribute. |
| E000023 | 400 | Created not contained in X-WSSE. | Check whether the X-WSSE field contains the Created attribute. |
| E000024 | 400 | PasswordDigest not contained in X-WSSE. | Check whether the X-WSSE field contains the PasswordDigest attribute. |
| E000025 | 400 | The format of Created is incorrect. | Check whether the format of the Created attribute in the X-WSSE field is correct. |
| E000026 | 400 | UsernameToken not contained in X-WSSE. | Check whether the X-WSSE field contains the UsernameToken attribute. |
| E000027 | 400 | Invalid request. | Check whether the parameters in the request are valid based on the parameter description and requirements in the API reference. |
| E000028 | 400 | Content_type is invalid. | Check whether the parameters in the request are valid based on the parameter description and requirements in the API reference. |
| E000040 | 400 | The value of ContentType must be application/x-www-form-urlencoded. | Check whether the value of the ContentType header field is application/x-www-form-urlencoded. |
| E000041 | 400 | X-Sdk-Date header is empty. | For special AK/SK authentication, check the value of X-Sdk-Date in the HTTP message header. |
| E000042 | 400 | The format of X-Sdk-Date header is invalid. | For special AK/SK authentication, check the format of X-Sdk-Date in the HTTP message header. The format is yyyyMMdd'T'HHmmss'Z'. |
| E000043 | 400 | The format of Authorization header is incorrect. | For special AK/SK authentication, check the format of Authorization in the HTTP message header. |
| E000044 | 400 | X-Sdk-Date is expired. | For special AK/SK authentication, check the time of X-Sdk-Date in the HTTP header. The difference between the time and the local time when the request is sent cannot exceed 15 minutes. Otherwise, the authentication fails. |
| E000045 | 400 | Authorization verify failed. | For special AK/SK authentication, check the Signature field in Authorization of the HTTP message header. |
| E000101 | 401 | Authorization failed. | Check whether the values of Authorization and X-WSSE are correct. |
| E000106 | 401 | The app_key is not allowed to invoke this API. | Contact the administrator to check whether the application corresponding to the app_key supports SMS capability exposure. |
| E000109 | 401 | The user status is deactivated. | Contact the administrator to activate the user. |
| E000110 | 401 | Time out limit. | When X-WSSE authentication is used, make sure that there is not too much difference between the time when the random string is generated and the local time when the request is sent. For details, contact the administrator. |
| E000111 | 401 | Incorrect user name or password. | The user information corresponding to app_key cannot be found. Contact the administrator. |
| E000112 | 401 | The subscriber status is frozen. | If the account is frozen due to arrears, top up the account by referring to Topping Up an Account (Prepaid Direct Customers). Then, the account is automatically unfrozen. |
| E000113 | 429 | The system is busy. Please try again later. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000500 | 400 | Empty HTTP request body. | Check whether the parameter format is correct. |
| E000501 | 400 | Http request body invalid | Check whether the parameter format is correct. |
| E000503 | 400 | The parameter format is incorrect. | Check whether the parameter format is correct. |
| E000504 | 400 | The parameter value length exceeds the limit. | Check whether the parameter format is correct. |
| E000505 | 400 | Mandatory parameters are not specified. | Check whether the parameter format is correct. |
| E200004 | 400 | The recipient number is empty or in an incorrect format. | Check whether the parameter format is correct. |
| E200008 | 400 | The SMS content length exceeds the limit or is 0. | Check whether the parameter format is correct. |
| E200014 | 400 | The number is contained in the blacklist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200015 | 400 | The number of SMSs to be sent is too large. | The SMS platform is performing flow control. Wait for about 10 minutes and try again. |
| E200016 | 400 | Too frequent SMS requests. | Slow down the frequency of sending SMS messages. |
| E200018 | 400 | Failed to verify the SMS sender channel. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200019 | 400 | Failed to match the SMS sender channel. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200020 | 400 | Failed to verify the SMS signature channel. | Possible cause: The signature carried in the SMS message does not match the channel signature.Recommended handling: Check whether the signature corresponding to the channel ID transferred by the from parameter is the same as the signature corresponding to the templateId parameter. If the template is a general signature, the signature name (signature parameter) must be carried. |
| E200021 | 400 | Failed to match the SMS signature channel. | Possible cause: No channel is configured for the application. 
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200022 | 400 | Failed to verify the SMS recipient channel. | Possible cause: The recipient number is not in the range supported by the app.The recipient number is not in the carrier code table configured by the application.  
Handling Suggestion: Contact HUAWEI CLOUD customer service to confirm the sending scope and exclude the numbers (value of to) that are not supported by the channel. |
| E200023 | 400 | Failed to match the SMS recipient channel. | Possible cause: The recipient number is not in the carrier code table configured by the application. Recommended handling: Check whether the SMS signature needs to be activated. Record the error information and contact HUAWEI CLOUD customer service. |
| E200024 | 400 | International SMS function unavailable. | Possible Cause: The international SMS capability is not enabled.  
Handling Suggestion: 1. Check whether the recipient numbers in the to parameter contain numbers from countries or regions outside the Chinese mainland. If yes, delete the numbers and try again. 2. Check the value of APP_Key and channel number in the from parameter to determine whether international SMS is supported. |
| E200025 | 400 | Failed to verify the international SMS recipient channel. | Possible Cause: The recipient number is not supported by the application. The recipient number does not support the channel.  
Handling Suggestion: Contact Huawei Cloud customer service to confirm the recipient numbers and delete any numbers that are not supported by the channel (that is, the value of to). |
| E200026 | 400 | Failed to match the international SMS recipient channel. | Possible Cause: The recipient number is not in the carrier code table configured for the application. No channel number is configured in the from parameter, and no channel is configured for the application.  
Handling Suggestion: Record related information and contact Huawei Cloud customer service. |
| E200027 | 400 | Failed to match the gateway. | Possible Cause: Routing information such as the gateway is not configured for the application.  
Handling Suggestion: Record related information and contact Huawei Cloud customer service. |
| E200028 | 400 | Failed to verify the template. | Check the value of templateParas in the request. Check whether the number of variables in the template is correct and whether the length of the variables is less than the specified length of the template specified by templateId.
 If the template specified by templateId is a non-variable template, the request does not carry templateParas. If templateParas is included, leave it blank.
 For example:
 Your verification code is ${NUM_6}. Finish the verification as soon as possible. Have a nice day!
 Note: The template contains a variable of the numeric type. The variable contains a maximum of six digits.
 The following are examples of correct values:
 templateParas='["12345"]'; //API for sending SMS messages
 templateParas=["345678"]; //API for sending SMS messages in batches
 The following are examples of incorrect values:
 templateParas='["123","456"]'; //API for sending SMS messages. The number of variables is incorrect.
 templateParas='["1234567"]'; //API for sending SMS messages. The variable length is incorrect.
 templateParas='["1a2b3c"]'; //API for sending SMS messages. The variable content type is incorrect. |
| E200029 | 400 | Failed to match the template. | Check the values of templateId and from in the request and verify that the template ID, signature sender number, and type are correct. 
 Log in to the Message & SMS console. Choose Chinese Mainland SMS > Template Management. Check Template Type and Signature 
 based on the value of templateId. 
 Log in to the Message & SMS console. Choose Chinese Mainland SMS > Signature Management. Check Signature Type and Signature 
 Name based on the value of from. 
 Check whether the template type is consistent with the signature type, and whether the signature is consistent with the 
 
 signature name. 
 If a common signature is used, you do not need to check the consistency between the signature and signature name. |
| E200030 | 400 | The template is not activated. | Check whether the value of templateId in the request is correct. |
| E200031 | 400 | Failed to verify the protocol. | Check whether the values of Application Key and Application Secret are correct. |
| E200032 | 400 | The SMS template is required. | Possible Cause: The SMS to be sent does not contain template parameters.  
Handling Suggestion: Check whether the request contains template parameters (templateId and templateParas). |
| E200033 | 400 | The template type is incorrect. | Rectify the fault by referring to the recommendation for E200029. Wait for about 10 minutes and send the request again. |
| E200034 | 400 | The SMS resending times out. | Possible cause: The SMS gateway is faulty.  
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200035 | 400 | The SMS protocol parameter fails to be replaced. | Possible cause: The content replaced by the protocol does not comply with the protocol specifications.  
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200036 | 400 | The max. south SMS rate is set to 0. | Possible cause: The rate of the channel used for sending SMS messages is 0.  
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200037 | 400 | System internal error. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000510 | 400 | The SMS fails to be sent. For details, see status. | Check the value of status in the response parameter to determine the cause of the failure, modify the parameter value, and resend the SMS. |
| E200038 | 400 | Long SMS message receiving timed out. | Possible Cause: This error code is reported if the SMS platform does not receive a complete long SMS request within the timeout period (3 minutes by default).  
Handling Suggestion: Check the code and network to ensure that the long SMS request can be sent within a period. |
| E200039 | 400 | The number of recipient numbers exceeds the upper limit,  and some SMSs fail to be delivered. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200040 | 400 | SMS intercepted by SCS review. | Possible cause: The SMS message content or format is abnormal.  
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200041 | 400 | The recipient numbers of the same SMS are duplicate. | The SMS platform automatically deletes duplicate numbers and sends only one SMS to the number. |
| E200042 | 400 | The SMS fails to be delivered due to southbound manual security control. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200043 | 400 | The number is contained in the calling number blacklist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200044 | 400 | The number is contained in the called number blacklist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200045 | 400 | Manual review of the security control platform times out. | Record the error information and contact HUAWEI CLOUD customer service. |
| E200046 | 400 | Invalid from. | Check whether the parameter format is correct. |
| E200047 | 400 | The SMS signature is not supported. | Possible cause: The SMS signature is blocked.  
Handling Suggestion: Record the error information and contact HUAWEI CLOUD customer service. |
| E200048 | 403 | The sending frequency limit is reached. | You can change the sending frequency limit on the Settings page of the console. Alternatively, you can send SMSs after the frequency control time expires. |
| E200049 | 403 | All supplier channel are frozen | Record the error information and contact HUAWEI CLOUD customer service. |
| E000612 | 400 | The record does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000613 | 400 | The recording function is not enabled for the application. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000614 | 403 | The number of task  exceeds the upper limit. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000615 | 403 | The task expired. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000616 | 400 | The number quantity exceeds the upper limit. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000617 | 400 | The carrierId corresponding to the number prefix does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000618 | 403 | The language of country or area is different from that of the carrier name. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000619 | 403 | The carrier does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000620 | 403 | The app client ip is not in ip white list | It takes about 10 to 15 minutes for the IP address whitelist configuration to take effect. This error may be reported if the configuration does not take effect in time. |
| E000622 | 403 | The message queue is abnormal. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000623 | 403 | Number of SMSs sent by the SP reached the limit. | Adjust limit values of the total number of SMSs sent by referring to Settings. The default limit value of the total number of SMSs sent per day is 500. The default limit value of the total number of SMSs sent per month is 10,000. You can submit a service ticket to increase the limit values. |
| E000624 | 403 | The SMS status report needs to be added to the queue again. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000625 | 403 | The channelGroup does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000626 | 403 | The channel does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000627 | 403 | The channelGroupInfo does not exist. | Record the error information and contact HUAWEI CLOUD customer service. |
| E000628 | 403 | Countries or regions to which recipient numbers belong are not in the whitelist. | Possible Cause: Countries or regions of the recipient numbers are not in the whitelist.  
Handling Suggestion: Countries or regions of the recipient numbers are not added to the whitelist when you set regions, causing the SMS sending failure. Add countries or regions of the recipient numbers to the whitelist on the Settings page on the console. |
| E000629 | 403 | Package usage exceeded the quota threshold. The platform will suspend SMS sending when the quota is used up. | Possible Cause: The package is used up or no package is purchased.  
Handling Suggestion: Check whether the package is used up. If yes, purchase a new package or contact the customer service manager to change the billing mode to pay-per-use. |
| E000630 | 403 | Number of SMSs sent by the SP reached the country/region limit. | Adjust country/region limit values of SMS sending by referring to Settings. |
| E000632 | 403 | The recipient number is in the country number blacklist. | Possible Cause: The recipient numbers are in the country number blocklist. 
Handling Suggestion:The recipient numbers are added to the blocklist of corresponding countries or regions, causing the SMS sending failure. Delete the configured number or number segment rule on the General Management page of the console. For details, see Number Control Restrictions. |

