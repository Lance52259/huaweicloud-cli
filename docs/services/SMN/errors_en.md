# SMN (SMN) Error Codes

This file is the model error code table for all operations of the service SMN. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SMN.0190 | 200 | The endpoint already exists. | Enter another endpoint. |
| SMN.0002 | 400 | Invalid topic name. | Enter a valid topic name. |
| SMN.0003 | 400 | Invalid display name. | Enter a valid display name for the topic. |
| SMN.0005 | 400 | Invalid topic URN. | Enter a valid topic_urn value. |
| SMN.0011 | 400 | Invalid protocol. | Specify a correct protocol. |
| SMN.0012 | 400 | Invalid endpoint. | Specify a valid endpoint. |
| SMN.0014 | 400 | Invalid subscription URN. | Enter a valid subscription-urn value. |
| SMN.0015 | 400 | Invalid offset or limit value. | Enter valid offset and limit values. |
| SMN.0017 | 400 | Invalid remark value. | Enter a valid remark value. |
| SMN.0019 | 400 | Generator exception. | Contact technical support. |
| SMN.0021 | 400 | Incorrect message structure. | Enter a valid message_structure value. |
| SMN.0024 | 400 | Invalid content. | Enter a valid content value. |
| SMN.0025 | 400 | The template already exists. | You cannot create the same template twice. |
| SMN.00290 | 400 | SubscriberUrn is unavailable. | Check whether the value of SubscriberUrn is correct. |
| SMN.0031 | 400 | Invalid template ID. | Enter a valid template_id value. |
| SMN.0032 | 400 | Invalid template name. | Enter a valid message_template_name value. |
| SMN.0033 | 400 | Invalid push_policy value. | Enter a valid push_policy value. |
| SMN.0034 | 400 | Invalid subscription_auth_policy value. | Enter a valid subscription_auth_policy value. |
| SMN.0035 | 400 | Invalid validation_policy value. | Enter a valid validation_policy value. |
| SMN.0036 | 400 | Invalid xdomain_type value. | Enter a valid xdomain_type value. |
| SMN.0038 | 400 | Invalid tag value. | Enter a valid tag value. |
| SMN.0042 | 400 | Invalid template name. | Enter a valid message_template_name value. |
| SMN.0043 | 400 | Invalid subscription. | Enter a valid subscription. |
| SMN.0044 | 400 | Templates exceeded the maximum number allowed. | Each user can create no more than 100 message templates. |
| SMN.0046 | 400 | Invalid attribute name. | Enter a valid attribute_name value. |
| SMN.0048 | 400 | Invalid access policy. | Enter a valid access_policy value. |
| SMN.0049 | 400 | Invalid access policy version. | Enter a valid version of the access policy. |
| SMN.0050 | 400 | Invalid access policy ID. | Enter a valid access_policy id value. |
| SMN.0051 | 400 | Invalid value for access_policy statement. | Enter a valid access_policy statement value. |
| SMN.0052 | 400 | Invalid value for access_policy statement id. | Enter a valid access_policy statement id value. |
| SMN.0053 | 400 | Invalid value for access_policy statement resource. | Enter a valid access_policy statement resource value. |
| SMN.0054 | 400 | Invalid value for access_policy statement effect. | Enter a valid access_policy statement effect value. |
| SMN.0055 | 400 | Invalid value for access_policy statement action. | Enter a valid access_policy statement action value. |
| SMN.0056 | 400 | Invalid value for access_policy statement principle. | Enter a valid access_policy statement principle value. |
| SMN.0058 | 400 | Invalid value for access_policy statement condition. | Enter a valid access_policy statement condition value. |
| SMN.0059 | 400 | Invalid job_id value. | Contact technical support. |
| SMN.0061 | 400 | Invalid Service name value. | Contact technical support. |
| SMN.0062 | 400 | Invalid Show name value. | Contact technical support. |
| SMN.0066 | 400 | Invalid System parameter name value. | Contact technical support. |
| SMN.0067 | 400 | Invalid value for System parameter value. | Contact technical support. |
| SMN.0072 | 400 | Invalid service value. | Enter a valid service value. |
| SMN.0073 | 400 | Invalid action value. | Enter a valid action value. |
| SMN.0074 | 400 | Failed to add permissions. | Contact technical support. |
| SMN.0077 | 400 | Invalid status value. | Enter a valid status value. |
| SMN.0080 | 400 | Invalid sign-id value. | Enter a valid sign_id value. |
| SMN.0081 | 400 | Invalid sign-name value. | Enter a valid sign_name value. It is a string of 2 to 8 characters containing only letters and digits. |
| SMN.0082 | 400 | Remark too long | Enter a valid remark value that contains no more than 1500 bytes. |
| SMN.0087 | 400 | SMS message signature not approved. | Enter an approved SMS message signature. |
| SMN.0090 | 400 | Invalid domain ID. | Enter a valid domain_id value. |
| SMN.0092 | 400 | Invalid Kafka ID. | Contact technical support. |
| SMN.0093 | 400 | Invalid address list. | Contact technical support. |
| SMN.0094 | 400 | Invalid queue parameter type. | Contact technical support. |
| SMN.0095 | 400 | Invalid queue parameter statistics. | Contact technical support. |
| SMN.0097 | 400 | Invalid names value. | Contact technical support. |
| SMN.0100 | 400 | Invalid event type. | Enter a valid event_type value. |
| SMN.0102 | 400 | Invalid message ID. | Enter a valid message_id value. |
| SMN.0103 | 400 | Invalid start time. | Enter a valid start_time value. |
| SMN.0104 | 400 | Invalid end time. | Enter a valid end_time value. |
| SMN.0108 | 400 | Invalid type. | Enter a valid type. |
| SMN.0110 | 400 | Invalid start date. | Enter a valid start_date value. |
| SMN.0112 | 400 | Invalid end date. | Enter a valid end_date value. |
| SMN.0113 | 400 | The start time and end time must be within the past 3 months. | The start time and end time must be within the past 3 months. |
| SMN.0114 | 400 | The end time must be later than the start time. | The end time must be later than the start time. |
| SMN.0115 | 400 | Invalid application name. | Enter a valid application name. |
| SMN.0118 | 400 | Certificate error. | Specify a valid certificate. |
| SMN.0121 | 400 | An application with the same name but different attributes already exists. | Enter a different application name. |
| SMN.0123 | 400 | Invalid application URN. | Enter a valid application_urn value. |
| SMN.0124 | 400 | Invalid application_attributes value. | Specify a valid application_attributes value. |
| SMN.0126 | 400 | Incorrect content type. | Contact technical support. |
| SMN.0129 | 400 | Incorrect certificate type. | Contact technical support. |
| SMN.0132 | 400 | Invalid user_data value. | Enter a valid user_data value. |
| SMN.0133 | 400 | Device token already exists. | You cannot create the same device token twice. |
| SMN.0134 | 400 | Invalid endpoint URN. | Enter a valid endpoint_urn value. |
| SMN.0135 | 400 | The endpoint does not exist. | Specify a valid endpoint. |
| SMN.0136 | 400 | Invalid enabled value. | Enter a valid enabled value. |
| SMN.0137 | 400 | Invalid application URN. | Enter a valid application_urn value. |
| SMN.0140 | 400 | The topic URN configured for the message sending failure event is invalid. | Enter a valid topic_urn value. |
| SMN.0141 | 400 | The topic URN configured for the message sending failure event does not exist. | Enter a valid topic_urn value. |
| SMN.0142 | 400 | Invalid topic URN. | Enter a valid topic_urn value. |
| SMN.0143 | 400 | The topic URN configured for the message sending success event does not exist. | Enter a valid topic_urn value. |
| SMN.0144 | 400 | The topic URN configured for the response message event is invalid. | Enter a valid topic_urn value. |
| SMN.0145 | 400 | The topic URN configured for the response message event does not exist. | Enter a valid topic_urn value. |
| SMN.0148 | 400 | Invalid user ID. | Enter a valid user_id value. |
| SMN.0150 | 400 | Use your certificate to complete real-name registration. | Contact technical support. |
| SMN.0151 | 400 | The signature cannot be a promotional message signature. | Specify a transactional SMS message signature. |
| SMN.0152 | 400 | SMS templates reached the maximum allowed number. | You can create no more than 100 SMS templates. |
| SMN.0155 | 400 | Invalid SMS template type. | Enter a valid sms_template_type value. |
| SMN.0156 | 400 | Invalid SMS template name. | Enter a valid sms_template_name value. |
| SMN.0157 | 400 | Invalid SMS template content. | Enter a valid sms_template_content value. |
| SMN.0159 | 400 | Endpoints reached the quota. | Enter no more than 1,000 phone numbers. |
| SMN.0160 | 400 | Invalid endpoint. | Specify a valid endpoint. |
| SMN.0161 | 400 | Invalid SMS template ID. | Enter a valid sms_template_id value. |
| SMN.0188 | 400 | Invalid SMS template type. | The template must be a promotional template. |
| SMN.0189 | 400 | Failed to obtain the certificate required for viewing the SMS template. | Contact technical support. |
| SMN.0191 | 400 | Invalid enterprise name. | Contact technical support. |
| SMN.0192 | 400 | Invalid enterprise certificate. | Contact technical support. |
| SMN.0204 | 400 | Promotional SMS messages must explain how recipients can unsubscribe, for example, by replying "unsubscribe". | Promotional SMS messages must explain how recipients can unsubscribe, for example, by replying "unsubscribe". |
| SMN.0215 | 400 | The SMS message signature ID does not match the signature name in the SMS template. | Specify a signature ID that matches the signature name in the template content. |
| SMN.0216 | 400 | No valid SMS message signature in the template content. | Enter a valid signature in the template content. |
| SMN.0217 | 400 | No SMS message signature in the template content. | The SMS template must contain an approved and available signature, for example, [xx mall]. |
| SMN.0224 | 400 | The SMS template has expired due to the deletion of the associated signature. | Specify a valid sms_template_id value. |
| SMN.0227 | 400 | Sensitive words contained in the message content. | There were sensitive words in the message content.  Modify the message content. |
| SMN.0230 | 400 | Invalid title. | Enter a valid title. |
| SMN.0261 | 400 | Check the account balance and top up your account if necessary. | Check the account balance and top up your account if necessary. |
| SMN.0001 | 403 | No permissions for the requested resource. | Request the required permissions. |
| SMN.0004 | 403 | Topics exceeded the maximum number allowed. | You can create a maximum of 3,000 topics. |
| SMN.0007 | 403 | Subscriptions exceeded the maximum allowed number. | You can add a maximum of 10,000 subscriptions to a topic. |
| SMN.0008 | 403 | Invalid subject value. | Enter a valid subject value. |
| SMN.0009 | 403 | Invalid message. | Enter a valid message value. |
| SMN.0022 | 403 | Invalid token value. | Specify a valid token. |
| SMN.00308 | 403 | Policy doesn't allow {} to be performed. | Check the SMN permission. |
| SMN.0047 | 403 | value exceeds the maximum length. | Enter a valid value. |
| SMN.0057 | 403 | SMS messages exceeded the maximum number allowed. | You can send no more than 60 SMS messages to a phone number within one hour and no more than 200 within 12 hours. |
| SMN.0065 | 403 | Email messages exceeded the maximum number allowed. | Contact technical support. |
| SMN.0069 | 403 | Subscription endpoint not authorized. | Enter a correct HTTP/HTTPS endpoint. |
| SMN.0070 | 403 | Insufficient permissions to operate the current resource. | Check the account balance and top up your account if necessary. If the fault persists, contact customer service. |
| SMN.0071 | 403 | Insufficient permissions to request the current resource. Your role is suspended. | Check whether your account has been frozen. |
| SMN.0075 | 403 | Tags exceeded the maximum allowed number. | Enter no more than 90 non-repeated tags in a message template. |
| SMN.0078 | 403 | Subscriptions reached the maximum allowed number. | Create a topic. |
| SMN.0083 | 403 | Complete real-name authentication. | Contact technical support. |
| SMN.0086 | 403 | SMS message signatures have reached quota. | You can create no more than 10 SMS message signatures. |
| SMN.0099 | 403 | SMN is not authorized to send messages to this queue. | Grant permissions to SMN in the queue policy. |
| SMN.0116 | 403 | Unsupported platform. | Enter a supported platform. |
| SMN.0117 | 403 | Unsupported certificate type. | Enter a supported certificate type. |
| SMN.0119 | 403 | UTF-8 encoded platform_principle must not exceed 8192 bytes. | Enter a valid, UTF-8 encoded value for platform_principle that does not exceed 8192 bytes. |
| SMN.0120 | 403 | UTF-8 encoded platform_credential must not exceed 8192 bytes. | Enter a valid, UTF-8 encoded value for platform_credential that does not exceed 8192 bytes. |
| SMN.0127 | 403 | Excessive file size. | Contact technical support. |
| SMN.0128 | 403 | Password not specified. | Contact technical support. |
| SMN.0131 | 403 | Invalid token. | Specify a valid token. |
| SMN.0147 | 403 | Only enterprise users who use certificates for identity authentication can create message signatures. | Contact technical support. |
| SMN.0153 | 403 | Only enterprise users can create SMS templates. | Complete enterprise authentication. |
| SMN.0154 | 403 | Only enterprise users who use certificates for identity authentication can create SMS templates. | Contact technical support. |
| SMN.0165 | 403 | Invalid tenant token. | Specify a valid tenant_token value. |
| SMN.0195 | 403 | Complete real-name authentication. | Complete real-name authentication. |
| SMN.0228 | 403 | Insufficient permissions to use this API. | Contact technical support to apply for the permissions required to use this API. |
| SMN.0006 | 404 | Topic not found. | The topic does not exist. Create a topic. |
| SMN.0013 | 404 | No subscription endpoint found. | Specify a valid subscription endpoint. |
| SMN.0027 | 404 | Specified template not found. | Using an existing template. |
| SMN.0045 | 404 | Attribute not found. | Specify a valid attribute. |
| SMN.0060 | 404 | Failed to query the job. | Contact technical support. |
| SMN.0063 | 404 | Cloud service not found. | Contact technical support. |
| SMN.0068 | 404 | System parameter not found. | Contact technical support. |
| SMN.0076 | 404 | The message template using the default protocol does not exist. | Create a message template using the default protocol. |
| SMN.0084 | 404 | SMS message signature not found. | Enter an approved SMS message signature. |
| SMN.0091 | 404 | The message template using the default protocol does not exist. | Create a system template using the default protocol. |
| SMN.0096 | 404 | Failed to find Kafka. | Contact technical support. |
| SMN.0101 | 404 | The function does not exist in FunctionGraph. | Enter a valid FunctionGraph endpoint. |
| SMN.0109 | 404 | start_date not found. | start_date must be specified. |
| SMN.0111 | 404 | end_date not found. | end_date must be specified. |
| SMN.0122 | 404 | Application not found. | Enter a different application name. |
| SMN.0125 | 404 | The endpoint does not exist. | Specify a valid application endpoint. |
| SMN.0130 | 404 | The cloud platform does not exist. | Enter a valid application_urn value. |
| SMN.0162 | 404 | The SMS template does not exist. | Specify a valid SMS template. |
| SMN.0167 | 404 | The mobile number does not exist. | Enter a valid phone number. |
| SMN.0168 | 404 | The e-mail address does not exist. | Enter a valid email address. |
| SMN.00359 | 429 | The number of messages published by a topic exceeds the traffic control limit. | Try again later. |
| SMN.00362 | 429 | The number of messages published by a topic exceeds the global traffic control limit. | Try again later. |
| SMN.0016 | 500 | Database exception. | Contact technical support. |
| SMN.0018 | 500 | Internal service error. | Contact technical support. |
| SMN.0089 | 500 | BSS error. Try again later. | Contact technical support. |
| SMN.0158 | 500 | Failed to upload the file. | Contact technical support. |

