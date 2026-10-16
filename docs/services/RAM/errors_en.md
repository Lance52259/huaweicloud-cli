# RAM (RAM) Error Codes

This file is the model error code table for all operations of the service RAM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| RAM.1001 |  | Invalid account ID or token. | Check whether the account ID is correct. |
| RAM.1002 |  | Invalid account ID. | Check whether the account ID is correct. |
| RAM.1003 |  | Invalid token. | Contact technical support. |
| RAM.1004 |  | Invalid account ID. | Check whether the account ID of the principal is correct. |
| RAM.1005 |  | Resource owner not allowed to act as principal. | Check whether the principal is correctly configured. |
| RAM.1006 |  | Duplicate principals. | Delete the duplicate principals. |
| RAM.1007 |  | Duplicate URNs of shared resources. | Delete the duplicate URNs. |
| RAM.1008 |  | No permissions for the shared resource. | Check whether the RAM permission has been granted to the IAM user. |
| RAM.1009 |  | No permissions for the shared resource. | Grant the permissions to access the shared resource. |
| RAM.1010 |  | Account ID and URN mismatched. | Check whether the account ID matches the URN. |
| RAM.1011 |  | Maximum quota exceeded. | Check the request parameters. |
| RAM.1012 |  | Maximum quota exceeded. | Check the request parameters. |
| RAM.1013 |  | Sharing with Organizations not enabled. | Enable sharing with Organizations. |
| RAM.1014 |  | Invalid cross-organization sharing. | Check whether the account of the principal belongs to another organization. |
| RAM.1015 |  | Invalid cross-organization sharing. | Check whether the account of the principal belongs to another organization. |
| RAM.1016 |  | Invalid cross-organization sharing. | Check whether the account of the principal belongs to another organization. |
| RAM.1017 |  | Invalid ID of a resource share. | Check whether the ID of the resource share is correct. |
| RAM.1018 |  | Invalid ID of the permission to access the shared resources. | Check whether the permission ID is correct. |
| RAM.1019 |  | The tenant has not applied for OBT. | Apply for OBT first. |
| RAM.1020 |  | Failed to get project information. | Check whether the account ID is correct. |
| RAM.1021 |  | Failed to obtain domain information. | Contact technical support. |
| RAM.1022 |  | Principal not found. | Check whether the principal is correctly configured. |
| RAM.1023 |  | Invalid principal. | Check whether the principal is correctly configured. |
| RAM.1024 |  | Invalid URN of the shared resources. | Check whether the URN is correct. |
| RAM.1025 |  | Failed to check the SSL certificate. | Contact technical support. |
| RAM.1026 |  | Failed to query the restricted list. | Contact technical support. |
| RAM.1027 |  | Failed to query the frozen list. | Contact technical support. |
| RAM.1028 |  | Request error. | Contact technical support. |
| RAM.1029 |  | The current operation has been restricted. | Check whether the account is restricted. |
| RAM.1030 |  | The current operation has been frozen. | Check whether the account is frozen. |
| RAM.1031 |  | Failed to verify the request header. | Contact technical support. |
| RAM.1032 |  | Incorrect quota type. | Check whether the quota type is correct. |
| RAM.1033 |  | The job fails to be executed. | Contact technical support. |
| RAM.1034 |  | Failed to obtain a lock. | Contact technical support |
| RAM.1035 |  | Request error. | Contact technical support. |
| RAM.1036 |  | Request error. | Contact technical support. |
| RAM.1037 |  | Request error. | Contact technical support. |
| RAM.1101 |  | Resource share not activated. | Check the status of the resource share. |
| RAM.1102 |  | Resource already associated. | Check whether the resource has been already associated with another resource share. |
| RAM.1103 |  | No permissions or multiple permissions for the resource share. | Check whether the permissions are configured correctly for the resource share. |
| RAM.1104 |  | The HTTP request header is invalid. | Check whether the HTTP request header is valid. |
| RAM.1105 |  | The UserProfile parameter in the HTTP request header is invalid. | Check whether the UserProfile parameter in the HTTP request header is valid. |
| RAM.1106 |  | Failed to obtain domain tags. | Contact technical support. |
| RAM.1107 |  | Failed to obtain the token of the OP account. | Contact technical support. |
| RAM.1108 |  | Cross-site resource sharing is not supported. | Check whether the resource owner and principals register with the same site. |
| RAM.1109 |  | Resource sharing between OP accounts and other accounts is not supported. | Check whether the resource owner and principals are using accounts of the same type. |
| RAM.1110 |  | Resource sharing between internal customer accounts and external customer accounts is not supported. | Check whether the resource owner and principals are using accounts of the same type. |
| RAM.1201 |  | Request parameters left blank. | Check the request parameters. |
| RAM.1202 |  | Same principal already associated. | Check whether the same principal is associated with multiple resource shares. |
| RAM.1203 |  | Resource already associated. | Check whether the same resource is associated with multiple resource shares. |
| RAM.1204 |  | Resource share not activated. | Contact technical support. |
| RAM.1205 |  | Failed to obtain the organization ID. | Check whether the account ID is correct. |
| RAM.1206 |  | Failed to obtain the upper-level organization. | Check whether the account ID is correct. |
| RAM.1207 |  | Disassociation not allowed for the resource or principal not in your organization or that does not exist. | Check whether the principal or resource is correctly configured. |
| RAM.1208 |  | Disassociation not allowed for the principal in your organization. | Check whether the principal belongs to your organization. |
| RAM.1209 |  | Failed to obtain the organization path of the tenant. | Contact technical support. |
| RAM.1301 |  | Resource share not activated. | Contact technical support. |
| RAM.1302 |  | Permission already associated with to the shared resource. | Check the request parameters. |
| RAM.1303 |  | Failed to disassociate the permission from the in-use shared resource. | Stop using the shared resource and then disassociate the permission from the shared resource. |
| RAM.1701 |  | Abnormal status of the resource sharing invitation. | Check whether the status of the resource sharing invitation is correct. |
| RAM.1702 |  | Invalid resource sharing invitation. | Check whether the resource sharing invitation has expired. |
| RAM.1801 |  | Account ID not being the management account. | Contact the organization administrator. Only the management account can perform this operation. |
| RAM.1802 |  | Incorrect organization information. | Check whether organization information is correct. |
| RAM.1803 |  | Sharing with Organizations not enabled by the management account. | Contact the organization administrator to use the management account to enable sharing with Organizations. |
| RAM.1804 |  | Sharing with Organizations not supported by RAM. | Contact technical support. |
| RAM.1901 |  | Sharing with Organizations not supported by RAM. | Contact technical support. |
| RAM.1902 |  | The tag key is in duplicate. | Check whether the tag key is in duplicate. |
| RAM.1903 |  | The tag value is in duplicate. | Check whether the tag value is in duplicate. |
| RAM.1904 |  | Failed to check the resource tag. | Contact technical support. |
| RAM.1905 |  | The tag policy does not allow the specified value for the following tag key. | Check whether the tag complies with the tag policy. |

