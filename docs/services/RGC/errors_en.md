# RGC (RGC) Error Codes

This file is the model error code table for all operations of the service RGC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| RGC.1000 |  | An error occurred when invoking an antecedent service. | An error occurred when invoking an antecedent service. |
| RGC.1001 |  | Failed to check whether an IAM Identity Center instance is enabled. | Try again later. |
| RGC.1002 |  | Failed to register a region. | Try again later. |
| RGC.1003 |  | Failed to enable the IAM Identity Center. | Try again later. |
| RGC.1004 |  | Failed to obtain a list of the regions with an IAM Identity Center instance enabled. | Try again later. |
| RGC.1005 |  | The selected home region is different from the region registered with IAM Identity Center. | Select another region as the home region. |
| RGC.1006 |  | Failed to create an IAM Identity Center instance. | Try again later. |
| RGC.1007 |  | The IAM Identity Center instance is unavailable. | Try again later. |
| RGC.1008 |  | Failed to create a permission. | Try again later. |
| RGC.1009 |  | Failed to create a user. | Try again later. |
| RGC.1010 |  | Failed to obtain the IAM Identity Center status. | Try again later. |
| RGC.1011 |  | Failed to create a permission set in the IAM Identity Center instance. | Try again later. |
| RGC.1012 |  | Failed to attach a system-defined policy to a permission set. | Try again later. |
| RGC.1013 |  | Failed to assign permissions to the account. | Try again later. |
| RGC.1014 |  | Failed to obtain the creation status of account assignment. | Try again later. |
| RGC.1015 |  | Failed to add users to a user group. | Try again later. |
| RGC.1016 |  | Failed to create a user group. | Try again later. |
| RGC.1017 |  | Failed to create an IAM Identity Center user. | Try again later. |
| RGC.1018 |  | Failed to query the project information. | Try again later. |
| RGC.1019 |  | No permissions. | Check your permissions. |
| RGC.1021 |  | Failed to create an agency. | Try again later. |
| RGC.1022 |  | Failed to switch the agency. | Try again later. |
| RGC.1024 |  | Failed to create the service-linked agency. | Try again later. |
| RGC.1028 |  | The current account is not the management account. | Check whether the account is the management account. |
| RGC.1029 |  | The OU has been created but is in the create-ou-failed state. | Contact technical support. |
| RGC.1032 |  | Failed to enable a trusted service. | Try again later. |
| RGC.1033 |  | The Organizations service is not enabled. | Enable the Organizations service. |
| RGC.1034 |  | Invalid token request header. | Ensure that authorization request header is valid. |
| RGC.1035 |  | HTTP request header not found. | Check whether the HTTP request header exists. |
| RGC.1036 |  | Invalid proof request header. | Ensure that proof request header is valid. |
| RGC.1037 |  | Failed to obtain the credential. | Contact technical support. |
| RGC.1038 |  | Failed to query the permission list. | Contact technical support. |
| RGC.1039 |  | Failed to create a baseline user group. | Contact technical support. |
| RGC.1040 |  | Failed to retrieve users. | Contact technical support. |
| RGC.1041 |  | Failed to query user details. | Contact technical support. |
| RGC.1042 |  | Failed to query compliance information. | Contact technical support. |
| RGC.1043 |  | Failed to query the list of compliance rules for resource aggregators. | Contact technical support. |
| RGC.1044 |  | Failed to query the list of resource aggregators. | Contact technical support. |
| RGC.1045 |  | Failed to request for a list of user groups. | Contact technical support. |
| RGC.1046 |  | The IAM Identity Center user already exists, but the username is different from the reserved username. | Check whether the username is correct and ensure that it is the same as the reserved username. |
| RGC.1049 |  | Failed to create an account. | Try again later. |
| RGC.1050 |  | Request error. Related resources are not found. | Check whether the resources are available. |
| RGC.1052 |  | The parent OU is not registered. | Check whether the parent OU has been registered. |
| RGC.1053 |  | The current OU is not empty. | Check whether there are child OUs or member accounts nested under the current OU. |
| RGC.1054 |  | The current account is not managed. | Check whether the current account is managed. |
| RGC.1055 |  | The current OU is not registered. | Check whether the current OU has been registered. |
| RGC.1056 |  | Failed to switch to the member account identity. | Contact technical support. |
| RGC.1057 |  | OU not found. | Check whether the OU has been registered. |
| RGC.1058 |  | Governance policy not found. | Check whether the governance policy exists. |
| RGC.1059 |  | The requested governance policy is not enabled for the OU. | Only enabled governance policies can be disabled. |
| RGC.1060 |  | Governance policies cannot be enabled for or disabled from the root and foundational OUs. | Do not enable or disable governance policies for the root and foundational OUs. |
| RGC.1062 |  | Governance policies cannot be enabled or disabled for unregistered OUs. | Ensure that the OUs for which you want to enable or disable governance policies have been registered. |
| RGC.1063 |  | Operation not allowed for the organization. The top OU is not registered successfully. | Check the OU. |
| RGC.1065 |  | Operation in progress. Try again later. | Try again later. |
| RGC.1067 |  | Landing zone has not been set up. | Set up the landing zone. |
| RGC.1068 |  | The selected home region is invalid. | Check whether the home region is available. |
| RGC.1069 |  | The bucket policy is empty. | Contact technical support. |
| RGC.1070 |  | Failed to request for the OBS service. | Try again later. |
| RGC.1071 |  | Failed to invoke OBS. | Contact technical support. |
| RGC.1072 |  | Failed to request for the Organizations service. | Contact technical support. |
| RGC.1073 |  | Failed to query the list of accounts in an OU. | Try again later. |
| RGC.1074 |  | Failed to invoke RFS to delete stackSet instances. | Check whether RFS is running properly and whether stackSet instances are normal. |
| RGC.1075 |  | The baseline governance policy cannot be enabled or disabled. | Do not enable or disable the baseline governance policy. |
| RGC.1076 |  | Operation not allowed. The governance policy status is abnormal. | Ensure that the governance policy is in the correct state, and then try again later. |
| RGC.1078 |  | The management account cannot be used as a core account. | Ensure that the management account is not used as a core account. |
| RGC.1079 |  | Failed to move an account. | Contact technical support. |
| RGC.1080 |  | The root and foundational OUs cannot be deleted or deregistered. | Do not delete or deregister the root and foundational OUs. |
| RGC.1081 |  | The parent OU cannot be the foundational OU. | Do not use the foundational OU as a parent OU. |
| RGC.1083 |  | Failed to create the account because the OU type is incorrect. | Check the OU type. |
| RGC.1084 |  | Failed to create the account because the account status is not supported. | Check whether the account is being managed. |
| RGC.1085 |  | The account already exists or is not managed by RGC. | Check whether the account is managed by RGC. |
| RGC.1086 |  | Fixed parameters cannot be modified. | Do not modify fixed parameters. |
| RGC.1087 |  | Parameters cannot be changed after the landing zone is set up. | Do not modify the parameters once the landing zone is set up. |
| RGC.1088 |  | The OU ID and account ID cannot be used as search criteria at the same time. | Use either the OU ID or the account ID for query. |
| RGC.1089 |  | Account not found. | Check whether the account exists. |
| RGC.1090 |  | Failed to assign permissions to the IAM Identity Center user. | Contact technical support. |
| RGC.1091 |  | Failed to create or deploy resources. | Go to RFS for details. |
| RGC.1092 |  | Failed to invoke RFS to deploy stackSet instances. | Ensure that RFS is working properly or stackSet instances are normal, and then try again. |
| RGC.1093 |  | Failed to invoke RFS to create stackSet instances. | Ensure that RFS is working properly or stackSet instances are normal, and then try again. |
| RGC.1094 |  | Failed to invoke RFS to create stackSet. | Ensure that RFS is working properly or stackSet is normal, and then try again. |
| RGC.1095 |  | The user already exists, but the user details cannot be queried. | Try again later. |
| RGC.1096 |  | The account already exists, but the email address is different from the one you configured. | Ensure that the email address of the account is the same as the one you configured. |
| RGC.1097 |  | User information not found. | Contact technical support. |
| RGC.1098 |  | The account is not a custom account and cannot be unmanaged. | Check whether the account is a custom account. |
| RGC.1099 |  | Failed to invoke PAP APIs. | Try again later. |
| RGC.1100 |  | The account has been managed by RGC. | Check whether the account is correct. |
| RGC.1102 |  | The account already exists, but the parent OU ID is different from the one you configured. | Ensure that the parent OU of the account is the same as the one you configured. |
| RGC.1104 |  | Account creation timed out. | Try again later. |
| RGC.1105 |  | Failed to query the parent OU for the account. | Check whether the account information is correct. |
| RGC.1106 |  | An error occurred when querying the status of the created account. | Ensure that the organization account is being created or the Organizations service is working properly, and then try again. |
| RGC.1107 |  | The IAM Identity Center administrator was not found. | Check whether the account information is correct. |
| RGC.1108 |  | Failed to query the governance policy details. The governance policy was not found. | Check whether the governance policy ID is correct. |
| RGC.1109 |  | Failed to query the bucket policy. The bucket policy was not found. | Try again later. |
| RGC.1110 |  | The account did not apply for RGC OBT. | Apply for RGC OBT. |
| RGC.1111 |  | The HTTP request header was not found. | Try again later. |
| RGC.1112 |  | Failed to obtain the user configuration file. | Try again later. |
| RGC.1113 |  | Failed to obtain the PKI Token. | Contact technical support. |
| RGC.1114 |  | Failed to set up the landing zone because the mobile number is different from the one you specified. | Check your mobile number. |
| RGC.1115 |  | Mobile number required. | Check whether the mobile number specified for the foundational OU is valid. |
| RGC.1116 |  | Empty PKI Token. | Contact technical support. |
| RGC.1117 |  | Failed to query the policy. The policy was not found. | Check whether the policy name is correct. |
| RGC.1118 |  | Failed to query core account details because the account type is invalid. | Check whether the type of the core account is correct. |
| RGC.1119 |  | Failed to query the RFS template. | Contact technical support. |
| RGC.1120 |  | Failed to query the RFS stack set. | Contact technical support. |
| RGC.1200 |  | A conflict occurs during the landing zone setup. | Try again later. |
| RGC.1201 |  | The root OU and foundational OU cannot be registered. | Check whether the registered OU is available and check the OU type. |
| RGC.1202 |  | The current account is not a custom account. | Check the account type. |
| RGC.1203 |  | This operation is not allowed for the current account. | Check the account status. |
| RGC.1204 |  | This operation is not allowed for accounts in the current OU. | Check the OU status. |
| RGC.1205 |  | This operation is not allowed for the current OU. | Check the OU status. |
| RGC.1206 |  | The OU is already registered. | Call the API for re-registering the OU. |
| RGC.1207 |  | The parent OU cannot be the root OU. | Check the type of the parent OU. |
| RGC.1208 |  | The OU is managed by another management account. | Check the OU ID. |
| RGC.1209 |  | No landing zone is set up for the current account. | Check whether a landing zone is set up for the current account. |
| RGC.1210 |  | Failed to set up the landing zone. This operation is not supported currently. | Check whether a landing zone is set up for the current account. |
| RGC.1211 |  | Duplicate OU name. Enter a unique OU name. | Check whether the OU to be registered is correct. |
| RGC.1212 |  | Failed to invoke PAP to query permissions. | Contact technical support. |
| RGC.1213 |  | Failed to invoke PAP to create an agency. | Contact technical support. |
| RGC.1214 |  | Failed to invoke PAP to grant project permissions to the agency. | Contact technical support. |
| RGC.1217 |  | Failed to invoke IAM to list projects. | Contact technical support. |
| RGC.1218 |  | The current account is already managed. | Do not attempt to manage the account again. |
| RGC.1219 |  | time format or range error. | time format or range error. |
| RGC.1220 |  | Tags attached to the tenant not found. | Check whether the tenant ID is correct. |
| RGC.1221 |  | Tenants not found. | Check whether the tenant ID is correct. |
| RGC.1222 |  | Email address required. | Enter an email address. |
| RGC.1223 |  | Failed to create a custom policy. | Contact technical support. |
| RGC.1224 |  | The start time cannot be later than the end time. | Specify the correct time range. |
| RGC.1225 |  | There are account-related operations in progress under the OU. | Try again later. |
| RGC.1226 |  | OU not found. | Check the OU ID. |
| RGC.1227 |  | Account not found. | Check the account ID. |
| RGC.1228 |  | Failed to delete the stack instance. Go to the RFS console for details. | Contact technical support. |
| RGC.1229 |  | Failed to delete the stack set. Go to the RFS console for details. | Contact technical support. |
| RGC.1230 |  | Custom accounts are not supported. | Check the account type. |
| RGC.1231 |  | The foundational OU is required. | Check the OU type. |
| RGC.1232 |  | Two accounts required for the foundational OU. | Check the number of accounts. |
| RGC.1233 |  | Each landing zone needs two core accounts (an audit account and a log archive account). | Modify input parameters. |
| RGC.1234 |  | The names of core accounts must remain the same as before. | Modify input parameters. |
| RGC.1235 |  | An email address is required for the audit account. | Modify input parameters. |
| RGC.1236 |  | The account already exists, but the account name is missing. | Modify input parameters. |
| RGC.1237 |  | The OU name is required. | Enter a correct OU name. |
| RGC.1238 |  | Parent OU not found. | Check whether the parent OU exists. |
| RGC.1239 |  | The account already exists, but the account ID and the account name do not match. | Modify input parameters. |
| RGC.1240 |  | "RGCServiceExecutionAgency" not found. | Contact technical support. |
| RGC.1242 |  | Governance policy not found. | Contact technical support. |
| RGC.1243 |  | Governance policy not enabled. | Contact technical support. |
| RGC.1244 |  | Skip the creation of the core OU. Only existing accounts can be used. | Modify input parameters. |
| RGC.1245 |  | Operation not allowed. The SCP has been updated or deleted. | Contact technical support. |
| RGC.1246 |  | Duplicate SCP name. Delete the existing SCP and try again. | Check the SCP. |
| RGC.1247 |  | Operation not allowed. The core accounts have been disabled or deleted, or the core OU has been deleted. | Contact technical support. |
| RGC.1248 |  | Incorrect parameters. | Modify input parameters. |
| RGC.4003 |  | Authentication failed. | Authentication failed. |
| RGC.4004 |  | Duplicate name. Enter a unique OU name. | Modify input parameters. |
| RGC.4005 |  | The organizational unit of the same type already exists. | Modify input parameters. |
| RGC.4006 |  | Duplicate name. Enter a unique account name. | Modify input parameters. |
| RGC.4007 |  | Operation not allowed. The landing zone has already been set up. | Modify input parameters. |
| RGC.4008 |  | Email address not required. | Modify input parameters. |
| RGC.4009 |  | Mobile number not required. | Modify input parameters. |
| RGC.4012 |  | Both account id and ou id are empty. | Modify input parameters. |
| RGC.4013 |  | Neither account id or ou id is empty. | Modify input parameters. |
| RGC.4014 |  | The operation record cannot be found. | Contact technical support. |
| RGC.4015 |  | The home region must be the current region. | Modify input parameters. |
| RGC.4016 |  | Failed to obtain the project ID. Generate a project ID and try again. | Generate a project ID and try again. |
| RGC.4017 |  | The blueprint param of account cannot be empty. | Modify input parameters. |
| RGC.4018 |  | The account name must be different from the administrator's account name. | Modify input parameters. |
| RGC.4019 |  | The account already exists in RGC. | The account already exists in RGC. |
| RGC.4021 |  | create agency token error. | Contact technical support. |
| RGC.4022 |  | The method (either creating a new account or using an existing account) cannot be changed. | Modify input parameters. |
| RGC.4031 |  | Operation not allowed. Related operations have been performed. | Modify input parameters. |
| RGC.4032 |  | The policy {0} is not created by RGC, maybe you should consider to delete it. | Delete the governance policy and try again. |
| RGC.4033 |  | Operation not allowed. The previous operation failed. | Modify input parameters. |
| RGC.4034 |  | The {0} organization unit name is required. | Modify input parameters. |
| RGC.4035 |  | OU name not required. | Modify input parameters. |
| RGC.4036 |  | OBS bucket retention information required. | Modify input parameters. |
| RGC.4037 |  | OBS bucket retention information not required. | Modify input parameters. |
| RGC.4038 |  | IAM Identity Center information is required, such as identity_store_user_name or identity_store_email. | Modify input parameters. |
| RGC.4039 |  | IAM Identity Center information not required, such as identity_store_user_name and Identity_store_email. | Modify input parameters. |
| RGC.4040 |  | Bucket not found. | Modify input parameters. |
| RGC.4041 |  | Failed to verify the {0} OBS bucket, failure message: {1}. | Contact technical support. |
| RGC.4042 |  | Operation not allowed. The account has been frozen. | Contact technical support. |
| RGC.4043 |  | The operation is not allowed because the account is restricted. | Contact technical support. |
| RGC.4045 |  | Modifying template parameters not allowed. | Modify input parameters. |
| RGC.4046 |  | Account update not allowed for accounts in the current state. | Check the account status. |
| RGC.4047 |  | The {0} account has requested close account operation. You cannot do current operation. | Check the account status. |
| RGC.4048 |  | Additional OU parameters not required. | Modify input parameters. |
| RGC.4049 |  | Additional OU parameters not required. | Modify input parameters. |
| RGC.4050 |  | The {0} parameter cannot be changed because the related steps have been performed. | Modify input parameters. |
| RGC.4051 |  | Another region cannot be added. Related operations have been performed. | Modify input parameters. |
| RGC.4053 |  | The account already exists in RGC. It cannot be used for repairing. Change the account. | Modify input parameters. |
| RGC.4054 |  | Administrator account cannot be updated. Change the account. | Modify input parameters. |
| RGC.5003 |  | Operation not allowed for accounts in the current state. | Check the account status. |
| RGC.5004 |  | Operation not allowed for OUs in the current state. | Check the OU status. |
| RGC.5006 |  | The {0} config rule is in the {1} state and cannot be deleted. | Contact technical support. |
| RGC.5009 |  | Failed to process the account. | Contact technical support. |
| RGC.5010 |  | Failed to process the OU. | Contact technical support. |
| RGC.5013 |  | Failed to configure the OBS bucket policy. | Contact technical support. |
| RGC.5014 |  | Failed to create or unmanage some accounts under the OU. | Contact technical support. |
| RGC.5015 |  | Governance policy not found. | Contact technical support. |
| RGC.5016 |  | Governance policy not found. | Contact technical support. |
| RGC.5017 |  | Failed to set ACLs for the OBS bucket. | Contact technical support. |
| RGC.5018 |  | create agency credential error. | Contact technical support. |
| RGC.5021 |  | Failed to attach the policy to the agency. | Contact technical support. |
| RGC.5023 |  | Failed to obtain the preset template. | Contact technical support. |
| RGC.6001 |  | [RFS] An error occurred when listing stack instances. Go to the RFS console for details. | Contact technical support. |
| RGC.6002 |  | Failed to obtain template deploy params from RFS. | Contact technical support. |
| RGC.6003 |  | Failed to delete template from RFS. | Contact technical support. |
| RGC.6004 |  | [RFS]The stack delete failed, you can check detail at RFS view. | Contact technical support. |

