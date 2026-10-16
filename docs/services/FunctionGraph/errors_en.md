# FunctionGraph (FunctionGraph) Error Codes

This file is the model error code table for all operations of the service FunctionGraph. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| FSS.0400 |  | Invalid parameter. | Check the parameters in the body of the request |
| FSS.1001 |  | Invalid query parameter. | Check query parameters |
| FSS.1002 |  | Invalid function name. | Check function name |
| FSS.1003 |  | Invalid function handler. | Check function handler |
| FSS.1004 |  | Invalid Package (function app). | Check function package  (function app). |
| FSS.1005 |  | Invalid runtime. | Check runtime |
| FSS.1006 |  | Invalid function code entry mode. | Check function code entry mode. |
| FSS.1007 |  | Invalid function memory. | Check function memory |
| FSS.1008 |  | Invalid function timeout. | Check function timeout |
| FSS.1009 |  | Invalid function UserData. | Check function UserData. |
| FSS.1010 |  | Invalid URL. | Check URL |
| FSS.1011 |  | Invalid function code. | Check function code. |
| FSS.1012 |  | The function code must be configured. | Check function code |
| FSS.1013 |  | Invalid file type. | Check file type. |
| FSS.1014 |  | Invalid function alias. |  Check function alias. |
| FSS.1015 |  | Invalid function version. | Check function version. |
| FSS.1016 |  | The function cannot be published because no changes have been made since last publication. | Confirm that the function have been  changed  since last publication. |
| FSS.1017 |  | The number of items in the UserData field exceeds the maximum allowed limit (20). | Check the number of items in the UserData field |
| FSS.1018 |  | The total size of the UserData field exceeds the maximum allowed limit (2 KB). | Check the total size of the UserData field  |
| FSS.1019 |  | The description exceeds the maximum allowed limit. | Check the description |
| FSS.1022 |  | Only one YAML file is allowed. | Confirm if there is only one YAMLfile |
| FSS.1023 |  | The imported file is too large. | Check the size of the imported file |
| FSS.1024 |  | Invalid dependency. | Check dependency. |
| FSS.1025 |  | Invalid YAML file. | Check the YAML file. |
| FSS.1026 |  | Invalid Concurrency. | Check the Concurrency |
| FSS.1027 |  | Invalid packageName (app name). | Check the  packageName (app name). |
| FSS.1028 |  | The app cannot be deleted because it contains functions. | Check  if app  contains functions before delete it . |
| FSS.1029 |  | The default app cannot be deleted. | The default app cannot be deleted. |
| FSS.1031 |  | The dependency already exists. | Check if the dependency exists. |
| FSS.1032 |  | Invalid dependency type. | Check dependency type. |
| FSS.1034 |  | Invalid image URL. | Check image URL. |
| FSS.1035 |  | The image does not exist. | Check if the image exists |
| FSS.1036 |  | The VPC does not exist. | Check if VPC exists |
| FSS.1037 |  | No subnet matches the specified ID. | Check if the subnet exists |
| FSS.1038 |  | The file system configuration already exists in the function. | Check if the file system configuration is duplicated |
| FSS.1039 |  | The mounting path is invalid. | Check the mounting path |
| FSS.1058 |  | The app name and function name cannot be the same in the YAML file. | Check if the app name and function name in YAML file are duplicated |
| FSS.1074 |  | The event field is invalid. | Check the event field |
| FSS.1075 |  | The value of UserId or GroupId must be a non-zero integer from -1 to 65534. | Check the value of UserId or GroupId |
| FSS.1076 |  | The number of reserved instances exceeds the maximum allowed limit. | Check the number of reserved instances  |
| FSS.1077 |  | The code and configurations of the function cannot be updated because the function has at least one reserved instance. | Check if the function has at least one reserved instance. |
| FSS.1091 |  | The additional version is invalid. | Check the additional version |
| FSS.1092 |  | The weight of the additional version is invalid. | Check the weight of the additional version |
| FSS.1093 |  | The major version and the additional version cannot be the same. | Check the major version and the additional version |
| FSS.1101 |  | Invalid trigger type. | Check the trigger type. |
| FSS.1102 |  | Invalid SMN trigger parameters. | Check SMN trigger parameters. |
| FSS.1103 |  | Invalid DMS trigger parameters. | Check DMS trigger parameters. |
| FSS.1104 |  | Invalid DIS trigger parameters. | Check DIS trigger parameters. |
| FSS.1106 |  | Invalid OBS trigger parameters. | Check OBS trigger parameters. |
| FSS.1107 |  | Invalid APIG trigger parameters. | Check APIG trigger parameters. |
| FSS.1109 |  | Invalid timer trigger parameters. | Check  timer trigger parameters. |
| FSS.1110 |  | Invalid LTS trigger parameters. | Check  LTS trigger parameters. |
| FSS.1112 |  | Invalid Kafka trigger parameters. | Check  Kafka  trigger parameters. |
| FSS.1113 |  | The username and password must be specified because Kafka SASL_SSL is enabled. | If kakfa opens the SASL_SSL protocol, check whether the corresponding user name and password are set |
| FSS.1114 |  | The subnet of the function must be the same as that of the Kafka instance. | Check whether the subnet of the function is  the same as that of the Kafka instance. |
| FSS.1116 |  | Kafka instance configuration error. Please check the username and password. | check the username and password of Kafka instance |
| FSS.1117 |  | Failed to query messages from the Kafka instance. | Check Kafka instance. |
| FSS.1164 |  | Invalid DDS trigger parameters. | Check DDS trigger parameters  |
| FSS.1172 |  | The database or collection does not exist. | Check the database or collection |
| FSS.1173 |  | DDS DB instance configuration error. Please contact DDS R&D personnel. | Contact the DDS developer |
| FSS.1301 |  | The CTS trigger does not exist. | Check CTS trigger. |
| FSS.1303 |  | Access denied due to insufficient permissions. | Check if authorized |
| FSS.1304 |  | The CTS service failed to process the request. | Contact CTS developers |
| FSS.1305 |  | Invalid CTS trigger parameters. | Check CTS trigger parameters. |
| FSS.1306 |  | The number of triggers exceeds the maximum allowed limit. | Check if the number of triggers exceeds the maximum allowed limit. |
| FSS.1307 |  | The trigger name already exists. | Check if the trigger name is duplicate |
| FSS.1308 |  | The operation resource does not exist. | Check if the operation  resource exists |
| FSS.1309 |  | Invalid function URN. | Check functionUrn |
| FSS.1310 |  | Unauthorized user. | Check permissions |
| FSS.1311 |  | Unauthorized access. | Check if the CTS service is activated |
| FSS.1312 |  | The notification name must be specified. | Check the notification name  |
| FSS.1313 |  | The number of operation resources has reached the maximum allowed limit. | Check if the number of operation resources has reached the maximum allowed limit. |
| FSS.1314 |  | The operation resource must be specified. | Check if the operation resource is specified. |
| FSS.1316 |  | The resource operation has already been selected. | Check if the resource operation has already been selected. |
| FSS.1317 |  | The trigger name is too long. | Check the length of the trigger name |
| FSS.1318 |  | Invalid trigger operation. | Check trigger operation. |
| FSS.1404 |  | Invalid function initializer. | Check function initializer. |
| FSS.1405 |  | Invalid initialization timeout. | Check  initialization timeout. |
| FSS.0401 |  | Unauthorized access. | Check user permissions. |
| FSS.1118 |  | Access denied. | Check whitelist configuration |
| FSS.0403 |  | Forbidden | Check user operation permissions |
| FSS.1040 |  | The selected Xrole does not have permissions to mount the resources. | Check if the selected Xrole  has  permissions to mount the resources. |
| FSS.1041 |  | The number of functions exceeds the maximum allowed limit. | Check if the number of functions exceeds the maximum allowed limit. |
| FSS.1042 |  | The total code size of functions exceeds the maximum allowed limit（20G）. | Check if the total code size of functions exceeds the maximum allowed limit（20G）. |
| FSS.1043 |  | The number of aliases exceeds the maximum allowed limit. | Check if the number of aliases exceeds the maximum allowed limit. |
| FSS.1044 |  | The number of apps exceeds the maximum allowed limit (400). | Check if the number of apps exceeds the maximum allowed limit (400). |
| FSS.1045 |  | The number of dependencies exceeds the maximum allowed limit. | Check if the number of dependencies exceeds the maximum allowed limit. |
| FSS.1046 |  | The dependency is inaccessible. | Check if the dependency is inaccessible. |
| FSS.1047 |  | The number of bound VPCs exceeds the maximum limit allowed for a tenant. | Check if the number of bound VPCs exceeds the maximum limit allowed for a tenant. |
| FSS.1048 |  | The number of bound VPCs exceeds the maximum limit allowed for a project. | Check if the number of bound VPCs exceeds the maximum limit allowed for a project. |
| FSS.1049 |  | The number of file systems mounted to the function exceeds the maximum allowed limit (5). | Check if the number of file systems mounted to the function exceeds the maximum allowed limit (5). |
| FSS.1068 |  | The number of events configured for the function exceeds the maximum allowed limit. | Check if the number of events configured for the function exceeds the maximum allowed limit. |
| FSS.1069 |  | The size of EventData exceeds 4 KB. | Check if the size of EventData exceeds 4 KB. |
| FSS.1073 |  | The function event already exists. | Check if the function event already exists. |
| FSS.1094 |  | The version cannot be deleted because it has been used as the additional version of an alias. | Check if The version has been used as the additional version of an alias. |
| FSS.1096 |  | The file sharing protocol of the mounted resource is not NFS. | Check if the file sharing protocol of the mounted resource is not NFS. |
| FSS.1108 |  | The bucket configuration of the current trigger conflicts with that of an existing OBS trigger. | Check if the bucket configuration of the current trigger conflicts with that of an existing OBS trigger. |
| FSS.1121 |  | Forbidden | Check if the corresponding DMS delegate is configured |
| FSS.1122 |  | Forbidden | Check if there is a DIS delegate corresponding to the configuration |
| FSS.1123 |  | The number of pull triggers exceeds the maximum allowed limit. | Check if the number of pull triggers exceeds the maximum allowed limit. |
| FSS.1124 |  | The number of APIs exceeds the maximum allowed limit. | Check if the number of APIs exceeds the maximum allowed limit. |
| FSS.1125 |  | Forbidden | Check whether the corresponding LTS delegate is configured |
| FSS.1126 |  | You do not have permissions to call the API. | Check if you have permissions to call the API. |
| FSS.1127 |  | The EPS user does not have permissions to call the API. | Check permissions |
| FSS.1154 |  | Aliases of a function bound with triggers cannot be deleted. | Before deleting the function alias, delete the trigger under it |
| FSS.0404 |  | The specified resource was not found. | Check if the specified resource exists |
| FSS.1050 |  | The mounted resource cannot be found. | Check if the mounted resource exists |
| FSS.1051 |  | The function does not exist. | Check if the function exists |
| FSS.1052 |  | The version does not exist. | Check if the version does not exist. |
| FSS.1053 |  | The alias does not exist. | Check if the alias  exists |
| FSS.1054 |  | The function app does not exist in OBS. | Check if the function app exists in OBS. |
| FSS.1055 |  | The app does not exist in obs. | Check if the specified app exists in OBS |
| FSS.1056 |  | The dependency does not exist. | Check if the dependency exists. |
| FSS.1057 |  | The function name does not exist in the YAML file. | Check if the function name exists in the YAML file. |
| FSS.1059 |  | The function template does not exist. | Check if the function template  exists.  |
| FSS.1060 |  | The event template cannot be found. | Check if the event template exists. |
| FSS.1070 |  | The event cannot be found. | Check if the event exists. |
| FSS.1111 |  | The Kafka resource cannot be found. | Check if The Kafka resource  exists. |
| FSS.1130 |  | The DIS stream does not exist. | Check if The DIS stream exists. |
| FSS.1131 |  | The trigger does not exist. | Check if the trigger exists. |
| FSS.1132 |  | The SMN trigger does not exist. View the SMN console. | Check if the SMN trigger exists. |
| FSS.1133 |  | The DMS trigger does not exist. | Check if the DMS trigger exists. |
| FSS.1134 |  | The DIS trigger does not exist. | Check if the DIS trigger  exists. |
| FSS.1135 |  | The DMS queue does not exist. | Check if the DMS queue exists. |
| FSS.1136 |  | The OBS trigger does not exist. | Check if the OBS trigger exists. |
| FSS.1137 |  | Invalid trigger type. | Check if the trigger type is legal |
| FSS.1138 |  | The APIG trigger does not exist. | Check if the APIG trigger exists. |
| FSS.1139 |  | The DMS consumer group does not exist. | Check if the DMS consumer group exists. |
| FSS.1140 |  | The timer trigger does not exist. | Check the timer trigger exists. |
| FSS.1160 |  | The LTS trigger does not exist. | Check if the LTS trigger exists. |
| FSS.1161 |  | The LTS topic does not exist. | Check if the LTS topic exists. |
| FSS.1163 |  | The DDS trigger cannot be found. | Check if the DDS trigger exists. |
| FSS.1171 |  | The SMN topic does not exist. Create it on the SMN console. | Check the SMN topic exists.  |
| FSS.1174 |  | The Kafka trigger does not exist. | Check the Kafka trigger  exists. |
| FSS.0406 |  | Not acceptable. | Check the request body  |
| FSS.1151 |  | The OBS bucket is in a different region. | Replace OBS bucket |
| FSS.0408 |  | Request timeout. | Check the network |
| FSS.0409 |  | The specified resource already exists. | Check if resources are created repeatedly |
| FSS.1061 |  | The function already exists. | Check if the function is created repeatedly |
| FSS.1062 |  | The version already exists. | Check if the function version is created repeatedly |
| FSS.1063 |  | The alias already exists. | Check if the function version alias is created repeatedly |
| FSS.1064 |  | The app already exists. | Check if the function application is created repeatedly |
| FSS.1065 |  | The dependency already exists. | Check if the dependency package is created repeatedly |
| FSS.1066 |  | The version is already in use by another alias. | Check if the version number is occupied |
| FSS.1067 |  | The function template already exists. | Check if the function template is created repeatedly |
| FSS.1141 |  | The SMN trigger already exists. | Check if SMN trigger is created repeatedly |
| FSS.1142 |  | The DMS trigger already exists. | Check if the DMS trigger is created repeatedly |
| FSS.1143 |  | The DIS trigger already exists. | Check if DIS trigger is created repeatedly |
| FSS.1145 |  | The OBS trigger already exists. | Check if OBS trigger is created repeatedly |
| FSS.1146 |  | The APIG trigger already exists. | Check if APIG trigger is created repeatedly |
| FSS.1147 |  | The request path already exists. | check if the request path exists. |
| FSS.1148 |  | The timer trigger already exists. | Check if the timer trigger exists. |
| FSS.1149 |  | The LTS trigger already exists. | Check if the LTS trigger exists. |
| FSS.1150 |  | The Kafka trigger already exists. | Check if the Kafka trigger exists. |
| FSS.1166 |  | The DDS trigger already exists. | Check if the DDS trigger exists. |
| FSS.0410 |  | The specified resource does not exist. | Check if  the specified resource exists. |
| FSS.1033 |  | The dependency is currently in use. | Before deleting dependent packages, please check whether they are used |
| FSS.1090 |  | The subnet is not in the ACTIVE state. | Check if the subnet is in the ACTIVE state. |
| FSS.1095 |  | The mounted resource is not ready. | Ready to mount resources |
| FSS.1153 |  | The triggering conditions have not been met. | Check trigger conditions  |
| FSS.0413 |  | The request body is too large. | Check the request body |
| FSS.1071 |  | The size of the code package to be uploaded exceeds the maximum allowed limit (50 MB). | Check if the size of the code package to be uploaded exceeds the maximum allowed limit (50 MB). |
| FSS.1072 |  | The size of the inline code exceeds the maximum allowed limit (10 KB). | Check if the size of the inline code exceeds the maximum allowed limit (10 KB). |
| FSS.1201 |  | The request body is too large. | Check the request body |
| FSS.0424 |  | Invalid dependency. | Check if the dependency is valid |
| FSS.0426 |  | An upgrade is required. | Contact developer |
| FSS.1152 |  | The selected bucket cannot be used to create a trigger. | Contact developer |
| FSS.0428 |  | The preconditions have not been met. | Check the preconditions  |
| FSS.0429 |  | Too many requests. | Too many requests, try again later |
| FSS.0500 |  | Internal server error. | Temporary service exception, service internal call error, try again later |
| FSS.1162 |  | The operation cannot take effect immediately due to service exception. | Contact developer |
| FSS.1202 |  | The response body or callback body is invalid because they do not contain any status code. | Contact developer |
| FSS.1302 |  | Failed to save the data. | Try again later or contact the developer |
| FSS.1315 |  | The CTS service is unavailable. | Contact CTS  developer |
| FSS.0502 |  | Bad gateway. | Contact developer |
| FSS.1319 |  | Invalid trigger name. | Change trigger name |
| FSS.0503 |  | Service unavailable. | Contact developer |
| FSS.1115 |  | The network is unreachable. | Check the network |
| FSS.1169 |  | The network is unreachable. | Check the network |
| FSS.1170 |  | Authentication error. | Check DDS configuration |
| FSS.1401 |  | Failed to obtain the image information. | Check the configuration for obtaining the image |
| FSS.1402 |  | Failed to pull the image to create a container. | Check image address |
| FSS.1403 |  | Failed to pull the image to delete a container. | Check image address |
| FSS.0504 |  | Gateway timeout. | Check the network |
| FSS.4204 |  | The user bootstrap script syntax is incorrect. | Check the bootstrap |
| FSS.4205 |  | runtime memory limit exceeded. | Check the memory footprint of the function code and the configured memory size limit |
| FSS.4202 |  | runtime bootstrap not found. | Check whether the bootstrap script file path is correctly configured |
| FSS.4026 |  | instanceName is not exist. | Check that the stateful instance name has been created successfully |
| FSS.4004 |  | the return value of the function exceeds the maximum allowed limit. | Check that the size of the function return content exceeds the platform limit (6M). |
| FSS.4027 |  | cannot be created repeatedly instanceID. | Check that the function repeatedly creates a stateful instance with the same stateful instance name. |
| FSS.4203 |  | runtime process is exited. | Check whether the bootstrap script exits abnormally. |
| FSS.4206 |  | failed to mount volumes for function. | Check whether the disk information (such as paths) used in the code is consistent with the configuration information. If the fault persists, contact technical support engineers. |
| FSS.4207 |  | disk uages exceed limit. | Check that the function code is not overusing disk storage. If the fault persists, contact technical support engineers. |
| FSS.1206 |  | Failed to convert result for apig. | Check APIG back or contact the developer. |
| FSS.4010 |  | invoke timed out. | Check the reason for function timeout and the configured timeout period. |
| FSS.4021 |  | trigger request of this tenant is limited at this frontend instance. | Contact technical support engineers. |
| FSS.4140 |  | the size of request body is beyond maximum body size. | Check whether the function request body size exceeds the limit. If the problem persists, contact technical support engineers. |
| FSS.4002 |  | The user function failed to run. | Check your own code according to the error information. |
| FSS.4024 |  | function metadata is not found. | Check whether the function to be called is deleted or contact technical support engineers. |
| FSS.4014 |  | reading the storeObject timeout.Use larger memory. | Increases the memory size of a function. |
| FSS.4201 |  | function initialization failed. | Check the initialization function code. |
| FSS.4025 |  | can not create a state using a stateless function. | Check whether the function is stateful. |
| FSS.4001 |  | function entry cannot be found. | Check that the function execution entry is the same as the function entry for uploading the code. |
| FSS.4208 |  | function invocation canceled. | The user invoked the request cancellation interface. |
| FSS.4011 |  | Initialization function execution times out. | Please check why the function initialization times out. |
| FSS.1086 |  | The function async invocation configuration does not exist. | Please check the function asynchronous configuration. |
| FSS.1221 |  | The lts log has been enabled. | Please check whether the LTS log has been enabled. |
| FSS.1128 |  | Failed to list the enterprise projects for which you have permission. | Check your fine-grained permissions for enterprise projects. |
| FSS.1021 |  | Failed to create the service-linked agency. | Check the permissions of the service-linked agency. |
| FSS.4006 |  | function name has no service ID. | Check whether serviceID is configured for the function. |
| FSS.4007 |  | function result is invalid. | Check the function code according to the error message. |
| FSS.4005 |  | state is undefined. | Check the status information. |
| FSS.4008 |  | response body size %d exceeds the limit of %d. | Check the return value of the function request. |
| FSS.4009 |  | function initialization exception. | Check the code logic of the init function. |
| FSS.4020 |  | runtime dir xxx is forbidden. | Check whether the user code is in the chmod /home/snuser and /opt/function/runtime directories. |
| FSS.4013 |  | failed to check auth of the request. | Check the function authentication information. |
| FSS.4003 |  | state content is too large. | Check the status information. |
| FSS.4012 |  | load function timed out after %s. | Check whether the OBS downloads the code package successfully and contact related O&M personnel. |
| FSS.1601 |  | Invalid swr image param. | Check the SWR image parameters. |
| FSS.1081 |  | Invalid function async invoke config. | Check the asynchronous configuration parameters. |
| FSS.1406 |  | Invalid heartbeat handler. | Check the heartbeat handler. |
| FSS.1407 |  | Invalid restore hook handler. | Check the restore hook configuration. |
| FSS.1020 |  | Failed to validate XRole. | Check the xrole parameter in the request body. |
| FSS.1441 |  | The dependency has versions, can not update or delete. | Check whether the dependency package has a version. |
| FSS.1204 |  | Failed to get response from functionAccessor. | Contact the developers. |
| FSS.1426 |  | This release[{version}] has reserved instances configured. | Check whether a scaling policy is configured for the version corresponding to the target alias. |
| FSS.1429 |  | Function concurrent invocation requests exceeds max value, please increase the max instances num or max concurrency per instance. | Increase the maximum number of function instances or the number of concurrent instances and try again. |
| FSS.1440 |  | Specified dependency version is used by X functions, please delete the function or the relation at first. | Check whether the dependency package version is in use. |
| FSS.4218 |  | The function fails to be started for multiple times. | Check the function code. |
| FSS.1501 |  | The delegate not exist. | Please check the xrole parameter in the request body. |
| FSS.1417 |  | Invalid APIG Exclusive trigger parameters. | Please check the APIG Exclusive trigger parameters in the request body. |

