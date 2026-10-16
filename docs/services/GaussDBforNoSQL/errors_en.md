# GaussDBforNoSQL (GaussDBforNoSQL) Error Codes

This file is the model error code table for all operations of the service GaussDBforNoSQL. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DBS.200001 |  | Parameter Error. | Check whether transferred parameters or URLs are correct. |
| DBS.200002 |  | Instance not found. | Check whether the instance and its ID are correct and whether the instance exists. |
| DBS.200010 |  | Authentication failed | Check whether the tenant and instance match. |
| DBS.200013 |  | Node not found. | Check whether the node ID or group ID is correct. |
| DBS.200022 |  | Instance name already exists. | Check whether the instance name exists. |
| DBS.200024 |  | Unavailable region. | Check whether the region name is correct and whether the region is available. |
| DBS.200025 |  | Invalid AZ. | Check whether the AZ name is correct and whether the AZ is available. |
| DBS.200029 |  | Invalid username and password. | Check whether the username and password match and whether the password meets password strength requirements. |
| DBS.200041 |  | Invalid datastore version. | Check whether the database version is supported. |
| DBS.200042 |  | Invalid database engine. | Check whether the DB version is supported. |
| DBS.200047 |  | Operation cannot be executed in current state of the instance or node. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200048 |  | Invalid VPC. | Check whether the VPC ID and name are correct and meet the requirements. |
| DBS.200049 |  | Invalid subnet. | Check whether the subnet ID and name are correct and meet the requirements. |
| DBS.200050 |  | Invalid security group. | Check whether the security group ID and name are correct and meet the requirements. |
| DBS.200052 |  | Invalid password. | Check whether the username and password match and whether the password meets password strength requirements. |
| DBS.200053 |  | Instance specifications not found. | Check whether the specifications are correct and supported in the current AZ. |
| DBS.200054 |  | Invalid instance specifications. | Check whether the specifications are correct and supported in the current AZ. |
| DBS.200057 |  | Invalid parameter template. | Check whether the parameter template is supported. |
| DBS.200058 |  | Parameter template not found. | Check whether the parameter template exists. |
| DBS.200059 |  | Invalid database port | Check whether the database port is missing or valid. |
| DBS.200060 |  | Database port is not in the specified range. | Check whether the database port is valid. |
| DBS.200063 |  | Invalid DB instance type. | Check whether the database port is valid. |
| DBS.200068 |  | Weak password. | Password is too easy to guess. Change it to a strong password. |
| DBS.200072 |  | Invalid storage space. | Check whether the storage space exceeds the upper limit. |
| DBS.200075 |  | Invalid node role. | Check whether the role of the node meets the requirements and whether the instance is normal. |
| DBS.200077 |  | Updating password failed. | Check whether the username is correct. |
| DBS.200091 |  | Invalid IP address. | Check whether the required IP address is missing or whether the input IP address is valid. |
| DBS.200092 |  | IP address already exists. | Check whether the IP address exists. |
| DBS.200095 |  | Parameter error. | Check whether parameters in the request and URLs are correct. |
| DBS.200166 |  | CPU quota of the enterprise project is insufficient. | Increase the CPU quota on the GaussDB NoSQL console. |
| DBS.200167 |  | Memory quota of the enterprise project is insufficient. | Increase the memory quota on the GaussDB NoSQL console. |
| DBS.200302 |  | Storage space increase is not a positive integer. | Check whether the storage space increase is a positive integer. |
| DBS.200165 |  | Enterprise project quota of the instance is insufficient. | Increase the enterprise project quota on the GaussDB NoSQL console. |
| DBS.200303 |  | Storage space has reached its upper limit and cannot be scaled up any more. | Contact technical support to scale upt the storage space. |
| DBS.200304 |  | Storage space can be scaled up at most four times. | Check how many times the instance has been scaled up. |
| DBS.200306 |  | Invalid storage space. | Check whether the storage space is correct and meets the requirements. |
| DBS.200311 |  | Scaling up storage space not allowed on the current node. | Check whether the node type, instance type, and node ID are correct. |
| DBS.200434 |  | Restarting instance failed. | Check whether the instance is available or ongoing other operations. |
| DBS.200451 |  | Node not found. | Check whether the node ID is correct. |
| DBS.200462 |  | Database port is the same as current port. | Check whether the new port number is the same as the original port number. |
| DBS.200470 |  | Invalid AZ. | Check whether the AZ is correct. |
| DBS.200501 |  | Subnet deleted. | Check whether the subnet ID and name exist and whether the subnet matches the VPC. |
| DBS.200502 |  | Security group is not found or does not belong to the VPC. | Check whether the security group ID and name exist and whether the security group matches the VPC. |
| DBS.200503 |  | VPC deleted. | Check whether the VPC is available to the tenant. |
| DBS.200506 |  | Storage encryption key ID not found. | Check whether the disk encryption key ID exists. |
| DBS.200507 |  | Storage encryption key unavailable. | Check whether the disk encryption key is available. |
| DBS.200604 |  | Instance does not belong to the current user. | Check whether the project ID is subordinate to the instance ID. |
| DBS.200700 |  | EIP is being bound and cannot be bound again. | Check whether there is an EIP being bound to the instance. |
| DBS.200701 |  | EIP cannot be unbound. | Check whether the EIP status allows an unbinding operation. |
| DBS.200702 |  | Node has already an EIP bound and cannot be bound with another EIP. | Check whether an EIP has been bound to the node. |
| DBS.200705 |  | Target EIP not found. | Check whether the EIP exists and whether the EIP and its ID match. |
| DBS.200816 |  | Creating database user failed. | Check whether the database user name is valid and check the database status and instance status. |
| DBS.200817 |  | Obtaining database users failed | Check the database status and instance status. |
| DBS.200818 |  | Deleting database user failed | Check the database status and instance status. |
| DBS.200823 |  | Database not found. | Check whether the database name is valid. |
| DBS.200824 |  | Database account not found. | Check whether the database user name is valid. |
| DBS.200826 |  | Database name already exists. | Check whether the database name is valid. |
| DBS.200827 |  | Database account name already exists. | Check whether the database user is valid. |
| DBS.200828 |  | This is an internal database account and cannot be operated by users. | Check whether the database user is valid. |
| DBS.200998 |  | The system is busy. Try again later. | The system is busy. Try again later. |
| DBS.201006 |  | Parameter error. | Check whether transferred parameters or URLs are correct. |
| DBS.201020 |  | Invalid DB engine. | Check whether the DB engine is supported. |
| DBS.201035 |  | Database name already exists. | Check whether the same database name exists. |
| DBS.201038 |  | Collection name already exists. | Check whether the same collection name exists. |
| DBS.201101 |  | Invalid backup cycle. | Check whether the backup cycle meets the requirements. |
| DBS.201106 |  | Invalid retention period. | Check whether the backup retention period is correct. |
| DBS.201201 |  | Backup file already exists. | Check whether the backup name or ID already exists. |
| DBS.201202 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201204 |  | Backup file not found. | Check whether the backup file exists and matches the instance. |
| DBS.201212 |  | Invalid backup ID. | Check whether the backup ID exists. |
| DBS.201214 |  | Backup file not found. | Check whether the backup file exists and matches the instance. |
| DBS.201215 |  | Invalid time. | Check whether the time meets the requirements. |
| DBS.201319 |  | Original backup file cannot be deleted during restoration. | Check whether the backup is being used to restore instances. |
| DBS.201501 |  | Instance not found. | Check whether the instance belongs to the tenant, whether the instance name or ID is correct, and whether the instance exists. |
| DBS.201502 |  | Instance not found. | Check whether the instance belongs to the tenant, whether the instance name or ID is correct, and whether the instance exists. |
| DBS.212001 |  | Parameter template not found. | Check whether the parameter template exists. |
| DBS.212003 |  | Operation not allowed. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.212006 |  | Node associated with the parameter template is abnormal. | Check whether the node associated with the parameter template is normal. |
| DBS.212008 |  | Unsupported database version. | Check whether the database version supports this operation. |
| DBS.212013 |  | Parameter template not found. | Check whether the parameter template exists or belongs to the current tenant. |
| DBS.212017 |  | Invalid parameter. | Check whether transferred parameters or URLs are correct and meet the requirements. |
| DBS.212019 |  | Invalid parameter. | Check whether transferred parameters or URLs are correct and meet the requirements. |
| DBS.212028 |  | Invalid parameter template description. | Check whether the parameter template description is valid. |
| DBS.212030 |  | Parameter template name already exists. | Check whether the parameter template name exists. |
| DBS.212031 |  | Invalid parameter template name. | Check whether the parameter template name is valid. |
| DBS.212032 |  | Operation is not allowed because the parameter template is applied to one or more instance nodes. | Check whether the parameter template has been applied to the instance. |
| DBS.212035 |  | Operation cannot be performed in current state of the instance. | Check whether the instance is ongoing other operations. |
| DBS.212037 |  | Parameter error. | Check whether the parameter value is valid or within the valid range. |
| DBS.216016 |  | Instance not found. | Check whether the instance exists. |
| DBS.216029 |  | Operation not allowed. | Check whether the operation is valid or whether the current engine supports the operation. |
| DBS.216030 |  | Queried node does not belong to the current instance. | Check whether the input node belongs to the current instance. |
| DBS.238007 |  | Operation cannot be performed in the current IP address state. | Check whether the delivered IP address is in use. |
| DBS.239010 |  | Invalid quantity of nodes to be deleted or invalid nodes. | Check whether the input node belongs to the current instance. |
| DBS.239011 |  | Invalid number of nodes to be deleted. | Check whether the number of input nodes is valid. |
| DBS.239012 |  | Invalid node to be deleted. | Check whether the input node belongs to the current instance. |
| DBS.239013 |  | Inappropriate specifications. | Check whether the input specifications are valid. |
| DBS.239014 |  | Current storage space does not allow deleting nodes. | Check the storage space of the instance. |
| DBS.240001 |  | Inconsistent nodes. | Check whether the number of nodes is consistent. |
| DBS.240002 |  | Invalid quantity of nodes. | Check whether the number of nodes is valid. |
| DBS.240003 |  | Invalid billing mode. | Check whether the billing mode is valid. |
| DBS.240004 |  | Invalid subscription type. | Check whether the subscription type is valid. |
| DBS.240005 |  | Invalid required duration. | Check whether the required duration is valid. |
| DBS.240006 |  | Invalid renewal mode. | Check whether the renewal mode is valid. |
| DBS.240007 |  | Invalid payment mode. | Check whether the payment mode is valid. |
| DBS.240008 |  | Order submission failed. | Contact customer service. |
| DBS.240009 |  | Deleting nodes is not allowed in current state of the instance. | Check whether the current instance has nodes that can be deleted. |
| DBS.240010 |  | Selected nodes cannot be deleted. | Check whether the selected nodes can be deleted. |
| DBS.240011 |  | Order submission failed. | Check whether an error message is returned. |
| DBS.240012 |  | The maximum number of resources that can be changed has been reached. | Check whether the number of nodes in the current instance exceeds the upper limit. |
| DBS.240013 |  | Specifications cannot be changed because the storage space is too small. | Check whether the storage space of the current instance exceeds the upper limit defined by the target instance specifications. |
| DBS.280001 |  | Parameter error. | Check whether transferred parameters or URLs are correct and meet the requirements. |
| DBS.280015 |  | Insufficient permissions. | Check whether the token expires and whether the instance matches the tenant. |
| DBS.280016 |  | Insufficient permissions. | Check whether the token expires and whether the instance matches the tenant. |
| DBS.280040 |  | Parameter missed. | Check whether there are parameters not input. |
| DBS.280045 |  | Parameter template not found. | Check whether the parameter template exists in the request. |
| DBS.280066 |  | Invalid log type. | Check whether the log type meets the requirements. |
| DBS.280067 |  | Invalid start time. | Check whether the start time meets the requirement. |
| DBS.280068 |  | Invalid end time. | Check whether the end time meets the requirement. |
| DBS.280110 |  | Instance not found. | Check whether the instance belongs to the tenant, whether the instance name or ID is correct, and whether the instance exists. |
| DBS.280122 |  | Invalid storage engine. | Check whether the storage engine matches the instance engine. |
| DBS.280123 |  | Invalid node quantity. | Check whether the number of nodes meets the requirements. |
| DBS.280124 |  | Invalid backup ID. | Check whether the backup ID is correct and meets the requirements. |
| DBS.280125 |  | Invalid automated backup policy. | Check whether the automated backup policy meets the requirements. |
| DBS.280127 |  | Invalid backup description. | Check whether the backup description is correct and meets the requirements. |
| DBS.280200 |  | Password contains invalid characters. | Check whether the password is correct and meets the requirements. |
| DBS.280214 |  | Invalid retention period. | Check whether the backup retention period is correct. |
| DBS.280215 |  | Invalid backup cycle. | Check whether the backup start time, end time, and backup cycle are correct and meet the requirements. |
| DBS.280216 |  | Invalid backup start time. | Check whether the backup start time meets the requirements and whether the relationship between the backup start time and end time is rational. |
| DBS.280234 |  | Invalid instance name. | Check whether the instance name is correct and whether the instance exists. |
| DBS.280235 |  | Invalid DB engine. | Check whether the DB engine name is correct. |
| DBS.280236 |  | Invalid database version. | Check whether the database version is supported. |
| DBS.280239 |  | Invalid specifications. | Check whether specification code is correct and whether the specifications are available in the AZ. |
| DBS.280240 |  | Specification code not found. | Check whether the specification code is correct and the specifications are available. |
| DBS.280241 |  | Invalid storage type. | Check whether the storage type is correct and meets the requirements. |
| DBS.280242 |  | Storage space is out of range. | Check whether the storage space is correct. |
| DBS.280244 |  | Invalid AZ. | Check whether parameters of the AZ are correct, whether the AZ exists, and whether the AZ matches the specifications. |
| DBS.280247 |  | Invalid VPC. | Check whether the VPC ID is correct and whether the VPC exists. |
| DBS.280248 |  | Invalid subnet. | Check whether the subnet ID is correct and whether the subnet exists. |
| DBS.280249 |  | Invalid security group. | Check whether the security group ID is correct and whether the security group exists. |
| DBS.280251 |  | Invalid backup cycle. | Check whether the backup cycle meets the requirements. |
| DBS.280266 |  | Invalid storage space. | Check whether the storage space is correct and meets the requirements. |
| DBS.280267 |  | Specifications do not match. | Check whether the specification information is correct and whether the specifications match the instance. |
| DBS.280269 |  | Invalid database information. | Check whether datastore information is correct and meets the requirements. |
| DBS.280277 |  | Invalid backup name. | Check whether the backup name is correct and meets the requirements. |
| DBS.280280 |  | Invalid instance quantity. | Check whether the number of instances is correct and meets the requirements. |
| DBS.280284 |  | Invalid IP address. | Check whether the IP address is correct and meets the requirements. |
| DBS.280292 |  | Invalid username. | Check whether the username is correct and meets the requirements. |
| DBS.280308 |  | Inconsistent AZs. | Check whether the instance is in the same AZ as dedicated resources. |
| DBS.280311 |  | Invalid storage space. | Check whether the storage space is correct and meets the requirements. |
| DBS.280314 |  | Invalid storage space. | Check whether the storage type is correct and whether the instance supports the disk type. |
| DBS.280327 |  | Invalid node type. | Check whether the node type is correct, whether the node type matches the instance, and whether the node type matches the group ID and node ID. |
| DBS.280341 |  | Invalid DB instance type. | Check whether the GaussDB engine supports the instance. |
| DBS.280342 |  | Invalid instance type. | Check whether the instance type is correct and matches the instance ID. |
| DBS.280347 |  | Unsupported instance type. | Check whether the instance type is correct and meets the requirements. |
| DBS.280365 |  | Invalid payment mode. | Check whether the payment mode is correct and meets the requirements. |
| DBS.280366 |  | Invalid order ID. | Check whether the yearly/monthly order ID is transferred and meets the requirements. |
| DBS.280391 |  | Invalid action. | Check whether the input action meets the requirements. |
| DBS.280404 |  | Invalid instance ID. | Check whether the instance ID is correct and meets the requirements. |
| DBS.280407 |  | Invalid node ID. | Check whether the node ID is correct and meets the requirements. |
| DBS.280408 |  | Unauthorized project ID | Check whether the project ID is correct and meets the requirements. |
| DBS.280414 |  | Invalid group type. | Check whether the instance group type is correct and meets the requirements and whether it matches the instance and group ID. |
| DBS.280416 |  | Invalid backup end time. | Check whether the backup end time is missing and whether the backup end time period and format meet the requirements. |
| DBS.280421 |  | Invalid EIP. | Check whether the EIP exists and meets the requirements. |
| DBS.280434 |  | Invalid resource specification code. | Check whether the resource specification code exists and meets the requirements. |
| DBS.280437 |  | Enterprise project not supported. | The current user has not enabled the enterprise project service. Enable it or do not transfer related parameters. |
| DBS.280438 |  | Invalid storage encryption key ID. | Check whether there is a disk encryption key ID available in the request and whether the current DB engine supports disk encryption. |
| DBS.280439 |  | Invalid query limit. | Check whether the value of the limit parameter is valid. |
| DBS.280440 |  | Invalid offset. | Check whether the value of the offset parameter is valid. |
| DBS.280441 |  | Invalid key. | Check whether the tag key is valid. |
| DBS.280444 |  | Invalid tag value. | Check whether the tag value is valid. |
| DBS.280445 |  | Unavailable instance specifications. | The current instance specifications are unavailable. Select another one. |
| DBS.280446 |  | Database information not found. | Check whether the datastore parameter exists. |
| DBS.280453 |  | Invalid DSS storage pool ID. | Check whether the storage pool ID is correct. |
| DBS.280456 |  | This operation is not supported by the current billing mode. | Check the billing mode. |
| DBS.280465 |  | Invalid password. | Check the password. |
| DBS.280469 |  | Invalid ECS group policy. | Check the ECS group policy. |
| DBS.280480 |  | The target specification is same as current. | Check the specification. |
| DBS.290000 |  | Parameter error. | Check whether transferred parameters or URLs are correct and meet the requirements. |
| DBS.301024 |  | Invalid backup and restoration information. | Check whether the backup and restoration information is valid. |
| DBS.301040 |  | Target security group is the same as current security group. | Check whether the target security group is the same as the current security group. |
| DBS.280056 |  | Invalid token. | Check whether the instance belongs to the tenant and whether the token has been obtained again. |
| DBS.200011 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200018 |  | Unavailable instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200019 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.200028 |  | Maximum storage space has been reached. | Check whether the storage space exceeds the upper limit. |
| DBS.200076 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201000 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201014 |  | Operation cannot be performed in current state of the instance. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201015 |  | Operation cannot be performed because another operation is being performed. | Check whether the instance status or the ongoing operation on the instance conflicts with the request. |
| DBS.201028 |  | Instance not found. | Check whether the instance belongs to the tenant and whether the instance exists. |
| DBS.280019 |  | Account in arrears. | Check the account balance. |
| DBS.280032 |  | Permission denied. | Check whether the user group to which the current user belongs has the corresponding operation permission. |
| DBS.280042 |  | Invalid request. | Check whether the current instance status and the ongoing operation allow this operation or whether the request is valid. |
| DBS.280063 |  | Current user does not have the permission to perform xxx operation. Contact the account administrator. | Check whether the user group to which the current user belongs has the corresponding operation permission. |
| DBS.280406 |  | Instance cannot be deleted. | Check whether the DB engine and billing mode support deletion of instances. |
| DBS.280433 |  |  | Check whether the enterprise project ID meets the requirements. |
| DBS.280443 |  | Invalid enterprise project ID. |  |
| DBS.280005 |  | Server error. Try again later. | Contact technical support. |
| DBS.280064 |  | Fine-grained authentication failed. | Contact customer service. |
| DBS.301071 |  | Invalid session ID. | Check whether the session ID is correct and meets the requirements. |
| DBS.301072 |  | Invalid execution plan. | Check whether the execution plan is correct and meets the requirements. |
| DBS.301073 |  | Invalid operation type. | Check whether the operation type is correct and meets the requirements. |
| DBS.301074 |  | Invalid namespace. | Check whether the namespace is correct and meets the requirements. |
| DBS.301075 |  | Invalid execution time. | Check whether the execution time is correct and meets the requirements. |
| DBS.301076 |  | Query session failed. | Contact customer service to check the instance status. |
| DBS.301077 |  | Killing session failed. | Contact customer service to check the instance status. |
| DBS.216046 |  | Invalid subnet CIDR block. | Check whether the format of the input VPC CIDR block is valid. |
| DBS.216044 |  | Invalid VPC CIDR block. | Check whether the format of the input VPC CIDR block is valid. Check whether the DR instance has overlapping VPC CIDR blocks in DR scenarios. |
| DBS.216045 |  | Invalid DB engine version. | Check whether the DB engine version is available or whether the version supports the current operation. |
| DBS.03000001 |  | Instance has no dual-active DR relationships. | Check whether the instance has a dual-active DR relationship. |
| DBS.03000002 |  | Incorrect input threshold. | Check whether the input threshold meets the requirements. |
| DBS.03000003 |  | Inputting autoscaling increment failed. | Check whether the input increase step meets the requirements. |
| DBS.03000004 |  | Invalid parameter settings. | Check whether the input switch option is on or off. |

