# CSS (CSS) Error Codes

This file is the model error code table for all operations of the service CSS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CSS.0001 | 400 | Incorrect parameters. | Change the parameters based on the displayed information. |
| CSS.0006 | 400 | The request is null. Enter the request parameters. | Enter the request parameters based on the error information. |
| CSS.0017 | 400 | Invalid parameter letter case. | Set the parameter based on the naming rules. |
| CSS.0021 | 400 | The account is frozen. | Contact technical support. |
| CSS.0026 | 400 | The log size is too large. | Contact technical support. |
| CSS.0036 | 400 | Internal error. | Try again later or contact technical support. |
| CSS.0047 | 400 | The cluster does not exist or has been deleted. | The operation cannot be performed because the cluster does not exist. |
| CSS.0048 | 400 | The OBS bucket does not exist. | Check whether the OBS bucket exists or whether the user has the permission to access the bucket. |
| CSS.0050 | 400 | Invalid cluster administrator password. | Change the password based on the API reference. |
| CSS.0051 | 400 | The current policy does not allow the #actionName# operation. | Grant the required permissions to the account. |
| CSS.0052 | 400 | Insufficient CPU quota. | Release unused clusters, reduce the number of new CPUs, or increase the quota. |
| CSS.0053 | 400 | Insufficient resource quota on the node. | Release unused clusters, reduce the number of new nodes, or increase the quota. |
| CSS.0054 | 400 | Insufficient memory quota. | Release unused clusters, reduce the memory size, or increase the quota. |
| CSS.0055 | 400 | Insufficient disk quota. | Release unused clusters, reduce the disk size, or increase the quota. |
| CSS.0060 | 400 | Insufficient disk capacity quota. | Release unused resources, reduce the disk capacity, or increase the quota. |
| CSS.0061 | 400 | Insufficient EIP quota. | Release unused resources or increase the quota. |
| CSS.0062 | 400 | Insufficient ELB quota. | Release unused resources or increase the quota. |
| CSS.0063 | 400 | Insufficient VPC endpoint quota. | Release unused resources or increase the quota. |
| CSS.0064 | 400 | Insufficient subnet IP address quota. | Release unused resources or increase the quota. |
| CSS.0065 | 400 | The disk has been sold out. | Contact technical support. |
| CSS.0066 | 400 | Invalid password. | Change the password based on the API reference. |
| CSS.0068 | 400 | The flavor has been sold out. | Release unused resources. |
| CSS.0069 | 400 | The disk has been sold out. | Release resources or increase the quota. |
| CSS.0070 | 400 | Interconnection with the enterprise project is not supported. | This site does not support enterprise projects. |
| CSS.0071 | 400 | Invalid bandwidth size. | Change the bandwidth size based on the error information. |
| CSS.0072 | 400 | Failed to create the SMN agency. Check whether the account has the required permission. | Grant the required permissions to the account. |
| CSS.0074 | 400 | The number of data nodes (including cold nodes) must be greater than or equal to three. | Scale out the cluster or cancel the copy verification. |
| CSS.0075 | 400 | The target flavor is not supported. | The target flavor must be smaller than the original one. |
| CSS.0076 | 400 | Invalid node role type. | Change the role type based on the API parameter description. |
| CSS.0077 | 400 | The cluster is being scaled out or scaled in. | Perform the operation after the cluster status becomes normal. |
| CSS.0078 | 400 | The cluster is in a status that does not support upgrade. | Perform the operation after the cluster status becomes normal. |
| CSS.0080 | 400 | The default agency already exists. Check whether the agency has the required permissions before using it. | Check whether the account has the required permissions. |
| CSS.0081 | 400 | Failed to create the agency. Check whether the account has the permission to create an agency. | Grant the required permissions to the account. |
| CSS.0082 | 400 | The record does not exist. | Contact technical support. |
| CSS.0083 | 400 | Some indexes have not been backed up. Perform full index backup in the snapshot module of the cluster. | Perform full index backup in the snapshot module of the cluster. |
| CSS.1111 | 400 | Invalid scale-out parameters. | Check whether the scale-out parameters are correct. |
| CSS.1119 | 400 | The Kibana public access already exists. | Do not repeatedly bind an IP address for Kibana public access. |
| CSS.1120 | 400 | The Kibana public access does not exist. | Bind an IP address for Kibana public access. |
| CSS.1122 | 400 | To change the security mode, disable the public access and try again. | Disable the public access based on the error information. |
| CSS.1123 | 400 | To change the security mode, disable the Kibana public access and try again. | Disable the Kibana public access based on the error information. |
| CSS.2026 | 400 | This is a weak password. Enter a strong password. | Set a strong password based on the error information. |
| CSS.3011 | 400 | Invalid retention period. | Check whether the value is an integer in the range 1 to 90. |
| CSS.3016 | 400 | The backup file is being deleted. Try again later. | Perform the operation after the backup file is deleted. |
| CSS.3026 | 400 | The backup file does not exist. | Internal error. Contact technical support. |
| CSS.3030 | 400 | The new instance volume cannot be smaller than the old instance volume. | Change the parameter values based on the displayed information. |
| CSS.5002 | 400 | Invalid database type. | Currently, only Elasticsearch is supported. |
| CSS.5003 | 400 | Invalid database version. | Elasticsearch and Kibana support the versions 7.6.2 and 7.10.2. |
| CSS.5004 | 400 | The datastore parameter is not specified. | Specify the datastore parameter. |
| CSS.5005 | 400 | The database type or version is not supported. | Elasticsearch and Kibana support the versions 7.6.2 and 7.10.2. |
| CSS.5006 | 400 | Flavor is illegal. | Change the flavors based on the API parameter description. |
| CSS.5007 | 400 | The selected flavors do not exist. | Change the flavors based on the API parameter description. |
| CSS.5008 | 400 | Invalid volume type. | Select a correct volume type. |
| CSS.5009 | 400 | Invalid volume size. | Enter a valid size. |
| CSS.5011 | 400 | Invalid AZ. | Select a correct AZ. |
| CSS.5017 | 400 | Invalid retention period of automated backups. | Check whether the retention period of automated backups is set to 1 to 90 days. |
| CSS.5018 | 400 | Invalid automated backup period. | Only the full hour backup is supported. Add the time zone at the end of the time. The format is HH:mm z. |
| CSS.5020 | 400 | Invalid automated backup start time. | Set a valid backup time based on the API parameter description. |
| CSS.5033 | 400 | The volume size is not an integer multiple of 10. | Check whether the volume size is a multiple of 4 and 10. |
| CSS.5036 | 400 | Datastore does not exist. | Currently, only Elasticsearch is supported. |
| CSS.5037 | 400 | The parameter does not exist. | Check the parameter value range based on the API reference. |
| CSS.5038 | 400 | The value of the parameter is out of range. | Change the parameter values based on the displayed information. |
| CSS.5039 | 400 | Duplicate parameters. | Delete duplicate parameters. |
| CSS.5044 | 400 | Invalid backup prefix. | Change the backup prefix based on the API parameter description. |
| CSS.5046 | 400 | NICS is left blank. | Specify NICS (VPC and subnet information). |
| CSS.5047 | 400 | Invalid instance quantity. | Check the parameter value range based on the API parameter description. |
| CSS.5048 | 400 | Invalid extended parameters. | Internal error. Contact technical support. |
| CSS.5049 | 400 | Invalid cluster name. | Change the cluster name. |
| CSS.5050 | 400 | The cluster name already exists. | Change the cluster name. |
| CSS.5051 | 400 | Invalid IP address. | Enter a correct IP address. |
| CSS.5052 | 400 | Available zone is illegal. | Select a correct AZ. |
| CSS.5055 | 400 | Invalid flavor ID. | Change the flavor ID based on the API parameter description. |
| CSS.5056 | 400 | Invalid string length. | Check the supported string length based on the displayed information. |
| CSS.5057 | 400 | The cluster name contains invalid characters or the name length is not allowed. | Change the cluster name. |
| CSS.5059 | 400 | Invalid database username. | Currently, only Elasticsearech is supported. |
| CSS.5061 | 400 | Invalid volume type. | Check whether the volume type is supported based on the API reference. |
| CSS.5063 | 400 | Invalid value of the Specific parameter. | Internal error. Contact technical support. |
| CSS.5068 | 400 | Invalid hard disk parameters. | Contact technical support. |
| CSS.5069 | 400 | Invalid node quantity. | Change the number of nodes based on the API parameter description. |
| CSS.5073 | 400 | Instances of this type cannot be restarted separately. | Do not select a type that is not contained in the resource. |
| CSS.5074 | 400 | Subnet does not belong to VPC | Check and enter correct subnet parameters. |
| CSS.5077 | 400 | Invalid cluster name. | Change the cluster name. |
| CSS.5078 | 400 | Invalid disk size. | Change the disk size based on the API parameter description. |
| CSS.5087 | 400 | Inconsistent disk specifications are used for the same type of instances. | Internal error. Contact technical support. |
| CSS.5088 | 400 | The SSL is not globally consistent. | Internal error. Contact technical support. |
| CSS.5090 | 400 | In this status, the current operation is not allowed. | Rectify the fault based on the error information and then perform the operation again. |
| CSS.5091 | 400 | The number of nodes has reached the upper limit. Contact the administrator. | Change the number of nodes. |
| CSS.5092 | 400 | Invalid storage information. | Internal error. Contact technical support. |
| CSS.5093 | 400 | Invalid node specifications. | Change the node specifications based on the description about the API used to obtain the instance specifications list. |
| CSS.5094 | 400 | Invalid node scale-out type. | Check and enter a valid node type. |
| CSS.5095 | 400 | The current instance type does not support this operation. | The local disk does not support this operation. |
| CSS.5098 | 400 | Invalid EIP binding type. | Change the EIP binding type based on the API parameter description. |
| CSS.5106 | 400 | Invalid instance type. | Enter a correct instance type. |
| CSS.5107 | 400 | Invalid cluster mode. | Internal error. Contact technical support. |
| CSS.5110 | 400 | Inconsistent parameter groups are used for the same type of instances. | Internal error. Contact technical support. |
| CSS.5111 | 400 | The backup file ID does not exist. | Contact technical support. |
| CSS.5130 | 400 | Invalid agency name. | Perform operations based on the error information. |
| CSS.5134 | 400 | The total number of master nodes must be an odd number. | Change the parameters based on the error information. |
| CSS.5135 | 400 | The disk size must be a multiple of 20. | Change the parameters based on the error information. |
| CSS.5137 | 400 | Invalid tag key. | Change the parameter based on the error information. |
| CSS.5138 | 400 | Invalid tag value. | Change the parameter based on the error information. |
| CSS.5140 | 400 | The cluster does not support this operation. | Perform this operation after the cluster status becomes normal. |
| CSS.5141 | 400 | Tag not found. | Check whether the tag in the request body belongs to the cluster. |
| CSS.5158 | 400 | Only bound public IP addresses can be unbound from clusters. | Check the public access binding status. |
| CSS.5159 | 400 | Only unbound public IP addresses can be bound to clusters. | Check the public access binding status. |
| CSS.5160 | 400 | Failed to bind the public IP address. Please try again. | Try again later or contact technical support. |
| CSS.5164 | 400 | Failed to update the public network access whitelist. Please try again. | Try again later or contact technical support. |
| CSS.5167 | 400 | No data nodes are selected. | Select at least one data node. |
| CSS.5169 | 400 | The selected version does not support the security mode. | For details about how to create a security cluster, see the Cloud Search Service User Guide. |
| CSS.5170 | 400 | The volume parameter is not required for local disk specifications. | Delete the specified volume based on the error information. |
| CSS.5171 | 400 | If httpsEnable is set to true, authorityEnable cannot be set to false. | If httpsEnable is set to true, authorityEnable cannot be set to false. |
| CSS.5172 | 400 | The number of instances must be greater than or equal to the number of AZs. | Increase the number of instances. |
| CSS.5174 | 400 | Failed to obtain VPC information. Try again later. | Check whether the VPC exists and the network is available. |
| CSS.5177 | 400 | The https enable parameter is not specified. | Specify the httpsEnable parameter (mandatory). |
| CSS.5178 | 400 | Invalid time zone. | Change the time zone format based on the API parameter description. |
| CSS.5180 | 400 | Kibana public access is not enabled. | Enable Kibana public access. |
| CSS.5181 | 400 | The whitelist does not exist. | The current whitelist is empty. Add IP addresses to the whitelist and then perform related operations. |
| CSS.5182 | 400 | The VPC endpoint service is not enabled. | Enable the VPC endpoint service and then perform related operations. |
| CSS.5300 | 400 | This operation is not allowed for yearly/monthly clusters. | This operation is not supported. |
| CSS.5301 | 400 | This operation is not allowed because the cluster has been frozen. | If the account is frozen due to arrears, renew the account. Otherwise, contact technical support. |
| CSS.5302 | 400 | Invalid subscription period type. | Modify the subscription period type based on the API parameter description. |
| CSS.5303 | 400 | Invalid subscription period. | Modify the subscription period based on the API parameter description. |
| CSS.5304 | 400 | Invalid auto-renewal parameter. | Modify the renewal parameters based on the API parameter description. |
| CSS.5305 | 400 | Invalid automated payment parameters. | Modify the automated payment parameters based on the API parameter description. |
| CSS.5306 | 400 | An unpaid order exists. | Pay for or cancel the order. |
| CSS.5307 | 400 | An order is being processed. | Wait until the order is processed. |
| CSS.5308 | 400 | The bandwidth exceeds the limit. | Reduce the bandwidth. |
| CSS.5310 | 400 | If httpsEnable is set to false, public network access cannot be enabled. If authorityEnable is set to false, Kibana public network access cannot be enabled. | Enable the related functions based on the error information. |
| CSS.5312 | 400 | Nodes and disks cannot be scaled out at the same time in a cluster billed in yearly/monthly mode. | The operation is not supported. |
| CSS.5313 | 400 | Insufficient permissions on the VPC endpoint. Check whether the user has the VPC endpoint administrator role. | Check whether the user has the required permissions based on the error information. |
| CSS.6000 | 400 | Failed to create the cluster. Contact technical support or try again later. | Try again later. If the fault persists, contact technical support. |
| CSS.6001 | 400 | Failed to scale out the cluster. Contact technical support or try again later. | Try again later. If the fault persists, contact technical support. |
| CSS.6003 | 400 | Failed to restore the cluster. Contact technical support or try again later. | Try again later. If the fault persists, contact technical support. |
| CSS.6004 | 400 | Failed to create the node due to an ECS exception. Contact technical support or try again later. Error code: #failedReason#. | Try again later. If the fault persists, contact technical support. |
| CSS.6009 | 400 | Failed to create the snapshot. Contact technical support or try again later. | Try again later. If the fault persists, contact technical support. |
| CSS.6012 | 400 | Failed to restore the snapshot because the OBS object does not exist or has been deleted. | Check whether the OBS bucket exists. |
| CSS.6013 | 400 | Parameters cannot be modified because another operation is being performed on the cluster. | Ensure that the cluster is available before modifying parameters. |
| CSS.6014 | 400 | Unchangeable parameters are contained. | Delete the unchangeable parameters if any and try again. |
| CSS.6015 | 400 | Parameters are not in the YAML format. | Modify the parameter format and try again. |
| CSS.0010 | 403 | The instance ID or user ID may be null, or the operation is not authorized. | Check the account permission. |
| CSS.0015 | 403 | No resources are found or the access is denied. | Insufficient permission. Add the required permission and try again. |
| CSS.5045 | 403 | The current tenant is not allowed to perform this operation. | Check whether the tenant is frozen or has required permissions. |
| CSS.0002 | 404 | The instance does not exist. | Check whether the permission and resource exist. |
| CSS.0007 | 404 | The VM information of the DB instance cannot be found. | Try again later or contact technical support. |
| CSS.0016 | 404 | Resource not found. | Check whether the resource exists based on the displayed information. |
| CSS.0022 | 404 | The instance does not exist or has been deleted. | Check whether the resource exists. |
| CSS.0028 | 404 | The object does not exist. | Check whether the current resource exists based on the displayed information. |
| CSS.1103 | 404 | The instance does not exist! | Check whether the cluster exists. |
| CSS.3027 | 404 | The cluster does not exist! | The cluster does not exist. No operations are supported. |
| CSS.5012 | 404 | The region or AZ does not exist. | Select a correct region or AZ. |
| CSS.5021 | 404 | The VPC does not exist or does not belong to the user. | Check whether the VPC exists and belongs to the user. |
| CSS.5022 | 404 | The subnet does not exist or does not belong to the VPC. | Check and enter a subnet that belongs to the VPC. |
| CSS.5023 | 404 | The security group does not exist or does not belong to the VPC. | Check and enter a security group that belongs to the VPC. |
| CSS.5042 | 404 | The source instance does not exist. | The request body contains an instance that does not exist in the cluster. |
| CSS.0011 | 409 | This operation cannot be performed because another operation is being performed on the cluster. | Operation conflict. Perform the operation after the cluster status is restored. |
| CSS.0012 | 409 | Operation is not allowed because the cluster has a standby instance. | Perform the operation after the cluster backup is complete. |
| CSS.0029 | 409 | The object is being created. Please wait. | The cluster or snapshot is being created. Do not perform other operations. |
| CSS.0031 | 409 | The object already exists. | Change the object name. |
| CSS.0043 | 409 | The snapshot name already exists. | Change the snapshot name. |
| CSS.1102 | 409 | The instance name already exists. | Change the instance name. |
| CSS.3004 | 409 | Backup is in progress. | Perform the operation after the backup succeeded. |
| CSS.0030 | 413 | The number of snapshots reaches the quota. | Release the resources that do not need to be backed up. |
| CSS.1112 | 413 | The number of DB instances has reached the quota. | Contact technical support. |
| CSS.0004 | 415 | Invalid operation. | Change the parameter based on the error information. |
| CSS.5108 | 415 | The operation is not supported. | The operation is not supported. |
| CSS.0023 | 419 | Insufficient resource. | Contact technical support. |
| CSS.0040 | 422 | The parameter cannot be processed. | Try again later or contact technical support. |
| CSS.0005 | 500 | Server error. | Internal error. Contact technical support. |
| CSS.1004 | 500 | Database service error. | Try again later or contact technical support. |
| CSS.9999 | 500 | Failed to process the request. | Check whether the request path and request body are correct based on the displayed information. |

