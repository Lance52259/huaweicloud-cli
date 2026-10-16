# Workspace (Workspace) Error Codes

This file is the model error code table for all operations of the service Workspace. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| WKS.0035 |  | The enterprise ID has been used. | Please change company ID |
| WKS.00000038 |  | The REST service port to be accessed is invalid. | Please replace the service port with the correct one. |
| WKS.00000039 |  | Failed to authenticate the IAM user. | Please contact your system administrator. |
| WKS.0570 |  | The token role does not have the permission to perform this operation. | Please contact your system administrator. |
| WKS.00000040 |  | File is not exist. | Check whether the file path or file name is correct. |
| WKS.0012 |  | The user is not authorized. | Please contact your system administrator. |
| WKS.00000001 |  | Common query internal info failed. | Please contact your system administrator. |
| WKS.00000002 |  | The tenant is not allowed to apply for services in the current state. | The tenant is not allowed to apply for services in the current state. |
| WKS.00000003 |  | Failed to obtain database information. | Click Cancel Service and Apply Now again. |
| WKS.00000004 |  | Failed to obtain the management node IP address. | Click Cancel Service and Apply Now again. |
| WKS.00000005 |  | Failed to obtain the system disk type. | Click Cancel Service and Apply Now again. |
| WKS.00000006 |  | Failed to apply for service due to abnormal resources. | Click Cancel Service and Apply Now again. |
| WKS.00000007 |  | Failed to obtain the network segment information about the management node. | Click Cancel Service, change the subnet network segment, and re-apply. |
| WKS.00000008 |  | Task query timed out. | Click Retry or Cancel Service, and then Apply Now again. |
| WKS.00000009 |  | Failed to create the vAG management node. | Click Retry or Cancel Service, and then Apply Now again. |
| WKS.00000010 |  | There are ongoing tasks. | Please wait for the task to stop and try again |
| WKS.00000012 |  | Failed to obtain task information. | Please contact your system administrator. |
| WKS.00000013 |  | Failed to obtain information about internal tokens. | Click Retry or Cancel Service, and then Apply Now again. |
| WKS.00000014 |  | Failed to clear tenant data. | Please contact your system administrator. |
| WKS.00000015 |  | Failed to invoke IMS interface. | Please contact your system administrator. |
| WKS.00000016 |  | Failed to invoke WKSITA interface. | Please contact your system administrator. |
| WKS.00000017 |  | Failed to delete the tenant information in WKSDesktopsController. | Please contact your system administrator. |
| WKS.00000018 |  | Failed to invoke ELB interface. | Please contact your system administrator. |
| WKS.00000019 |  | Failed to invoke VPCEP interface. | Please contact your system administrator. |
| WKS.00000020 |  | Failed to invoke EIP interface. | Please contact your system administrator. |
| WKS.00000021 |  | Failed to query agent information. | Please contact your system administrator. |
| WKS.00000022 |  | Failed to config agent. | Please contact your system administrator. |
| WKS.00000023 |  | Failed to install agent. | Please contact your system administrator. |
| WKS.00000024 |  | Failed to obtain the resource tenant token. | Please contact your system administrator. |
| WKS.00000025 |  | The service status does not allow task retry. | Please wait for account opening success or failure and try again |
| WKS.00000027 |  | The domain type is invalid. | Please confirm that the AD domain has been configured |
| WKS.00000028 |  | Internal task operation error (an internal error of task framework). | Please check whether the task time is set to Never trigger. |
| WKS.00000029 |  | Failed to create the task because the interval is less than or equal to 0. | The interval is less than or equal to 0. |
| WKS.00000030 |  | Failed to invoke WKSDesktopsController interface. | Please contact your system administrator. |
| WKS.00000031 |  | Failed to invoke WKSDesktopsManager interface. | Please contact your system administrator. |
| WKS.00000032 |  | The third-party password data is not configured. | Please configure third-party password data first |
| WKS.00000033 |  | The configuration item values are incorrect. | Please check the input value and try again. |
| WKS.00000034 |  | The Configuration Name already exists. | Please replace with a different configuration name |
| WKS.00000035 |  | The configuration is being called by another component. | Ensure that it is not used and try again. |
| WKS.00000036 |  | The button 'Whether to Enable Third-party SSO' cannot be toggled on because no third-party SSO data is available. | Please configure third-party single sign-on data |
| WKS.00000037 |  | The value can not contain the special characters: <>. | Please enter a drive path without '<>' |
| WKS.00000041 |  | Cache error or parameter configuration error. | Please contact your system administrator. |
| WKS.00000042 |  | Apollo error or parameter configuration error. | Please contact your system administrator. |
| WKS.00000043 |  | Failed to invoke WKSOPS interface. | Please contact your system administrator. |
| WKS.00000061 |  | Failed to connect to Windows AD. | Check the following configurations:1. Whether the network connectivity between the LiteAS and Windows AD is normal.2. Whether the domain name, domain administrator account, and password are correct.3. Whether the time of the LiteAS is synchronized with that of Windows AD. |
| WKS.00000062 |  | Enter a standard auth URL. | For example, https://cc.idp4.idsmanager.com/oauth/authorize. |
| WKS.00000063 |  | The AD domain information already exists. | Please contact your system administrator. |
| WKS.00000064 |  | Enter a standard token URL. | For example, https://cc.idp4.idsmanager.com/oauth/token. |
| WKS.00000065 |  | Enter a standard redirect URL. | For example, https://10.23.126.80:8080/servlet/AuthenServlet. |
| WKS.00000066 |  | Invalid user information template. | Pay attention to the check or fill in the information by referring to the online help. |
| WKS.00000067 |  | Invalid screen unlocking template. | Pay attention to the check or fill in the information by referring to the online help. |
| WKS.00000068 |  | The format of the parameters entered through the interface is invalid. | Pay attention to the check or fill in the information by referring to the online help. |
| WKS.00000069 |  | Invalid user synchronization template. | Pay attention to the check or fill in the information by referring to the online help. |
| WKS.0003 |  | Database error or parameter configuration error. | Please try again after opening service |
| WKS.0005 |  | Failed to invoke ECS interface. | Please try again after opening service |
| WKS.0009 |  | Failed to authenticate user information. | Please try again after opening service |
| WKS.0010 |  | No resources in the system. | Please try again after opening service |
| WKS.0008 |  | Failed to invoke the SMN interface. | Please contact the administrator |
| WKS.00170101 |  | The password complexity is insufficient. | Change the password again to improve the password complexity. |
| WKS.00170102 |  | The password is the same as the historical password. | Please redefine the password to ensure that the password is different from the history. |
| WKS.00170103 |  | The password contains the user name. | Modify the password so that the password does not contain the user name. |
| WKS.0020 |  | Failed to invoke query subnets interface. | Please contact the administrator |
| WKS.0163 |  | Failed to export the XML file. | Check the error and contact the administrator. |
| WKS.0164 |  | Failed to import the XML file. | Check the file for specific errors and contact the administrator. |
| WKS.0165 |  | Multiple policy groups with the same name exist in the file | Change the policy group name in the file. |
| WKS.0300 |  | Get customer product info fail. | Please contact the administrator |
| WKS.0301 |  | Product package info error. | Please check product package info |
| WKS.0401 |  | The desktop cannot be modified because it is not started. | Please check desktop status |
| WKS.0406 |  | The desktop cannot be modified because it is being started, stopped, or restarted. | Please check desktop status |
| WKS.0503 |  | Rest project id invalid. | Please check parameter |
| WKS.0505 |  | Invalid parameter action. | Please contact the administrator |
| WKS.0506 |  | Request parameters cannot contain offset or limit. | Please check parameter |
| WKS.0508 |  | The value of offset cannot be smaller than 0. | Please check parameter |
| WKS.0509 |  | The value of limit must be greater than 0 and smaller than 1000. | Please check parameter |
| WKS.0560 |  | The value of matches cannot be left empty. | Please check parameter |
| WKS.0563 |  | The number of tag keys cannot be 0 or greater than 10. | Please check parameter |
| WKS.0564 |  | Invalid tag. | Please check parameter |
| WKS.0565 |  | Duplicate tag keys. | Please check parameter |
| WKS.0566 |  | A maximum of 10 tags can be added to each desktop. | Please check parameter |
| WKS.0011 |  | This operation is not allowed because the service has not been enabled for the tenant. | Please check service status |
| WKS.0403 |  | The desktop failed to be deleted and cannot be modified. | Please check desktop status |
| WKS.0407 |  | This operation cannot be performed because disks are being added. | Please check desktop status |
| WKS.00170107 |  | The enterprise ID is not exists. | Check whether the enterprise ID is correct. |
| WKS.0569 |  | The tag key does not exist. | Please check parameter |
| WKS.00170108 |  | Reset user's password failed. | Please contact the administrator |
| WKS.00170112 |  | This migration is not complete. | Wait until the migration is complete. |
| WKS.0208 |  | Failed to apply the service environment preparation status. Click Retry or Cancel to re-register the user. | Please contact the administrator |
| WKS.00010109 |  |  |  |
| WKS.00010110 |  |  |  |
| WKS.00010306 |  |  |  |
| WKS.0106 |  |  |  |
| WKS.0402 |  |  |  |
| WKS.0404 |  |  |  |
| WKS.0405 |  |  |  |
| WKS.0417 |  |  |  |
| WKS.0000 |  |  |  |
| WKS.0001 |  |  |  |
| WKS.00010000 |  |  |  |
| WKS.00010013 |  |  |  |
| WKS.00010037 |  |  |  |
| WKS.00010139 |  |  |  |
| WKS.0006 |  |  |  |
| WKS.0418 |  |  |  |
| WKS.0426 |  |  |  |
| WKS.0568 |  |  |  |
| WKS.0631 |  |  |  |
| WKS.00010025 |  |  |  |
| WKS.5100 |  |  |  |
| WKS.00010024 |  |  |  |
| WKS.00010033 |  |  |  |
| WKS.00010031 |  |  |  |
| WKS.00010032 |  |  |  |
| WKS.00010100 |  |  |  |
| WKS.00010101 |  |  |  |
| WKS.00010102 |  |  |  |
| WKS.00010103 |  |  |  |
| WKS.00010104 |  |  |  |
| WKS.00010105 |  |  |  |
| WKS.00010107 |  |  |  |
| WKS.00010108 |  |  |  |
| WKS.0016 |  |  |  |
| WKS.00010115 |  |  |  |
| WKS.00010116 |  |  |  |
| WKS.00010001 |  |  |  |
| WKS.00010003 |  |  |  |
| WKS.00010010 |  |  |  |
| WKS.00010011 |  |  |  |
| WKS.00010020 |  |  |  |
| WKS.00010028 |  |  |  |
| WKS.00010029 |  |  |  |
| WKS.00010030 |  |  |  |
| WKS.00010039 |  |  |  |
| WKS.00010043 |  | This migration is not complete. | Waiting for the migration to complete |
| WKS.00010119 |  |  |  |
| WKS.00010137 |  |  |  |
| WKS.00010200 |  |  |  |
| WKS.00010201 |  |  |  |
| WKS.00010202 |  |  |  |
| WKS.00010302 |  |  |  |
| WKS.00010320 |  |  |  |
| WKS.0002 |  |  |  |
| WKS.0004 |  |  |  |
| WKS.0014 |  |  |  |
| WKS.0018 |  |  |  |
| WKS.0126 |  |  |  |
| WKS.0221 |  |  |  |
| WKS.0224 |  |  |  |
| WKS.0923 |  |  |  |

