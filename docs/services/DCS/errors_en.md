# DCS (DCS) Error Codes

This file is the model error code table for all operations of the service DCS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| 111400002 |  | Invalid project ID format. |  |
| 111400004 |  | Empty request body. |  |
| 111400005 |  | The message body contains invalid characters or is not in JSON format. |  |
| 111400007 |  | The selected cache engine type is not supported. |  |
| 111400008 |  | The selected cache engine version is not supported. |  |
| 111400009 |  | Invalid product ID in the request. |  |
| 111400010 |  | Invalid DCS instance name. The name must be 4 to 64 characters in length. Only letters (case-insensitive), digits, underscores (_) ,and hyphens (-) are allowed. |  |
| 111400011 |  | DCS instance description cannot exceed 1024 characters. |  |
| 111400012 |  | Invalid capacity parameter in the request. |  |
| 111400013 |  | Invalid vpc_id in the request. |  |
| 111400014 |  | Invalid security_group_id in the request. |  |
| 111400016 |  | Invalid subnet_id in the request. |  |
| 111400017 |  | This DCS instance job task is still running. |  |
| 111400018 |  | This subnet must exist in the VPC. |  |
| 111400019 |  | The password does not meet complexity requirements. |  |
| 111400020 |  | DHCP must be enabled for this subnet. |  |
| 111400021 |  | The isAutoRenew parameter in the request must be either 0 or 1. |  |
| 111400022 |  | Engine does not match the product id. |  |
| 111400026 |  | This operation is not allowed when the DCS instance is in the current state. |  |
| 111400027 |  | This operation is not supported on this node. |  |
| 111400035 |  | DCS instance quota of the tenant is insufficient. |  |
| 111400036 |  | Memory quota of the tenant is insufficient. |  |
| 111400037 |  | The instanceParams parameter in the request contains invalid characters or is not in JSON format. |  |
| 111400038 |  | The periodNum parameter in the request must be an integer. |  |
| 111400039 |  | The quota limit has been reached. |  |
| 111400042 |  | This AZ does not exist. |  |
| 111400045 |  | This DCS instance is already unfrozen. |  |
| 111400046 |  | This security group does not exist. |  |
| 111400047 |  | The periodType parameter in the request must be either 2 or 3. |  |
| 111400048 |  | The security group must have both outbound and inbound rules with protocols set to ANY. |  |
| 111400053 |  | the upgrade instance version equals to current version. |  |
| 111400054 |  | the selected available zone quota not enough. |  |
| 111400060 |  | This DCS instance name already exists. |  |
| 111400061 |  | Invalid instance ID format. |  |
| 111400062 |  | Invalid {0} parameter in the request. |  |
| 111400063 |  | Invalid {0} parameter in the request. |  |
| 111400064 |  | The action parameter in the request must be start, stop, or restart. |  |
| 111400065 |  | The instances parameter in the request cannot be a null value or left unspecified. |  |
| 111400066 |  | Invalid value of the configure parameter {0}. |  |
| 111400067 |  | The available_zones parameter in the request must an array that contains only one AZ ID. |  |
| 111400068 |  | This VPC does not exist. |  |
| 111400070 |  | Invalid task ID format. |  |
| 111400072 |  | Invalid saveDays instance backup policy parameter in the request. |  |
| 111400073 |  | Invalid backupType instance backup policy parameter in the request. |  |
| 111400074 |  | Invalid periodType instance backup policy parameter in the request. |  |
| 111400075 |  | Invalid backupAt instance backup policy parameter in the request. |  |
| 111400076 |  | Invalid beginAt instance backup policy parameter in the request. |  |
| 111400080 |  | Instance password verify failed. |  |
| 111400086 |  | only master standby instance is support this action |  |
| 111400087 |  | the backup record status is err when restore this instance |  |
| 111400094 |  | the system is not support dcs job. |  |
| 111400095 |  | the system is not support backup and restore. |  |
| 111400096 |  | the instance is backuping. |  |
| 111400097 |  | the instance is restoring. |  |
| 111400098 |  | The value of the remark parameter must be 0 to 128 characters in length. |  |
| 111400099 |  | DCS instances in the Creating, Starting, Stopping, or Restarting state cannot be deleted. |  |
| 111400100 |  | The number of instance IDs in an instances array cannot exceed 50. |  |
| 111400102 |  | The system is not support resize. |  |
| 111400103 |  | The system is not support resize. |  |
| 111400104 |  | The DCS instance is recovering from an internal fault. Please try again later or contact customer service. |  |
| 111400105 |  | The value of reserved-memory cannot be greater than the free memory size of this DCS instance. |  |
| 111400106 |  | The value of maintain time illegal. |  |
| 111400107 |  | The instance exists for unpaid sacle up orders. Please process non payment orders first. |  |
| 111400108 |  | The Instance exists for processing sacle up order. Please try again later. |  |
| 111400111 |  | the instance is restarting. |  |
| 111400113 |  | the instance is extending. |  |
| 111400114 |  | the instance is configuring. |  |
| 111400115 |  | the instance is changing the password. |  |
| 111400116 |  | the instance is upgrading. |  |
| 111400117 |  | the instance is rollbacking the version. |  |
| 111400118 |  | the instance is creating. |  |
| 111400119 |  | Query Bill Sample failed |  |
| 111400120 |  | the instance is Freezing. |  |
| 111400800 |  | Invalid {0} in the request. |  |
| 111400843 |  | The no_password_access parameter is missing or its value is invalid. |  |
| 111400844 |  | The access_user parameter is missing or its value is invalid. |  |
| 111400845 |  | The password parameter is missing or its value is invalid. |  |
| 111400849 |  | The request parameter new_password should not exist. |  |
| 111400850 |  | This operation is not supported when Password-Free Access is enabled for the instance. |  |
| 111400857 |  | DCS instances cannot be deleted if they are billed on a yearly/monthly basis. |  |
| DCS. 4855 |  | Master standby swap is not supported. |  |
| DCS.4002 |  | Invalid project ID format. |  |
| DCS.4004 |  | Empty request body. |  |
| DCS.4005 |  | The message body contains invalid characters or is not in JSON format. |  |
| DCS.4006 |  | The selected cache engine type is not supported. |  |
| DCS.4007 |  | Instance type is not supported. |  |
| DCS.4008 |  | The selected cache engine version is not supported. |  |
| DCS.4009 |  | Invalid product ID in the request. |  |
| DCS.4010 |  | Invalid DCS instance name. The name must be 4 to 64 characters in length. Only letters (case-insensitive), digits, underscores (_) ,and hyphens (-) are allowed. |  |
| DCS.4011 |  | DCS instance description cannot exceed 1024 characters. |  |
| DCS.4012 |  | Invalid capacity parameter in the request. |  |
| DCS.4013 |  | Invalid vpc_id in the request. |  |
| DCS.4014 |  | Invalid security_group_id in the request. |  |
| DCS.4016 |  | Invalid subnet_id in the request. |  |
| DCS.4017 |  | This DCS instance job task is still running. |  |
| DCS.4018 |  | This subnet must exist in the VPC. |  |
| DCS.4019 |  | The password does not meet complexity requirements. |  |
| DCS.4020 |  | DHCP must be enabled for this subnet. |  |
| DCS.4021 |  | The isAutoRenew parameter in the request must be either 0 or 1. |  |
| DCS.4026 |  | This operation is not allowed when the DCS instance is in the current state. |  |
| DCS.4027 |  | This operation is not supported on this node. |  |
| DCS.4035 |  | DCS instance quota of the tenant is insufficient. |  |
| DCS.4036 |  | Memory quota of the tenant is insufficient. |  |
| DCS.4037 |  | The instanceParams parameter in the request contains invalid characters or is not in JSON format. |  |
| DCS.4038 |  | The periodNum parameter in the request must be an integer. |  |
| DCS.4039 |  | The quota limit has been reached. |  |
| DCS.4042 |  | This AZ does not exist. |  |
| DCS.4045 |  | This DCS instance is already unfrozen. |  |
| DCS.4046 |  | This security group does not exist. |  |
| DCS.4047 |  | The periodType parameter in the request must be either 2 or 3. |  |
| DCS.4048 |  | The security group must have both outbound and inbound rules with protocols set to ANY. |  |
| DCS.4049 |  | The instance status is not running. |  |
| DCS.4053 |  | the upgrade instance version equals to current version. |  |
| DCS.4054 |  | the selected available zone quota not enough. |  |
| DCS.4060 |  | This DCS instance name already exists. |  |
| DCS.4061 |  | Invalid instance ID format. |  |
| DCS.4062 |  | Invalid {0} parameter in the request. |  |
| DCS.4063 |  | Invalid {0} parameter in the request. |  |
| DCS.4064 |  | The action parameter in the request must be start, stop, or restart. |  |
| DCS.4065 |  | The instances parameter in the request cannot be a null value or left unspecified. |  |
| DCS.4066 |  | Invalid value of the configure parameter {0}. |  |
| DCS.4067 |  | The available_zones parameter in the request must an array that contains only one AZ ID. |  |
| DCS.4068 |  | This VPC does not exist. |  |
| DCS.4070 |  | Invalid task ID format. |  |
| DCS.4072 |  | Invalid saveDays instance backup policy parameter in the request. |  |
| DCS.4073 |  | Invalid backupType instance backup policy parameter in the request. |  |
| DCS.4074 |  | Invalid periodType instance backup policy parameter in the request. |  |
| DCS.4075 |  | Invalid backupAt instance backup policy parameter in the request. |  |
| DCS.4076 |  | Invalid beginAt instance backup policy parameter in the request. |  |
| DCS.4080 |  | Instance password verify failed. |  |
| DCS.4086 |  | only master standby instance is support this action |  |
| DCS.4087 |  | the backup record status is err when restore this instance |  |
| DCS.4094 |  | the system is not support dcs job. |  |
| DCS.4095 |  | the system is not support backup and restore. |  |
| DCS.4096 |  | the instance is backuping. |  |
| DCS.4097 |  | the instance is restoring. |  |
| DCS.4098 |  | The value of the remark parameter must be 0 to 128 characters in length. |  |
| DCS.4099 |  | DCS instances in the Creating, Starting, Stopping, or Restarting state cannot be deleted. |  |
| DCS.4100 |  | The number of instance IDs in an instances array cannot exceed 50. |  |
| DCS.4102 |  | The system is not support resize. |  |
| DCS.4103 |  | The system is not support resize. |  |
| DCS.4104 |  | The DCS instance is recovering from an internal fault. Please try again later or contact customer service. |  |
| DCS.4105 |  | The value of reserved-memory cannot be greater than the free memory size of this DCS instance. |  |
| DCS.4106 |  | The value of maintain time illegal. |  |
| DCS.4107 |  | The instance exists for unpaid sacle up orders. Please process non payment orders first. |  |
| DCS.4108 |  | The Instance exists for processing sacle up order. Please try again later. |  |
| DCS.4111 |  | the instance is restarting. |  |
| DCS.4113 |  | the instance is extending. |  |
| DCS.4114 |  | the instance is configuring. |  |
| DCS.4115 |  | the instance is changing the password. |  |
| DCS.4116 |  | the instance is upgrading. |  |
| DCS.4117 |  | the instance is rollbacking the version. |  |
| DCS.4118 |  | the instance is creating. |  |
| DCS.4119 |  | Query Bill Sample failed |  |
| DCS.4120 |  | the instance is Freezing. |  |
| DCS.4253 |  | All replicas have a priority of 0. |  |
| DCS.4800 |  | Invalid {0} in the request. |  |
| DCS.4819 |  | The first_scan_at parameter is invalid. Its must be ISO format utc date-time. The time must be later than the current time. |  |
| DCS.4820 |  | The interval parameter is invalid. must Greater than or equal to 0. |  |
| DCS.4821 |  | The timeout parameter is invalid. Its must Greater than or equal to interval * 2, if interval is 0, timeout must Greater than 1 second. |  |
| DCS.4822 |  | The scan_keys_count parameter is invalid. Its must Greater than or equal to 10, and Less than or equal to 1000. |  |
| DCS.4838 |  | Do not support feature client ip transparent transmission. |  |
| DCS.4839 |  | Do not support feature public dns. |  |
| DCS.4840 |  | Do not support feature dns. |  |
| DCS.4841 |  | Instance do not support client ip transparent transmission. |  |
| DCS.4843 |  | The no_password_access parameter is missing or its value is invalid. |  |
| DCS.4844 |  | The access_user parameter is missing or its value is invalid. |  |
| DCS.4845 |  | The password parameter is missing or its value is invalid. |  |
| DCS.4846 |  | Client ip transparent transmission is already closed,please do not repeat the operation. |  |
| DCS.4847 |  | Client ip transparent transmission is already opened,please do not repeat the operation. |  |
| DCS.4300 |  | Client IP transparent transmission is being processed, please do not submit it repeatedly. |  |
| DCS.4849 |  | The request parameter new_password should not exist. |  |
| DCS.4850 |  | This operation is not supported when Password-Free Access is enabled for the instance. |  |
| DCS.4857 |  | DCS instances cannot be deleted if they are billed on a yearly/monthly basis. |  |
| DCS.4875 |  | Create replication number exceed max number limit. |  |
| DCS.4879 |  | r/w instance have only one repl can not remove ip from dns |  |
| DCS.4911 |  | The network ip insufficient. |  |
| DCS.4918 |  | Instance bigkey analyze is running. |  |
| DCS.4919 |  | Does not support bigkey analyze. |  |
| DCS.4930 |  | The request param node_list is invalid |  |
| DCS.4931 |  | Node is not replica, can't delete. |  |
| DCS.4935 |  | Only one slave replication has dns ip, can not delete |  |
| DCS.4936 |  | The master node cannot be deleted |  |
| DCS.4937 |  | Only has one slave node,can not delete |  |
| DCS.4939 |  | The param slave_priority_weight is invalid. |  |
| DCS.4941 |  | The hotkey id does not exist. |  |
| DCS.4942 |  | The bigkey id does not exist. |  |
| DCS.4998 |  | Domain names are up to date. |  |
| DCS.4999 |  | Do not support feature update domain name. |  |
| 111401001 |  | Invalid token. |  |
| 111401002 |  | Token expired. |  |
| 111401003 |  | No token in the request. |  |
| 111401004 |  | Project ID does not match the token. |  |
| DCS.1001 |  | Invalid token. |  |
| DCS.1002 |  | Token expired. |  |
| DCS.1003 |  | No token in the request. |  |
| DCS.1004 |  | Project ID does not match the token. |  |
| 111403002 |  | This tenant has read permission only and cannot perform this operation. |  |
| 111403003 |  | This role does not have the permission to perform this operation. |  |
| DCS.2007 |  | Policy does not allow {} to be performed. |  |
| DCS.3002 |  | This tenant has read permission only and cannot perform this operation. |  |
| DCS.2003 |  | This role does not have the permission to perform this operation. |  |
| 111404001 |  | The requested URL does not exist. |  |
| 111404022 |  | This DCS instance does not exist. |  |
| 111404023 |  | This DCS order does not exist. |  |
| DCS.4001 |  | The requested URL does not exist. |  |
| DCS.3022 |  | This DCS instance does not exist. |  |
| DCS.4023 |  | This DCS order does not exist. |  |
| 111405001 |  | This request method is not allowed. |  |
| DCS.5001 |  | This request method is not allowed. |  |
| 111400069 |  | Another user is modifying configuration parameters of the DCS instance. Please try again later. |  |
| 111400101 |  | Delete instance backup file failed. |  |
| 111400842 |  | job execution status failed. |  |
| 111500000 |  | Internal service error. |  |
| 111500006 |  | Internal service error. |  |
| 111500017 |  | Internal service error. |  |
| 111500020 |  | vm add port fail |  |
| 111500024 |  | Internal service error. |  |
| 111500031 |  | create instance fail |  |
| 111500032 |  | Internal service error. |  |
| 111500037 |  | query order info fail |  |
| 111500041 |  | No resource tenant available. |  |
| 111500044 |  | update resource status fail |  |
| 111500053 |  | Internal service error. |  |
| 111500054 |  | Internal service error. |  |
| 111500070 |  | Internal service error. |  |
| 111500071 |  | Internal service error. |  |
| 111500077 |  | Internal service error. |  |
| 111500078 |  | Internal service error. |  |
| 111500079 |  | Internal service error. |  |
| 111500082 |  | Internal service error. |  |
| 111500083 |  | Internal service error. |  |
| 111500085 |  | Internal service error. |  |
| 111500090 |  | Internal service error. |  |
| 111500091 |  | Internal service error. |  |
| 111500092 |  | Internal service error. |  |
| 111500095 |  | Internal service error. |  |
| 111500104 |  | Internal service error. |  |
| DCS. 5094 |  | Master standby swap failed. |  |
| DCS.4069 |  | Another user is modifying configuration parameters of the DCS instance. Please try again later. |  |
| DCS.4101 |  | Delete instance backup file failed. |  |
| DCS.4842 |  | job execution status failed. |  |
| DCS.5000 |  | Internal service error. |  |
| DCS.5006 |  | Submit job failed. |  |
| DCS.5017 |  | Failed to save instance information. |  |
| DCS.5020 |  | vm add port fail |  |
| DCS.5024 |  | Query instance failed. |  |
| DCS.5031 |  | create instance fail |  |
| DCS.5032 |  | Failed to create order. |  |
| DCS.5037 |  | query order info fail |  |
| DCS.5041 |  | No resource tenant available. |  |
| DCS.5044 |  | update resource status fail |  |
| DCS.5053 |  | Instance node not found. |  |
| DCS.5054 |  | Failed to generate password. |  |
| DCS.5070 |  | Internal service error. |  |
| DCS.5071 |  | Failed to create instance backup strategy. |  |
| DCS.5077 |  | Query instance backup strategy failed |  |
| DCS.5078 |  | Query backup record failed. |  |
| DCS.5079 |  | Query group node failed. |  |
| DCS.5081 |  | The resource tenant does not exist. |  |
| DCS.5082 |  | Failed to register resource tenant backup user. |  |
| DCS.5083 |  | Failed to save backup user. |  |
| DCS.5085 |  | Failed to update backup strategy. |  |
| DCS.5090 |  | Failed to save backup information. |  |
| DCS.5091 |  | Script execution failed. |  |
| DCS.5092 |  | Failed to save and restore data. |  |
| DCS.5095 |  | The script execution failed and needs to be retried. |  |
| DCS.5104 |  | Failed to modify order. |  |
| DCS.4022 |  | Engine does not match the product id. | Check whether the request parameters are valid. |
| DCS.3003 |  | This role does not have the permission to perform this operation. | Check whether the request parameters are valid. |
| DCS.4957 |  | This operation is not allowed when the task is in the current state. | Only tasks in the successful state support this operation. |
| DCS.4848 |  | Session management is not supported. | Operation not allowed. |
| DCS.5101 |  | Create agency failed. | Try again later or contact technical support. |
| DCS.5039 |  | Obtain IAM service failed. | Contact technical support. |
| DCS.5040 |  | Call IAM API for querying agency failed. | Contact technical support. |
| DCS.5042 |  | Call IAM API for creating agency failed. | Contact technical support. |
| DCS.5043 |  | Call IAM API for querying permission failed. | Contact technical support. |
| DCS.5045 |  | Call IAM API for adding project-level agency permissions failed. | Contact technical support. |
| DCS.4031 |  | The start time must be before than the current server time. | Check whether the request parameters are valid. |
| DCS.4033 |  | The start time must be after the instance start time. | Check whether the request parameters are valid. |
| DCS.4030 |  | The start time must be within the last seven days. | Check whether the request parameters are valid. |
| DCS.4028 |  | The diagnosis time range is max 10 minutes. | Check whether the request parameters are valid. |
| DCS.4025 |  | The end time must be after the start time. | Check whether the request parameters are valid. |
| DCS.4200 |  | Do not support change instance type. | Check whether the instance type are available. |
| DCS.4927 |  | The param spec_code is invalid. | Check whether the spec_code are valid. |
| DCS.4933 |  | The param available_zones is invalid. | Check available_zones are valid. |
| DCS.5050 |  | Shared VPCs are not supported. | Not Supported shared vpc |
| DCS.4202 |  | ssl request params are invalid. | Check whether ssl params are valid. |

