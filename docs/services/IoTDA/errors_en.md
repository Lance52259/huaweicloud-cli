# IoTDA (IoTDA) Error Codes

This file is the model error code table for all operations of the service IoTDA. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IOTDA.014111 | 200 | Command request timed out. Check whether the device returns a response within the specified time after receiving the request. | When this synchronous API is called, the device needs to respond after receiving the command. Check whether the device returns a response to the platform within the specified time after receiving the request. |
| IOTDA.000006 | 400 | Invalid input data. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.000008 | 400 | Invalid input. The request format is invalid. For details, see the error message. | Check whether the request format is correct. |
| IOTDA.000009 | 400 | Invalid input. Invalid time format. | Check whether the time format in request parameters is the same as that specified in the documentation. |
| IOTDA.000010 | 400 | Invalid input. The start time must be earlier than the end time. | The start time in the request must be earlier than the end time. |
| IOTDA.000011 | 400 | Invalid input. The specified parameter 'pageNo' is out of range. | Check whether the value of pageNo in the request is within the range specified in the documentation. |
| IOTDA.000012 | 400 | Invalid input. The specified parameter 'pageSize' is out of range. | Check whether the value of pageSize in the request is within the range specified in the documentation. |
| IOTDA.000013 | 400 | Invalid input. The value of 'pageSize' multiplying 'pageNo' exceeds the upper limit. | Check the values of pageSize and pageNo. |
| IOTDA.000014 | 400 | Invalid input. The specified parameter 'nextToken' is out of range. | Check whether the value of nextToken in the request is within the range specified in the documentation. |
| IOTDA.000017 | 400 | Invalid input. The specified parameter 'limit' is out of range. | Check whether the value of limit in the request is within the range specified in the documentation. |
| IOTDA.000018 | 400 | Invalid input. The specified parameter 'marker' is out of range. | Check whether the value of marker in the request is within the range specified in the documentation. |
| IOTDA.000030 | 400 | Failed to register the resource in Stage. Please try again later. | Try again later or contact Huawei technical support engineers. |
| IOTDA.000031 | 400 | Failed to deregister the resource in Stage. Please try again later. | Try again later or contact Huawei technical support engineers. |
| IOTDA.000032 | 400 | Failed to update the resource in Stage. Please try again later. | Try again later or contact Huawei technical support engineers. |
| IOTDA.001001 | 400 | Invalid input for this application. | Refer to the request parameters in the Huawei Cloud documentation at [Create a Resource Space](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_6012.html). |
| IOTDA.001004 | 400 | AppId is not in request header. | Carry the corresponding application ID. |
| IOTDA.001011 | 400 | Invalid input. The specified parameter 'app_id' is not carried. | Add the app_id parameter to the request. |
| IOTDA.001012 | 400 | Invalid input. The appId already exists. | Change a resource space ID. |
| IOTDA.001013 | 400 | Invalid input. The source and target instance IDs cannot be the same. | Check whether the instance ID is correct. |
| IOTDA.004002 | 400 | Invalid input. The tag_key %s cannot start with 'iot_'. | Change the value of tag_key and try again. |
| IOTDA.004003 | 400 | Invalid input. The tag_key %s does not exist. | Check whether the value of tag_key is correct or whether the tag exists. |
| IOTDA.004004 | 400 | Invalid input. This tag key %s already exists. | Change the value of tag_key and try again. |
| IOTDA.005002 | 400 | Upgrade Failed. Invalid device version. | Check whether the version number reported by the device is empty. |
| IOTDA.005003 | 400 | Upgrade failed. Verify device version failed. | Ensure that the version number reported by the device is the same as the version number of the software and firmware packages. |
| IOTDA.005004 | 400 | Upgrade failed. The current version cannot be upgraded to the target version. | Ensure that the version number reported by the device is the same as the source version number of the software and firmware packages. |
| IOTDA.005005 | 400 | Upgrade failed. Invalid update status. | Check whether the reported update status is correct. |
| IOTDA.005006 | 400 | Upgrade Failed. ErrorCode: %s, description : %s. | Check whether the reported code stream is correct, you can refer to the document [Device Reporting the Upgrade Status](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_3031.html). |
| IOTDA.005007 | 400 | Upgrade failed. The format of the device data is invalid. | Check the format of data reported by the device by following the instructions in[Software and Firmware Upgrade](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_3027.html). |
| IOTDA.005008 | 400 | Upgrade failed. Reported progress %d%% is invalid. | Ensure that the reported upgrade progress ranges from 0 to 100. |
| IOTDA.005009 | 400 | Upgrade failed. Invalid result_code. | Check the value of result_code in the paras structure by following the instructions in  [Device Reporting the Upgrade Status](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_3031.html) page. |
| IOTDA.005010 | 400 | Upgrade failed. Waiting for %s timed out. | The device needs to respond in time. Otherwise, the task times out and fails. |
| IOTDA.005011 | 400 | Upgrade failed. Send %s command failed. | Contact Huawei technical support engineers. |
| IOTDA.009002 | 400 | The resource model does not exist. | Check whether the request parameters contain resource and event, or notifyType. |
| IOTDA.009004 | 400 | The subscription subject does not belong to the current application. | Check whether the mapping between the subscription record and the application is correct. |
| IOTDA.009005 | 400 | Invalid request callback URL. | Modify the callback URL by following the instructions in [Subscription and Push](https://support.huaweicloud.com/intl/en-us/iothub_faq/iot_faq_00101.html). |
| IOTDA.009006 | 400 | The subscription subject already exists. | The subscription record already exists. You do not need to subscribe again. |
| IOTDA.009007 | 400 | The request channel is invalid. | Check whether the channel parameter in the request meets the value requirements of the corresponding API. |
| IOTDA.009009 | 400 | The filter is invalid. | Contact Huawei technical support engineers. |
| IOTDA.009010 | 400 | The resource and event do not match. | Check whether the resource and event parameters in the request meet the requirements in the API reference. |
| IOTDA.010000 | 400 | Invalid input for this rule. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010001 | 400 | The rule name already exists. | Use another rule name and try again. |
| IOTDA.010004 | 400 | Invalid parameter in the rule condition. | Ensure that the parameters related to SQL statements in the request are correct. |
| IOTDA.010005 | 400 | Invalid parameter in the rule action. | Check whether the action parameter in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010006 | 400 | Duplicate rule condition ID. | Change the rule condition ID and try again. |
| IOTDA.010007 | 400 | Duplicate rule action ID. | Change the rule action ID and try again. |
| IOTDA.010008 | 400 | The device in the rule condition does not exist. | Check whether the request parameters are correct or whether the device exists on the platform. |
| IOTDA.010009 | 400 | The device in the rule action does not exist. | Check whether the request parameters are correct or whether the device exists on the platform. |
| IOTDA.010010 | 400 | The device information in the rule condition does not exist. | Check whether the request parameters are correct or whether the device exists on the platform. |
| IOTDA.010011 | 400 | The device information in the rule action does not exist. | Check whether the request parameters are correct or whether the device exists on the platform. |
| IOTDA.010012 | 400 | The tag in the rule condition does not exist. | Check whether the request parameters are correct or whether the tag exists on the platform. |
| IOTDA.010013 | 400 | Invalid rule parameter. | Verify parameters by referring to "Request Parameters". |
| IOTDA.010014 | 400 | Invalid input. The rule action of the DEVICE_ALARM type can be created only in the condition of the DEVICE_DATA type. | When creating a rule action of the DEVICE_ALARM type, set the rule condition type to the DEVICE_DATA rule condition. |
| IOTDA.010015 | 400 | Max rules (10) reached. | Delete unnecessary rules and try again. |
| IOTDA.010016 | 400 | Invalid input. Only one DEVICE_ALARM rule can be created. | The DEVICE_ALARM rule already exists and does not need to be created again. |
| IOTDA.010017 | 400 | Invalid input. The rule condition of the DEVICE_DATA type cannot contain both product_id and device_id. | Ensure that either device_id or product_id in the rule condition of the DEVICE_DATA type is specified. |
| IOTDA.010018 | 400 | Invalid input. Both device_id and product_id in the rule condition of the DEVICE_DATA type are empty. | Ensure that either device_id or product_id in the rule condition of the DEVICE_DATA type is specified. |
| IOTDA.010019 | 400 | The rule with the same condition already exists. | The rule already exists and does not need to be created again. |
| IOTDA.010021 | 400 | Invalid app_id. | Check whether the app_id parameter in the request is correct. |
| IOTDA.010022 | 400 | The rule has no action and cannot be enabled. | Use the API for modifying a rule to add an action to the rule. |
| IOTDA.010023 | 400 | Duplicate channeldetail in the rule action. | The rule already exists. Do not register it again or delete unnecessary rules and try again. |
| IOTDA.010024 | 400 | Invalid input. Invalid address. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010025 | 400 | Invalid input. Invalid username or password. | Check whether the username and password in the request meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010026 | 400 | Invalid input. The streamId or streamName is empty. | Check whether the stream ID and stream name in the request meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010027 | 400 | Invalid input. Failed to query the channel. | Check whether the request parameters are consistent with the actual cloud service product parameters. |
| IOTDA.010028 | 400 | Invalid input. Invalid log_group_id or log_stream_id. | Check whether log_group_id and log_stream_id in the request meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010029 | 400 | Invalid input. Invalid func_urn. | Check whether the func_urn parameter in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010030 | 400 | Invalid input. Connect to the database failed. | Check whether the database connection parameter in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010031 | 400 | Invalid input. The table name does not exist. | Check whether the table_name parameter in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010032 | 400 | Invalid input. The suffix of the krb_file file is .conf, and the suffix of the keytab_file file is .keytab in the request. | Check whether krb_file and keytab_file in the request meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010033 | 400 | Invalid input. The credential file does not exist. | Check whether the configuration credential file meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010034 | 400 | Invalid input. Connect to the cloud service failed. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010035 | 400 | Invalid input. Max time range (24 hours) exceeded. | Change the parameters and try again. |
| IOTDA.010036 | 400 | Invalid input. The query time dimension is invalid. | Change the parameters and try again. |
| IOTDA.010038 | 400 | Invalid input. Connect to database failed due to invalid database info. | Check whether the forwarding database information in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.010039 | 400 | Invalid input. Repeated column in the action database. | Check whether the forwarding parameters in the storage configuration meet the requirements specified in the Huawei Cloud documentation. |
| IOTDA.010040 | 400 | Invalid input. Column in the action does not match that in the database. | Check whether the target storage parameter in the data forwarding configuration exists in the forwarding database. |
| IOTDA.010042 | 400 | The number of rules in a project has reached the upper limit. | Delete unnecessary rules and try again. |
| IOTDA.010044 | 400 | Invalid input. The stack policy already exists. | The stack policy configuration already exists. You do not need to create it again. Delete the configuration and try again. |
| IOTDA.010045 | 400 | Invalid input. The %s parameter is invalid. | Check whether the stack policy configuration parameters meet the Huawei Cloud console requirements. |
| IOTDA.010047 | 400 | Invalid input. The flow control policy is duplicated. | The flow control policy already exists. You do not need to create it again. Delete it and try again. |
| IOTDA.010048 | 400 | Invalid input. The %s parameter is invalid. | Check whether the flow control policy configuration meets the Huawei Cloud console requirements. |
| IOTDA.010050 | 400 | Invalid input. Invalid address or the topic does not exist. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.013000 | 400 | The product does not exist or does not belong to the application. | heck whether the request parameters are correct or whether the product has been registered in the specified resource space. If no resource space is specified, products in the default resource space are searched. |
| IOTDA.013001 | 400 | The serviceType of the product does not exist. | Check whether the product has a service type. If the product does not have a service type, call the API for modifying a product to add a service type. |
| IOTDA.013002 | 400 | The properties of deviceServiceCapability do not exist. | Check whether the product has properties. If the product does not have properties, call the API for modifying a product to add properties. |
| IOTDA.013003 | 400 | Operation not allowed. The product is unavailable. | Check whether the device has a product ID. If the device does not have a product ID, call the API for modifying a device to add a product ID. |
| IOTDA.013005 | 400 | The productName has been used in the same application. | Change the product name and try again. |
| IOTDA.013008 | 400 | The product ID has been used in the same application. | Change the product ID and try again. |
| IOTDA.013010 | 400 | Invalid input. The content in the product service capability is duplicate. Check the content %s. | The product model contains duplicate naming information. |
| IOTDA.013012 | 400 | Invalid input. The size of product profile content has reached or exceeded %s. | Keep the defined product model content within the specified range. |
| IOTDA.013015 | 400 | Invalid input. The number of content items %s in the product has reached the limit %s. | Check the number of fields in the product. |
| IOTDA.013501 | 400 | Invalid input. Invalid topic_short_name. If the value of operation_type is not SUBSCRIBE, the value of topic_short_name cannot contain the number sign (#) or plus sign (+). | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.013502 | 400 | Invalid input. The topic_short_name is duplicated under the same product. | Change the topic_short_name value and try again. |
| IOTDA.014001 | 400 | Invalid input. The externalId parameter already exists. | Change the value of the externalId parameter and try again. |
| IOTDA.014002 | 400 | Invalid input. The type of externalId must be String. | Change the type of the externalId parameter to String. |
| IOTDA.014008 | 400 | Invalid input. Duplicated nodeId. | Change the node ID and try again. |
| IOTDA.014009 | 400 | Invalid input. Duplicated deviceName. | Change the device name and try again. |
| IOTDA.014010 | 400 | Invalid input. The secretDevice cannot be empty when authType is SECRET. | Modify the parameters and try again. |
| IOTDA.014011 | 400 | Invalid input. The secretEncryptionType cannot be empty when authType is MQTT. | Contact Huawei technical support engineers. |
| IOTDA.014012 | 400 | Invalid input. The pskDevice cannot be empty when authType is PSK. | Change the parameters and try again. |
| IOTDA.014013 | 400 | Invalid input. The SecureAccess (isSecure) must be true. | Set isSecure to true. |
| IOTDA.014017 | 400 | Invalid input. The serviceType does not exist. | Check whether the value of serviceType is the same as the value of serviceType of the product. |
| IOTDA.014023 | 400 | Gateway and sensor authentication types are inconsistent. | Ensure that the authentication type of the gateway is the same as that of the child device. |
| IOTDA.014025 | 400 | Invalid input. Invalid serviceId. | Check whether the service ID in the request meets the requirements in the Huawei Cloud documentation. |
| IOTDA.014027 | 400 | Invalid input. The initialization cannot be empty when mode is INITIALIZATION. | Contact Huawei technical support engineers. |
| IOTDA.014028 | 400 | Invalid input. The gateway is not online. | Try again after the gateway goes online. |
| IOTDA.014031 | 400 | Invalid input. The device already exists. | The device ID already exists,Change the parameter, such as the device ID, and try again. |
| IOTDA.014033 | 400 | Invalid input. When the product protocol is CoAP, the password must be in hexadecimal format. | Change the password to a hexadecimal character string. |
| IOTDA.014034 | 400 | Invalid input. The serviceId or eventType does not match. | Check whether the values of service_id and event_type in the request are the same as those defined in the product model. |
| IOTDA.014035 | 400 | Invalid input. The size of extension_info has reached or exceeded 1 KB. | Ensure that the value size of extension_info is not greater than 1 KB. |
| IOTDA.014043 | 400 | Invalid input. The gateway does not exist. | Check whether the gateway_id parameter in the request has been registered with the platform. |
| IOTDA.014051 | 400 | Invalid input. The device does not exist or does not belong to the application. | Check whether the request parameters are correct and whether the device has been registered with the application. |
| IOTDA.014100 | 400 | Invalid command status. | Contact Huawei technical support engineers. |
| IOTDA.014104 | 400 | The device command cannot be canceled because it has been canceled, executed, or expired. | Contact Huawei technical support. |
| IOTDA.014105 | 400 | Invalid parameter 'mode'. | Check whether the value of mode is correct. The value can only be null, PASSIVE, or ACTIVE. |
| IOTDA.014107 | 400 | Invalid input. Invalid parameter 'lifeCycle'. | Contact Huawei technical support engineers. |
| IOTDA.014108 | 400 | Invalid parameter 'command_name'. | Check whether the values of service_id and command_name are the same as those in the product model. |
| IOTDA.014110 | 400 | Invalid input. The format of parameter 'commandBody' is not JSON. | Ensure that the paras parameter in the request is in JSON format. |
| IOTDA.014112 | 400 | Send to device failed because the device does not subscribe to the topic. | Check whether the device has subscribed to the topic. |
| IOTDA.014113 | 400 | Invalid input. The size of paras has exceeded the upper limit. | Reduce the length of the paras parameter value in the request. |
| IOTDA.014114 | 400 | The API does not support MQTT devices. | Replace the device with an NB-IoT device or use the API that supports MQTT. |
| IOTDA.014115 | 400 | The API does not support NB-IoT devices. | Use the API for delivering asynchronous device commands for NB-IoT devices. |
| IOTDA.014116 | 400 | Invalid input. The size of request body has exceeded the upper limit. | Reduce the size of request body. |
| IOTDA.014130 | 400 | Invalid input. The messageId of the device is not unique. | The message_id must be unique. Modify the message_id parameter. |
| IOTDA.014150 | 400 | Invalid input. The topic has no permission. | Check the topic parameter and ensure that the input value is correct and you have the subscription permission or all permissions on the topic in the product. |
| IOTDA.014151 | 400 | Invalid input. The topic-related parameters in the request are duplicate. | Ensure that either topic or topic_full_name is specified in the request body. |
| IOTDA.014201 | 400 | Invalid input. The batch task name already exists. | Change the task name and try again. |
| IOTDA.014203 | 400 | Invalid input. The document parameter is invalid. errorMsg : %s. | Check the document parameter by following the instructions in "Request Parameters" in [Create a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html). |
| IOTDA.014204 | 400 | Invalid input. The targets and targets_filter cannot both be empty. | Specify any one of the parameters. |
| IOTDA.014205 | 400 | Invalid input. The key of targets_filter only supports %s. | Check the targets_filter parameter by following the instructions in "Request Parameters" in [Create a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html). |
| IOTDA.014207 | 400 | Invalid input. The start time cannot be earlier than the current time, and the latest start time cannot exceed %s days. | Check the schedule_time parameter by following the instructions in "Request Parameters" in [Create a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html). |
| IOTDA.014208 | 400 | Invalid input. retry_count and retry_interval depend on each other and must be assigned at the same time. | Specify the retry_count and retry_interval parameters. |
| IOTDA.014209 | 400 | Invalid input. The task cannot be stopped because it is completed or being stopped. | Check whether the task is completed or being stopped. |
| IOTDA.014210 | 400 | Invalid input. The parameter 'targets_filter' does not support multiple keys. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.014216 | 400 | Invalid input. The task cannot retry because the task has succeeded, stopped, being stopped or is waiting. | Check whether the task has succeeded, stopped, being stopped, or is waiting. |
| IOTDA.014219 | 400 | Invalid input. The target is not in the task. | Check whether The target is not in the task. |
| IOTDA.014300 | 400 | Operation not allowed. The number of certificates has reached the upper limit (%s). | Delete unnecessary certificates and try again. The maximum number of certificates for a tenant is 100. |
| IOTDA.014301 | 400 | Invalid certificate content. | Check whether the certificate content meets the X.509 standard. For details about how to parse a certificate, visit [ parse a certificate](https://myssl.com/cert_decode.html). |
| IOTDA.014302 | 400 | Invalid input. The certificate (certificate_id: %s) already exists. | You have uploaded a certificate with the same content. Do not upload it again. |
| IOTDA.014303 | 400 | Operation not allowed. Upload certificate failed. | Contact Huawei technical support engineers. |
| IOTDA.014304 | 400 | Operation not allowed. Delete certificate failed. | Contact Huawei technical support engineers. |
| IOTDA.014305 | 400 | Operation not allowed. Query certificate failed. | Contact Huawei technical support engineers. |
| IOTDA.014307 | 400 | Operation not allowed. The certificate failed to verify the verifyCode. | The certificate cn_name is inconsistent with the verification code of the current CA certificate. Check the certificate and generate a new certificate for verification. |
| IOTDA.014308 | 400 | Operation not allowed. The certificate failed to verify the path. | The certificate path is inconsistent with the path of the current CA certificate. Ensure that the two certificates are issued by the same CA. |
| IOTDA.014309 | 400 | The certificate is expired or about to expire. The expiry date must be seven days later than current date. | Apply for a valid certificate. |
| IOTDA.014310 | 400 | The size of the certificate file cannot be larger than 1 MB and the file name must match the pattern ^[.a-zA-Z0-9_-]{1,255}$. | Upload a certificate that meets the requirements. |
| IOTDA.014311 | 400 | The certificate is in use and cannot be deleted. | Disassociate the certificate and then delete it. |
| IOTDA.014312 | 400 | Invalid input. The certificate scene does not exist. | Check whether the request parameters are correct. |
| IOTDA.014313 | 400 | Invalid input. The certificate scene already exists. | Check whether the request parameters are correct. |
| IOTDA.014314 | 400 | Invalid input. The server certificate does not exist. | Check whether the request parameters are correct. |
| IOTDA.014315 | 400 | Invalid input. The CA certificate does not exist. | Check whether the request parameters are correct. |
| IOTDA.014316 | 400 | Invalid input. Failed to parse the private key and certificate. | Check whether the private key and certificate are valid and match with each other. |
| IOTDA.014318 | 400 | Invalid input. The CA certificate not bind provisioning-template. | Bind the template and try again. |
| IOTDA.014320 | 400 | Invalid input. The provisioning-template is not exist. | Check whether the template exists and try again. |
| IOTDA.014322 | 400 | Invalid input. The same CA certificate has been bound provisioning-template in another application. | Unbind certificates template from other applications and try again. |
| IOTDA.014602 | 400 | Invalid input. The batch task file name already exists. | Change the file name and try again. |
| IOTDA.014603 | 400 | Invalid input. The size of the batch task file exceeds the upper limit. | The maximum size of a batch task file is 4 MB. |
| IOTDA.014604 | 400 | Invalid input. The number of lines in the batch task file exceeds the upper limit. | The maximum number of lines in a batch task file is 30,000. |
| IOTDA.014605 | 400 | Invalid input. The resource-suffix of the batch task file is wrong. | Check the file parameter by following the instructions in "Request Parameters" in [Upload a Batch Task File](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0021.html). |
| IOTDA.014606 | 400 | Invalid input. Invalid batch task file name. | Check the file parameter by following the instructions in "Request Parameters" in [Upload a Batch Task File](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0021.html). |
| IOTDA.014608 | 400 | Invalid input. The content of batch task file is invalid. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.014900 | 400 | Invalid input. The search SQL contains unknown field.%s. | Please check the search SQL statement, correct invalid fields, and try again. |
| IOTDA.014901 | 400 | Invalid input.The SQL statement contains invalid parameters.%s. | Please check the search SQL statement, correct invalid parameters, and try again. |
| IOTDA.014902 | 400 | Invalid input.The search SQL is invalid.%s. | Please check the search SQL statement, use the correct syntax in the reference document, and try again. |
| IOTDA.015100 | 400 | Invalid input. proxy_name is already exists. | Change the parameter, such as the proxy_name, and try again. |
| IOTDA.015200 | 400 | Invalid input. policy_name is already exists. | Change the parameter, such as the policy_name, and try again. |
| IOTDA.015203 | 400 | Invalid input. The bind target not exist or does not belong to the application. | Check whether the request parameters are correct and whether the bind target exist in the application. |
| IOTDA.015205 | 400 | Invalid input. The target has been bound to the device-policy. | The target has been bound to the device-policy, no need to bind again. |
| IOTDA.015206 | 400 | Invalid input. The device-policy id does not exist. | The device-policy ID does not exist. Check whether the parameter is correct. |
| IOTDA.015300 | 400 | Invalid input. template_name is already exists. | Change the parameter, such as the template_name, and try again. |
| IOTDA.015304 | 400 | Invalid input. The parameter defined in the template does not exist. | Check whether the device certificate information is complete. and try again. |
| IOTDA.015305 | 400 | Invalid input. The field [template_body.resources.device.product_id] does not exist. | Check whether the request parameters are correct and whether the product id exist. |
| IOTDA.016000 | 400 | Invalid input, The queue name already exist in the same spUserName. | Change the queue name and try again. |
| IOTDA.016004 | 400 | Invalid queue name. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.016005 | 400 | Invalid AMQP access configuration. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.016006 | 400 | Invalid HTTP access configuration. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.016008 | 400 | The integration configuration already exists. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.019304 | 400 | Invalid input. Invalid obs info. | Check whether the request parameters region_name, bucket_name, object_key are correct. |
| IOTDA.019305 | 400 | Invalid input. The format of the upgrade package is incorrect. | Please refer to the upgrade package format restrictions in the HUAWEI CLOUD document [Software/Firmware Package Upload](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0155.html). |
| IOTDA.019306 | 400 | Invalid input. The upgrade package size exceeds the limit. | Please refer to the upgrade package size limit in the HUAWEI CLOUD document [Software/Firmware Package Upload](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0155.html). |
| IOTDA.019600 | 400 | Invalid input. The bridge name is duplicated. | Check whether a bridge with the same name has been created. |
| IOTDA.019603 | 400 | Invalid input. The bridge ID is duplicated. | Check whether a bridge with the same ID has been created. |
| IOTDA.019702 | 400 | The tunnel has already closed. | The tunnel has been closed. Create a tunnel again. |
| IOTDA.019708 | 400 | Failed to deliver tunnel information to the device. | Ensure that the device is running properly and has subscribed to the topic for receiving tunnel notifications. |
| IOTDA.021304 | 400 | The number of device log configurations exceeds the upper limit. | Disable log collection for some devices and then enable it again. |
| IOTDA.021310 | 400 | Invalid input. The authorizer name is duplicated. | Check whether a customized authorizer with the same name has been created. |
| IOTDA.000002 | 401 | Authentication failed. | Check whether the authentication parameters carried in the request are correct. |
| IOTDA.000025 | 401 | SP user authentication failed. | Check whether the SP token is correct. |
| IOTDA.000026 | 401 | Stage user authentication failed. | Check whether the stage token is correct. |
| IOTDA.001003 | 401 | Incorrect AppId or secret. | Check whether the secret is correct. |
| IOTDA.014032 | 401 | Invalid input. The time does not match. | Contact Huawei technical support engineers. |
| IOTDA.019704 | 401 | Invalid tunnel access token. | Check whether the request parameters are correct. |
| IOTDA.019705 | 401 | The tunnel access token is expired. | Create a tunnel and try again. |
| IOTDA.000004 | 403 | Invalid access token. | Check whether the token in the request is valid. |
| IOTDA.000005 | 403 | Refresh access token failed. | Check whether the value of refreshToken in the request is correct. |
| IOTDA.000015 | 403 | The account is frozen. | Contact the account owner to unfreeze the account. |
| IOTDA.000021 | 403 | Operation not allowed. User not found by IAM token or the authorized user has not subscribed to IoTDA. | Check whether the user to which the IAM token belongs has subscribed to IoTDA. |
| IOTDA.000022 | 403 | Operation not allowed. The user does not have the permission. | Check whether you have the required permissions. |
| IOTDA.000023 | 403 | Request frequency reached the upper limit %s. | Reduce the request frequency. |
| IOTDA.000024 | 403 | Operation not allowed. Only one token is allowed in the request header. | Delete unnecessary tokens from the header. |
| IOTDA.000028 | 403 | System is being maintained. The configuration cannot be modified. | Try again later. |
| IOTDA.000033 | 403 | Operation not allowed. The current instance does not support the parameter. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.000034 | 403 | Operation not allowed. The user does not have the permission. | Check whether you have the required permissions. |
| IOTDA.001000 | 403 | The application does not exist. | Check whether the resource space has been created on the platform and whether the resource space ID is correct. |
| IOTDA.001002 | 403 | Operation not allowed. You do not have the permissions required to access the application. | Check whether you have been authorized to access the application. |
| IOTDA.001005 | 403 | Operation not allowed. The parameter 'app_id' is not carried, and the authorized user has more than one application. Include the parameter 'app_id', or contact Huawei technical support engineers to merge application data. | Carry the corresponding app_id or contact Huawei engineers to combine application data. |
| IOTDA.001006 | 403 | Operation not allowed. Application not found by authorized user or the authorized user has no application. | Check whether you have a resource space or whether there is a specified resource space. |
| IOTDA.001007 | 403 | Operation not allowed. The application does not belong to the authorized user. | Check whether you have the specified resource space. |
| IOTDA.001008 | 403 | Operation not allowed. The app name already exists. | Change a resource space name. |
| IOTDA.001009 | 403 | Operation not allowed. The maximum number of applications has been reached. | Delete unnecessary resource spaces and try again. |
| IOTDA.001010 | 403 | Operation not allowed. The default app cannot be deleted. | Change the parameters and try again. |
| IOTDA.001014 | 403 | Operation not allowed. The application does not belong to the authorized instance. | Check whether the specified resource space exists in the instance. |
| IOTDA.003002 | 403 | Operation not allowed. The group name already exists. | Change the device group name and try again. |
| IOTDA.003003 | 403 | Operation not allowed. Max groups (1,000) reached. | Delete unnecessary device groups and try again. |
| IOTDA.003004 | 403 | Operation not allowed. Max group depths (5) reached. | Use the ID of a parent device group with a higher level for registration. |
| IOTDA.003005 | 403 | Operation not allowed. The device already exists in the group. | The device already exists in the device group and does not need to be added again. |
| IOTDA.003006 | 403 | Operation not allowed. The device does not exist in the group. | The device does not exist in the device group and does not need to be deleted. |
| IOTDA.003007 | 403 | Operation not allowed. Max devices (20,000) reached for the group. | Delete unnecessary devices or replace the group. |
| IOTDA.003008 | 403 | Operation not allowed. A device can be added to up to 10 groups. | Remove the device from other groups and try again. The number of groups to which the device belongs has reached the maximum. |
| IOTDA.003009 | 403 | Operation not allowed. The parent group contains child groups. Delete the child groups and try again. | Delete all child device groups in the group and try again. |
| IOTDA.003010 | 403 | Operation not allowed. The group contains devices and cannot be deleted. | Delete all devices in the device group and try again. |
| IOTDA.003011 | 403 | Operation not allowed. The group and device do not belong to the same application. | Use the group and device of the same application. |
| IOTDA.004001 | 403 | Operation not allowed. Max bindable tags (10) reached for the device. | Delete unnecessary tags and try again. The number of tags bound to the device has reached the upper limit. |
| IOTDA.005000 | 403 | Operation not allowed. Only one task can be started for a device at a time. | Manually stop the ongoing task or start another task after the ongoing task is complete. |
| IOTDA.005001 | 403 | Operation not allowed. The protocol of the device does not support upgrade. | [submit a service ticket](https://console-intl.huaweicloud.com/ticket?region=cn-north-4&locale=en-us#/ticketindex/createIndex) and contact Huawei technical support engineers. |
| IOTDA.009001 | 403 | Max application subscription records reached. | Delete unnecessary subscription records. |
| IOTDA.009008 | 403 | The maximum number of queries has been reached. | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.010003 | 403 | The number of rules has reached the upper limit. | Delete unnecessary rules and try again. |
| IOTDA.010037 | 403 | The rule cannot be deleted because actions exist in the rule. | Delete the rule action before deleting the rule. |
| IOTDA.010049 | 403 | Operation not allowed. Total number of flow control policies exceeds the upper limit (4). | Delete unnecessary flow control policies and try again. |
| IOTDA.013004 | 403 | Operation not allowed. You have no write permission. | Check whether the product property is writable. If not, call the API for modifying a product to change the property to writable. |
| IOTDA.013006 | 403 | The number of products in the application has reached the upper limit. | Delete unnecessary products and try again. |
| IOTDA.013007 | 403 | Operation not allowed. The product is in use and cannot be deleted. | Before deleting the product, ensure that no device is under the product, and then try again. |
| IOTDA.013009 | 403 | Operation not allowed. The value of default_value must be writable. | Set the property to writable by calling the API for modifying a product. |
| IOTDA.013011 | 403 | Operation not allowed. The number of assets properties has reached the upper limit (%s). | Delete unnecessary asset property definitions. |
| IOTDA.013013 | 403 | Operation not allowed. The protocol type cannot be changed to CoAP. | Create a CoAP product again. |
| IOTDA.013503 | 403 | Operation not allowed. The number of topics in a product exceeds the upper limit (%s). | Delete unnecessary topics and try again. |
| IOTDA.014003 | 403 | Operation not allowed. The number of frozen devices has reached the upper limit. | Unfreeze the devices that do not need to be frozen or contact Huawei engineers. |
| IOTDA.014004 | 403 | Operation not allowed. This device is online. | Set the device status to offline and try again. |
| IOTDA.014005 | 403 | Operation not allowed. This device is not active. | Activate the device by following the instructions. |
| IOTDA.014006 | 403 | Operation not allowed. The secret cannot be reset. | NB-IoT devices do not use secrets. You do not need to reset the secret. |
| IOTDA.014007 | 403 | Operation not allowed. The PSK cannot be reset. | Change the parameters and try again. |
| IOTDA.014015 | 403 | Operation not allowed. The number of concurrent location service requests has exceeded the upper limit. | Reduce the API calling frequency. |
| IOTDA.014016 | 403 | Operation not allowed. The device is not online. | Try again after the device goes online. |
| IOTDA.014018 | 403 | Operation not allowed. The device has been frozen and cannot be operated. | [Unfreeze the device](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0095.html) and try again. |
| IOTDA.014019 | 403 | Operation not allowed. The number of devices of the user has reached the upper limit. | Delete unnecessary devices or contact Huawei technical support engineers. |
| IOTDA.014020 | 403 | Operation not allowed. The number of devices bound to this application has reached the upper limit. | Delete unnecessary devices or contact Huawei technical support engineers. |
| IOTDA.014021 | 403 | Operation not allowed. The number of devices has reached the upper limit of the package. | Delete unnecessary devices or contact Huawei technical support engineers. |
| IOTDA.014022 | 403 | Operation not allowed. The number of license resources has reached the upper limit. | Contact Huawei technical support engineers. |
| IOTDA.014024 | 403 | Operation not allowed. The device already has an endpoint. | To delete the gateway, ensure that the child devices under the gateway are no longer used or not associated with other gateways, delete the child devices first, and then try again. |
| IOTDA.014026 | 403 | Operation not allowed. The number of non-security devices has reached the upper limit. | Delete unnecessary non-security devices or contact Huawei technical support engineers. |
| IOTDA.014029 | 403 | Operation not allowed. The timeout parameter cannot be modified when the device has been activated. | Cancel the modification of the timeout parameter or perform the operation on a device that is not activated. |
| IOTDA.014036 | 403 | Operation not allowed. The device service capabilities are not defined in the product. | Use the API for modifying a product to add device service capabilities to the product. |
| IOTDA.014037 | 403 | Operation not allowed. Max device depths (2 levels) reached. | The gateway supports up to two levels of child devices. |
| IOTDA.014038 | 403 | Operation not allowed. Only gateways or directly connected devices are supported. | Select a directly connected device or gateway to operate. |
| IOTDA.014039 | 403 | Operation not allowed. The device has already been frozen. | Unfreeze the device and try again. |
| IOTDA.014040 | 403 | Operation not allowed. The device is not frozen and cannot be unfrozen. | Only frozen devices can be unfrozen. |
| IOTDA.014041 | 403 | Operation not allowed. The device does not belong to the currently connected gateway. | Select a child device under the currently connected gateway. |
| IOTDA.014101 | 403 | The number of commands reached the upper limit. | Try again after the pending commands are delivered or increase the queue for storing pending commands. |
| IOTDA.014106 | 403 | Invalid CommandBody for the MQTT protocol. | The command parameter must be in JSON format. Check whether the delivered parameter is correct. |
| IOTDA.014109 | 403 | Operation not allowed. The command status is not 'PENDING'. | Contact Huawei technical support engineers. |
| IOTDA.014133 | 403 | Operation not allowed. The topic has no 'SUBSCRIBE' permission. | Contact Huawei technical support engineers. |
| IOTDA.014202 | 403 | Operation not allowed. The number of unfinished tasks has reached the upper limit (%s). | The number of batch tasks being executed has exceeded the upper limit. Stop unfinished tasks and try again. |
| IOTDA.014206 | 403 | Operation not allowed. The number of targets has reached the upper limit (%s). | Check whether the request parameters meet the requirements in the Huawei Cloud documentation. |
| IOTDA.014217 | 403 | Operation not allowed. The target cannot retry because the task of target has succeeded, is waiting or is processing. | Check whether the task of target has succeeded, is waiting or is processing. |
| IOTDA.014218 | 403 | Operation not allowed. The target cannot stop because the task of target has succeeded, failed or stopped. | Check whether the task of target has succeeded, failed or stopped. |
| IOTDA.014220 | 403 | Operation not allowed. The task type is not supported. | Check whether The task type is supported. |
| IOTDA.014221 | 403 | Invalid input. The task cannot be deleted because it is not completed. | Please check if the task status is Success, Fail, PartialSuccess or Stopped. |
| IOTDA.014319 | 403 | Operation not allowed. The CA certificate state is not verified, please verify the certificate first. | Verify the CA certificate and try again. |
| IOTDA.014601 | 403 | Operation not allowed. The number of batch task files of the current user exceeds the upper limit. | Delete unnecessary files and try again. |
| IOTDA.014607 | 403 | Operation not allowed. The batch task file is in use and cannot be deleted. | Perform the operation after the task is complete. |
| IOTDA.015101 | 403 | Operation not allowed. The device  already exists in the other device-proxy. | Replace the proxy devices and try again. |
| IOTDA.015102 | 403 | Operation not allowed. The endpoint device is not allowed to be added to device-proxy. | The endpoint device are not allowed to be added to device-proxy. Change the device, and try again. |
| IOTDA.015104 | 403 | Operation not allowed. The number of device-proxy has reached the upper limit (10). | Delete unnecessary device-proxy and try again. |
| IOTDA.015201 | 403 | Operation not allowed. The number of device-policy has reached the upper limit. | Delete unnecessary device-policy and try again. |
| IOTDA.015204 | 403 | Operation not allowed. The number of policies bound to the target reaches the upper limit. | Unbind unnecessary device-policy from the target object and try again. |
| IOTDA.015303 | 403 | Operation not allowed. The provisioning-template is associated by certificate. | Disassociate the device CA certificate and try again. |
| IOTDA.015306 | 403 | Operation not allowed. The number of provisioning-template has reached the upper limit (10). | Delete unnecessary provisioning-template and try again. |
| IOTDA.016001 | 403 | Operation not allowed, The number of queues exceeds the limit for each spUserName. | Each tenant can create up to 100 AMQP queues. |
| IOTDA.016003 | 403 | Operation not allowed. The queue is in use. | Unsubscribe from the rules and try again. |
| IOTDA.016009 | 403 | Operation not allowed. The number of queues exceeds the system limit. | Contact Huawei technical support engineers. |
| IOTDA.019303 | 403 | Operation not allowed. The number of packages for the user has reached the upper limit. | Delete unnecessary packages. |
| IOTDA.019601 | 403 | Operation not allowed. The number of bridges in the system has reached the upper limit. | Check whether the number of bridge under the spUser is 20. |
| IOTDA.019701 | 403 | Operation not allowed. The device does not belong to the authorized user. | Check whether the device ID is correct. |
| IOTDA.019703 | 403 | The open tunnel cannot be deleted. | Call the API [Disable a Device Tunnel](https://support.huaweicloud.com/intl/en-us/api-iothub/CloseDeviceTunnel.html) to disable the tunnel before deleting it. |
| IOTDA.019706 | 403 | Operation not allowed. The number of tunnels for a device has reached the upper limit. | Delete old device tunnels and try again. |
| IOTDA.019707 | 403 | Operation not allowed. The number of device tunnels for a user has reached the upper limit. | Delete old device tunnels and try again. |
| IOTDA.021311 | 403 | Operation not allowed. The number of authorizer has reached the upper limit(10). | Check whether the number of customized authorizer under the spUser is 10. |
| IOTDA.021313 | 403 | The function does not exist. | Check whether the function created in FunctionGraph. |
| IOTDA.000016 | 404 | Target not found. | Contact Huawei technical support engineers. |
| IOTDA.000029 | 404 | Invalid input. The path does not exist. | Check whether the request path is correct. |
| IOTDA.003000 | 404 | The group does not exist. | Check whether the device group exists or whether the device group parameters are correctly carried. |
| IOTDA.003001 | 404 | The parent group does not exist. | Check whether the device group exists or whether the device group parameters are correctly carried. |
| IOTDA.004000 | 404 | The resource does not exist. | Check whether the request parameters, such as the resource ID, are correct. |
| IOTDA.009003 | 404 | The subscription subject cannot be found. | Check whether the parameters in the request match the subscription. |
| IOTDA.010002 | 404 | The rule does not exist. | Check whether the rule exists on the platform or whether the request parameters are correct. |
| IOTDA.010020 | 404 | The rule action does not exist. | Check whether the rule action exists on the platform or whether the request parameters are correct. |
| IOTDA.010043 | 404 | The stack policy does not exist. | Check whether the stack policy configuration exists on the platform or whether the request parameters are correct. |
| IOTDA.010046 | 404 | The flow control policy does not exist. | Check whether the corresponding flow control policy configuration exists on the platform or whether the request parameters are correct. |
| IOTDA.013014 | 404 | The product does not exist. | Check whether the request parameters are correct or whether the product has been registered with the platform. |
| IOTDA.013500 | 404 | The topic does not exist. | Contact Huawei technical support engineers. |
| IOTDA.014000 | 404 | The device does not exist. | Check whether the request parameters are correct and whether the device has been registered with the platform. |
| IOTDA.014014 | 404 | The IMSI does not exist. | Specify the IMSI and try again. |
| IOTDA.014042 | 404 | The device access information does not exist. | Check whether the device is connected to the platform and activated. |
| IOTDA.014103 | 404 | The device command does not exist. | Check whether the request parameters are correct. |
| IOTDA.014131 | 404 | The message does not exist. | Contact Huawei technical support engineers. |
| IOTDA.014200 | 404 | The batch task does not exist. | Check whether task_id in the request is valid. |
| IOTDA.014306 | 404 | The certificate does not exist. | The target certificate ID does not exist. Check whether the request parameter is correct. |
| IOTDA.014600 | 404 | The batch task file does not exist. | Check whether the request parameters are correct. |
| IOTDA.015105 | 404 | device-proxy not exist or does not belong to the application. | Check whether the request parameters are correct and whether the device-proxy has been registered with the application. |
| IOTDA.015202 | 404 | Invalid input. device-policy not exist or does not belong to the application. | Check whether the request parameters are correct and whether the device-policy exist in the application. |
| IOTDA.015301 | 404 | provisioning-template does not exist. | Check whether the request parameters are correct and whether the provisioning-template exist. |
| IOTDA.016002 | 404 | The queue ID does not exist. | Check whether the request parameters are correct. |
| IOTDA.019300 | 404 | The package does not exist. | Check whether package exists or the request parameters package_id are correct. |
| IOTDA.019602 | 404 | Invalid input. The bridge does not exist. | Check whether the bridge is created. |
| IOTDA.019700 | 404 | Invalid input. The tunnel does not exist. | Check whether a tunnel is created and whether the tunnel ID is correct. |
| IOTDA.021312 | 404 | The authorizer does not exist. | Check whether the customized authorizer is created. |
| IOTDA.000003 | 405 | The request method is not supported. | Check whether the request mode is the same as that in the documentation. |
| IOTDA.000019 | 405 | Method not allowed. | Check whether the request mode is the same as that in the documentation. |
| IOTDA.000037 | 406 | Invalid input. The Accept is missing or not supported in the request header. | Check whether the Accept in the request header is valid. |
| IOTDA.014030 | 409 | The version of the serviceId %s conflicts with another one. | Use the correct version number. |
| IOTDA.014047 | 409 | Device status update conflicts occur. | Check whether the request is sent repeatedly or the gateway is offline. |
| IOTDA.000036 | 415 | Invalid input. The Content-Type is missing or not supported in the request header. | Check whether the Content-Type in the request header is valid. |
| IOTDA.014102 | 429 | Congestion occurs. The network is under flow control. | Contact Huawei technical support engineers. |
| IOTDA.000001 | 500 | Internal server error. | Contact Huawei technical support engineers. |
| IOTDA.000007 | 500 | The data in database is abnormal. | Contact Huawei technical support engineers. |
| IOTDA.000020 | 500 | Decrypt IAM token failed. | Contact Huawei technical support engineers. |
| IOTDA.018009 | 404 | The function in FunctionGraph does not exist. | Check whether the request parameters are correct. |
| IOTDA.018010 | 400 | The product function already exists for the specified product. | Check whether the request parameters are correct. |
| IOTDA.018012 | 404 | The product function does not exist for the specified product. | Check whether the request parameters are correct. |
| IOTDA.014120 | 404 | The async commandId does not exist. | Check whether the request parameters are correct. |
| IOTDA.021351 | 400 | Invalid input. The port conflicts with other service ports. | Please try using another available port. |
| IOTDA.021352 | 400 | Invalid input. The port is already in use. | Please try using another available port. |
| IOTDA.021353 | 400 | Invalid input. The frame decoding type of DELIMITER must require the following two parameters: delimiter and maxFrameLength. | Please ensure that the input parameters include the following two parameters required by the frame decoding type of DELIMITER: delimiter and maxFrameLength. |
| IOTDA.021354 | 400 | Invalid input. The frame decoding type of FIXED_LENGTH must require the following parameter: fixedFrameLength. | Please ensure that the input parameters include the following parameter required by the frame decoding type of FIXED_LENGTH: fixedFrameLength. |
| IOTDA.021355 | 400 | Invalid input. The frame decoding type of FIELD_LENGTH must require the following parameters: maxFrameLength, fieldOffset and fieldLength. | Please ensure that the input parameters include the following parameters required by the frame decoding type of FIELD_LENGTH: maxFrameLength, fieldOffset and fieldLength. |
| IOTDA.021356 | 400 | Invalid input. The format of the input fun_urn is incorrect. | Please check the input fun_urn format to ensure it is correct and meets the system requirements. |
| IOTDA.021357 | 403 | The number of user protocol configurations has reached the limit. | Please check the current configuration quantity to ensure it does not exceed the system limit. |
| IOTDA.021358 | 404 | Invalid input. The specified protocol configuration does not exist. | Please ensure that the protocol configuration is correctly defined and exists. |
| IOTDA.021107 | 404 | The request rate has reached the upper limit for the tenant (%s). | Check whether the request parameters are correct. |

