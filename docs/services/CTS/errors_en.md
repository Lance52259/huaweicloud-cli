# CTS (CTS) Error Codes

This file is the model error code table for all operations of the service CTS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CTS.0001 |  | The IAM or OBS service is abnormal. | Contact technical support. |
| CTS.0003 |  | The message body is empty or invalid. | Check the content and format of the message body. |
| CTS.0200 |  | The number of trackers has reached the upper limit. | Delete or modify trackers no longer needed. |
| CTS.0201 |  | A management tracker has been created. | Check whether a management tracker is already available. |
| CTS.0202 |  | The value of the tracker_type parameter is incorrect. | Change its value to system or data. |
| CTS.0203 |  | The value of tracker_name parameter is in an incorrect format. | Modify its value. Ensure that the tracker name is a string of 1 to 32 characters and does not start with an underscore (_) or hyphen (-) |
| CTS.0204 |  | The tracker_name parameter of a management tracker can only be set to system. | Change the value of tracker_name to system. |
| CTS.0205 |  | The status parameter can only be set to enabled or disabled. | Change its value to enabled or disabled. |
| CTS.0206 |  | The data_bucket parameter cannot be included in the message body for a management tracker. | Delete the data_bucket parameter. |
| CTS.0207 |  | The tracker_name parameter in the message body cannot be set to system for a data tracker. | Change the value of tracker_name to a value other than system. |
| CTS.0209 |  | A type of operations on an OBS bucket can be tracked by only one tracker. | Change the tracker configurations. |
| CTS.0210 |  | The OBS bucket to track cannot be empty. | Select another bucket or ensure that the bucket is not empty. |
| CTS.0211 |  | The tracked OBS bucket does not exist. | Check whether the bucket name is correctly set. |
| CTS.0212 |  | The tracked OBS bucket cannot be modified. | Withdraw the changes on the OBS bucket. |
| CTS.0213 |  | The OBS bucket used for trace transfer cannot be a tracked OBS bucket. | Select another OBS bucket for trace transfer. |
| CTS.0215 |  | The OBS bucket already exists. | Change the value of bucket_name. |
| CTS.0216 |  | Failed to create a bucket. | Contact technical support. |
| CTS.0217 |  | Failed to set a lifecycle rule for the OBS bucket. | Contact technical support. |
| CTS.0218 |  | The value of file_prefix_name is in an incorrect format. | Modify its value. Ensure that the file prefix name is a string of 0 to 64 characters and contains only letters, digits, underscores (_), hyphens (-), or periods (.) |
| CTS.0219 |  | The operation type cannot be empty. | Select at least one operation type to track. |
| CTS.0220 |  | KMS is not supported. | Contact technical support. |
| CTS.0221 |  | The KMS ID is empty. | Check whether the KMS ID is correct. |
| CTS.0222 |  | KMS verification failed. | Check whether the KMS ID is correct. |
| CTS.0225 |  | Only WRITE and/or READ operations on the OBS bucket can be tracked. | Check whether the input parameters are correctly set. |
| CTS.0231 |  | Invalid bucket name. A bucket name must be a string of 3 to 63 characters, including only lowercase letters, digits, hyphens (-), or periods (.). It must start with a digit or a lowercase letter. | Check whether the bucket name is correct. |
| CTS.0300 |  | Query failed. | Try again later or contact technical support. |
| CTS.0002 |  | Authentication failed or you do not have the permissions required. | Check your permissions. |
| CTS.0208 |  | The tracker already exists. | Check whether the tracker exists. |
| CTS.0100 |  | API version query is not supported in CTS. | Contact technical support. |
| CTS.0214 |  | The tracker does not exist. | Check whether the tracker has been deleted. |
| CTS.0004 |  | Failed to write data. | Contact technical support. |
| CTS.0013 |  | You do not have the corresponding operation permission. | Configure the permission. |
| CTS.0228 |  | CTS is not trusted. | Enable CTS as a trusted service on the Organizations console. |
| CTS.0229 |  | The organization tracker already exists. | Disable the enabled organization tracker first. |
| CTS.0005 |  | Failed to read data. | Contact technical support. |

