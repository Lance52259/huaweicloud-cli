# EVS (EVS) Error Codes

This file is the model error code table for all operations of the service EVS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| Common.0011 |  | Failed to query JobVO using jobId. | Check whether the jobId value is correct. If the jobId value is correct, check whether the request is delivered to the target EVS service node. If the request has been delivered, contact customer service to locate the fault. If the request has not been delivered, contact customer service to deliver the request to the target EVS service node. |
| Common.0013 |  | Failed to parse the token because the token expires or the token string is incomplete. | Obtain the token again and ensure that the token string is complete. |
| Common.0018 |  | The project ID in the URI is different from the project ID in the token. | Ensure that the project ID in the URI is the same as that in the token and try again. |
| EVS.0001 |  | Incorrect tenant ID in the URI.The tenant ID is actually the project ID. | Use the correct tenant ID. |
| EVS.0002 |  | Header parameters in the HTTP request are incorrect. | Use the correct token. |
| EVS.1001 |  | The name and description formats set in the request to update the disk are incorrect. | Enter the disk name and description in the correct format. |
| EVS.1002 |  | Incorrect disk ID. | Enter the disk ID in the correct format. |
| EVS.1003 |  | Incorrect disk name format. | Enter the disk name in the correct format. |
| EVS.1004 |  | Incorrect disk description format. | Enter the disk description in the correct format. |
| EVS.1005 |  | The size of the metadata set in the request to create the disk exceeds the upper limit. | Check whether the metadata is too large. The metadata size must be smaller than 1048576 bytes. |
| EVS.1006 |  | The ID of the backup used to create the disk is incorrect. | Enter the correct backup ID. |
| EVS.1007 |  | Parameters name and description are incorrect. | Enter the correct disk name and description. |
| EVS.1008 |  | The format of the request to create the disk is incorrect. | Use the correct request format. |
| EVS.1009 |  | The body of the request to create the disk is incorrect. | Check the body of the request used to create the disk. |
| EVS.1010 |  | Parameter size set in the request to create the disk is invalid. | Enter a valid size value. |
| EVS.1011 |  | The format of the request to expand the disk capacity is incorrect. | Use the correct request format. |
| EVS.1012 |  | You do not have the permission to access this disk. | Do not perform operations for a temporary disk as it does not allow any operation. |
| EVS.1013 |  | Request conversion error. | Check whether the request body is correct. |
| EVS.1014 |  | Failed to meet the capacity expansion requirements. | Ensure that the disk meets the expansion requirements. |
| EVS.1015 |  | The new size of the disk is incorrect. | Ensure that the new disk capacity is larger than the original disk capacity. |
| EVS.1016 |  | Only one data source among image, snapshot, and backup can be selected when creating a disk from a data source. | Select one data source. |
| EVS.1017 |  | Parameter orderId set in the request to expand the yearly/monthly-billed disk is incorrect. | Enter the correct orderId value. |
| EVS.1018 |  | Type conversion error. The parameter type is unexpected. | Check whether the input parameters are correct. For details about the parameter requirements, see the Elastic Volume Service API Reference. |
| EVS.1020 |  | The disk type set in the request to create the disk is incorrect. | Enter a valid disk type. |
| EVS.1021 |  | The disk quantity set in the request to batch create disks is incorrect. | Enter a valid disk quantity. |
| EVS.1022 |  | Parameter size set in the request to create the disk using a backup is incorrect. | Ensure that the entered disk size is larger than the backup size. |
| EVS.1023 |  | Parameter limit in the URL for querying the disk is incorrect. | Ensure that the limit value ranges from 1 to 1000. The default value is 1000. |
| EVS.1024 |  | Parameter marker in the URL for querying the disk is incorrect. | Ensure that the marker value is in the UUID format. |
| EVS.1025 |  | Metadata decoding error. | Check whether parameter metadata is correctly specified. |
| EVS.1031 |  | Input value of parameter resources status is invalid. | Specify a valid value for resources status. |
| EVS.1032 |  | Parameter resources id cannot be left empty. | Specify a valid value for resources id. |
| EVS.1033 |  | Failed to query the tenant quota. | Check whether the tenant quota is configured. |
| EVS.1034 |  | Insufficient disk quantity quota assigned to the tenant. | Apply for a higher disk quantity quota. |
| EVS.1035 |  | Disks billed in yearly/monthly mode cannot be deleted. | Try again later or contact customer service. |
| EVS.1036 |  | Parameter availability_zone set in the request to create the disk is incorrect. | Enter the correct AZ. |
| EVS.1039 |  | Input parameter sort_key is incorrect. | Check whether parameter sort_key is correctly specified. |
| EVS.1040 |  | Parameter sort_dir in the URL for querying the disk is incorrect. | Ensure that the sort_dir value is desc or asc. |
| EVS.1041 |  | Parameter availability-zone in the URL for querying the disk is incorrect. | Check whether the AZ specified in the request is valid. |
| EVS.1042 |  | Insufficient disk capacity quota assigned to the tenant. | Increase the disk capacity quota. |
| EVS.1043 |  | Parameters __system__encrypted, __system__cmkid, and hw:passthrough are not supported when a disk is created from an image or a snapshot. | Check whether the request body is correct. For details, see the metadata field description for creating disks. |
| EVS.1044 |  | The backup cannot be used to create a disk. | The backup is unavailable. |
| EVS.1045 |  | Failed to query the backup details. | Contact customer service. |
| EVS.1046 |  | Failed to delete the disk because the disk status is incorrect. | Contact customer service. |
| EVS.1047 |  | Failed to delete the snapshot because the snapshot status is incorrect. | Contact customer service. |
| EVS.1048 |  | Failed to expand the disk capacity because the disk status is incorrect. | Ensure that the disk status meets the expansion requirements. |
| EVS.1049 |  | The backup used to create the disk is in the incorrect AZ. | The backup and the disk to be created must in the same AZ. |
| EVS.1051 |  | Batch creating disks from a backup is not available. | Batch creating disks from a backup is not available. |
| EVS.1052 |  | Request conversion error. | Check whether the request body is correct. |
| EVS.1053 |  | Too many disks are specified in the request for batch deleting disks. | Reduce the number of disks specified in the batch. |
| EVS.1054 |  | Input parameter shareable is invalid. | Check whether parameter shareable is correctly specified. |
| EVS.1057 |  | Input parameter hw:passthrough under metadata is invalid. | Check whether parameter hw:passthrough is correctly specified. |
| EVS.1058 |  | Metadata decoding error. | Check whether parameter metadata is correctly specified. |
| EVS.1061 |  | The tag quantity of this EVS disk exceeds the upper limit. | Ensure that the tag quantity of the disk is within the upper limit. |
| EVS.1062 |  | Invalid tag. | Check the formats of the tag key and tag value and ensure that the formats are correct. |
| EVS.1063 |  | Input parameter full_clone under metadata is invalid. | Check whether parameter full_clone in metadata is correctly specified. |
| EVS.1064 |  | A disk can be expanded only when its status is available or in-use. | Ensure that the disk is in the available or in-use state before expansion. |
| EVS.1065 |  | A shared disk can be expanded only when its status is available. | Ensure that the shared disk is in the available state before expansion. |
| EVS.1066 |  | The ECS or BMS status fails to meet the requirement of online disk expansion. | Ensure that the ECS or BMS status meets the requirement. |
| EVS.1067 |  | Failed to purchase yearly/monthly-billed disks. | Try again later or contact customer service. |
| EVS.1068 |  | Failed to change the specification of a yearly/monthly-billed disk. | Try again later or contact customer service. |
| EVS.1070 |  | Request conversion error. | Check whether the request body is correct. |
| EVS.2040 |  | Incorrect key status. | Ensure that the key status is correct. |
| EVS.2041 |  | The input encryption parameter is invalid. | Check whether the encryption parameter in the request body is correct. |
| EVS.2043 |  | The snapshot status is in correct. | Ensure that the snapshot status is available or backing-up. |
| EVS.2045 |  | Input parameter snapshot_id is invalid. | Ensure that the input snapshot_id value is correct. |
| EVS.2046 |  | Input parameter imageRef is invalid. | Ensure that the input imageRef value is correct. |
| EVS.2047 |  | The metadata field cannot be modified. | Ensure that the input metadata value is correct. |
| EVS.2052 |  | The job corresponding to the order ID is not unique. | Try again later or contact customer service. |
| EVS.2053 |  | Input parameter availability_zone is invalid. | Ensure that the input availability_zone value is correct. |
| EVS.2054 |  | When the disk is created from a snapshot, the input availability_zone value of the disk is inconsistent with that of the snapshot. | Ensure that the availability_zone value of the disk is consistent with that of the snapshot. |
| EVS.2055 |  | KMS access rights have not been granted to EVS. | Before you use the disk encryption function, KMS access rights need to be granted to EVS. Grant the KMS access rights to EVS on the management console. After the rights have been granted, EVS can obtain KMS keys to encrypt or decrypt EVS disks.For details about how to grant the KMS access rights, see EVS Disk Encryption in the Elastic Volume Service User Guide. |
| EVS.2059 |  | Invalid enterprise project ID. | Check whether the enterprise project ID is valid. |
| EVS.2066 |  | unlock volume failed. | Contact customer service. |
| EVS.2068 |  | Operations cannot be performed on locked resources. | Unlock the resource and then perform the operation. |
| EVS.2070 |  | Disk type does not exist. | Try again later or contact customer service. |
| EVS.2071 |  | This type of disks in the current AZ is sold out. | Try again later or contact customer service. |
| EVS.2072 |  | Disks of the ultra-high I/O type in AZ1 are sold out.NOTE:The ultra-high I/O disk type and AZ1 are used as the sample disk type and AZ. The disk type and AZ vary depending on the actual condition. | Select another disk type or contact customer service. |
| EVS.2078 |  | Request conversion error. | Check whether the request body is empty. |
| EVS.2083 |  | The AZ or disk type parameter in the request is invalid. | Ensure that the input AZ and disk type parameters are correct. |
| EVS.2084 |  | The disk size parameter in the request is invalid. | Check whether the disk size specified in the request body is correct. |
| EVS.2085 |  | The disk ID is invalid during expansion. | Check whether the disk ID specified in the request body is correct. |
| EVS.2087 |  | Invalid request parameter. | Ensure that the new type has higher specifications than the old type. |
| EVS.2089 |  | The disk is used by the SDRS service. | Free the disk from SDRS or select another disk. |
| EVS.2093 |  | The disk is not an EVS disk. | This operation cannot be performed because the disk is not an EVS disk. |
| EVS.2094 |  | A shared disk cannot be created from a system disk image. | A shared disk cannot be created from a system disk image. |
| EVS.2096 |  | When a disk is created from a snapshot, the disk type of the snapshot's source disk is inconsistent with that of the new disk. | Ensure that the disk type of the snapshot's source disk is consistent with that of the new disk. |
| EVS.2108 |  | Request conversion error. | Check whether the request body is correct. |
| EVS.2130 |  | Failed to delete the disk because the snapshot is in the backing-up state when a disk backup is being created. | Wait until the backup is created or contact customer service. |
| EVS.2131 |  | Failed to query the server details. | Try again later or contact customer service. |
| EVS.2133 |  | Failed to find the server's order information. | Try again later or contact customer service. |
| EVS.2134 |  | Failed to attach the disk. | Try again later or contact customer service. |
| EVS.2142 |  | Request parameter limit cannot be greater than 1000. | Ensure that the limit value ranges from 1 to 1000. The default value is 1000. |
| EVS.2147 |  | Input parameter bssParam is invalid. | Check whether parameter bssParam is correctly specified. |
| EVS.2174 |  | snapshot creates volume error, because of incorrect source volume status. | Check the source disk status. |
| EVS.2263 |  | The AZ to create the disk is different from the AZ where the selected VM resides. | Select the AZ of the VM to create the disk. |
| EVS.5400 |  | Incorrect request body parameter and format. | Check whether the parameters and format of the request body are correct. |
| EVS.2143 |  | The account does not have the encryption permission. | Create an agency. |
| EVS.5401 |  | This operation is unauthorized. | Call the API after authorization. |
| EVS.0003 |  | The token used is incorrect. | The account permission set is empty. Add the required permissions to this account. |
| EVS.1027 |  | You do not have the rights to perform the operation. | Check whether the account has relevant permissions, or the account is in arrears, does not pass real-name authentication, or has violations. |
| EVS.2056 |  | Fine-grained PDP authentication failed. | Check whether the account has relevant permissions, or the account is in arrears, does not pass real-name authentication, or has violations. |
| EVS.2144 |  | Insufficient permission because the account is frozen. | Check whether either of the following conditions exists: (If no such condition exists, contact customer service.)The account does not pass real-name authentication.The account is in arrears. |
| EVS.2145 |  | Insufficient permission because the account is suspended. | Check whether one of the following conditions exists: (If no such condition exists, contact customer service.)The account payment method is not complete.The account does not pass real-name authentication.The account is in arrears. |
| EVS.5403 |  | Insufficient permission. | Add the permission and try again. |
| EVS.2044 |  | Failed to check KMS. | Try again later or contact customer service. |
| EVS.5404 |  | Resources, such as the disk, snapshot, and backup, do not exist. | Check whether the resources are available. |
| EVS.5413 |  | Insufficient disk quotas. | Check whether the disk capacity and quantity quotas are sufficient. |
| EVS.2001 |  | Failed to submit the task. | Contact customer service. |
| EVS.2002 |  | The system is currently unavailable. | Contact customer service. |
| EVS.2005 |  | A connection exception occurs. | Contact customer service. |
| EVS.2007 |  | Updating the metadata of the disk timed out. | Try again later or contact customer service. |
| EVS.2010 |  | Failed to obtain the token for the tenant. | Check the user permissions. |
| EVS.2011 |  | Deleting order information from the disk metadata timed out. | Try again later or contact customer service. |
| EVS.2013 |  | Failed to elevate the permissions. | Contact customer service. |
| EVS.2014 |  | Failed to escalate rights. | Try again later or contact customer service. |
| EVS.2019 |  | Failed to delete the snapshot because the snapshot is in the error_deleting status. | Contact customer service. |
| EVS.2020 |  | Failed to delete the disk because the disk is in the error_deleting status. | Contact customer service. |
| EVS.2021 |  | The disk status is error_detaching. | Try again later or contact customer service. |
| EVS.2023 |  | Network connection timed out. | Try again. If the network fails, check the network status.If the network status is abnormal, contact customer service. |
| EVS.2024 |  | The status of the created disk is error. | Contact customer service. |
| EVS.2025 |  | The status of the created disk is error_restoring. | Contact customer service. |
| EVS.2026 |  | Failed to expand the disk capacity because the disk is in the error_extending state. | Contact customer service. |
| EVS.2029 |  | Incorrect subtask quantity. | Contact customer service. |
| EVS.2030 |  | Failed to submit the subtask again. | Contact customer service. |
| EVS.2031 |  | Failed to query the context. | Contact customer service. |
| EVS.2032 |  | Failed to query the disk quantity quota assigned to the tenant. | Try again later or contact customer service. |
| EVS.2033 |  | Failed to query the disk capacity quota assigned to the tenant. | Try again later or contact customer service. |
| EVS.2034 |  | Token resolution failure. | Check whether the account information is correct. |
| EVS.2035 |  | Token resolution failure. | Check whether the account information is correct. |
| EVS.2036 |  | Empty token. | Check whether the account information is correct. |
| EVS.2042 |  | Failed to create the CMK. | Try again later or contact customer service. |
| EVS.2050 |  | Failed to set the disk QoS. | Ensure that the input qos value is correct. |
| EVS.2051 |  | Failed to create yearly/monthly-billed resources. | Try again later or contact customer service. |
| EVS.2105 |  | The ID of the CMK used to encrypt the disk does not exist, or has been deleted and cannot be restored. | Contact customer service. |
| EVS.5500 |  | Internal server error. | Try again later or contact customer service. |
| EVS.5503 |  | The service is unavailable. | Try again later or contact customer service. |
| EVS.2220 |  | Idempotent requests timed out. | The first idempotent request was sent more than 8 hours ago. |
| EVS.2231 |  | Unsupported IOPS and throughput values in the request. | Transfer supported IOPS and throughput values. |
| EVS.2232 |  | Only the iops parameter can be transferred for Extreme SSD V2 disks. | Do not transfer the throughput parameter. |
| EVS.2221 |  | Idempotent request wait timed out. | Wait until earlier idempotent requests are processed. |
| EVS.2230 |  | This ECS is not a yearly/monthly ECS. | Specify a yearly/monthly ECS. |
| EVS.2235 |  | Parameters iops and throughput are only supported for Extreme SSD V2 and General Purpose SSD V2 disks. | Transfer the iops and throughput parameters only for Extreme SSD V2 and General Purpose SSD V2 disks. |
| EVS.2236 |  | This disk is already a yearly/monthly disk. | Transfer a pay-per-use disk. |
| EVS.2233 |  | Both IOPS and throughput are required for General Purpose SSD V2 disks. | Specify both IOPS and throughput for General Purpose SSD V2 disks. |
| EVS.2222 |  | Idempotent request query resource error. | Check whether the resource is invalid or the system is abnormal. |
| EVS.2223 |  | Idempotent requests are not supported because the idempotence switch is disabled. | Enable the evs.supported.new.idempotent switch. |
| EVS.2234 |  | This API can be called to modify QoS for Extreme SSD V2 and General Purpose SSD V2 disks only. | This API can be called to modify QoS for Extreme SSD V2 and General Purpose SSD V2 disks only. |
| EVS.2228 |  | More than 60 disk IDs are transferred. | Specify no more than 60 disk IDs for the volume_ids parameter in the request body. |
| EVS.2238 |  | Maximum number of disks allowed is a batch expansion reached. | Remove some disks and try again. |
| EVS.2239 |  | Failed to retry the job. | Check whether the job type is supported. |
| EVS.2218 |  | The X-Client-Token value transferred is not in the UUID format. | Convert the X-Client-Token value to the UUID format. |
| EVS.2229 |  | ECS not found. | Specify a valid ECS ID. |
| EVS.2226 |  | Parameter server_id is required when a shared disk is changed to yearly/monthly billing. | Ensure that the server_id parameter is transferred in the request body. |
| EVS.2227 |  | Only in-use disks can have their billing modes changed. | Ensure that the disk status is in-use. |
| EVS.2219 |  | Inconsistent X-Client-Token value in the body, URL, and project ID. | Conflict X-Client-Token values in the body, URL, or project ID. Change them to the same value. |
| EVS.2088 |  | Failed to perform the pre-check for the EVS disk retype.  | Check whether the target disk type is supported and whether the disk is sold out. |
| EVS.3001 |  | cmk id is not used to enable the multi-region key at the destination site. | Enable the multi-region function for the CMK ID. The default key does not support the multi-region function. |
| EVS.3002 |  | copy job is running at this region already. | After the replication task is complete, start the next replication task. |
| EVS.3003 |  | The snapshot copy task is busy. Please try again later. | The snapshot copy task is busy. Please try again later. |
| EVS.3004 |  | The snapshot copy to this region already. | The snapshot copy to this region already. |
| EVS.3005 |  | The snapshot chain of the target region is being updated. Please try again later. | The snapshot chain of the target region is being updated. Please try again later. |

