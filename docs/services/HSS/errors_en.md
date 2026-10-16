# HSS (HSS) Error Codes

This file is the model error code table for all operations of the service HSS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| HSS.0001 |  | Invalid parameter. | Check whether the parameters are valid. |
| HSS.0002 |  | Failed to parse the request. | Contact technical support. |
| HSS.0003 |  | The server is busy. | Try again later. |
| HSS.0004 |  | Database operation failed. | Contact technical support. |
| HSS.0005 |  | Cache operation failed. | Contact technical support. |
| HSS.0006 |  | File operation error. | Contact technical support. |
| HSS.0007 |  | Task failed. | Contact technical support. |
| HSS.0008 |  | Internal system error. | Contact technical support. |
| HSS.0009 |  | Failed to call the third-party API. | Contact technical support. |
| HSS.0010 |  | Access denied. | Check whether the parameters are valid. |
| HSS.0011 |  | Requested resource not found. | Check whether the parameters are valid. |
| HSS.0012 |  | Invalid user token. | Check whether the user token is correct. |
| HSS.0013 |  | Insufficient permissions. | Check user permissions. |
| HSS.0014 |  | Quota creation not allowed. | Contact technical support. |
| HSS.0015 |  | Failed to access the ECS API. | Contact technical support. |
| HSS.0016 |  | Failed to access the CCE API. | Contact technical support. |
| HSS.0017 |  | Failed to access the CBC API. | Contact technical support. |
| HSS.0018 |  | Failed to access the IAM API. | Contact technical support. |
| HSS.0019 |  | Failed to access the SWR API. | Contact technical support. |
| HSS.0020 |  | Failed to access the CBR API. | Contact technical support. |
| HSS.0021 |  | Failed to access the VPC API. | Contact technical support. |
| HSS.0041 |  | An error occurred during query. | Contact technical support. |
| HSS.1001 |  | The selected server is not associated with any agent. | Check whether the agent has been installed on the selected server. |
| HSS.1002 |  | Available quotas are insufficient. | None |
| HSS.1003 |  | Protected servers cannot be ignored. | Disable protection and try again. |
| HSS.1004 |  | Failed to query the policy. | Check whether the parameter is correct. |
| HSS.1005 |  | Invalid policy. | Check whether the parameter is correct. |
| HSS.1006 |  | Failed to send requests to the agent. | Contact technical support. |
| HSS.1007 |  | The agent is offline. | Start the agent. |
| HSS.1008 |  | Failed to query server information. | Check whether the parameter is correct. |
| HSS.1009 |  | Failed to save WTP information. | Contact technical support. |
| HSS.1010 |  | Failed to update protected directory information. | Contact technical support. |
| HSS.1011 |  | Failed to convert the time format. | Check whether the parameter is correct. |
| HSS.1012 |  | The added period overlaps with an existing one. | Check whether the parameter is correct. |
| HSS.1013 |  | Failed to add an unprotected time period. | Check whether the parameter is correct. |
| HSS.1014 |  | Failed to add the description of the unprotected time period. | Check whether the parameter is correct. |
| HSS.1015 |  | Failed to add the privileged process. | Contact technical support. |
| HSS.1016 |  | Failed to set the unprotected period. | Contact technical support. |
| HSS.1017 |  | Failed to load security reports. | Check whether the parameter is correct. |
| HSS.1018 |  | Invalid file information. | Check whether the parameter is correct. |
| HSS.1019 |  | Failed to load server groups. | Check whether the parameter is correct. |
| HSS.1020 |  | The policy group name already exists. | Change the name. |
| HSS.1021 |  | Failed to load policy groups. | Check whether the parameter is correct. |
| HSS.1022 |  | Invalid policy group settings. | Check whether the parameter is correct. |
| HSS.1023 |  | Invalid policy group name. | Change the name. |
| HSS.1024 |  | Failed to query the application process whitelist. | Check whether the parameter is correct. |
| HSS.1025 |  | The server group name already exists. | Change the name. |
| HSS.1026 |  | Failed to scan container private image vulnerabilities. | Contact technical support. |
| HSS.1027 |  | Failed to call CBR. HTTP connection timed out. | Contact technical support. |
| HSS.1028 |  | Failed to call CBR. Token authentication failed. | Contact technical support. |
| HSS.1029 |  | Failed to query the default backup policy. | Check whether the parameter is correct. |
| HSS.1030 |  | Failed to query the security check result. | Check whether the parameter is correct. |
| HSS.1031 |  | Duplicate security report name. | Change the name. |
| HSS.1032 |  | A policy in use cannot be deleted. | Disable protection and try again. |
| HSS.1033 |  | The protection policy name already exists. | Change the name. |
| HSS.1034 |  | Failed to add the protection policy. Up to 20 policies allowed. | None |
| HSS.1035 |  | Only letters, numbers, commas (,), periods, spaces, hyphens(-) and underscores(_) are allowed. | Modify the input according to the error message. |
| HSS.1036 |  | Unsupported operation. | None |
| HSS.1037 |  | Unsupported edition. | Change to another edition. |
| HSS.1038 |  | The edition does not support this operation. | Change to another edition. |
| HSS.1039 |  | Insufficient permission for modifying vulnerability scan policies. | Check user permissions. |
| HSS.1040 |  | Failed to query container information. | Check whether the parameter is correct. |
| HSS.1041 |  | Failed to query cluster asset information. | Check whether the parameter is correct. |
| HSS.1042 |  | Failed to deliver the container firewall policy. | Contact technical support. |
| HSS.1043 |  | The synchronization task already exists. Please wait. | None |
| HSS.1044 |  | The export task already exists. Please wait. | None |
| HSS.1045 |  | The export task does not exist. | Check whether the parameter is correct. |
| HSS.1046 |  | The exported file does not exist. | Check whether the parameter is correct. |
| HSS.1047 |  | Not all whitelist policy processes are confirmed. | On the Application Process Control page, select a whitelist policy and manually mark the trust status of processes. |
| HSS.1048 |  | The vulnerabilities added to the whitelist exceed 500. | None |
| HSS.1049 |  | The servers added to the whitelist exceed 2,000. | None |
| HSS.1050 |  | The agent is not updated. | Upgrade the agent. |
| HSS.1051 |  | A scan task is being performed on the selected server. | None |
| HSS.1052 |  | The selected server has been associated with another custom antivirus policy. | None |
| HSS.1053 |  | The number of login blacklist items has reached 50. Delete unnecessary whitelist IP addresses. | Rectify the fault according to the error message. |
| HSS.1054 |  | Due to security reasons, your account has been restricted from purchasing certain pay-per-use cloud service resources according to the User Agreement. If you have any questions, contact customer service. | Rectify the fault according to the error message. |
| HSS.1055 |  | Insufficient account balance. Top up your account. | Top up your account. |
| HSS.1056 |  | The number of vulnerabilities to be handled exceeds the upper limit. Please handle them in multiple batches. | Rectify the fault according to the error message. |
| HSS.1057 |  | Do not select servers that cannot be scanned (servers with abnormal agents or editions lower than professional). | Rectify the fault according to the error message. |
| HSS.1058 |  | The honeypot port policy does not exist. | Check whether the parameter is correct. |
| HSS.1059 |  | No vulnerabilities can be handled. Check whether the agent status, protection edition, and system version support vulnerability handling. | Rectify the fault according to the error message. |
| HSS.1060 |  | No servers available for vulnerability scan. Check whether the agent status, protection edition, and vulnerability type support manual scan. | Rectify the fault according to the error message. |
| HSS.1061 |  | Up to 50 policies can be created for a workload. | None |
| HSS.1062 |  | A workload can be associated with up to five security groups. | None |
| HSS.1063 |  | The logo size exceeds the upper limit. | None |
| HSS.1064 |  | Incorrect logo type. | None |
| HSS.1065 |  | Invalid sensitive file filtering path. | Check whether the parameter is correct. |
| HSS.1066 |  | Failed to obtain the multi-cloud cluster deployment template. | Contact technical support. |
| HSS.1067 |  | Cluster logs not collected. | Check whether the parameter is correct. |
| HSS.1068 |  | Operation too frequent. Wait for 2 minutes and synchronize again. | Try again later. |
| HSS.1069 |  | The number of whitelisted trustworthy processes is 0. Start learning again and then enable protection. | Rectify the fault according to the error message. |
| HSS.1070 |  | Pay-per-use antivirus scan is not enabled. | Enable pay-per-use virus scan. |
| HSS.1071 |  | The number of clusters has reached the upper limit. | None |
| HSS.1072 |  | Incorrect file type. | None |
| HSS.1073 |  | Failed to query event information. | Check whether the parameter is correct. |
| HSS.1079 |  | Failed to save the CCE integrated protection configuration. | Check whether the parameter is correct. |
| HSS.1080 |  | The number of connected image repositories exceeds the upper limit. | None |
| HSS.2001 |  | Cluster certificate expired. | Rectify the fault according to the error message. |
| HSS.9101 |  | The service is currently busy: Request frequent. | Please wait a few minutes and try again, or check back later. |
| HSS.9102 |  | The service is currently busy: Insufficient thread. | Please wait a few minutes and try again, or check back later. |
| HSS.9103 |  | The service is currently busy: Failed to access the Wise operation API. | Please wait a few minutes and try again, or check back later. |
| HSS.9104 |  | The service is currently busy: Insufficient task pool. | Please wait a few minutes and try again, or check back later. |
| HSS.9105 |  | The service is currently busy: Agent event frequent. | Please wait a few minutes and try again, or check back later. |
| HSS.9201 |  | Internal system error: URL format error. | Contact technical support. |
| HSS.9202 |  | Internal system error: License already exists error. | Contact technical support. |
| HSS.9203 |  | Internal system error: The used control item in license is not exist. | Contact technical support. |
| HSS.9204 |  | Internal system error: The control item in new license is not enough. | Contact technical support. |
| HSS.9205 |  | Internal system error: The excess value of the newly imported control items is less than the current usage. | Contact technical support. |
| HSS.9206 |  | Internal system error: Change license error. | Contact technical support. |
| HSS.9207 |  | Internal system error: Find license info error. | Contact technical support. |
| HSS.9208 |  | Internal system error: Parse license error. | Contact technical support. |
| HSS.9209 |  | Internal system error: Check order info error. | Contact technical support. |
| HSS.9210 |  | Internal system error: Callback resource info error. | Contact technical support. |
| HSS.9211 |  | Internal system error: Parse string to json error. | Contact technical support. |
| HSS.0022 |  | Failed to access the EVS API. | Contact technical support. |
| HSS.1074 |  | Current license expired on 0. The grace period is 1 day. | The current application has expired. Import a new license. |
| HSS.1075 |  | Total HSS quota allowed by the current license: 0; Additional HSS quota allowed: 1. | Your HSS applications have exceeded the quota. Import a new license. |
| HSS.1076 |  | No license is imported or the current license does not support this mode. | Import a new license and try again. |
| HSS.1077 |  | The trial period (60 days) has expired. | Please apply for a license. |
| HSS.1078 |  | A maximum of 0 servers can be protected in the trial period. | Please buy HSS quotas. |
| HSS.1081 |  | The registry already exists. | None |
| HSS.1082 |  | Batch RASP policy update can only be performed on servers using the same OS. | Please ensure the OS is consistent. |
| HSS.1083 |  | The number of policy group exceeds the upper limit. | Please delete unnecessary policy groups. |
| HSS.1084 |  | Restricted users cannot enable pay-per-use protection. | Please confirm if it is a restricted user. |
| HSS.1085 |  | Users who have not completed real-name authentication cannot enable pay-per-use protection. | Please complete real-name authentication first. |
| HSS.1086 |  | Whitelist items exceed the upper limit. | Please delete non-essential whitelists. |
| HSS.1087 |  | Synchronizing confirmation results of the application process whitelist. | Please check back later. |
| HSS.1088 |  | The default policy group cannot be deployed. | Please deploy custom policy groups. |
| HSS.1089 |  | Duplicate name. | Please modify the sandbox name. |
| HSS.1090 |  | Too many sandboxes. Expand your storage capacity. | Please expand capacity in a timely manner. |
| HSS.1091 |  | Too many probes. Expand your storage capacity. | Please expand capacity in a timely manner. |
| HSS.1092 |  | Server OS version too early. | Please upgrade the Server OS. |
| HSS.1097 |  | Non baseline policy groups cannot be replicated. | Please ensure that the baseline policy group is being replicated. |
| HSS.1098 |  | Baseline policy group name already exists. | Please change the policy group name. |
| HSS.1099 |  | The number of baseline policy groups cannot exceed 3000. | Please delete the unnecessary baseline policy group. |
| HSS.1100 |  | A single host cannot be associated with more than 5 baseline policy groups. | Please delete the unused policy group associated with the host. |
| HSS.1101 |  | The number of baselines whitelisted for a single tenant in the baseline whitelist has exceeded the specification limit. | Please expand capacity in a timely manner. |
| HSS.1102 |  | The number of hosts whitelisted for a single baseline in the baseline whitelist for a single tenant has exceeded the specification limit. | lease expand capacity in a timely manner. |
| HSS.1103 |  | The selected clusters and risk items are being scanned. You do not need to scan them again. | Please do not scan repeatedly. |
| HSS.1104 |  | The current number of backup hosts is 0. | None |
| HSS.1105 |  | Some hosts do not exist. | None |
| HSS.1106 |  | The number of host associated with the check rule item are in the process of verifying or fixing is 0. | None |

