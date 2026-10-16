# OMS (OMS) Error Codes

This file is the model error code table for all operations of the service OMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| TRF.0001 |  | System error. | Click Restart to restart the migration task. |
| TRF.0003 |  | Waiting for task execution timed out. | Click Restart to restart the migration task. |
| TRF.0012 |  | Failed to verify the task parameters. | Ensure that there are objects for the selected migration method. |
| TRF.0013 |  | The object list file does not exist or cannot be obtained. | Ensure that the object list file exists, and the current AK and SK have read and write permissions for the file. |
| TRF.0014 |  | Invalid object list file. | Ensure the object list file is a .txt file, and is no larger than 100 MB. |
| TRF.0015 |  | The source AK and SK are invalid because the Azure storage account does not use Blob storage. | Enter a valid AK and SK. |
| TRF.0016 |  | The format of the URL list file is incorrect. | Check the format of the URL list file by referring to SMS User Guide or contact technical support. |
| TRF.0017 |  | No URL found in the specified list file. | Check the list file. |
| TRF.0051 |  | The entered AK or SK does not have the permissions required to access the destination bucket or objects. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0052 |  | The entered AK or SK does not have the permissions required to access the destination bucket or objects. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0053 |  | The migration operation cannot be completed because your OBS account is expired or frozen. | Contact customer service. |
| TRF.0054 |  | The entered AK or SK does not have the permissions required to access the destination bucket or objects. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0055 |  | The destination OBS bucket does not have enough space. | Ensure that the destination bucket has enough space and try again. |
| TRF.0056 |  | Your OBS account is frozen. | Try again after your account is unfrozen. |
| TRF.0057 |  | Invalid AK or SK. | Enter the correct AK and SK and try again. |
| TRF.0058 |  | The destination OBS bucket does not exist (do not modify permissions to access the destination bucket or object during the migration). | Ensure that the destination bucket name is correct and try again. |
| TRF.0059 |  | The destination objects do not exist (do not modify permissions to access the destination bucket or object during the migration). | Ensure that the names of the destination bucket and objects are correct and try again. |
| TRF.0060 |  | The path for storing the migrated objects is too long. | Change the object names or the path for storing it. |
| TRF.0061 |  | There is a problem with the destination object storage service. | Try again later or contact technical support. |
| TRF.0062 |  | Some objects cannot be migrated. |  |
| TRF.0063 |  | The migration task failed. Data cannot be migrated to the destination OBS bucket because your account balance is insufficient. | Top up your account or contact customer service. |
| TRF.0151 |  | The source AK/SK is invalid. | Enter the correct AK and SK and try again. |
| TRF.0152 |  | The entered AK/SK does not have the permissions required to access the source bucket or object. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0153 |  | The entered AK/SK does not have the permissions required to access the source bucket or object. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0154 |  | The entered AK/SK does not have the permissions required to access the source bucket or object. | Ensure that the AK and SK have the required permissions and try again. |
| TRF.0155 |  | The source bucket does not exist (do not modify permissions to access the source bucket or objects during the migration). | Ensure that the source bucket name is correct and try again. |
| TRF.0156 |  | The source objects do not exist (do not modify permissions to access the source bucket or objects during the migration). | Ensure that the names of the source bucket and objects are correct and try again. |
| TRF.0157 |  | There is a problem with the source object storage service. | Try again later or contact technical support. |
| TRF.0158 |  | The migration task is completed, but the object data in the destination bucket is unencrypted. | Check whether the region where the destination bucket is located supports KMS encryption. |
| TRF.0159 |  | The task failed because the frequency of access to the source object storage exceeded the allowed limit. | For details, see the returned error message or contact technical support. |
| TRF.0160 |  | Failed to read archived data. | Restore archived data and restart the task. |
| TRF.0201 |  | Failed to restore archived data. | Restore archived data on the source server and restart the task. |
| TRF.0202 |  | Failed to migrate the data because there is archive data that has not been restored. | Restore archived data and restart the task. |
| TRF.0301 |  | The object list file cannot be obtained. | Restore the object list file and restart the task. |
| OMS.0001 |  | Invalid parameter settings. | Modify the request parameters. |
| OMS.0002 |  | Invalid parameter format. | Modify the parameter format. |
| OMS.0004 |  | Invalid HTTP request. | Modify the parameter format. |
| OMS.0005 |  | The HTTP request method does not exist. | Ensure that the request method is correct. |
| OMS.0051 |  | Invalid value for parameter range. | Enter a valid value for range. |
| OMS.0052 |  | Invalid value for parameter state. | Enter a value from 0 to 50 (whole numbers only). |
| OMS.0053 |  | Failed to query the tasks or you do not have the required permissions. | Check whether the parameters are correct. |
| OMS.0054 |  | Invalid task ID. | Enter a valid task ID. |
| OMS.0057 |  | Invalid values for source parameters. | Modify the source parameters. |
| OMS.0058 |  | Invalid values for destination parameters. | Modify the destination parameters. |
| OMS.0059 |  | Invalid value for the number of threads specified for migration. | Enter a value from 0 to 50 (whole numbers only). |
| OMS.0060 |  | Migration to the current region is not supported. | For details, see the returned error message or contact technical support. |
| OMS.0061 |  | Invalid format for task parameters. | Modify the parameter format. |
| OMS.0062 |  | Failed to save the task. | For details, see the returned error message or contact technical support. |
| OMS.0063 |  | The task is in progress. | Pause the task and then delete it. |
| OMS.0064 |  | Invalid request parameters. | Enter valid parameter values. |
| OMS.0065 |  | The task has already started. |  |
| OMS.0066 |  | Failed to pause the task. The task is not in progress. | Check the task status. |
| OMS.0067 |  | The parameters are not in JSON format. | Modify the parameter format. |
| OMS.0068 |  | Token authentication failed. | For details, see the returned error message or contact technical support. |
| OMS.0070 |  | The task is complete. You cannot start or stop it. |  |
| OMS.0072 |  | You do not have the required permissions. | For details, see the returned error message or contact technical support. |
| OMS.0073 |  | Failed to delete the task. | For details, see the returned error message or contact technical support. |
| OMS.0074 |  | The parameters must be the same as those in the Object Storage Migration Service API Reference. | Modify the parameter format by referring to OSM API Reference. |
| OMS.0077 |  | The number of created migration tasks has exceeded the limit. | Try again later or contact customer service. |
| OMS.0078 |  | The description cannot contain the following special characters: <>()"'& | Delete the special characters that are not allowed: <>()"'& |
| OMS.0079 |  | Migration from the region where the source bucket is located is not supported. | Modify the source bucket parameter. |
| OMS.0080 |  | Migration to the region where the selected destination bucket is located is not supported. | Modify the destination bucket parameter. |
| OMS.0081 |  | Failed to pass the custom domain name check. | Enter a valid custom domain name. |
| OMS.0083 |  | The number of traffic limiting rules exceeds the maximum. | Change the number of traffic limit rules. Refer to OMS API Reference for details. |
| OMS.0084 |  | The maximum traffic value is out of the range. | Change the maximum traffic value. Refer to OMS API Reference for details. |
| OMS.0085 |  | The time segments are overlapped. | Ensure that time segments do not overlap. |
| OMS.0086 |  | Failed to update bandwidth_policy. | Try again later or contact customer service. |
| OMS.0087 |  | Invalid values for bandwidth_policy parameter. | Modify the time segments. |
| OMS.0089 |  | The source objects do not exist (do not modify permissions to access the source bucket or object during the migration). | Ensure that the names of the source bucket and objects are correct and try again. |
| OMS.0151 |  | Invalid parameters. | For details, see the returned error message or contact technical support. |
| OMS.0152 |  | Failed to query regions. | For details, see the returned error message or contact technical support. |
| OMS.0153 |  | Failed to query bucket information. | For details, see the returned error message or contact technical support. |
| OMS.0154 |  | List buckets failed. Listing is only supported for an account with up to 700 buckets. | Ensure the concurrent task count per account stays below 700, or use the API method to create tasks. |
| OMS.0155 |  | Failed to get bucket region. | For details, see the returned error message or contact technical support. |
| OMS.0156 |  | Failed to send the notification using the SMN service due to internal SMN service errors. | Try again later or contact customer service. |
| OMS.0157 |  | Failed to send the notification using the SMN service because the SMN topic does not exist. | For details, see the returned error message or contact technical support. |
| OMS.0158 |  | Failed to send the notification using the SMN service because OMS has not been authorized to access the SMN topic. | For details, see the returned error message or contact technical support. |
| OMS.0159 |  | System error. Failed to send the SMN notification. | Try again later or contact customer service. |
| OMS.0160 |  | System busy. Failed to send the SMN notification. | Try again later or contact customer service. |
| OMS.0161 |  | Network error. Failed to send SMN notification. | Try again later or contact customer service. |
| OMS.0167 |  | Failed to find the list of failed objects. | For details, see the returned error message or contact technical support. |
| OMS.0168 |  | Failed to send SMN messages because your selected topic is not in the same region as the current service. | For details, see the returned error message or contact technical support. |
| OMS.0169 |  | The SMN topic does not exist or you do not have the permissions needed to use the current topic. Select another topic or obtain the required permissions. | For details, see the returned error message or contact technical support. |
| OMS.0201 |  | Your account has been restricted. | Check your account balance or contact customer service. |
| OMS.0202 |  | Sorry, your account has been frozen. | Contact customer service. |
| OMS.0203 |  | Validate your personal information before continuing using OMS. | For details, see the returned error message or contact technical support. |
| OMS.0204 |  | Real-name authentication is required for this operation. | Complete real-name authentication. |
| OMS.0217 |  | Selected key algorithm does not support symmetric encryption. Use AES_256 or SM4 instead. | Select AES_256 or SM4. |
| OMS.0218 |  | Too many requests. | Try again later. |
| OMS.0219 |  | Response error. | Try again later. |
| OMS.0302 |  | Failed to list objects failed to be migrated. | For details, see the returned error message or contact technical support. |
| OMS.0303 |  | Failed to record objects failed to be migrated. | For details, see the returned error message or contact technical support. |
| OMS.0304 |  | Failed to store the list of objects failed to be migrated. | For details, see the returned error message or contact technical support. |
| OMS.0305 |  | Object list file has reached the maximum allowed size. | Check the size of the object list. Refer to OMS API Reference for details. |
| OMS.0306 |  | No source objects found. | Ensure that there are objects in the source bucket. |
| OMS.0307 |  | Failed to add the information about the objects failed to be migrated to the OBS. | For details, see the returned error message or contact technical support. |
| OMS.0308 |  | Incomplete list of objects failed to be migrated. Contact technical support. | Contact customer service. |
| OMS.1001 |  | Internal server error. | For details, see the returned error message or contact technical support. |
| OMS.1002 |  | Invalid parameter type. | Use a valid parameter type as described in OMS API Reference. |
| OMS.1003 |  | Incorrect parameter constraints. | Modify the parameter constraints. Refer to OMS API Reference for details. |
| OMS.1004 |  | Some required parameters are missing. | Ensure that all required parameters are included. |
| OMS.1005 |  | Authentication failed. | For details, see the returned error message or contact technical support. |
| OMS.1006 |  | The parameter is not in JSON format. | Ensure that the parameter format is in JSON format. |
| OMS.1007 |  | Some required parameters are missing. | Ensure that all required parameters are included. |
| OMS.1008 |  | Invalid request method. | Use the request method described in OMS API Reference. |
| OMS.1009 |  | No resources found. | Ensure that the resources exist and resource parameters are correct. |
| OMS.1010 |  | Incorrect parameter type. | Use the correct parameter type. |
| OMS.1011 |  | No bucket ID found in the list. | Ensure that bucket list contains bucket IDs. |
| OMS.1012 |  | You can create a maximum of 50 evaluation tasks at a time. | Try again later or contact technical support. |
| OMS.1013 |  | Invalid bucket ID. | Enter a valid bucket ID. |
| OMS.1014 |  | Failed to obtain source bucket details. | Ensure that the AK and SK are correct and you have the permissions to access the bucket. |
| OMS.1015 |  | A maximum of 50 tasks can be retried at a time. | Select less than 50 tasks and try again. |
| OMS.1016 |  | Failed to obtain the source bucket details because the authentication failed or no bucket ID was found in the list. | Ensure that the AK and SK are correct and you have the permissions to access the bucket. |
| OMS.1017 |  | A maximum of 50 buckets can be selected at a time. | Try again later or contact customer service. |
| OMS.1018 |  | Invalid parameter. Invalid source bucket is included. | Check the source bucket parameter. |
| OMS.1019 |  | Failed to create the migration task because the source bucket evaluation has not been completed. | Try again later. |
| OMS.1020 |  | Failed to access the destination bucket. | Ensure that the AK and SK are correct and you have the permissions to access the bucket. |
| OMS.1021 |  | The number of created migration tasks exceeded the quota. | Please try again in 24 hours. |
| OMS.1022 |  | A migration task is being created for the source bucket. Select another bucket. | If the error persists, contact technical support. |
| OMS.1023 |  | No bucket selected. | For details, see the returned error message or contact technical support. |
| OMS.1026 |  | Failed to create the object storage migration task due to a service error. | For details, see the returned error message or contact technical support. |
| OMS.1027 |  | Record cannot be empty. | For details, see the returned error message or contact technical support. |
| OMS.1028 |  | The number of records that can be selected each time cannot exceed 50. | For details, see the returned error message or contact technical support. |
| OMS.1030 |  | Record status invalid. | For details, see the returned error message or contact technical support. |
| OMS.1031 |  | Failed to recreate the migration task because only the tasks under the same cloud service provider can be recreated. | Select one cloud service provider during retry. |
| OMS.1032 |  | CDN authentication key required. | Enter the correct CDN authentication key. |
| OMS.1033 |  | Only tasks in Evaluating state can be stopped. | Check the task status. |
| OMS.1035 |  | Upload object list file failed. | For details, see the returned error message or contact technical support. |
| OMS.1036 |  | Operations cannot be performed on task groups in current state. | Check the task group status. |
| OMS.1037 |  | A maximum of 100 task groups can be created within 24 hours. | Try again later or contact customer service. |
| OMS.1038 |  | Only tasks in Executing state can be paused. | Check the task status. |
| OMS.1039 |  | Only tasks in Paused state can be resumed. | Check the task status. |
| OMS.1040 |  | Only tasks in Creation failed or Failed state can be restarted. | Check the task status. |
| OMS.1041 |  | Authentication failed because the migration task contains buckets that do not belong to the logged-in user account. | Ensure that all selected buckets belong to the logged-in user. |
| TRF.0018 |  | Failed to verify the task parameters. | Ensure that the length of each line in the object list file does not exceed 65,535 characters. |
| TRF.0019 |  | Failed to verify the task parameters. | Ensure that contentType in metaData of the object list file is set to text/plain and contentEncoding is not set. |
| OMS.2002 |  | The synchronization task is not found or not started. |  |
| OMS.0205 |  | Insufficient permission. Read-only users do not have the permissions to create, modify, or delete resources. | Check the permission configuration. |
| OMS.0206 |  | Insufficient permissions. You do not have the OMS operation permissions. | Check the permission configuration. |
| OMS.2004 |  | Service busy. | Try again later. |
| S3M.1025 |  | Create OMS task failed. Response http code is [{0}], error code is [{1}], error msg is[{2}] | Please try again later. |
| S3M.0057 |  | Invalid values for source parameters. | Please modify the source parameters and try again. |
| S3M.1024 |  | Create OMS task failed. Response http code is [{0}]. | Please try again later. |
| OMS.1048 |  | Archive Data Restoration is not supported for the selected source cloud vendor. | Please contact the source vendor to check if they can support the thawing process. |
| S3M.1023 |  | Bucket pairs can''t be empty. | Please check the associated bucket. |
| S3M.1022 |  | Selected source bucket [{0}] is already in creating status. Do not repeat operations. | Please do not repeat the operation. |
| S3M.0054 |  | Invalid task ID. | Please modify and try again. |
| OMS.1046 |  | Evaluation tasks that are being evaluated or terminated cannot be deleted. Please try again after terminating the evaluation task. | Please try again after terminating the evaluation task. |
| S3M.1028 |  | A maximum of 50 tasks can be retried at a time. | Please select a retry with fewer than 50 tasks. |
| OMS.1047 |  | Task groups in currrent state cannot be deleted. | The task group status (in the process of creation, monitoring, suspension, or deletion) cannot be deleted. |
| S3M.1027 |  | The failed objects record is empty. Select another one. | Please choose another one. |
| S3M.0059 |  | Invalid value for the number of threads specified for migration. Enter an integer from 0 to 50. | Please enter an integer between 0 and 50. |
| S3M.0058 |  | Invalid values for destination parameters. | Please modify the destination parameters and try again. |
| S3M.1026 |  | Create OMS task failed. Internal error. | Please try again later or contact technical support. |
| TRF.0401 |  | Failed to upload the object operation logs. Please try again. | Do you have the permission to upload objects to the /etc/oms/logs/oper directory? |
| TRF.0004 |  | Some objects failed to be migrated | View the list of failed objects in the task details. Refer to the OMS documentation to identify and correct the issues. |
| TRF.0002 |  | The task fails due to unknown reasons. | Check the list of faulty items or contact customer service. |
| S3M.0064 |  | Invalid request parameters. | Please modify the parameters and try again. |
| S3M.1032 |  | Lack of required parameter cdn authentication key. | Please check the CDN authentication key. |
| S3M.1031 |  | Can''t create two cloud types in once operation. | Please make the necessary changes and try again. |
| S3M.0063 |  | The task is in progress. You must pause the task before deleting it. | Please pause the task and try again. |
| S3M.0062 |  | Failed to save the task. | Please try again later or contact technical support. |
| S3M.1030 |  | Invalid record status. | Please check the status. |
| S3M.0061 |  | Invalid task parameter type. | Please modify the task parameter type and try again. |
| S3M.0167 |  | Failed to find the list of failed objects. | Please try again later or contact technical support. |
| S3M.1014 |  | Can''t get source bucket [{0}]. Ensure that the AK and SK are correct and you have the permission to access the bucket. | Ensure that the AK and SK are correct, and you have the necessary permissions to access the bucket. |
| S3M.0166 |  | Failed to thaw resource. | Please try again later or contact technical support. |
| S3M.1013 |  | Invalid bucket id. | Please use a valid bucket ID. |
| S3M.1012 |  | The number of object assessments that can be create each time cannot exceed 50. | Please modify the evaluation quantity and try again. |
| S3M.0165 |  | Failed to freeze resource. | Please try again later or contact technical support. |
| S3M.0164 |  | Failed to delete the SDR data. | 请稍后重试或联系技术支持 |
| S3M.1011 |  | The parameter ''bucket_ids'' is empty. | Please add the parameters and try again. |
| S3M.1018 |  | The parameter ''bucket_pairs'' contains invalid source bucket id. | Please modify the parameters and try again. |
| S3M.0204 |  | Real-name authentication is required for this operation. | Please verify your personal information and try again. |
| S3M.0203 |  | Validate your personal information before continuing using OMS. | Please verify your personal information and try again. |
| S3M.1017 |  | The number of buckets that can be selected each time cannot exceed 50. | Please modify the number of barrels and try again. |
| S3M.0169 |  | The SMN topic does not exist or you do not have the permissions needed to use the current topic. Select another topic or obtain the required permissions. | Select another topic or obtain the required permissions. |
| S3M.1016 |  | Can''t access to source bucket. Ensure that the AK and SK are correct and you have the permission to access the bucket. | Ensure that the AK and SK are correct, and you have the right to access the bucket. |
| OMS.2001 |  | project verify fail. | Please check if the project information is available. |
| S3M.0202 |  | Sorry, your account has been frozen. Contact customer service to learn why. | Please check if the account is functioning properly. |
| S3M.1015 |  | The number of object assessments that can be create each day cannot exceed 500. | Please modify the evaluation quantity and try again. |
| S3M.0168 |  | Failed to send the SMN notification. The selected topic is not in the same region as the current service. | Please select the same region's SMN topic and try again. |
| S3M.0201 |  | Your account has been restricted. Check your account balance or contact the customer service. | Check your account balance or contact customer service. |
| OMS.0183 |  | The destination bucket region does not match the input region. | Please verify whether the destination barrel area matches the region associated with the login account. |
| S3M.0207 |  | The agency does not exist. Check whether the agency is correct. | Check if the proxy is correct. |
| OMS.0182 |  | The source bucket region does not match the input region. | Please check whether the source bucket region matches the region associated with the login account. |
| S3M.0206 |  | Insufficient permissions. You do not have the OMS operation permissions. Check the permission configuration. | Please check the OMS operation permissions. |
| S3M.1019 |  | Selected source buckets must assess successfully. | Please check the evaluation results and try again. |
| OMS.0184 |  | API processing times out. Please try again later. | Please try again later. |
| S3M.0205 |  | Insufficient permission. Read-only users do not have the permissions to create, modify, or delete resources. Check the permission configuration. | Check permission configuration. |
| S3M.1021 |  | Task quota is not enough to create {0} tasks this time.There are {1} tasks have been created in 24 hours. | Please check the bucket permissions on the destination end. |
| S3M.0053 |  | Task query failed due to invalid parameters or insufficient permissions. | Check whether the parameters are correct and whether you have the required permissions. |
| S3M.1020 |  | Can''t get dest bucket [{0}]. Ensure that the AK and SK are correct and you have the permission to access the bucket. | Ensure that the AK and SK are correct, and you have the necessary permissions to access the bucket. |
| S3M.0052 |  | Invalid value for parameter state. Enter an integer from 0 to 5. | Please modify the parameter status and try again. |
| S3M.0051 |  | Invalid value for parameter range. | Please modify the parameter range and try again. |
| S3M.0172 |  | Request content too large. | Please revise the content and try again. |
| S3M.0171 |  | Failed to get the bucket region. Ensure that the account has the required permissions and try again. | Please ensure that the account has the required permissions, then try again. |
| S3M.0156 |  | Failed to send the notification using SMN. Internal SMN service errors. | Please check if the SMN configuration is correct. |
| S3M.1003 |  | The parameter key[{0}] constraints must be consistent with that given in the Cloud Migration Center API Reference. | Please check the parameters. |
| S3M.0310 |  | Failed to store the list of objects successful to be migrated. | Please check whether the destination bucket has write permissions. |
| S3M.0155 |  | Failed to get the bucket region. Ensure that the account has the required permissions and try again. | Please ensure that the account has the required permissions and then try again. |
| S3M.1002 |  | The parameter key[{0}] type must be {1} | Please check the parameters. |
| S3M.1001 |  | Internal server error. | Please try again later or contact technical support. |
| S3M.0153 |  | Failed to query the bucket information. Ensure that the account has the required permissions and try again. | Please ensure that the account has the required permissions and then try again. |
| S3M.1007 |  | Lack of required parameters. | Please add the required parameters and try again. |
| S3M.1006 |  | The parameter format must be JSON. | Please check the parameter format. |
| S3M.0159 |  | Failed to send the SMN notification due to internal system errors. | Please try again later or contact technical support. |
| S3M.0312 |  | Failed to store the list of objects skipped to be migrated. | Please check whether the destination bucket has write permissions. |
| S3M.1005 |  | Token authentication failed. | Please check the authorization information. |
| S3M.0158 |  | Failed to send the notification using SMN. OMS has not been authorized to access the SMN topic. | Please obtain the SMN authorization first. |
| S3M.0157 |  | Failed to send the notification using SMN. The SMN topic does not exist. | Please add the smn topic and try again. |
| S3M.1004 |  | Lack of necessary parameters key[{0}] required in the Cloud Migration Center API Reference. | Please check the parameters. |
| S3M.0311 |  | Failed to record objects skipped to be migrated. | Please check whether the destination bucket has write permissions. |
| S3M.1009 |  | Resources are not found. | Please check the resources. |
| S3M.1008 |  | The request method is not supported. | Please modify the request method and try again. |
| OMS.0170 |  | The migration tasks update failed. | Please try again later. |
| TRF.0023 |  | The object list file cannot be read. Please manually restore it and restart the task. | Please manually restore it and restart the task. |
| TRF.0022 |  | In the target OBS bucket, Ensure that the list of failed objects exists and can be downloaded. | Check whether the objects in the destination bucket can be downloaded. |
| TRF.0021 |  | In the target OBS bucket, the list of unmigrated objects failed to be downloaded | Create a new migration task |
| TRF.0020 |  | In the target OBS bucket, data failed to be written to the path for recording the migration progress. | Check whether the AK/SK of the target bucket has write permissions for the path oms/. |
| TRF.0027 |  | Failed to list objects. Please check whether the source bucket contains objects containing special characters and the source account has the list Object permission. | Please check whether the source bucket contains objects with special characters and whether you have the corresponding permissions to list the source bucket. |
| OMS.9999 |  | no auth | Please verify first. |
| TRF.0026 |  | Failed to obtain metadata of the first object in the specified object list. | Ensure that the object exists and that the source account has permission to access the object. |
| TRF.0025 |  | Failed to list objects with the specified name prefixes. | Ensure that the object exists and that the source account has list object permissions. |
| TRF.0024 |  | Failed to obtain metadata of the specified files or folders. | Ensure that the file or folder exists and that the source account has the necessary permissions to access the object. |
| S3M.1010 |  | The parameter type must be the same as that given in the Cloud Migration Center API Reference. | Please check the parameters. |
| S3M.0163 |  | Request token too large. | Please modify and try again. |
| S3M.0162 |  | Request header fields too large. | Please modify and try again. |
| S3M.0161 |  | Network error. Failed to send the SMN notification. | Please check if the network is available. |
| TRF.0029 |  | Failed to list objects with the specified name prefixes. | Ensure that the object exists and that the source account has list object permissions. |
| OMS.0207 |  | Admission check failed. | Please reauthorize. |
| TRF.0028 |  | Failed to obtain metadata of the specified files or folders. | Ensure that the file or folder exists and that the source account has the necessary permissions to access the object. |
| S3M.0160 |  | System busy, failed to send the SMN notification. Please try again later. | Please try again later or contact technical support. |
| S3M.0303 |  | Failed to record objects failed to be migrated. | Please try again later or contact technical support. |
| S3M.0302 |  | Failed to list source objects. | Please check the object listing permissions of the source bucket. |
| S3M.0301 |  | Do not enable failed object retransmission. | Please enable the failure object recording switch and try again. |
| S3M.0306 |  | No source objects found. | Please check the object listing permissions of the source bucket. |
| S3M.0305 |  | This operation cannot be performed because the maximum size of the object list file has been reached. | Please modify the maximum value for the list of allowed stored objects and try again. |
| S3M.0304 |  | Failed to store the list of objects failed to be migrated. | Please check whether the destination bucket has write permissions. |
| S3M.0309 |  | Failed to record objects successful to be migrated. | Please check whether the destination bucket has write permissions. |
| CMM.0154 |  | Illegal token | Please check the authorization information. |
| CMM.0151 |  | No authority | Please check the permissions. |
| S3M.0152 |  | Failed to query regions. Ensure that the account has the required permissions and try again. | Please add the required permissions and try again. |
| S3M.0151 |  | Invalid parameters. | Please modify the parameters and try again. |
| S3M.0256 |  | The current API version does not exist. | Please select another version or contact technical support. |
| OMS_INTERNAL.002000 |  | Failed to upload the file. | Please try again later or contact technical support. |
| OMS_INTERNAL.002001 |  | Failed to execute the script. | Please try again later or contact technical support. |
| OMS.2052 |  | Rollup algorithm parameters: Period: 1 hour, Statistic: Sum | Please try performing other operations. |
| OMS.2051 |  | All graphs are based on raw data. Period: 5 minutes, Statistic: Sum | Please try performing other operations. |
| TRF.0161 |  | The source connection string is invalid. | Please enter a valid connection string and try again. |
| CMM.0101 |  | Invalid parameter | Please check the parameters. |
| S3M.0002 |  | Invalid parameter format. | Please modify the parameters and try again. |
| S3M.0089 |  | The source object does not exist (do not modify permissions to access the source bucket or objects during the migration). | Please ensure the source bucket and object names are correct, then try again. |
| S3M.0001 |  | Invalid parameter values. | Please modify the parameters and try again. |
| S3M.0088 |  | The list_file or object_key value is invalid because it does not match with the value of task_type. | Please revise the parameter values to match the task_type. |
| S3M.0087 |  | Invalid values for time segments. | Please revise the time period. |
| S3M.0005 |  | The HTTP request method does not exist. | Please modify the request method and try again. |
| S3M.0004 |  | Invalid HTTP request method. | Please modify the request method and try again. |
| TRF.0030 |  | Failed to obtain metadata of the first object in the specified object list. | Ensure that the object exists and that the source account has permission to access the object. |
| TRF.0031 |  | Failed to list objects. Please check whether the source bucket contains objects containing special characters and the source account has the list Object permission. | Please check whether the source bucket contains objects with special characters and whether you have the corresponding permissions to list the source bucket. |
| S3M.0093 |  | Unsupported overwriteMode | Please select a supported coverage mode and try again. |
| S3M.0092 |  | Invalid request parameters dstNode SavePrefix, check SavePrefix if is start with /. | Please check SavePrefix. |
| S3M.0091 |  | The number of synchronizing tasks has exceeded the limit. | By default, there are 5 running synchronization tasks, and no further increase is possible. |
| S3M.0090 |  | The migration tasks in the Failed, Paused, or Succeeded state cannot be authorized. | Please recreate the task and retry. |
| S3M.0096 |  | Not agreeing to the privacy agreement. | Please agree to the privacy policy first. |
| S3M.0095 |  | CloudType and TaskType not match | Please modify the source data type and try again. |
| S3M.0094 |  | Unsupported migrationPolicy | Please select a supported migration strategy and try again. |
| S3M.0079 |  | The region where the source bucket locates is not supported. | Please select a source bucket from another region. |
| S3M.1047 |  | Task groups in current state cannot be deleted. | Tasks in the following statuses (creating, monitoring, paused, deleting) cannot be deleted. |
| S3M.0078 |  | The description cannot contain the following special characters: <>()"'& | Please modify the special characters first and try again. |
| S3M.0077 |  | The number of created migration tasks has exceeded the limit. | Please apply for a quota and try again. |
| S3M.1045 |  | The maximum number of list files has been reached. | Please modify the file size configuration and try again. |
| S3M.1044 |  | The list file must be in .txt format. | Please check the file format. |
| S3M.1048 |  | Source cloud is not support restore | Please contact the source vendor to check if they can support the thawing process. |
| OMS.0095 |  | You do not have permission to access the task or the task does not exist. | Please check the access permissions. |
| OMS.0094 |  | The synchronization task is in the non-synchronizing state. Start the synchronization task and try again. | Initiate the synchronization task and retry. |
| OMS.0090 |  | The maximum number of failures has been reached. Please try again later | Please try again later. |
| OMS.0093 |  | The synchronization task has been deleted. | Please recreate the synchronization task and try again. |
| OMS.0092 |  | Agree to the privacy agreements on the OMS console to continue. | Please retry after agreeing to the privacy agreement on the OMS console. |
| TRF.0065 |  | Failed to read the target archived data. | Please thaw the data before migration. |
| TRF.0064 |  | The migration task is completed, but the object data in the destination bucket is unencrypted. | Check whether the target region supports KMS encryption. |
| S3M.0082 |  | Values for destination parameters are incorrect or the object list file and the destination bucket are in different regions. | Please modify the target parameters and try again. |
| S3M.0081 |  | Failed to pass the custom domain name check. | Check the network connection and the entered domain name. |
| S3M.0080 |  | The bucket region must be the same as the OMS endpoint region. | Modify the OMS endpoint or storage bucket to ensure regional consistency. |
| S3M.0086 |  | Failed to update bandwidth_policy. | Please try again later or contact technical support. |
| S3M.0085 |  | The time segments are overlapped. | Please revise the time period. |
| S3M.0084 |  | The maximum traffic value is out of the range. | Please modify the scope first and try again. |
| S3M.0083 |  | The number of traffic limit rules exceeds the maximum. | Please modify the restriction rules and try again. |
| S3M.1036 |  | Task group not support the action in current status | Please check the task group status. |
| S3M.0068 |  | Token authentication failed. | Please obtain the token again and try again. |
| S3M.1035 |  | TaskGroup status value is invalid | Please check the status. |
| S3M.0067 |  | The parameters are not in JSON format. | Please modify the parameter type to JSON format and try again. |
| S3M.0066 |  | Failed to pause the task. The task is not in progress. | Please check if the task status is running. |
| S3M.1034 |  | The number of created migration tasks has exceeded the limit. | Please increase the quota and try again. |
| S3M.1033 |  | Only running task can be stopped. | Please check the task status and try again. |
| S3M.0065 |  | The task already starts. | Please do not repeat the operation. |
| S3M.1039 |  | Only tasks in the Paused state can be resumed. | Please check the task execution status. |
| S3M.1038 |  | Only tasks in the Running or Monitoring state can be paused. | Please check the task execution status. |
| S3M.1037 |  | project task group exceed maxTaskGroupOneDayOneProject. | Please adjust the number of task groups and then recreate them. |
| S3M.0071 |  | The task is complete. You cannot update bandwidth_policy. | You are unable to update the speed limit policy. |
| S3M.0070 |  | The task is complete. You cannot start or stop it. | Please recreate the task and then execute it. |
| S3M.1043 |  | The size of a list file has reached the maximum size allowed. | Please modify the file size configuration and try again. |
| S3M.1042 |  | No list file found in the directory for this migration task group. | Please check whether the list file in the directory exists. |
| S3M.0074 |  | The parameters must be the same as those in the OMS API Reference. | Please modify the parameters and try again. |
| S3M.1041 |  | Authentication failed because the buckets selected for the task do not belong to the logged-in user account. | Please check user permissions. |
| S3M.0073 |  | Failed to delete the task. | Please try again later or contact technical support. |
| S3M.0072 |  | You do not have the required permission. | Please add the corresponding permissions and try again. |
| S3M.1040 |  | Only tasks in the Creation failed or Failed state can be restarted. | Please check the task execution status. |
| OMS.0213 |  | Obtain agency token failed. | Try again later or contact technical support. |
| OMS.0179 |  | Line length in the URL list file exceeds 65,535 characters. | Each line must be at most 65,535 characters. |
| OMS.0212 |  | KMS key information is missing. | Try again later or contact technical support. |
| OMS.0215 |  | Insufficient permission. The kms:cmk:createDataKeyWithoutPlaintext action is not authorized in the identity-based policy. | Try again later or contact technical support. |
| OMS.0214 |  | Insufficient permission. The kms:cmk:get action is not authorized in the identity-based policy. | Try again later or contact technical support. |
| OMS.0187 |  | Content-Encoding of the URL list file must be empty. | Update the metadata and try again. |
| OMS.0176 |  | Incorrect URL list file format. | Use a correct URL list file. |
| OMS.0175 |  | Read URL list file failed. | Ensure that the source URL list file exists. |
| OMS.0186 |  | Content-Type of the URL list file must be text/plain. | Update the metadata and try again. |
| OMS.0178 |  | Object name in the URL list file exceeds 1024 characters. | Shorten it to 1024 or fewer characters. |
| OMS.0211 |  | The key status of KMS is incorrect. | Try again later or contact technical support. |
| OMS.0210 |  | Decrypt data failed. | Try again later or contact technical support. |
| OMS.0177 |  | URL list file contains unsupported protocols. | Ensure that the included URLs use HTTP or HTTPS. |
| OMS.0188 |  | URL list file must not contain a BOM. | Save it as UTF-8 without BOM. |
| OMS.0189 |  | The destination AK/SK is invalid. | Enter the correct AK and SK and try again. |
| OMS.0185 |  | URL list file must be a .txt file. | Choose a valid .txt file. |
| OMS.0174 |  | Parse URL list file failed. | Ensure that both the URL list file and the characters in URLs are UTF-8. |
| OMS.0173 |  | URL list file contains invalid URLs. | Use valid URLs in the file. |
| OMS.0181 |  | URL list file exceeds 1 GB. | Reduce its size and try again. |
| OMS.0180 |  | Failed to obtain the metadata of the URL list file. | Obtain the permission to access the URL list file and try again. |
| OMS.0209 |  | Create key failed. | Try again later or contact technical support. |
| OMS.0216 |  | Insufficient permission. The kms:cmk:decryptDataKey action is not authorized in the identity-based policy. | Try again later or contact technical support. |
| OMS.0208 |  | API request failed. | Try again later or contact technical support. |

