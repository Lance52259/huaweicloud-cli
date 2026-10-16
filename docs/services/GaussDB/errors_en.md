# GaussDB (GaussDB) Error Codes

This file is the model error code table for all operations of the service GaussDB. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DBS.108000 |  | Server failure. | Please contact customer service. |
| DBS.108002 |  | Server failure. | Please contact customer service. |
| DBS.108005 |  | Server failure. | Please contact customer service. |
| DBS.200001 |  | Parameter error. | Check whether the transferred parameters or URLs are correct. |
| DBS.200002 |  | The DB instance does not exist. | Check whether the instance ID is correct and whether the instance exists. |
| DBS.200004 |  | Parameter error. | Check whether the transferred parameters or URLs are correct. |
| DBS.200005 |  | Server failure. | Please contact customer service. |
| DBS.200006 |  | The request is null. Enter a request parameter. | Check whether any mandatory request parameter is empty. |
| DBS.200008 |  | The ECS information of the DB instance cannot be found. | Check whether the parameters are correctly configured and whether the instance status is normal. |
| DBS.200010 |  | The DB instance ID or user ID may be null, or the operation is not authorized. | Check whether the input parameters are correct, whether the instance exists, and whether the tenant performs unauthorized operations. |
| DBS.200011 |  | Another operation is being performed on the DB instance or the DB instance is faulty. | Check the instance status or whether the ongoing operation on the instance conflicts with the request. |
| DBS.200013 |  | The original DB instance does not exist. | Check whether the instance ID is correct and whether the instance exists. |
| DBS.200019 |  | Another operation is being performed on the DB instance or the DB instance is faulty. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200021 |  | Invalid DB instance name. | Check whether the instance name is correct. |
| DBS.200022 |  | The DB instance name already exists. | Check whether the instance name exists. |
| DBS.200023 |  | Storage space is out of range. |  |
| DBS.200024 |  | Invalid region. | Check whether the storage space exceeds the allowed range. |
| DBS.200025 |  | Invalid AZ. | Check whether the AZ name is correct and whether the AZ is available. |
| DBS.200026 |  | Invalid storage type. | Check whether the storage type is correct. |
| DBS.200027 |  | Storage space must be a multiple of 10. | 检查磁盘大小是否是10的整数倍。 |
| DBS.200040 |  | The DB engine or version is not supported. | Check whether the DB engine and version match and meet the requirements. |
| DBS.200041 |  | Invalid database version. | Check whether the database version is supported. |
| DBS.200042 |  | The DB engine does not exist. | Check whether the DB engine is supported by TaurusDB. |
| DBS.200043 |  | Invalid synchronize model. | Check whether the HA synchronization model meets the requirements. |
| DBS.200044 |  | Resource not found or permission denied. | Check whether the parameters are correctly configured, whether the access resources exist, and whether the tenant has the access permission. |
| DBS.200045 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.200046 |  | The number of DB instances has reached the quota. | Contact the database administrator to adjust the quota. |
| DBS.200047 |  | Another operation is being performed on the DB instance or the DB instance is faulty. | Check the instance status or whether the ongoing operation on the instance conflicts with the request. |
| DBS.200048 |  | Invalid VPC ID. | Check whether the VPC ID and name are correct and meet the requirements. |
| DBS.200049 |  | Invalid network ID. | Check whether the subnet ID and name are correct and meet the requirements. |
| DBS.200050 |  | The security group does not exist or does not belong to the VPC. | Check whether the security group ID is valid, whether the security group exists, and whether the private IP address for read of the node belongs to the security group. |
| DBS.200051 |  | Invalid HA mode. | Check whether the HA mode meets the requirements. |
| DBS.200052 |  | Invalid database root password. | Check whether the username and password match and whether the password meets the requirements. |
| DBS.200053 |  | The selected specifications do not exist. | Check whether the specifications are correct and available in the current AZ. |
| DBS.200054 |  | Invalid specifications. | Check whether the specifications are correct and available in the current AZ. |
| DBS.200056 |  | The maximum number of nodes has been reached. | Check whether the number of instance nodes reaches the upper limit. |
| DBS.200063 |  | Invalid cluster mode. | Check whether the cluster mode is valid. |
| DBS.200086 |  | This operation is not allowed by the DB instance status. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200087 |  | The number of tags added for the DB instance has reached the quota. | Check whether the number of tags for the DB instance exceeds the upper limit. |
| DBS.200098 |  | The tag already exists. | Check whether the tag exists. |
| DBS.200208 |  | Server failure. | Please contact customer service. |
| DBS.200302 |  | Storage space must be a multiple of 10. | Check whether the storage space is a multiple of 10. |
| DBS.200306 |  | The new storage space must be greater than or equal to the original storage space. | Check whether the storage space exceeds the upper limit. |
| DBS.200316 |  | This operation cannot be performed because the DB instance status is Storage full. | Adjust the storage space. |
| DBS.200408 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.200461 |  | The parameter value is out of range. | Check whether the port is valid. |
| DBS.200470 |  | The region or AZ does not exist. | Check whether the region or AZ is correct. |
| DBS.200501 |  | The subnet does not exist or does not belong to the VPC. | Check whether the subnet ID and name exist and whether the subnet belongs to the VPC. |
| DBS.200503 |  | The VPC does not exist or does not belong to the user. | Check whether the tenant has the VPC. |
| DBS.200504 |  | Invalid database version. | Check whether the database version is valid. |
| DBS.200543 |  | The job does not exist. | Check whether the task ID is valid. |
| DBS.200602 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.200604 |  | The DB instance ID or user ID may be null, or the operation is not authorized. | Check whether the input parameters are correct, whether the instance exists, and whether the tenant performs unauthorized operations. |
| DBS.200810 |  | You are not allowed to create databases on read replicas. | Create databases on the primary node. |
| DBS.200819 |  | You are not allowed to delete database users on read replicas. | Database users cannot be deleted from read replicas. |
| DBS.200821 |  | Failed to modify database user permissions. | This operation is not allowed in the current instance status. Try again later. |
| DBS.200823 |  | The database does not exist. | Check whether the input database is not found. |
| DBS.200824 |  | The database account does not exist. | Check whether the database account exists. |
| DBS.200826 |  | The database name already exists. | Check whether the database name is valid. |
| DBS.200827 |  | The database user already exists. | Check whether the database user is valid. |
| DBS.200828 |  | You are not allowed to create a database built-in account. | Check whether the database user is valid. |
| DBS.200811 |  | Failed to create the database. | Check whether resources are insufficient and then contact customer service. |
| DBS.201003 |  | Resource not found or permission denied. | Check whether the parameters are correctly configured, whether the access resources exist, and whether the tenant has the access permission. |
| DBS.201010 |  | The backup information does not exist. | Check whether the backup exists and matches the instance. |
| DBS.201014 |  | This operation is not allowed by the DB instance status. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201028 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.201101 |  | Invalid backup cycle. | Check whether the backup cycle meets the requirements. |
| DBS.201103 |  | Invalid backup start time. | Check whether the start time meets the requirement. |
| DBS.201106 |  | Invalid retention days. | Check whether the backup retention period meets the requirements. |
| DBS.201202 |  | Another operation is being performed on the DB instance or the DB instance is faulty. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201203 |  | The backup file does not exist. | Check whether the backup exists and matches the instance. |
| DBS.201205 |  | Backup is in progress, please wait. | Try again after the backup is complete. |
| DBS.201207 |  | The DB engine or version is not supported. | Check whether the DB engine is supported by TaurusDB. |
| DBS.201208 |  | The operation is not allowed by the backup status. | Check whether the status of the backup is Completed. |
| DBS.212001 |  | The parameter template does not exist. | Check whether the parameter template exists. |
| DBS.212002 |  | Incorrect parameter template quota. | Delete unnecessary parameter templates and create a new one. |
| DBS.212003 |  | Operation not allowed. | Default parameter templates cannot be reset or deleted. |
| DBS.212004 |  | Parameter template update error. | Check whether the new parameter values are valid. |
| DBS.212005 |  | The node does not belong to the group. | Check whether the instance ID or node ID is correct. |
| DBS.212006 |  | Another operation is being performed on the DB instance or the DB instance is faulty. | Check the instance status or whether the ongoing operation on the instance conflicts with the request. |
| DBS.212007 |  | The DB engine does not exist. | Check whether the DB engine exists. |
| DBS.212008 |  | The DB engine is not supported. | Check whether the DB engine is supported by TaurusDB. |
| DBS.212009 |  | Task processing failed. | Contact customer service. |
| DBS.212010 |  | The parameter template is being applied. | Perform the operation after the application is complete. |
| DBS.212011 |  | Application failed. | Contact customer service. |
| DBS.212012 |  | The parameter does not exist. | Check whether the parameter to be modified is correct. |
| DBS.212014 |  | The node does not have a default parameter template. | Check whether the node ID or parameter template ID is correct. |
| DBS.212015 |  | Partial success | Check whether the parameters to be modified are correct. |
| DBS.212016 |  | Parameter update failed. | Contact customer service. |
| DBS.212017 |  | Invalid parameter. | Check whether the parameter name is valid. |
| DBS.212019 |  | The parameter cannot be processed. | Check whether the parameter is valid. |
| DBS.212025 |  | Update failed. | Contact customer service. |
| DBS.212030 |  | Parameter error | The parameter template name already exists. |
| DBS.212032 |  | The parameter template has been applied. | The parameter template has been applied and cannot be deleted. |
| DBS.212037 |  | Parameters are incorrectly set. | Check whether the parameter values are valid or within the valid range. |
| DBS.213002 |  | Failed to process the request. | Internal service error. Contact customer service. |
| DBS.213004 |  | Failed to process the request. | Internal service error. Contact customer service. |
| DBS.280001 |  | Parameter error. | Check whether the transferred parameters or URLs are correct and meet the requirements. |
| DBS.280015 |  | Resource not found or permission denied. | Check whether the parameters are correctly configured, whether the access resources exist, and whether the tenant has the access permission. |
| DBS.280056 |  | Invalid token. | Check whether the instance belongs to the tenant and whether the token has been obtained again. |
| DBS.280127 |  | Invalid backup description. | Check whether the backup description is correct and meets the requirements. |
| DBS.280128 |  | The database name does not exist. | Check whether the tenant has the DB instance, whether the DB instance name or ID is correct, and whether the DB instance exists. |
| DBS.280203 |  | This is a weak password. Please enter a strong password. | The password is too weak. Change it to a strong one. |
| DBS.280204 |  | Invalid parameter. | Check whether the parameter value is valid or within the valid range. |
| DBS.280214 |  | The backup does not exist. | Check whether the backup retention period is correct. |
| DBS.280216 |  | Invalid backup start time. | Check whether the backup start time meets the requirements and whether the requirements between the backup start time and end time are correct. |
| DBS.280235 |  | Invalid database type. | Check whether the DB engine is correct. |
| DBS.280237 |  | The datastore is empty. | Check whether the DB engine is supported by TaurusDB. |
| DBS.280238 |  | The DB engine or version is not supported. | Check whether the DB engine and version match and meet the requirements. |
| DBS.280239 |  | Invalid specifications. | Check whether the specification code is correct, whether the specifications exist in the current AZ, and whether the specifications are supported. |
| DBS.280241 |  | Invalid storage type. | Check whether the storage type is correct and meets the requirements. |
| DBS.280242 |  | Storage space is out of range. | Check whether the specified storage space is correct. |
| DBS.280246 |  | Invalid database root password. | Check whether the username and password match and whether the password meets the requirements. |
| DBS.280250 |  | Invalid backup retention days. | Check whether the backup data retention period is valid or within the valid range. |
| DBS.280251 |  | Invalid backup cycle. | Check whether the backup cycle is valid or within the valid range. |
| DBS.280253 |  | Invalid backup start time. | Check whether the backup start time meets the requirements and whether the requirements between the backup start time and end time are correct. |
| DBS.280270 |  | The parameter does not exist. | Check whether the new parameter is valid. |
| DBS.280271 |  | The parameter value is out of range. | Check whether the parameter value is within the valid range. |
| DBS.280272 |  | The tag key must be unique. | Check whether the new tag exists. |
| DBS.280277 |  | Invalid object name. | Check whether the backup name is correct and meets the requirements. |
| DBS.280285 |  | Invalid AZ. | Check whether the AZ name is correct and whether the AZ is available. |
| DBS.280288 |  | Invalid flavor. | Check whether the specification ID is null or a null string. |
| DBS.280311 |  | Invalid size of the storage space. | Check whether the specified storage space is correct and meets the requirements. |
| DBS.280325 |  | Invalid disk information. | Check whether the storage space or type is valid. |
| DBS.280342 |  | Invalid cluster mode. | Check whether the instance mode is correct and whether the instance mode matches the instance ID. |
| DBS.280364 |  | Invalid port number of the database. | Check whether the database port is available. |
| DBS.280402 |  | Invalid HA mode. | Check whether the HA mode meets the requirements. |
| DBS.280404 |  | Invalid DB instance ID or node ID format. | Check whether the instance ID is valid. |
| DBS.280406 |  | Operation not allowed by the DB instance type or status. | Check whether the instance type and instance status meet requirements. |
| DBS.280434 |  | Invalid specification code. | Check whether the specification code complies with the rules, whether the specification exists, and whether the specification is available. |
| DBS.280448 |  | The storage type is sold out. | Check whether the current storage type is available. |
| DBS.280449 |  | Operation not allowed on frozen objects. | Check whether the instance is frozen and whether the current operation can be performed when the instance is frozen. |
| DBS.280450 |  | The DB instance specifications are sold out. | Change the AZ or contact customer service. |
| DBS.280500 |  | ELB must be enabled. | Enable ELB. |
| DBS.280505 |  | CBC error: There are unprocessed orders. | Check whether the current order has been processed. |
| DBS.290000 |  | Parameter error. | Check whether the transferred parameters or URLs are correct and meet the requirements. |
| DBS.290001 |  | Invalid parameter letter case. | Check whether the parameter letter case is correct and meets the requirements. |
| DBS.290002 |  | The selected specifications do not exist. | Check whether the specifications are correct and available in the current AZ. |
| DBS.290003 |  | The number of DB instances has reached the quota. | Contact the database administrator to adjust the quota. |
| DBS.290005 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.290006 |  | Failed to process the request. | Internal service error. Contact customer service. |
| DBS.290011 |  | The DB instance does not exist. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.290013 |  | Resource not found. | Check whether the parameters are correct and whether the DB instance exists. |
| DBS.290015 |  | Failed to process the request. | Internal service error. Contact customer service. |
| DBS.280260 |  | Invalid available zone mode. | Check whether the AZ mode is valid. |
| DBS.270026 |  | Invalid proxy mode. | Check whether the database proxy type is correct. |
| DBS.270027 |  | Select a proxy instance. | Check whether the proxy instance ID is null. |
| DBS.270024 |  | Proxy instance does not exist. | Check whether the tenant has the proxy instance, whether the input proxy instance ID is correct, and whether the proxy instance exists. |
| DBS.270025 |  | Invalid weight. | Check whether the weight format and range are correct. |
| DBS.280439 |  | Invalid records. Enter a positive integer less than 100. | Check whether the number of queried records is within the valid range. |
| DBS.05000000 | 500 | server error. | Please contact customer service. |
| DBS.05000001 | 400 | The kernel version is too early. | Upgrade the kernel version. |
| DBS.05000006 | 400 | The username and password must be different. | Enter a strong password. |
| DBS.05000007 | 400 | The password cannot be the username spelled backwards. | Enter a strong password. |
| DBS.05000008 | 400 | The current version is the latest. No update is available. | Enter a strong password. |
| DBS.05000009 | 400 | The truncate_lsn value exceeds the threshold.Change the value during off-peak hours or contact technical support. | The value of truncate_lsn exceeds the threshold. Change the value during off-peak hours or contact technical support. |
| DBS.05000010 | 400 | The write priority of proxy nodes must be unique. | Reset the write priority. |
| DBS.05000011 | 400 | The value must be a positive integer and less than the number of primary nodes. | Reset the value. |
| DBS.05000012 | 400 | Please contact Huawei cloud customer service to upgrade. | Contact customer service to perform the upgrade. |
| DBS.05000014 | 400 | Dedicated edition cannot be changed to general-purpose edition. | Do not change dedicated edition to general-purpose edition. |
| DBS.05000015 | 400 | General-purpose edition is not supported. | Do not choose general-purpose edition. |
| DBS.05000018 | 400 | Request parameter list is empty. | Check the parameter list. |
| DBS.05000019 | 400 | DBA Assistant is not supported. | Contact customer service to enable DBA Assistant. |
| DBS.05000020 | 400 | No more ip addresses are available, need ${ipNumNeed} ,left ${ipNumLeft}. | Select another subnet to create an instance. |
| DBS.05000021 | 400 | dnsName has already exist. | Change the private domain name. |
| DBS.05000022 | 400 | InstanceId do not match proxy. | Change the proxy instance. |
| DBS.05000023 | 400 | The operation not supported. Contact the administrator please. | Contact customer service. |
| DBS.05000024 | 400 | This operation cannot be performed because there are large transactions in the database. | Contact customer service. |
| DBS.05000025 | 400 | Failed to lock the resource package. | Contact customer service. |
| DBS.05000026 | 400 | Resource package already exists. | Contact customer service. |
| DBS.05000027 | 400 | If read replicas can be automatically added or deleted during the auto scaling policy, you cannot create or delete proxy instances. | Do not create or delete proxy instances. |
| DBS.05000028 | 400 | You do not have operation permissions ${agencyName}. Check account permissions on IAM. | Check account permissions on IAM. |
| DBS.05000029 | 400 | Encrypted backup and cross-region backup cannot be both enabled. | Disable encrypted backup first. |
| DBS.05000030 | 400 | Encrypted backup and cross-region backup cannot be both enabled. | Disable cross-region backup first. |
| DBS.05000031 | 400 | The current KMS algorithm does not support encrypted backup. | Select the SM4 or AES algorithm. |
| DBS.05000032 | 400 | Proxy not support this port. | Enter a correct port by referring to the official document. |
| DBS.05000033 | 400 | Proxy dns duplicate, please reset it. | Reset the domain name of the proxy address. |
| DBS.05000034 | 400 | The kernel version of the new instance must be later than or equal to original instance, please reset it. | Select a later kernel version. |
| DBS.05000035 | 400 | Specifying complete kernel version is not supported, please reset it. | Contact customer service to enable the corresponding whitelist feature. |
| DBS.05000036 | 400 | Invalid records. Enter a valid value. | Enter a valid value. |
| DBS.05000037 | 400 | Invalid database charset. Enter a valid charset from [${charsets}]. | Correct the character set. |
| DBS.05000038 | 400 | The tag is not compliant. The tag must comply with the corresponding tag policy. | Contact customer service. |
| DBS.05000042 | 400 | Invalid databases. Enter a valid value. | Check whether the database table name is correct. |
| DBS.05000043 | 400 | Invalid last_table_info. Enter a valid value. | Check whether the final database table is correct. |
| DBS.05000044 | 400 | Param error: [${parameter}]. | Enter a correct parameter based on the error description. |
| DBS.05000045 | 400 | Some databases name are repeated. | Check whether there are duplicate databases in the request. |
| DBS.05000046 | 400 | Some tables name are repeated. | Check whether there are duplicate tables in the request. |
| DBS.05000047 | 400 | Some databases name are not exists. | Check whether the source database is correct. |
| DBS.05000048 | 400 | Some tables name are not exists. | Check whether the source database table is correct. |
| DBS.05000049 | 400 | Binlog meta data is not exist. | Contact customer service. |
| DBS.05000058 | 400 | The non-extended-use specifications cannot be changed to extended-use specifications or the other way around. | Select correct specifications. |
| DBS.05000062 | 400 | Kernel parameter [${parameter}] must be [${paraValue}]. | Change the parameter value based on the error description. |
| DBS.05000068 | 400 | Not support open TDE function. | Contact customer service to enable the corresponding whitelist feature. |
| DBS.05000069 | 400 | The current kernel version does not support the TDE function. | Select a kernel version that supports TDE. |
| DBS.05000070 | 400 | Invalid TDE encryption type. Only SM4 or AES256 is supported. | Select a supported TDE encryption type. |
| DBS.05000071 | 400 | Failed to update the TDE information. | Contact customer service. |
| DBS.05000072 | 400 | The current user is in the blacklist. They have no permissions to create DB instances. | Contact customer service. |
| DBS.05000073 | 400 | The TDE instance cannot change to a kernel version that does not support TDE. | Select a kernel version that supports TDE. |
| DBS.05000074 | 400 | You cannot specify AZs for read replicas. | Contact customer service to enable the corresponding whitelist feature. |
| DBS.05000076 | 400 | Invalid proxy name. | Choose a valid proxy instance name. |
| DBS.05000077 | 400 | Node deletion failed. Delete residual data on the node first. | Delete residual data on the node first. |
| DBS.05000078 | 400 | New node weight is null. Please input it. | When adding a node, enter its weight. |
| DBS.05000079 | 400 | Failed to verify the database synchronization configuration. Please check: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000080 | 400 | Failed to verify the table synchronization configuration. Please check: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000081 | 400 | Too many nodes. | Select the number of nodes allowed. |
| DBS.05000084 | 400 | Read replicas are being created. | Disable the auto scaling policy after the read replicas are created. |
| DBS.05000085 | 400 | The availability zone mode is not supported: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000086 | 400 | Invalid AZ: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000087 | 400 | Invalid dedicated resource id: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000088 | 400 | Invalid backup time: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000089 | 400 | Invalid node quantity: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000090 | 400 | Invalid security group: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000091 | 400 | Unsupported operation: [${parameter}]. | Check the error parameter based on the error description. |
| DBS.05000092 | 400 | General volume is not supported. | Contact customer service to enable the corresponding whitelist feature. |
| DBS.05000093 | 400 | Readonly proxy with balance route not support route to master. | Contact customer service. |
| DBS.05000094 | 400 | The cv_lsn value exceeds the threshold.Change the value during off-peak hours or contact technical support. | Contact customer service. |
| DBS.05000095 | 400 | This operation cannot be performed because there are long transactions in the database. | Contact customer service. |
| DBS.05000096 | 400 | CPU usage is too high or tables number exceeds the upper limit not support re-diagnose. | Contact customer service. |
| DBS.05000097 | 400 | The same account name and host IP already exist. | Select a different account name or host IP address. |
| DBS.05000098 | 400 | The current kernel version does not support level-1 backups. | Select a proper kernel version. |
| DBS.05000099 | 400 | The flavor of arm standard don't support to resize. | Select a correct specification code. |
| DBS.05000100 | 400 | The failover priority cannot be set to 1 because the specifications of this node are different from those of the primary node. | Set a different failover priority. |
| DBS.05000101 | 400 | A manual switchover can be performed only for nodes with the failover priority set to 1. | A manual switchover can be performed only for nodes with the failover priority set to 1. |
| DBS.05000102 | 400 | A node with failover priority set to 1 is required. | When changing the failover priority, ensure that there is at least one node with the failover priority set to 1. |
| DBS.05000103 | 400 | Specifications of yearly/monthly instances cannot be upgraded and downgraded at the same time. | Contact customer service. |

