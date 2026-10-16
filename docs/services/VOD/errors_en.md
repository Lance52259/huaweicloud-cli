# VOD (VOD) Error Codes

This file is the model error code table for all operations of the service VOD. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| VOD.10053 |  | The request parameter is illegal, illegal field | Check whether the fields are the same as those defined in the interface. |
| VST.10001 |  | The request parameter is illegal, illegal field | Check whether the fields are the same as those defined in the interface. |
| VST.10004 |  | Authentication failed | Check whether the authentication parameters such as the token are correct. |
| VOD.10052 |  | The internal communication of the service is abnormal | Contact Huawei engineers to solve the problem |
| VOD.10054 |  | Authentication failed | Check whether the authentication parameters such as the token are correct. |
| VOD.10055 |  | User does not have real-name authentication | Check whether real-name authentication is complete. |
| VOD.10056 |  | The user is in an abnormal state | Check whether the user status is correct. |
| VOD.10057 |  | Tenant ID verification failed | Check whether the tenant ID is correct. |
| VOD.10058 |  | The request method is incorrect | Check the request method. |
| VOD.10059 |  | The requested content type is incorrect | The requested content type is incorrect |
| VOD.10060 |  | Media asset is not downloaded successfully or not released, please check. | Media asset is not downloaded successfully or not released, please check. |
| VOD.10061 |  | The operation failed, and the current media asset status is not allowed to be updated. | The operation failed, and the current media asset status is not allowed to be updated. |
| VOD.10062 |  | Media asset or resource does not exist, please check. | Media asset or resource does not exist, please check. |
| VOD.10063 |  | Media asset type is not supported at this time. | Media asset type is not supported at this time. |
| VOD.10064 |  | Media asset classification does not exist, please check. | Media asset classification does not exist, please check. |
| VOD.10065 |  | Media asset classification already exists, please check. | Media asset classification already exists, please check. |
| VOD.10066 |  | The media asset classification exceeds the maximum level, please check. | The media asset classification exceeds the maximum level, please check. |
| VOD.10067 |  | Media asset classification exceeds the maximum number limit, please check. | Media asset classification exceeds the maximum number limit, please check. |
| VOD.10068 |  | The theme does not exist, please check. | The theme does not exist, please check. |
| VOD.10069 |  | The topic already exists, please check. | The topic already exists, please check. |
| VOD.10070 |  | Set message notification failed, no permission to post message to topic, please check. | Set message notification failed, no permission to post message to topic, please check. |
| VOD.10071 |  | Referer header field verification failed, please check. | Referer header field verification failed, please check. |
| VOD.10072 |  | The url authentication setting failed. The old key has not expired. The new key cannot be set. Please set the new key again after expiration. | The url authentication setting failed. The old key has not expired. The new key cannot be set. Please set the new key again after expiration. |
| VOD.10073 |  | Failed to create a media asset transcoding task. Contact Huawei engineers. | Failed to create a media asset transcoding task. Contact Huawei engineers. |
| VOD.10074 |  | There is no permission to perform this operation. | There is no permission to perform this operation. |
| VOD.10075 |  | The object storage source address or destination address is incorrect. Please check. | The object storage source address or destination address is incorrect. Please check. |
| VOD.10076 |  | Failed to get the object storage source file. | Failed to get the object storage source file. |
| VOD.10077 |  | hms request playback interface authentication failed. | hms request playback interface authentication failed. |
| VOD.10078 |  | The public measurement limit, the usage exceeds the threshold. | The public measurement limit, the usage exceeds the threshold. |
| VOD.10079 |  | The task was processed successfully. | The task was processed successfully. |
| VOD.10080 |  | Task processing. | Task processing. |
| VOD.10081 |  | The request parameters are illegal, please check. | The request parameters are illegal, please check. |
| VOD.10082 |  | The template group already exists. | The template group already exists. |
| VOD.10083 |  | The current media asset status does not support this operation. | The current media asset status does not support this operation. |
| VOD.10084 |  | Media asset release failed. | Media asset release failed. |
| VOD.10085 |  | The number of domain names allowed to be created cannot exceed {0}. | The number of domain names allowed to be created cannot exceed {0}. |
| VOD.10086 |  | The total number of preheating urls cannot exceed {0}. | The total number of preheating urls cannot exceed {0}. |
| VOD.10087 |  | The total number of refresh urls cannot exceed {0}. | The total number of refresh urls cannot exceed {0}. |
| VOD.10088 |  | Only operate enabled domain name. | Only operate enabled domain name. |
| VOD.10089 |  | Accelerated domain name does not exist. | Accelerated domain name does not exist. |
| VOD.10090 |  | The modification failed, request to confirm the watermark image upload first. | The modification failed, request to confirm the watermark image upload first. |
| VOD.10091 |  | Media asset transcoding was successful. | Media asset transcoding was successful. |
| VOD.10092 |  | Media asset transcoding failed. | Media asset transcoding failed. |
| VOD.10093 |  | The OBS transfer media asset was successfully released. | The OBS transfer media asset was successfully released. |
| VOD.10094 |  | The OBS transfer media asset failed to be released. | The OBS transfer media asset failed to be released. |
| VOD.10095 |  | The source domain name cannot be configured to speed up the domain name. | The source domain name cannot be configured to speed up the domain name. |
| VOD.10096 |  | The domain name has been used. | The domain name has been used. |
| VOD.10097 |  | Default accelerated domain name cannot be created. | Default accelerated domain name cannot be created. |
| VOD.10098 |  | Operation failed, domain name is configuring. | Operation failed, domain name is configuring. |
| VOD.10099 |  | Media asset is BLOCKED. | Media asset is BLOCKED. |
| VOD.10100 |  | No key URL has been configured. | No key URL has been configured. |
| VOD.10101 |  | Unable to get the key because there is no encryption. | Unable to get the key because there is no encryption. |
| VOD.10102 |  | Edit task only support Mp4/Flv video. | Edit task only support Mp4/Flv video. |
| VOD.10103 |  | Concat index asset must in input asset list. | Concat index asset must in input asset list. |
| VOD.10104 |  | The thumbnail task failed. | The thumbnail task failed. |
| VOD.10105 |  | The review task failed. | The review task failed. |
| VOD.10106 |  | Cannot delete the default assigned domain name or default domain name | Cannot delete the default assigned domain name or default domain name |
| VOD.10107 |  | Default allocation of domain names cannot configure Https | Default allocation of domain names cannot configure Https |
| VOD.10108 |  | The interval of Cut task is too small. | The interval of Cut task is too small. |
| VOD.10109 |  | TinyAsset preheat url is over 10 limit. | TinyAsset preheat url is over 10 limit. |
| VOD.10110 |  | Unable to create cdn preHeating task, please check if the asset is enabled for cdn. | Unable to create cdn preHeating task, please check if the asset is enabled for cdn. |
| VOD.10111 |  | No access to resources. | No access to resources. |
| VOD.10112 |  | OBS Resource not exists. | OBS Resource not exists. |
| VOD.10113 |  | OBS notify config is not set. | OBS notify config is not set. |
| VOD.10114 |  | Bucket not Authorized. | Bucket not Authorized. |
| VOD.10115 |  | The output bucket can not be cannel auth. | The output bucket can not be cannel auth. |
| VOD.10116 |  | OBS notify config is configing. | OBS notify config is configing. |
| VOD.10117 |  | Transcode template is used in hosting task. | Transcode template is used in hosting task. |
| VOD.10118 |  | Bucket asset is handling. | Bucket asset is handling. |
| VOD.10119 |  | URL mapping already exists. | URL mapping already exists. |
| VOD.10120 |  | You have arrears, please recharge. | You have arrears, please recharge. |
| VOD.10121 |  | URL pull asset failed. | URL pull asset failed. |
| VOD.10122 |  | Cancel url pull failed. | Cancel url pull failed. |
| VOD.10123 |  | The url pull task is processing or stopping can not be delete. | The url pull task is processing or stopping can not be delete. |
| VOD.10124 |  | Watermark template is valid or not exists, {0} | Watermark template is valid or not exists, {0} |
| VOD.10125 |  | Watermark number reach limitation: {0} | Watermark number reach limitation: {0} |
| VOD.10126 |  | Uploading confirmation is not allowed in the current media asset status. Please check the media asset status. | Uploading confirmation is not allowed in the current media asset status. Please check the media asset status. |
| VOD.10127 |  | APIGW rate limit. | APIGW rate limit. |
| VOD.10128 |  | The task status does not support recovery operations. | The task status does not support recovery operations. |
| VOD.10129 |  | Subtitle resource does not exist, please check. | Subtitle resource does not exist, please check. |
| VOD.10130 |  | The domain name does not support configuration key anti-theft chain: {0}. | The domain name does not support configuration key anti-theft chain: {0}. |
| VOD.10131 |  | The watermark template already exists. | The watermark template already exists. |
| VOD.10132 |  | Account cancellation or public security freeze, access to services is not allowed. | Account cancellation or public security freeze, access to services is not allowed. |
| VOD.10133 |  | No permission to operate related resource. | No permission to operate related resource. |
| VOD.10134 |  | The domain name is invalid and cannot be created. | The domain name is invalid and cannot be created. |
| VOD.10135 |  | The asset is not in the upload state and cannot obtain temporary authorization. | The asset is not in the upload state and cannot obtain temporary authorization. |
| VOD.10136 |  | This feature is temporarily offline. | This feature is temporarily offline. |
| VOD.10137 |  | The number of published or unpublished meta resources exceeds the threshold limit:{0} | The number of published or unpublished meta resources exceeds the threshold limit:{0} |
| VOD.10138 |  | You do not have permission to operate, contact a tenant administrator barrel authorize or sub-account to the tenant administrator privileges conferred OBS. | You do not have permission to operate, contact a tenant administrator barrel authorize or sub-account to the tenant administrator privileges conferred OBS. |
| VOD.10150 |  | Workflow does not exist, please check. | Workflow does not exist, please check. |
| VOD.10151 |  | TemplateGroup does not exist, please check. | TemplateGroup does not exist, please check. |
| VOD.10152 |  | Domain does not exist, please check. | Domain does not exist, please check. |
| VOD.10051 |  | System problem | please contact Huawei engineers |
| VST.10002 |  | System problem | please contact Huawei engineers |

