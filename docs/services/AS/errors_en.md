# AS (AS) Error Codes

This file is the model error code table for all operations of the service AS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| AS.0001 |  | A system error occurs. | Try again later or contact technical support. |
| AS.0049 |  | Call IAM failed. | Try again later or contact technical support. |
| AS.0002 |  | The message body is empty. | Enter a valid message body. |
| AS.0008 |  | The project id value carried in the URL is different from that resolved from the token. | Check whether the parameter in the URL matches that in the token. |
| AS.0022 |  | The request is invalid. | Check whether the request body is in standard JSON format or whether an unsupported parameter exists. |
| AS.0026 |  | No scaling action is allowed in the cooldown period. | Try again later. |
| AS.0031 |  | Fine-grained authentication failed because no authentication item is specified. | Add the required authorization item. |
| AS.0033 |  | Invalid API ID. | Enter a correct API ID. |
| AS.0034 |  | Failed to trigger the AS policy because a scaling action in the AS group is in progress. | An AS policy can be automatically triggered only when there is no in-progress scaling action in the AS group. Try again later. |
| AS.0050 |  | Failed to expand the capacity because the maximum number of instances allowed for the AS group was reached. | Modifying the setting of the maximum number of instances. |
| AS.1001 |  | The start number value is invalid. | Enter a valid start number value. |
| AS.1002 |  | The limit value is invalid. | Enter a valid limit value. |
| AS.1003 |  | The AS configuration ID is empty. | Add an AS configuration ID. |
| AS.1004 |  | The AS configuration does not exist. | Use a correct AS configuration ID. |
| AS.1006 |  | The AS configuration is being used by an AS group and cannot be deleted. | Change this AS configuration for the AS group to another one and delete the AS configuration. |
| AS.1007 |  | The AS configuration name is empty. | Add an AS configuration name. |
| AS.1008 |  | The AS configuration name is too long. | Use an AS configuration name of proper length. |
| AS.1009 |  | The AS group ID is not specified. | Add an AS group ID. |
| AS.1011 |  | The instance_config field is not specified. | Enter a valid instance_config value. |
| AS.1014 |  | The image ID is not specified. | Add an image ID. |
| AS.1015 |  | The image in the AS configuration does not exist. | Use a correct image ID. |
| AS.1016 |  | The flavor ID is not specified. | Add a flavor ID. |
| AS.1017 |  | The flavor of the AS configuration does not exist. | Use a correct flavor ID. |
| AS.1018 |  | The flavor and image do not match. | Check whether the flavor matches the image. If not, modify the configuration. |
| AS.1019 |  | The flavor and disk do not match. | Check whether the flavor matches the disk type. If not, change the resources. |
| AS.1021 |  | The image in the AS configuration is not activated. | Use a correct image ID. |
| AS.1022 |  | The image in the AS configuration is unavailable. | Use a correct image ID. |
| AS.1023 |  | The AS configuration name is invalid. | Use a valid AS configuration name. |
| AS.1024 |  | The number of AS configurations exceeds the upper limit. | Delete idle AS configurations or apply for a higher quota. |
| AS.1025 |  | The user login mode in the AS configuration is not unique. | Use account-and-password or key-pair login mode only. |
| AS.1026 |  | The user login mode in the AS configuration is empty. | Use account-and-password or key-pair login mode only. |
| AS.1027 |  | The user AS configuration is invalid. | Enter a valid personality value. |
| AS.1028 |  | The disk in the AS configuration is empty. | Enter a valid disk value. |
| AS.1029 |  | The number of system disks in the AS configuration is invalid. | Ensure that there is only one system disk. |
| AS.1030 |  | The size of the system disk in the AS configuration is smaller than the requirement. | Use a proper system disk size. |
| AS.1031 |  | The size of the disk in the AS configuration is invalid. | Use a proper disk size. |
| AS.1032 |  | The number of disks in the AS configuration exceeds 24. | Ensure that the number of disks does not exceed the limit. |
| AS.1033 |  | The volumeType of the disk in the AS configuration is invalid. | Use a valid volume_type value. |
| AS.1034 |  | The diskType in the AS configuration is invalid. | Use a valid disk_type value. |
| AS.1035 |  | The password in the AS configuration fails to meet the complexity requirements. | Use passwords that meet complexity requirements. |
| AS.1036 |  | The memory of 32-bit OS exceeds 4 GB. | Change the image or the policy. |
| AS.1037 |  | The flavorRef in the AS configuration is not available. | Change the flavorRef. |
| AS.1038 |  | Deleting AS configurations in batches fails. | If this error code is returned, use parameter Message to obtain the configuration ID and the failure cause. |
| AS.1039 |  | The number of AS configurations to be deleted in batches exceeds the upper limit. | Delete a maximum of 50 AS configurations at a time. |
| AS.1040 |  | The AS configuration list is empty. | Add the IDs of the AS configurations to be deleted in batches. |
| AS.1041 |  | The eip field in the public_ip field is empty. | Ensure that the eip field is not empty when specifying the public_ip field. |
| AS.1042 |  | The bandwidth size is invalid. | Enter a valid bandwidth. |
| AS.1043 |  | The EIP type is invalid. | Use a valid EIP type. |
| AS.1044 |  | The bandwidth billing model of the AS configuration is invalid. | Use a valid bandwidth billing model. |
| AS.1045 |  | The bandwidth type is invalid. | Use a valid bandwidth. |
| AS.1046 |  | The bandwidth size is not specified. | Add the bandwidth value of the AS configuration. |
| AS.1047 |  | The bandwidth billing model is not specified. | Specify a proper bandwidth billing model. |
| AS.1048 |  | The shared bandwidth ID of the AS configuration is not specified. | Add the shared bandwidth ID. |
| AS.1049 |  | Parameter userdata in the AS configuration is invalid. | Use a valid userdata. |
| AS.1050 |  | The user login mode in the AS configuration is invalid. | Use a valid login mode. |
| AS.1052 |  | The metadata in the AS configuration is invalid. | Use a valid metadata, whose maximum length is 512 bytes and the key value cannot contain spaces, $, or periods(.). |
| AS.1053 |  | The data image in the AS configuration is unavailable. | Use a valid data image. |
| AS.1054 |  | The size of the data disk in the AS configuration is smaller than what the data image requires. | Use a proper data disk. |
| AS.1055 |  | A data disk image cannot be used to create a system disk. | Refer to the error code description. |
| AS.1056 |  | The data image in the AS configuration does not exist. | Use a valid data image ID. |
| AS.1057 |  | The selected DSS device is unavailable. | Use a correct DSS device. |
| AS.1058 |  | The selected DSS device does not support the disk type. | Change the DSS device or disk type. |
| AS.1059 |  | The storage space on the selected DSS device is insufficient. | Change the DSS device. |
| AS.1060 |  | You can use either DSS or EVS disks in an AS configuration. | Refer to the error code description. |
| AS.1061 |  | The selected DSS devices must be in the same AZ. | Change DSS devices so that they are in the same AZ. |
| AS.1062 |  | The number of disks with snapshot IDs in the AS configuration is different from that of EVS disks specified in the full-ECS image. | Refer to the error code description. |
| AS.1063 |  | The disk data backup in a full-ECS image is used to restore the disk in DSS. | Refer to the error code description. |
| AS.1064 |  | Your selected data disk will recover from the disk backup in the full-ECS image, and data mirroring is unavailable now. | Refer to the error code description. |
| AS.1065 |  | The VMs in the AS configuration do not belong to the same AZ. | Use ECS resources (specifications, images, disk) in the same AZ. |
| AS.1066 |  | The AS configuration contains EVS disks with invalid snapshot IDs. | Use a correct snapshot ID. |
| AS.1067 |  | Parameter offset is invalid. | Use a valid offset value. |
| AS.1068 |  | The ECS group in the AS configuration does not exist. | Use the ID of an existing ECS group. |
| AS.1069 |  | The maximum number of ECSs has been reached for the ECS group. | Change to another ECS group ID. |
| AS.1070 |  | The shared bandwidth of the AS configuration does not exist. | Use an existing shared bandwidth ID. |
| AS.1071 |  | Parameter tenancy in the AS configuration is invalid. | Use a valid tenancy value. |
| AS.1072 |  | The ECS group ID in the AS configuration is invalid. | Change to a correct ECS group ID. |
| AS.1073 |  | DeH ID in the AS configuration does not exist. | Use the ID of an existing DeH. |
| AS.1074 |  | Parameter marker is invalid. | Use a valid marker value. |
| AS.1075 |  | Image ID in the AS configuration is invalid. | Use a correct image ID. |
| AS.1076 |  | Shared bandwidth ID in the AS configuration is invalid. | Enter a correct shared bandwidth ID. |
| AS.1077 |  | No DeH available. | Create a DeH or restore an existing DeH. |
| AS.1078 |  | The selected DeH does not have sufficient capacity. | Allocate a DeH or use another DeH. |
| AS.1079 |  | No DeH that supports this type of ECSs is available. | Change the type of ECSs in the AS configuration. |
| AS.1080 |  | No DeH is available in the AZ. | Change the AZ of the AS group or create a DeH in the AZ. |
| AS.1081 |  | The AS configuration does not support IPv6 addresses. | Change the AS configuration. |
| AS.1082 |  | The bandwidth is not shared. | Use a shared bandwidth. |
| AS.1083 |  | The billing model in the AS configuration is invalid. | Use a valid market_type value. |
| AS.1084 |  | Failed to query the spot pricing or pay-per-use flavor price. | Change the flavor in the AS configuration or contact technical support. |
| AS.1085 |  | The priority policy used in multi-flavor AS configuration is invalid. | Use a valid multi_flavor_priority_policy value. |
| AS.1086 |  | The AS configuration is unavailable. | Replace the AS configuration in the AS group. |
| AS.1087 |  | The number of flavors in the AS configuration reaches the upper limit. | Ensure that the number of flavors in the AS configuration does not exceed the upper limit. |
| AS.1088 |  | The image in the AS configuration is not available in the AZ of the AS group. | Change another AS configuration or AZ for the AS group. |
| AS.1090 |  | The selected flavor is incompatible with the image architecture. | Ensure that the selected flavor is compatible with the image architecture. |
| AS.1097 |  | Parameter iops in the AS configuration is invalid. | Use a valid value. |
| AS.1098 |  | Parameter throughput in the AS configuration is invalid. | Use a valid value. |
| AS.1099 |  | Can not create AS configuration with exist instance that volume_type is GPSSD2,ESSD2 | Use other volume_type. |
| AS.1103 |  | The parameter cpu_options in the AS configuration is invalid. | Transfer a valid cpu_options parameter. |
| AS.1104 |  | The cpu_options parameter is not supported. | Avoid using the cpu_options parameter. |
| AS.2002 |  | The AS group name is empty. | Add an AS group name. |
| AS.2003 |  | The AS group name is too long. | Use an AS group name of proper length. |
| AS.2004 |  | The maximum or minimum number of instances is invalid. | Enter correct maximum/minimum number of instances for the AS group. |
| AS.2005 |  | The expected number of instances in the AS group is invalid. | Enter a valid number of expected instances for the AS group. |
| AS.2006 |  | The cooldown period in the AS group is invalid. | Enter a valid cooldown period for the AS group. |
| AS.2007 |  | The AS group does not exist. | Use a correct AS group ID. |
| AS.2008 |  | The execution action of the AS group is invalid. | Use a correct scaling action for the AS group. |
| AS.2009 |  | The AS group ID is not specified. | Add an AS group ID. |
| AS.2010 |  | The expected number of instances in the AS group cannot be smaller than the number of instances for which instance protection has been configured. | Ensure that the number of expected instances is no less than the protected instances, or change the expected number of instances after canceling instance protection. |
| AS.2011 |  | The AZ in the AS group is invalid. | Use a valid value. |
| AS.2012 |  | The VPC of the AS group does not exist. | Use a valid value. |
| AS.2013 |  | Parameter networks in the AS group is invalid. | Use a valid value. |
| AS.2014 |  | The security group of the AS group does not exist. | Use a valid value. |
| AS.2015 |  | The load balancer listener of the AS group is invalid. | Use a valid value. |
| AS.2016 |  | The VPC to which the ELB listener in the AS group belongs is different from the VPC in the AS group. | Change the VPC ID or ELB listener ID. |
| AS.2017 |  | The VPC ID in the AS group is not specified. | Add a VPC ID. |
| AS.2018 |  | No AS is configured in the AS group. | Enable the AS group after adding an AS configuration to the AS group. |
| AS.2019 |  | The value of the parameter that specifies whether to forcibly delete an AS group is invalid. | Use a valid value. |
| AS.2020 |  | The AS group status is invalid. | You are not allowed to perform the operation when the AS group is in the current status. |
| AS.2021 |  | Deleting the AS group fails because there are instances in it. | Before deleting the AS group, deleting its instances. |
| AS.2022 |  | The AS group name contains invalid characters. | Use a correct AS group name. |
| AS.2023 |  | The number of AS groups exceeds the upper limit. | Delete idle AS groups or apply for a higher quota. |
| AS.2024 |  | The number of subnets in the AS group exceeds the upper limit. | Ensure that the number of subnets does not exceed the upper limit. |
| AS.2025 |  | The number of security groups in the AS group exceeds the upper limit. | Ensure that the number of security groups does not exceed the upper limit. |
| AS.2026 |  | There are ELB listeners of different types in the AS group. | lb_listener_id is alternative to lbaas_listeners. |
| AS.2027 |  | The VPC to which some subnets in the AS group belong is different with the VPC in the AS group. | Change the VPC ID or subnet. |
| AS.2028 |  | The new expected number of instances is the same as the original number. | Refer to the error code description. |
| AS.2029 |  | The health check method for instances in the AS group is incorrect. | Use a valid health_periodic_audit_method value. |
| AS.2030 |  | You are not allowed to modify theAZ, subnet, or security group information when there are instances in the AS group, the AS group is scaling, or the AS group is in Inservice state. | Check the number of instances in the AS group and the status of the AS group, or try again later. |
| AS.2031 |  | The health check period of the AS group is invalid. | Use a valid health_periodic_audit_time value. |
| AS.2032 |  | The instance removal policy for the AS group is invalid. | Use a valid instance_terminate_policy value. |
| AS.2033 |  | You are not allowed to perform the operation when the AS group is in the current status. | Refer to the error code description. |
| AS.2034 |  | The notification method for the AS group is invalid. | Use a valid notification method. |
| AS.2035 |  | The number of ECSs in the AS group is greater than the upper limit because some ECSs are manually added. | Add a proper number of ECSs or increase the maximum number of instances in the AS group. |
| AS.2036 |  | The number of ECSs in the AS group is smaller than the lower limit because some ECSs are manually deleted. | Delete a proper number of ECSs or decrease the minimum number of instances in the AS group. |
| AS.2037 |  | The number of ELB listeners in the AS group reaches the upper limit. | Select a proper number of load balancer listeners. |
| AS.2038 |  | The ECSs of this type in the AZ of the AS group have been sold out. | Refer to the error code description. Change the AZ of the AS group or change the AS configuration for the AS group. |
| AS.2039 |  | Parameter protocolPort of the AS group is invalid. | Use a valid protocolPort. |
| AS.2040 |  | Parameter weight of the AS group is invalid. | Use a valid weight. |
| AS.2042 |  | The load balancer pool in the AS group is invalid. | Use a valid pool. |
| AS.2043 |  | Storage resources of this type are sold out or do not exist in the AZ specified for this AS group. | Refer to the error code description. Change the AZ of the AS group or change the AS configuration for the AS group. |
| AS.2044 |  | The AZ in the AS group is invalid. | Refer to the error code description. Change the AZ of the AS group. |
| AS.2045 |  | The minimum or maximum number of instances in the AS group exceeds the limit. | Enter proper maximum and minimum numbers of instances for the AS group. |
| AS.2046 |  | The grace period for the instance health check is invalid. | Use a valid health_periodic_audit_grace_period value. |
| AS.2047 |  | Failed to modify load balancer parameters because a scaling action is ongoing. | Wait until the scaling action is complete and modify the load balancer parameters again. |
| AS.2048 |  | The subnet does not support IPv6 addresses. | Change to a subnet that supports IPv6 or disable IPv6. |
| AS.2049 |  | The AZ does not support IPv6 addresses. | Change to an AZ that supports IPv6 or disable IPv6. |
| AS.2050 |  | IPv6 shared bandwidth can be used only after IPv6 is enabled. | Enable IPv6 and then use the IPv6 bandwidth. |
| AS.2051 |  | The number of expected instances cannot be less than that of standby instances. | Ensure that the number of expected instances is not less than that of standby instances (including instances that are entering the standby mode and those that are already in standby mode). |
| AS.2052 |  | The number of expected instances cannot be less than the total of standby and protected instances. | Ensure that the number of expected instances is not less than the total of standby (including instances that are entering the standby mode and those that are already in standby mode) and protected instances. |
| AS.2053 |  | The priority policy used for multiple AZs in the AS group is invalid. | Change the priority policy used for multiple AZs in the AS group. |
| AS.2054 |  | Failed to change the AZ because a scaling action is ongoing. | Wait until the scaling action is complete and change the AZ again. |
| AS.3002 |  | The AS policy type is invalid. | Use a valid scaling_policy_type value. |
| AS.3003 |  | When the AS policy is scheduled or periodic, parameter scheduled_policy is empty. | Use a valid scheduled_policy value. |
| AS.3004 |  | The period type is incorrect. | Use a valid recurrence_type value. |
| AS.3005 |  | The end time is not specified for a periodic AS policy. | Enter a valid end_time value. |
| AS.3006 |  | The format of the end time for the periodically triggered scaling action is incorrect. | Use a correct format for the end time. |
| AS.3007 |  | The end time of the scaling action triggered periodically must be later than the current time. | Ensure that the end time is later than the current time. |
| AS.3008 |  | The triggering time is not specified. | Use a correct triggering time format. |
| AS.3009 |  | The triggering time format is incorrect. | Use a correct triggering time format. |
| AS.3010 |  | The triggering time of the scaling action triggered at a scheduled time must be later than the current time. | Ensure that the triggering time of the scheduled policy is later than the current time. |
| AS.3011 |  | The AS policy type is not specified. | Enter a valid scaling_policy_type value. |
| AS.3012 |  | The cooldown period in the AS policy is invalid. | Enter a valid cool_down_time value. |
| AS.3013 |  | The AS policy name is not specified. | Enter a valid scaling_policy_name value. |
| AS.3014 |  | The length of the AS policy name is invalid. | Enter a valid scaling_policy_name value. |
| AS.3015 |  | The execution action in the AS policy is not specified. | Enter a valid scaling_policy_action value. |
| AS.3016 |  | The operation to perform the execution action in the AS policy is not specified. | Enter a valid operation value. |
| AS.3017 |  | The operation to perform the action in the AS policy action is invalid. | Enter a valid operation value. |
| AS.3018 |  | The number of instances to which the AS policy applies is invalid. | Enter a valid instance_number value. |
| AS.3019 |  | The AS group ID in the AS policy is not specified. | Add an AS group ID. |
| AS.3020 |  | The AS policy does not exist. | Use a correct AS policy ID. |
| AS.3021 |  | The AS policy ID is not specified. | Add an AS policy ID. |
| AS.3022 |  | The action of the AS policy request body is invalid. | Use a valid action value. |
| AS.3023 |  | The period type of the AS policy is empty. | Use a valid recurrence_type value. |
| AS.3024 |  | The value of the periodically triggered tasks of the AS policy is empty. | Add a valid recurrence_value value. |
| AS.3025 |  | The period type of the AS policy is invalid. | Use a valid recurrence_type value. |
| AS.3026 |  | The alarm ID in the AS policy is empty. | Add an alarm ID. |
| AS.3027 |  | The AS group must be in service when the AS policy is performed. | Enable the AS group and try again. |
| AS.3028 |  | The format of the start time for the periodically triggered scaling action is incorrect. | Use a correct format for the start time. |
| AS.3029 |  | The start time of the periodically triggered scaling action must be earlier than the end time. | Ensure that the start time of the periodic policy is earlier than the end time. |
| AS.3030 |  | The alarm rule in the AS policy does not exist. | Modify the alarm rule used by the AS policy. |
| AS.3031 |  | The AS policy name is invalid. | Enter a valid scaling_policy_name value. |
| AS.3032 |  | The number of AS policies exceeds the upper limit. | Delete idle AS policies or apply for a higher quota. |
| AS.3033 |  | The triggering time of the periodic policy falls outside the effective time range of the policy. | Ensure that the triggering time of the periodic policy is within the range from the start time to the end time. |
| AS.3034 |  | The alarm ID in the AS policy is being used by another AS group. | Refer to the error code description. An alarm ID can be used only by the AS policy in one AS group at a time. |
| AS.3035 |  | The percentage of instances to which the AS policy applies is invalid. | Use a valid instance_percentage value. |
| AS.3036 |  | The action in the AS policy operates is not unique. | Select one from instance_percentage or instance_number. |
| AS.3037 |  | The resource type in the AS policy is invalid. | Use a valid scaling_resource_type value. |
| AS.3038 |  | The AS policy is being executed and cannot be executed again. | Try again later. |
| AS.3040 |  | The number of modifications to scaling resources in the AS policy has reached the upper limit. | Refer to the error code description. |
| AS.3041 |  | The scaling resource ID in the AS policy is not specified. | Enter a valid AS resource ID in the AS policy. |
| AS.3042 |  | The scaling resource in the AS policy does not exist. | Enter a valid AS resource ID in the AS policy. |
| AS.3043 |  | The value of parameter limits in the AS policy is invalid. | Use a valid limits value in the AS policy. |
| AS.3044 |  | Bandwidth charged in yearly/monthly mode cannot be dynamically changed. | Select a valid bandwidth. |
| AS.3045 |  | Failed to delete policies in batches. | If this error code is returned, use parameter Message to obtain the policy ID and the failure cause. |
| AS.3046 |  | Failed to enable policies in batches. | If this error code is returned, use parameter Message to obtain the policy ID and the failure cause. |
| AS.3047 |  | Failed to disable policies in batches. | If this error code is returned, use parameter Message to obtain the policy ID and the failure cause. |
| AS.3048 |  | The value of the parameter that specifies whether to forcibly delete the policy is invalid. | Use a valid force_delete value. |
| AS.3049 |  | The list of AS policies on which a batch operation is to be performed is empty. | Add the IDs of the AS policies to be operated in batches. |
| AS.3050 |  | The format of the alarm ID in the AS policy is incorrect. | Use an alarm ID in correct format. |
| AS.3054 |  | The scaling resource type in the AS policy cannot be left blank. | Use a valid scaling_resource_type value. |
| AS.3055 |  | The scaling resource ID in the scaling policy is invalid. | Enter a valid AS resource ID in the AS policy. |
| AS.3056 |  | The value of the alarm rule used for deleting the scaling policy is invalid. | Use a valid delete_alarm value. |
| AS.3057 |  | The sort_by value in the request is invalid. | Use a valid sort_by value. |
| AS.3058 |  | The order value in the request is invalid. | Use a valid order value. |
| AS.4000 |  | The start_number value in the instance request is invalid. | Use a valid start_number value. |
| AS.4001 |  | The limit value in the instance request is invalid. | Use a valid limit value. |
| AS.4003 |  | The life_cycle_statevalue in the instance request is invalid. | Use a valid life_cycle_state value. |
| AS.4004 |  | The health_status value in the instance request is invalid. | Use a valid health_status value. |
| AS.4005 |  | The scaling_group_id in the instance request does not exist. | Use a correct scaling_group_id. |
| AS.4006 |  | The instance does not exist. | Use a correct instance ID. |
| AS.4007 |  | The value of the parameter that specifies whether to delete the instance is invalid. | Use a valid value. |
| AS.4008 |  | The start time format of the log about the expected number of the instances is incorrect. | Use a correct format. |
| AS.4009 |  | The end time format of the log about expected number of the instances is incorrect. | Use a correct format. |
| AS.4010 |  | The start_number in the request for the log about the expected number of instances is invalid. | Use a valid start_number value. |
| AS.4011 |  | The value of limit in the request for the log about the expected number of instances is invalid. | Use a valid limit value. |
| AS.4012 |  | The logId in the request for the log about the expected number of instances is invalid. | Use a valid logId value. |
| AS.4013 |  | The list of instances to be deleted is empty. | Add instances to be deleted. |
| AS.4014 |  | The instances do not belong to the same AS group. | Select instances in the same AS group. |
| AS.4015 |  | The instance is not in inservice state. | Select an inservice instance. |
| AS.4016 |  | The instance cannot be deleted because it is charged by month or year. | Refer to the error code description. |
| AS.4017 |  | The requested instance is empty. | Enter a valid instance. |
| AS.4018 |  | The value of the request body action of the batch instance operation is invalid. | Use a valid value. |
| AS.4019 |  | The list of instances to be added to the AS group is empty. | Enter a valid instance. |
| AS.4020 |  | The AZ to which the instance belongs is different from the AZ to which the AS group belongs. | Select a proper instance for the AZ. |
| AS.4021 |  | The VPC to which the instance belongs is different from the VPC in the AS group. | Select a proper instance for the VPC. |
| AS.4022 |  | The number of instances added to the AS group exceeds the upper limit. | Add a proper number of instances. |
| AS.4023 |  | The added instance already exists. | Select another valid instance. |
| AS.4024 |  | The added instance is not in the active state. | Select an active instance. |
| AS.4025 |  | Invalid value for determining whether to add new ECSs when ECSs enter the standby mode. | Use a valid value. |
| AS.4026 |  | The number of instances deleted exceeds the upper limit. | Delete a proper number of instances. |
| AS.4027 |  | The instance has already been added to another AS group. | Select another valid instance. |
| AS.4028 |  | The instance ID cannot be left blank. | Use a correct instance ID. |
| AS.4029 |  | Failed to batch add instances. | If this error code is returned, use parameter Message to obtain the instance ID and the failure cause. |
| AS.4030 |  | Failed to batch delete instances. | If this error code is returned, use parameter Message to obtain the instance ID and the failure cause. |
| AS.4032 |  | The list of instances is empty. | Refer to the error code description. |
| AS.4033 |  | Failed to set instance protection in a batch. | If this error code is returned, use parameter Message to obtain the instance ID and the failure cause. |
| AS.4036 |  | Failed to set instances to standby mode. | If this error code is returned, use parameter Message to obtain the instance ID and the failure cause. |
| AS.4037 |  | Failed to cancel standby mode for instances. | If this error code is returned, use parameter Message to obtain the IDs of the instances and the failure cause. |
| AS.4038 |  | The instance is not in standby mode. | Select a standby instance. |
| AS.4039 |  | The number of expected instances cannot be greater than the maximum number of instances after the instances with the same number of standby instances are added to the AS group. | Change the maximum number of instances. |
| AS.4043 |  | The number of instances for batch operations exceeds the upper limit. | Ensure that the number of instances for batch operations is no more than 10 at a time. |
| AS.7003 |  | Failed to call APIs of the VPC service. | Try again later or contact technical support. |
| AS.7011 |  | This DeC does not support ECSs of this type. | Use other types of ECS specifications. |
| AS.7012 |  | The ELB listener does not exist. | Modify the ELB listener information. |
| AS.7016 |  | This DeC does not support this AZ. | Modify the AZ information. |
| AS.7019 |  | Private IP addresses in the subnet are insufficient. | Modify the subnet information and enable the AS group. |
| AS.7022 |  | The SSH key of the AS configuration does not exist. | Replace the AS configuration in the AS group. |
| AS.7025 |  | The notification subject is invalid. | Use a valid notification subject. |
| AS.7026 |  | The notification scene is invalid. | Use a valid notification scene. |
| AS.7027 |  | The notification subject is empty. | Add a notification subject. |
| AS.7028 |  | The number of notifications in the AS group exceeds the upper limit. | Add a maximum of five notifications. |
| AS.7029 |  | The notification subject is duplicate. | Use a correct notification subject. |
| AS.7030 |  | The lifecycle hook timeout duration is invalid. | Use a valid value. |
| AS.7031 |  | The lifecycle hook name is invalid. | Use a valid value. |
| AS.7032 |  | The lifecycle hook name is empty. | Add a lifecycle hook name. |
| AS.7033 |  | The lifecycle hook type is invalid. | Use a valid value. |
| AS.7034 |  | The default callback action of the lifecycle hook is invalid. | Use a valid value. |
| AS.7035 |  | The length of lifecycle hook metadata exceeds the maximum allowed. | Use a valid value. |
| AS.7036 |  | The lifecycle hook is empty. | Use a valid value. |
| AS.7037 |  | The lifecycle hook type is empty. | Use a valid value. |
| AS.7038 |  | The number of lifecycle hooks exceeds the upper limit. | Add a maximum of five lifecycle hooks. |
| AS.7039 |  | The lifecycle hook callback action is empty. | Use a valid value. |
| AS.7040 |  | The lifecycle hook callback object is empty. | Use a valid value. |
| AS.7041 |  | The lifecycle hook name already exists. | Use a valid value. |
| AS.7042 |  | The lifecycle hook callback object does not exist. | Use a valid value. |
| AS.7043 |  | The notification subject configured for your lifecycle hook does not exist. | Use a valid value. Check the notification subject configured for your lifecycle hook. |
| AS.7044 |  | The tag of this resource is empty. | Use a valid value. |
| AS.7045 |  | The number of tags exceeds the upper limit. | Add a maximum of 10 tags. |
| AS.7046 |  | Invalid tag. | Use the correct value. |
| AS.7047 |  | The tag value is too long. | Use a valid value. |
| AS.7048 |  | The resource type in this operation with tag is invalid. | Use a valid value. |
| AS.7049 |  | The action in this operation with tag is invalid. | Use a valid value. |
| AS.7050 |  | The key of tag is duplicate. | Use a valid value. |
| AS.7051 |  | The backend ECS group in the AS group does not exist. | Use a valid value. Change the pool of ELB. |
| AS.7052 |  | The matches value is invalid. | Use a valid matches value. |
| AS.7054 |  | The value of a key in the tag is duplicate. | Check the value of the tag to avoid repetition. |
| AS.7055 |  | The lifecycle hook metadata contains invalid characters. | Use a valid value. |
| AS.7059 |  | The enterprise project does not exist. | Please use an existing enterprise project. |
| AS.7060 |  | The enterprise project is unavailable. | Please use an available enterprise project. |
| AS.7061 |  | The value of the tag is empty. | Use a valid value. |
| AS.7062 |  | The key of the tag is empty. | Use a valid value. |
| AS.7063 |  | The tag key is too long. | Use a valid value. |
| AS.7065 |  | The value of enterprise_project_id in the request is invalid. | Use a valid enterprise_project_id. |
| AS.7078 |  | Failed to call the VPC API for obtaining security groups. | Try again later or contact technical support. |
| AS.7079 |  | IMS failed to respond to the request for querying an image. | Try again later or contact technical support. |
| AS.7081 |  | Failed to bind resources to the enterprise project because the project is unavailable. | Check whether the enterprise project is enabled. |
| AS.7111 |  | The ECS quota is insufficient. | The ECS quota is insufficient. |
| AS.7112 |  | The disk capacity quota is insufficient. | The disk capacity quota is insufficient. |
| AS.7113 |  | The EIP quota is insufficient. | The EIP quota is insufficient. |
| AS.7114 |  | The ECS memory quota is insufficient. | The ECS memory quota is insufficient. |
| AS.7115 |  | The ECS vCPU quota is insufficient. | The ECS vCPU quota is insufficient. |
| AS.7118 |  | The maximum number of EIPs that can be bound to the shared bandwidth has been reached. | The maximum number of EIPs that can be bound to the shared bandwidth has been reached. |
| AS.8004 |  | User resources are frozen and cannot be operated. | User resources are frozen and cannot be operated. |
| AS.9001 |  | The format of the start time of the scaling log is incorrect. | The format of the start time of the scaling log is incorrect. |
| AS.9002 |  | The format of the end time for the scaling log is incorrect. | The format of the end time for the scaling log is incorrect. |
| AS.9003 |  | The start_number in the request for the scaling log is invalid. | The start_number in the request for the scaling log is invalid. |
| AS.9004 |  | The limit in the request for the scaling log is invalid. | The limit in the request for the scaling log is invalid. |
| AS.9005 |  | The logId in the request for the scaling log is invalid. | The logId in the request for the scaling log is invalid. |
| AS.9007 |  | The time format of the AS policy execution log is incorrect. | The time format of the AS policy execution log is incorrect. |
| AS.9008 |  | Parameter start_number in the AS policy execution log is invalid. | Parameter start_number in the AS policy execution log is invalid. |
| AS.9009 |  | Parameter limit in the AS policy execution log is invalid. | Parameter limit in the AS policy execution log is invalid. |
| AS.9010 |  | Parameter logId in the AS policy execution log is invalid. | Parameter logId in the AS policy execution log is invalid. |
| AS.9011 |  | The resource ID in the AS policy execution log is invalid. | The resource ID in the AS policy execution log is invalid. |
| AS.9012 |  | The type in the request for the scaling action log is invalid. | The type in the request for the scaling action log is invalid. |
| AS.9013 |  | The status in the request for the scaling action log is invalid. | The status in the request for the scaling action log is invalid. |
| AS.0005 |  | The header in the request carries no or an empty token. | Enter a valid token. |
| AS.0006 |  | The header in the request carries an incorrect, invalid, or expired token. | Enter a valid token. |
| AS.0011 |  | You do not have the rights to perform the operation. | Check whether te_admin, as_adm, or other required roles exist. |
| AS.0012 |  | Your rights to perform the operation have been frozen. | Check whether your user roles include op_suspended, the frozen one. |
| AS.0013 |  | Your rights to perform the operation are disabled. | Check whether your user roles include op_restricted, the restricted one. |
| AS.0007 |  | The requested resources are not found. | Use the correct URL parameter. |
| AS.7100 |  |  The tag values for the tag key %s do not match the tag policy. | Check the tag or contact technical support. |

