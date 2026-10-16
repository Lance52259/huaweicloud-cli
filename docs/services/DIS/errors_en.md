# DIS (DIS) Error Codes

This file is the model error code table for all operations of the service DIS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DIS.4117 |  | Invalid project ID. | Ensure that the project ID is valid. |
| DIS.4200 |  | Invalid request. | Ensure that the request is invalid by referring to API Reference |
| DIS.4201 |  | Invalid partition ID. | Ensure that the partition ID is valid. |
| DIS.4202 |  | The request is empty. | Enter a valid request. |
| DIS.4203 |  | The start time for querying the monitoring information is invalid. | Enter a valid timestamp. |
| DIS.4204 |  | Only the monitoring information generated in the recent seven days can be queried. | Query the monitoring information generated in the recent seven days. |
| DIS.4205 |  | The stream is not in the running state. | Check the stream status. |
| DIS.4208 |  | The MRS cluster entered during MRS dump task creation is invalid. | Ensure that the MRS cluster name and ID are correct and the cluster is running in security mode. |
| DIS.4209 |  | The monitoring metric entered during monitoring information query is invalid. | Check and modify the monitoring metric by referring to API Reference. |
| DIS.4215 |  | The cursor type entered during data cursor acquisition is invalid. | Check and modify the cursor type by referring to API Reference. |
| DIS.4216 |  | The starting sequence number entered during data cursor acquisition is invalid. | Enter a valid starting sequence number. |
| DIS.4217 |  | The partition cursor entered during data download from DIS is invalid. | Obtain the partition cursor again and download the data. |
| DIS.4224 |  | The starting sequence number entered during data cursor acquisition is not in a valid range. | Enter a valid starting sequence number. |
| DIS.4225 |  | The partition cursor entered during data download from DIS has expired. | Obtain the partition cursor again and download the data. |
| DIS.4226 |  | The starting sequence number of the partition cursor entered during data acquisition has expired. | Obtain the data cursor again and use the new cursor to obtain data. |
| DIS.4300 |  | Incorrect request body. | Incorrect request body.Modify the request body by referring to API Reference. |
| DIS.4301 |  | The stream does not exist. | Ensure that the stream exists. |
| DIS.4302 |  | The partition does not exist. | Ensure that the partition ID exists. |
| DIS.4303 |  | The flow control limit is exceeded. | Reduce the requesting frequency and try again. |
| DIS.4305 |  | An excessive number of user requests are generated at the same time. | Reduce the requesting frequency and try again. |
| DIS.4306 |  | The OBS bucket does not exist. | Ensure that the OBS bucket exists. |
| DIS.4307 |  | The stream already exists. | Enter a new stream name. |
| DIS.4308 |  | Insufficient stream or partition quotas. | Release the resources that will not be used to ensure that the quota limit is not exceeded or submit a service ticket to increase the quota limit. |
| DIS.4309 |  | The IP address is added to the blacklist. | Ensure that the authentication information and request are valid and try again later. |
| DIS.4310 |  | OBS fails to be accessed. | Ensure that the user has permissions to access OBS. |
| DIS.4319 |  | The partition has expired. | Use a correct and valid partition. |
| DIS.4329 |  | The application quota exceeds the limit. | Release the applications that are not used. |
| DIS.4330 |  | An application with the same name already exists. | Enter a new application name. |
| DIS.4331 |  | The application fails to be deleted. | Ensure that the application that you want to delete is not being used. |
| DIS.4332 |  | app not found.The application does not exist. | Ensure that the application name is correct. |
| DIS.4335 |  | The IAM agency used during dump task creation is invalid. | Ensure that dis_admin_agency created by DIS or the user-defined IAM agency exists and permission is complete. |
| DIS.4336 |  | The MRS HDFS path entered during MRS dump task creation is invalid. | Ensure that the MRS HDFS path exists. |
| DIS.4339 |  | The consumer quota of the consumer group is insufficient. | Allocate consumers properly or create a consumer group to meet the requirement. |
| DIS.4354 |  | The dump task to be deleted or updated does not exist. | Ensure that the dump task exists. |
| DIS.4355 |  | A dump task with the same name already exists. | Enter a new dump task name. |
| DIS.4357 |  | A maximum of five dump tasks can be created for one stream at the same time. | Delete the discarded dump tasks and then add dump tasks again. |
| DIS.4360 |  | The data schema entered during stream creation or update is invalid. | Ensure that the data schema format is correct and try again. |
| DIS.4375 |  | The application does not submit the checkpoint operation in the stream. | Check whether the application has submitted the checkpoint operation in the consumption stream. |
| DIS.4601 |  | A maximum of 10 tags can be added to a resource. | Delete the discarded tags and then add tags again. |
| DIS.4602 |  | Invalid resource type. | Ensure that the resource type is valid. |
| DIS.4603 |  | The resource does not exist. | Ensure that the resource exists. |
| DIS.4116 |  | User operations are restricted. | Ensure that the account is not in arrears, or has permissions to operate DIS. |
| DIS.4604 |  | The tag key does not exist. | Ensure that the tag key exists. |
| DIS.4605 |  | The current tag operation is not supported. | Ensure that the current tag operation is valid. Currently, only the create and delete operations are supported. |
| DIS.5000 |  | System error. | Contact customer service or technical support to handle system errors. |

