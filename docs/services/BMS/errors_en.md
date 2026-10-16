# BMS (BMS) Error Codes

This file is the model error code table for all operations of the service BMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| BMS.0001 |  | Request error. | Check the request body according to the returned error message. |
| BMS.0002 |  | BMS?has not been launched. | Select a region where the BMS service is available. |
| BMS.0003 |  | Request error. | Check the request body according to the returned error message. |
| BMS.0004 |  | Insufficient permission. | See the returned error message or contact technical support. |
| BMS.0005 |  | Insufficient permission. | See the returned error message or contact technical support. |
| BMS.0008 |  | Failed to query a flavor. | See the returned error message or contact technical support. |
| BMS.0006 |  | Failed to create the task. | See the returned error message or contact technical support. |
| BMS.0009 |  | Failed to query flavor attributes. | See the returned error message or contact technical support. |
| BMS.0010 |  | Failed to query an image. | See the returned error message or contact technical support. |
| BMS.0011 |  | The images do not support?BMS. | See the returned error message or contact technical support. |
| BMS.0012 |  | Insufficient IP addresses in the selected subnet. | Check whether the IP addresses of the subnet are used up. |
| BMS.0013 |  | Failed to query the port. | See the returned error message or contact technical support. |
| BMS.0014 |  | IP address conflict. | Modify the NIC IP address. |
| BMS.0015 |  | Failed to query the NIC. | See the returned error message or contact technical support. |
| BMS.0017 |  | The EIP quota is insufficient. | Apply for a higher EIP quota. |
| BMS.0218 |  | Failed to create the order. | See the returned error message or contact technical support. |
| BMS.0219 |  | Failed to change the BMS name. | Contact technical support. |
| BMS.0018 |  | Invalid request parameters. | Modify the request parameters based on the returned error message. |
| BMS.0019 |  | Invalid NIC parameters. | See the returned error message or contact technical support. |
| BMS.0020 |  | Failed to check the billing mode. | See the returned error message or contact technical support. |
| BMS.0021 |  | The flavor is invalid for creating the?BMS. Select another flavor. | Select a valid flavor. |
| BMS.0022 |  | Invalid request parameters. | Modify the request parameters based on the returned error message. |
| BMS.0023 |  | Failed to query the quota. | See the returned error message or contact technical support. |
| BMS.0025 |  | The number of?BMSs exceeds the quota. | Apply for a higher quota. |
| BMS.0026 |  | The number of?BMS?CPUs exceeds the quota. | Apply for a higher quota. |
| BMS.0027 |  | The?BMS?memory exceeds the quota. | Apply for a higher quota. |
| BMS.0028 |  | The number of?BMSs and that of CPUs exceed the quotas. | Apply for a higher quota. |
| BMS.0029 |  | The number of?BMSs and the memory exceed the quotas. | Apply for a higher quota. |
| BMS.0030 |  | The?BMS?memory and the number of CPUs exceed the quotas. | Apply for a higher quota. |
| BMS.0031 |  | The number of?BMSs, the number of CPUs, and the memory exceed the quotas. | Apply for a higher quota. |
| BMS.0032 |  | Contact the administrator to apply for a?BMS. | See the returned error message or contact technical support. |
| BMS.0033 |  | You do not have operation rights. Contact the administrator. | See the returned error message or contact technical support. |
| BMS.0034 |  | Currently,?BMSs cannot be automatically provisioned. | This operation is not supported. |
| BMS.0047 |  | Invalid system disk. | See the returned error message or contact technical support. |
| BMS.0049 |  | Failed to query?key_name. | See the returned error message or contact technical support. |
| BMS.0102 |  | This image does not support volume attaching. | Contact technical support. |
| BMS.0103 |  | The disk does not exist. | Check whether the disk information is correct. |
| BMS.0104 |  | The data volume cannot be attached to the mount point of the system volume. | Select another mount point. |
| BMS.0105 |  | The mount point is invalid. | Check whether the mount point is valid. |
| BMS.0106 |  | The AZ of data disks is different from that of the?BMS. | Ensure that the AZ of data disks is the same as that of the?BMS. |
| BMS.0108 |  | The system disk does not match the?BMS. | Attach a matching system disk to the?BMS. |
| BMS.1001 |  | This operation can be performed only when the?BMS?is in running or stopped. | Try again later or contact technical support. |
| BMS.1002 |  | The number of data disks that can be attached to the?BMS?exceeds the quota. | Contact technical support. |
| BMS.1003 |  | The disk status is invalid. | Check whether the disk is in attached or other unavailable status. |
| BMS.1004 |  | The number of shared data disks that can be attached to the?BMS?exceeds the quota. | Contact technical support. |
| BMS.1006 |  | The running status of the?BMS?cannot be obtained. | Try again later or contact technical support. |
| BMS.1007 |  | Failed to call the API. | See the returned error message or contact technical support. |
| BMS.1008 |  | The disk type does not match the BMS. | Check whether the disk type matches the BMS or contact the technical support. |
| BMS.1009 |  | The data disk has been attached to the?BMS. | Select another data disk. |
| BMS.1011 |  | The data disk is being attached. | Do not repeatedly attach the data disk. |
| BMS.3001 |  | Failed to query the security group or subnet. | See the returned error message or contact technical support. |
| BMS.3011 |  | System error. | See the returned error message or contact technical support. |
| BMS.3025 |  | The EVS disk type is incorrect. | See the returned error message or contact technical support. |
| BMS.3035 |  | No matching disk is found for the?BMS. | Ensure that the disk matches the?BMS?or contact technical support. |
| BMS.3039 |  | Failed to verify password complexity. | See the password rules. |
| BMS.0201 |  | The parameters for creating the?BMS?are incorrectly configured. | See the returned error message or contact technical support. |
| BMS.0202 |  | The data disk type is invalid. | See the returned error message or contact technical support. |
| BMS.0203 |  | Parameter?Volume?is invalid. | See the returned error message or contact technical support. |
| BMS.0204 |  | The number of data disks exceeds the upper limit. | See the returned error message or contact technical support. |
| BMS.0205 |  | The?BMS?quantity is invalid. | Change the?BMS?quantity. |
| BMS.0206 |  | Invalid name. | Change the name as required. |
| BMS.0207 |  | No IP address can be specified when?BMSs are created in a batch. | See the returned error message or contact technical support. |
| BMS.0208 |  | Failed to query the AZ. | See the returned error message or contact technical support. |
| BMS.0210 |  | The length of the injected data exceeds the upper limit. | Modify the injected data. |
| BMS.0211 |  | Invalid key. | Select a valid key. |
| BMS.0114 |  | The disk to be detached is not in the disk list of the?BMS. | Check whether the disk exists. |
| BMS.0212 |  | The system is overloaded. | Try again later. |
| BMS.0213 |  | Insufficient permission. | See the returned error message or contact technical support. |
| BMS.0214 |  | Failed to query the NIC. | See the returned error message or contact technical support. |
| BMS.0215 |  | Failed to create the order. | See the returned error message or contact technical support. |
| BMS.0216 |  | Failed to submit the order. | See the returned error message or contact technical support. |
| BMS.0217 |  | Failed to verify metadata. | See the returned error message or contact technical support. |
| BMS.0222 |  | The primary NIC cannot be deleted. | See the returned error message or contact technical support. |
| BMS.0223 |  | Currently, only SCSI disks are supported. | Select the SCSI disk type. |
| BMS.0039 |  | The?BMS?has been shut down. | Do not stop the BMS again. |
| BMS.0040 |  | The?BMS?does not exist. | See the returned error message or contact technical support. |
| BMS.0035 |  | The?BMS?is being powered on and no other operations are allowed. | Do not start the BMS again. |
| BMS.0036 |  | The?BMS?is being powered off and no other operations are allowed. | See the returned error message or contact technical support. |
| BMS.0038 |  | The?BMS?is running and cannot be started. | See the returned error message or contact technical support. |
| BMS.0037 |  | The?BMS?is being restarted and no other operations are allowed. | See the returned error message or contact technical support. |
| BMS.0288 |  | 1、IAM3.0 API authentication failed, you do not have permissions to perform this operation. 
2、IAM5.0 API authentication failed, you do not have permissions to perform this operation. | Add permissions on IAM. For details, see API permissions. |
| BMS.0290 |  | The disk is not a shared disk and cannot be attached to multiple BMSs. | Select a shared disk. |
| BMS.0291 |  | The enterprise project ID cannot be empty. | See the returned error message or contact technical support. |
| BMS.0294 |  | Failed to invoke EPS to query the project. | See the returned error message or contact technical support. |
| BMS.0293 |  | Failed to query the project information. | See the returned error message or contact technical support. |
| BMS.0292 |  | The enterprise project has been suspended. | See the returned error message or contact technical support. |
| BMS.0071 |  | If an EIP has been specified for creating the?BMS, no other EIP can be created for the?BMS. | See the returned error message or contact technical support. |
| BMS.0072 |  | An EIP cannot be used to create multiple?BMSs. | See the returned error message or contact technical support. |
| BMS.0073 |  | The bandwidth parameter is empty. | See the returned error message or contact technical support. |
| BMS.0074 |  | The EIP extension parameter is unavailable. | See the returned error message or contact technical support. |
| BMS.0075 |  | The bandwidth ID is empty. | See the returned error message or contact technical support. |
| BMS.0076 |  | The EIP billing mode is unavailable. | See the returned error message or contact technical support. |
| BMS.0077 |  | Invalid bandwidth size. | See the returned error message or contact technical support. |
| BMS.0078 |  | EIP quota is insufficient. | See the returned error message or contact technical support. |
| BMS.0079 |  | The EIP bandwidth type is unavailable. | See the returned error message or contact technical support. |
| BMS.0080 |  | The subnet status is unavailable. | Check whether the subnet exists or whether it is in?ACTIVE?state. |
| BMS.0297 |  | The submitted EVS disk order has not been paid. The EVS disk cannot be attached to or detached from the BMS. | See the returned error message or contact technical support. |
| BMS.0054 |  | Failed to verify the capacity. | The capacity is insufficient. Contact technical support. |
| BMS.0055 |  | Failed to query the quota. | See the returned error message or contact technical support. |
| BMS.3037 |  | Insufficient resources or failed to start the BMS. | Contact technical support. |
| BMS.3004 |  | Failed to create the BMS due to an internal system error. | Contact technical support. |
| BMS.3005 |  | Failed to create the port. | Contact technical support. |
| BMS.3033 |  | Failed to create the system disk. | Contact technical support. |
| BMS.3029 |  | Failed to create the system disk. The disk status is abnormal. | Contact technical support. |
| BMS.3006 |  | Failed to assign the EIP. | Contact technical support. |
| BMS.3021 |  | Failed to create the data disk. | Contact technical support. |
| BMS.3019 |  | Failed to attach the data disk. | Contact technical support. |
| BMS.3038 |  | Failed to assign an EIP. | Contact technical support. |
| BMS.0315 |  | Disks cannot be attached to a BMS using this flavor. | See the returned error message or contact technical support. |
| BMS.0316 |  | The RAID level does not match the RAID type. | See the returned error message or contact technical support. |
| BMS.0317 |  | Disk information is empty. | See the returned error message or contact technical support. |
| BMS.0320 |  | This flavor does not support RAID formed by disks of this type. | See the returned error message or contact technical support. |
| BMS.0321 |  | This flavor does not support RAID formed by disks of this size. | See the returned error message or contact technical support. |
| BMS.0322 |  | Disk quantity and RAID level do not match. | See the returned error message or contact technical support. |
| BMS.0323 |  | Disk quantity does not match that in the flavor. | See the returned error message or contact technical support. |
| BMS.0325 |  | Disk quantity exceeds that supported by the flavor. | See the returned error message or contact technical support. |
| BMS.0327 |  | Only JBOD is supported. | See the returned error message or contact technical support. |
| BMS.0328 |  | Only single-disk RAID 0 is supported. | See the returned error message or contact technical support. |
| BMS.0329 |  | Disk type is empty. | See the returned error message or contact technical support. |
| BMS.0330 |  | RAID is not supported. | See the returned error message or contact technical support. |
| BMS.0331 |  | No IPv6 Open Beta Test permissions. | See the returned error message or contact technical support. |
| BMS.0333 |  | IPv6 is not supported. | See the returned error message or contact technical support. |
| BMS.0400 |  | The image does not support IPv6. | See the returned error message or contact technical support. |
| BMS.0360 |  | The disk has been frozen and cannot be operated for the?BMS. | See the returned error message or contact technical support. |
| BMS.3026 |  | The password does not meet requirements. | See the returned error message or contact technical support. |
| BMS.3027 |  | Invalid VPC parameters. | See the returned error message or contact technical support. |
| BMS.3028 |  | Disk quota is abnormal. | See the returned error message or contact technical support. |
| Common.0018 |  | tenant_id in the token is different from that in the URL. | Check whether the tenant token is correct. |
| BMS.0111 |  | Password or key pair is not specified, or both specified. | The password and key pair cannot be specified at the same time. Select one of them based on the login mode. |
| BMS.0246 |  | Failed to query a flavor. | See the returned error message or contact technical support. |
| BMS.0605 |  | The BMS is locked. | See the returned error message or contact technical support. |
| BMS.0395 |  | Windows?BMSs do not support remote login. | See the returned error message or contact technical support. |
| BMS.0089 |  | Tag policy compliance verification failed. | Please check the tag policy or contact technical support. |
| BMS.2005 |  | Network could not be found. | Please check the Network or contact technical support. |

