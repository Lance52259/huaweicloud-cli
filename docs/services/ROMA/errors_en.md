# ROMA (ROMA) Error Codes

This file is the model error code table for all operations of the service ROMA. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| APIC.7250 |  | Invalid query param | Use a valid query parameter. |
| APIC.9220 |  | Failed to update inbound access address of the instance | Contact technical support. |
| APIG.3707 |  | Only published APIs can be bound with plug-ins. | Publish the API and try again. |
| APIC.9221 |  | Inbound access address of the instance cannot be updated. | This operation is not supported. |
| APIG.2043 |  | Too many custom backends to take offline. | Reduce the number of custom backends. |
| APIG.3094 |  | Instance task does not exist. | Instance task is deleted or task ID is invalid. |
| APIG.2109 |  | Invalid certificate. SAN missing. | Generate a new certifcate that contains a SAN. |
| APIC.7251 |  | Invalid query param limit | Use a valid limit. |
| APIC.7252 |  | Invalid query param next_token | Use a valid next_token. |
| APIG.3149 |  | Too many MRS HBase data sources. | Do not perform this operation. |
| APIG.1149 |  | No permission for this instance task. | Use a token of the correct project. |
| APIC.7711 |  | Public inbound access is enabled for the instance. | Disable public inbound access and try again. |
| APIC.9218 |  | Create instance failed due to insufficient quota. | Increase the quota and try again. |
| APIC.9219 |  | Create instance failed due to insufficient resources. | Expand the resource capacity and try again. |
| APIG.2041 |  | Invalid microservice. | Change service_id to a valid microservice ID. |
| APIG.2042 |  | Invalid engine. | Change engine_id to a valid microservice engine ID. |
| APIG.1020 |  | Insufficient permissions. | Grant the read and write permissions to the user. |
| APIG.3330 |  | VPC already bound to a microservice. | Change vpc_channel_id to another ID not bound to any microservice. |
| APIG.2108 |  | Microservice unavailable. | Change service_id to the ID of an available microservice. |
| APIC.7709 |  | The egress eip has been opened | Close the egress eip, and try again |
| APIG.9013 |  | Synchronize CCMS data failed | Contact technical support. |
| APIG.3148 |  | Invalid certificate. Add one that expires before January 19, 2038 03:14:07 UTC.
 | Add one that expires before January 19, 2038 03:14:07 UTC. |
| APIC.7244 |  | Unsupported to update eip bandwidth | Do not perform this operation. |
| APIC.9206 |  | Failed to create the instance. | If resources are insufficient, expand resources. If the network is abnormal, check the network of the corresponding service and restore the network connectivity. |
| APIG.1000 |  | Failed to identify the user authentication information. Re-log in or try again later. | Access with a token. |
| APIG.1119 |  | No permissions to perform operations on this method. | Obtain the corresponding fine-grained permission first. |
| APIG.1120 |  | No permissions to create ELB channels. | The ELB channel to be operated must be under your own account. If the ELB channel is under another account, you must obtain the authorization first. |
| APIG.1201 |  | The resources belong to different tenants. | Ensure that the objects to be operated belong to the same tenant. |
| APIG.2000 |  | Incorrect request parameter {x}. | Modify the request parameter based on the returned cause. |
| APIG.2001 |  | Request parameter {x} must be specified. | Modify the request parameter based on the returned cause. |
| APIG.2002 |  | The value of parameter {x} is too small. | Modify the request parameter based on the returned cause. |
| APIG.2003 |  | The value of parameter {x} is too large. | Modify the request parameter based on the returned cause. |
| APIG.2004 |  | The value of parameter {x} is outside the allowable range. | Modify the request parameter based on the returned cause. |
| APIG.2005 |  | The parameter is too short. | Modify the request parameter based on the returned cause. |
| APIG.2006 |  | The parameter is too long. | Modify the request parameter based on the returned cause. |
| APIG.2007 |  | Invalid length. | Modify the request parameter based on the returned cause. |
| APIG.2008 |  | Only letters are allowed. | Modify the request parameter based on the returned cause. |
| APIG.2009 |  | Only digits are allowed. | Modify the request parameter based on the returned cause. |
| APIG.2010 |  | Only letters and digits are allowed. | Modify the request parameter based on the returned cause. |
| APIG.2011 |  | The setting of arameter {x} does not match the rule. | Modify the request parameter based on the returned cause. |
| APIG.2012 |  | The parameter matches an unexpected rule. | Modify the request parameter based on the returned cause. |
| APIG.2013 |  | Only letters, digits, hyphens (-), and underscores (_) are allowed. | Modify the request parameter based on the returned cause. |
| APIG.2014 |  | Invalid email address. | Modify the request parameter based on the returned cause. |
| APIG.2015 |  | Invalid IP address. | Modify the request parameter based on possible causes. |
| APIG.2016 |  | The characters are not encoded using Base 64. | Change the request parameter to a correct Base 64-encoded character string. |
| APIG.2017 |  | Invalid mobile number. | Modify the request parameter based on possible causes. |
| APIG.2018 |  | Invalid telephone number. | Modify the request parameter based on possible causes. |
| APIG.2019 |  | Invalid telephone or mobile number. | Modify the request parameter based on possible causes. |
| APIG.2020 |  | Invalid postal code. | Modify the request parameter based on possible causes. |
| APIG.2021 |  | The URL domain is not included in the IP address whitelist: {x}. | Modify the request parameter. |
| APIG.2022 |  | The URL domain is included in the IP address blacklist:  {x}. | Modify the request parameter. |
| APIG.2023 |  | URL domain CNAME resolution failed. | Register the CNAME resolution record of the domain name first. |
| APIG.2024 |  | Invalid URL domain. | Use a correct domain name. |
| APIG.2025 |  | Invalid backend port number. | Use a correct port number. |
| APIG.2026 |  | The request path parameters do not match the request URI. | Add the parameters contained in the request path to the request parameters. |
| APIG.2027 |  | The backend path parameters do not match the backend URI. | Add the parameters contained in the backend request path to backend parameters. |
| APIG.2028 |  | The backend parameters are not mapped to the request parameters. | Change the source in the backend parameter to a correct request parameter. |
| APIG.2030 |  | Bad request for debugging the API. | Use correct API debugging parameters. |
| APIG.2034 |  | The domain name has not been filed. File it first. | File the domain name first. |
| APIG.2035 |  | The ICP Filing System is busy. Please try again later. | Contact technical support engineers for assistance. |
| APIG.2037 |  | Plugin content invalid | Modify the plugin content. |
| APIG.2038 |  | Invalid cron expression | The cron expression is invalid. |
| APIG.2039 |  | Only boolean are allowed | Use a parameter of the Boolean type. |
| APIG.2101 |  | The certificate and private key do not match. | Use the matching certificate and private key. |
| APIG.2102 |  | The certificate has expired. | Use a certificate that has not expired. |
| APIG.2103 |  | The certificate common name does not match the domain name. | Ensure that the domain name in the certificate is the same as the user-defined domain name. |
| APIG.2104 |  | The certificate chain is not matched. | Place the server certificate at the beginning and the other certificates in sequence if a certificate chain contains multiple certificates. |
| APIG.2105 |  | Encrypted private keys are not supported. | Use an unencrypted private key. |
| APIG.2106 |  | Invalid certificate or private key. | Use a correct certificate and private key. |
| APIG.3141 |  | The number of API tasks exceeds the maximum allowed limit | Contact technical support engineers to increase the quota. |
| APIG.3145 |  | The number of member groups exceeds the maximum allowed limit | Contact technical support engineers to increase the quota. |
| APIG.3147 |  | The number of kafka log plugins exceeds the maximum allowed limit | Contact technical support engineers to increase the quota. |
| APIG.3201 |  | The API group name already exists. | Use another name. |
| APIG.3202 |  | The API name already exists. | Use another name. |
| APIG.3203 |  | The app name already exists. | Use another name. |
| APIG.3204 |  | The request throttling policy name already exists. | Use another name. |
| APIG.3205 |  | The environment name already exists. | Use another name. |
| APIG.3206 |  | The access control policy name already exists. | Use another name. |
| APIG.3207 |  | The signature key name already exists. | Use another name. |
| APIG.3208 |  | The VPC channel name already exists. | Use another name. |
| APIG.3209 |  | The parameter name already exists. | Use another name. |
| APIG.3210 |  | The backend policy name already exists. | Use another name. |
| APIG.3211 |  | The authorizer name already exists. | Use another name. |
| APIG.3212 |  | he identity source name already exists. | Use another name. |
| APIG.3213 |  | The API tag name already exists. | Use another name. |
| APIG.3215 |  | The backend API name already exists. | Use another name. |
| APIG.3216 |  | The response name already exists. | Use another name. |
| APIG.3301 |  | The API already exists. | Modify the API method and URL to avoid conflicts with other APIs. |
| APIG.3303 |  | The environment variable already exists. | Use another name. |
| APIG.3305 |  | The URL domain name already exists. | Check whether the domain name has already been used, or use another domain name. |
| APIG.3306 |  | The IP address already exists. | Check the IP addresses in the blacklist or whitelist, and delete duplicate ones. |
| APIG.3309 |  | The operation has already been performed. | Reduce concurrent operations or try again later. |
| APIG.3310 |  | The AppKey already exist. | Use another AppKey. |
| APIG.3311 |  | The AppCode already exists. | Use another AppCode. |
| APIG.3313 |  | The API Swagger file already exists. | Use another name. |
| APIG.3314 |  | The backend API already exists. | Modify the method and URL of the custom backend API to avoid conflicts with other APIs. |
| APIG.3315 |  | The returned object name already exists. | Use another name. |
| APIG.3316 |  | The API authorization relationship already exists. | Use other APIs or apps for authorization. |
| APIG.3317 |  | The sign binding relationship already exists | Check whether the signature key used by the custom backend is the same as that bound to the frontend API. |
| APIG.3318 |  | The plugin name already exists | Use another name. |
| APIG.3319 |  | The API task name already exists | Use another name. |
| APIG.3325 |  | The APP quota name already exists. | Use another name. |
| APIG.3326 |  | The vpc channel member already exists | Use another backend server. |
| APIG.3328 |  | The vpc channel member group already exists | Use another name. |
| APIG.3459 |  | The api group version not match. | Modify the version to match the group type. |
| APIG.3469 |  | All the members must bound to member group or not | Bind all servers of the load balance channel to the server group or unbind all the servers from the server group. |
| APIG.3471 |  | No permissions to perform operations on this type of VPC channel. | Do not perform this operation. |
| APIG.3472 |  | The instance has been used by another VPC. | Release the relationship with another VPC |
| APIG.3473 |  | The load balancer has already been bound to another endpoint service. | Do not perform this operation. |
| APIG.3474 |  | The API group ID in the URL does not match the API group to which the URL domain has been bound. | Change the group in the URL to the group bound to the domain name. |
| APIG.3475 |  | The API group ID in the URL does not match the API group to which the certificate has been bound. | Change the group in the URL to the group bound to the certificate. |
| APIG.3476 |  | The domain ID in the URL does not match the domain to which the certificate has been bound. | Change the domain name in the URL to the domain name bound to the certificate. |
| APIG.3477 |  | The authorizer type and API do not match. | Use the correct custom authorizer type. |
| APIG.3479 |  | No permissions to perform opreations on this ROMA integration application. | Modify the resources to belong to the same application. |
| APIG.3489 |  | The data source type is not supported. | Use the correct data source type. |
| APIG.3494 |  | The backend of API is livedata and cannot change. | Cancel the custom backend deployment, and try again after modification. |
| APIG.3499 |  | The API task logs cannot be queried when the API task status is init | Please start the API task first then query the API task logs. |
| APIG.3600 |  | Json or Yaml format error. | Check whether the file to be imported is a YAML or JSON file and whether the file format is correct. Note: This error is also reported when an Excel file is imported. |
| APIG.3601 |  | The Swagger file version must be 2.0. | Use a Swagger file of the 2.0 version. |
| APIG.3602 |  | Syntax error in the Swagger file. | Check the error in the Swagger file. |
| APIG.3603 |  | The Swagger file content is too long. | Reduce the Swagger file size. |
| APIG.3604 |  | Syntax error in the imported assets file. | Check the asset file format. |
| APIG.3605 |  | The number of assets exceeds the maximum allowed limit. | Reduce the number of assets. |
| APIG.3606 |  | Asset version transfer failed. | Change the mapping between asset versions and asset formats. |
| APIG.3607 |  | Valid external dependencies for assets fail. | Try again or contact technical support engineers to check whether the data plane synchronization is abnormal. |
| APIG.3608 |  | Cannot edit APIs in the API Designer. | Try other APIs. |
| APIG.3610 |  | When the backend uses the load balance channel, the number of retry count cannot exceed the number of available backend servers in the load balance channel | Change the number of retry times to a value less than the number of available backend servers of the load balance channel. |
| APIC.7100 |  | Token missing. | Access with a token. |
| APIC.7101 |  | Token expired. | Obtain a token again for access. |
| APIC.7102 |  | Incorrect token or token resolution failure. | Contact technical support engineers to check whether the token encryption/decryption setting is abnormal. |
| APIC.7103 |  | Token contains no project information. | Use the project information to obtain the token. |
| APIC.7104 |  | Token contains no project information. | Use the tenant project information to obtain the token. |
| APIC.7105 |  | Token contains no user information. | Use the user information to obtain the token. |
| APIC.7107 |  | Token contains no role information. | Use the role information to obtain the token. |
| APIG.1001 |  | The token has expired. | Obtain a token again for access. |
| APIG.1002 |  | Incorrect token or token resolution failed. | Use a correct token to access the system. |
| APIG.1003 |  | The token does not contain project information. | Access using a token containing project information. |
| APIG.1005 |  | No permissions to request this method. | Access using a token that contains the required permissions. |
| APIG.1009 |  | The token does not contain user information. | Access using a token containing user information. |
| APIG.1010 |  | PDP server connection failed. | Contact technical support engineers to view the management plane logs and check whether connection of the IAM fine-grained authentication server is abnormal. |
| APIG.1011 |  | You can request resources only after you complete real-name authentication. | Complete real-name authentication first. |
| APIG.1012 |  | Your account balance is insufficient. Top up your account. | Top up your account first. |
| APIG.1013 |  | Your account has been frozen. Some functions become unavailable. | Unfreeze your account first. |
| APIG.1144 |  | No permissions to perform operations on this API task | The scheduled task to be operated must be under your own account. If the task is under another account, you must obtain the authorization first. |
| APIG.1300 |  | No permissions to perform operations on this project | Use a token for the correct project. |
| APIG.3497 |  | The ROMA APP to which the API task belongs cannot be changed | Do not perform this operation. |
| APIG.3498 |  | The API task cannot be operated when the API task status is started | Stop the scheduled task and try again. |
| APIG.3700 |  | The API task status is started and does not need to be started again | Stop the scheduled task and try again. |
| APIG.3701 |  | The API task status is init or stopped and does not need to be stopped again | Start the scheduled task and try again. |
| APIC.7106 |  | No permissions to request for the method. | Access using a token that contains the required permissions. |
| APIC.7108 |  | Account frozen. No permissions to request the POST method. | Unfreeze the account first. |
| APIC.7109 |  | Account restricted. No permissions to request the POST method. | Cancel restrictions on the account first. |
| APIC.7110 |  | Readonly account. No permissions to request any method except GET. | Contact the account administrator to configure other permissions. |
| APIC.7111 |  | Token not belong to the project in URI. | Use a correct token to access the system. |
| APIC.7130 |  | No permissions for operating the instance | Use the correct project ID. |
| APIG.1101 |  | No permissions to perform operations on this API group. | The API group to be operated must be under your own account. If the API group is under another account, you must obtain the authorization first. |
| APIG.1102 |  | No permissions to perform operations on this API. | The API to be operated must be under your own account. If the API is under another account, you must obtain the authorization first. |
| APIG.1103 |  | No permissions to perform operations on this environment. | The environment to be operated must be under your own account. If the environment is under another account, you must obtain the authorization first. |
| APIG.1104 |  | No permissions to perform operations on this app. | The application to be operated must be under your own account. If the application is under another account, you must obtain the authorization first. |
| APIG.1105 |  | No permissions to perform operations on this request throttling policy. | The request throttling policy to be operated must be under your own account. If the request throttling policy is under another account, you must obtain the authorization first. |
| APIG.1106 |  | No permissions to perform operations on this access control policy. | The access control policy to be operated must be under your own account. If the access control policy is under another account, you must obtain the authorization first. |
| APIG.1109 |  | No permissions to perform operations on this app authorization record. | The app authorization to be operated must be under your own account. If the app authorization is under another account, you must obtain the authorization first. |
| APIG.1110 |  | No permissions to perform operations on this environment variable. | The environment variable to be operated must be under your own account. If the environment variable is under another account, you must obtain the authorization first. |
| APIG.1112 |  | No permissions to perform operations on this signature key. | The signature key to be operated must be under your own account. If the signature key is under another account, you must obtain the authorization first. |
| APIG.1113 |  | No permissions to perform operations on this VPC channel. | The VPC channel to be operated must be under your own account. If the VPC channel is under another account, you must obtain the authorization first. |
| APIG.1115 |  | No permissions to perform operations on this certificate. | The certificate to be operated must be under your own account. If the certificate is under another account, you must obtain the authorization first. |
| APIG.1136 |  | No permissions to perform operations on this instance. | Check whether you are using the ID of the project to which the instance belongs. |
| APIG.1137 |  | No permissions to perform operations on this authorizer | The custom authorizer to be operated must be under your own account. If the custom authorizer is under another account, you must obtain the authorization first. |
| APIG.1138 |  | No permissions to perform operations on this data source. | The data source to be operated must be under your own account. If the data source is under another account, you must obtain the authorization first. |
| APIG.1139 |  | No permissions to perform operations on this livedata API. | The backend API to be operated must be under your own account. If the backend API is under another account, you must obtain the authorization first. |
| APIG.1140 |  | No permissions to perform operations on this feature. | The feature to be operated must be under your own account. If the feature is under another account, you must obtain the authorization first. |
| APIG.1141 |  | No permissions to perform operations on this ROMA integration application. | Use the primary account or the sub-user who creates the ROMA integration application to grant corresponding permissions to the sub-user who needs to access the integration application. |
| APIG.1142 |  | No permissions to perform operations on this client quota | Use the administrator account to perform operations on the client quota. |
| APIG.1143 |  | No permissions to perform operations on this plugin | The plugin to be operated must be under your own account. If the plugin is under another account, you must obtain the authorization first. |
| APIG.1200 |  | No permissions to perform operations on this API Swagger file. | The API Swagger file to be operated must be under your own account. If the API Swagger file is under another account, you must obtain the authorization first. |
| APIG.3066 |  | The roma auth tunnel does not exist. | Check whether the green channel authorization type is correct. |
| APIG.3100 |  | The number of resources exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3101 |  | The number of API groups exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3102 |  | The number of APIs exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3103 |  | The number of apps exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3104 |  | The number of environments exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3105 |  | The number of signature keys exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3106 |  | The number of variables exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3107 |  | The number of request throttling policies exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3108 |  | The number of domain names exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3109 |  | The number of VPC channels exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3110 |  | The number of instances exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3111 |  | The number of parameters in req_params exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3112 |  | The number of access control policies exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3113 |  | The maximum number of API backend policies has been reached. | Contact technical support engineers to increase the quota. |
| APIG.3114 |  | The maximum number of policy conditions has been reached. | Contact technical support engineers to increase the quota. |
| APIG.3116 |  | The number of custom authorizers exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3117 |  | The number of identity sources exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3125 |  | The maximum number of APIs for one API group has been reached. | Contact technical support engineers to increase the quota. |
| APIG.3127 |  | The number of APIs has reached the upper limit. A maximum of xxx APIs can be imported at a time. | Reduce the number of APIs to be imported. |
| APIG.3131 |  | The number of AppCodes exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3132 |  | The number of Swagger API files exceeds the maximum limit allowed for an API group. | Contact technical support engineers to increase the quota. |
| APIG.3133 |  | The number of API tags exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3134 |  | The number of livedata APIs exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3135 |  | The number of API scripts exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3136 |  | The number of responses exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3138 |  | The number of Configurations for one APP exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3139 |  | The number of APP quotas exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3140 |  | The number of plugins exceeds the maximum allowed limit | Contact technical support engineers to increase the quota. |
| APIG.3146 |  | The number of ssl certificate exceeds the maximum allowed limit. | Contact technical support engineers to increase the quota. |
| APIG.3483 |  | The API is deployed and cannot be deleted. | Cancel the deployment and try again. |
| APIG.3484 |  | The API status does not support deployment. | Develop the API and then deploy it. |
| APIG.3486 |  | The API status does not support undeployment. | Complete API deployment and try again. |
| APIC.7302 |  | Instance not found | Check whether the instance exists and use the correct instance ID. |
| APIG.3001 |  | The API group does not exist. | Check whether the group exists. |
| APIG.3002 |  | The API does not exist. | Check whether the API exists. |
| APIG.3003 |  | The environment does not exist. | Check whether the environment exists. |
| APIG.3004 |  | The app does not exist. | Check whether the application exists. |
| APIG.3005 |  | The request throttling policy does not exist. | Check whether the request throttling policy exists. |
| APIG.3006 |  | The access control policy does not exist. | Check whether the access control policy exists. |
| APIG.3007 |  | The configuration does not exist. | Check whether the configuration exists. |
| APIG.3008 |  | The excluded configuration does not exist. | Check whether excluded configuration exists. |
| APIG.3009 |  | The app authorization record does not exist. | Check whether the app authorization exists. |
| APIG.3010 |  | The access control policy binding record does not exist. | Check whether the access control policy binding record exists. |
| APIG.3011 |  | The environment variable does not exist. | Check whether the environment variable exists. |
| APIG.3012 |  | The request throttling policy binding record does not exist. | Check whether the request throttling policy binding record exists. |
| APIG.3013 |  | The excluded request throttling configuration does not exist. | Check whether the special configuration of the request throttling policy exists. |
| APIG.3015 |  | The API publication record does not exist. | Check whether the API release record exists. |
| APIG.3017 |  | The signature key does not exist. | Check whether the signature key exists. |
| APIG.3018 |  | The signature key binding record does not exist. | Check whether the signature key binding record exists. |
| APIG.3019 |  | The function URN does not exist. | Check whether the function URN exists. |
| APIG.3020 |  | The URL domain does not exist. | Check whether the group domain name exists. |
| APIG.3021 |  | The SSL certificate does not exist. | Check whether the SSL certificate exists. |
| APIG.3022 |  | The API version does not exist. | Check whether the API version exists. |
| APIG.3023 |  | The VPC channel does not exist. | Check whether the load balance channel exists. |
| APIG.3024 |  | The instance does not exist. | Check whether the instance exists in the load balance channel. |
| APIG.3025 |  | The certificate does not exist. | Check whether the certificate exists. |
| APIG.3030 |  | The instance does not exist | Check whether the instance exists. |
| APIG.3064 |  | Roma app and api relation not found. | Contact technical support engineers for assistance. |
| APIG.3065 |  | Roma app authorize relation not found. | Contact technical support engineers for assistance. |
| APIG.3067 |  | The app quota does not exist. | Check whether the client quota exists. |
| APIG.3068 |  | The plugin does not exist | Check whether the plugin exists. |
| APIG.3069 |  | The plugin binding record does not exist | Check whether the plugin binding record exists. |
| APIG.3071 |  | The member group does not exist | Check whether the server group of the load balance channel exists. |
| APIG.3081 |  | Authorizer not found | Check whether the custom authorizer exists. |
| APIG.3082 |  | The AppCode does not exist. | Check whether the AppCode exists. |
| APIG.3083 |  | The data source does not exist. | Check whether the data source exists. |
| APIG.3084 |  | The livedata API does not exist | Check whether the custom backend API exists. |
| APIG.3087 |  | The feature configuration does not exist | Check whether the feature exists. |
| APIG.3088 |  | Deployment information of the backend API does not exist. | Check whether the API deployment record exists. |
| APIG.3089 |  | The response does not exist | Check whether the gateway response exists. |
| APIG.3090 |  | The Swagger API file does not exist. | Check whether the Swagger file exists. |
| APIG.3091 |  | The APP configuration does not exist | Check whether the application configuration exists. |
| APIG.3092 |  | The ECS does not exist | Check whether the ECS is deleted or the entered ID is incorrect. |
| APIG.3093 |  | The API task does not exist | Check whether the scheduled task exists. |
| APIG.9996 |  | The request URL does not exist | Contact technical support engineers to view the management plane logs. |
| APIG.3411 |  | The APIs belong to different tenants. | Authorizing access to APIs of another tenant is not allowed. Select other APIs. |
| APIG.3414 |  | The VPC channel is already being used by another API. | Before deleting the load balance channel, delete the API bound to the load balance channel. |
| APIG.3415 |  | The API group cannot be deleted because it contains APIs. | Delete APIs from the group and then delete the group. |
| APIG.3416 |  | The API cannot be deleted because it has been published. | Take the API offline and then delete the API. |
| APIG.3418 |  | The environment contains published APIs. | Take APIs offline in this environment, and then try again. |
| APIG.3457 |  | The configuration name already exists. | Change the configuration name. |
| APIG.3460 |  | The ld api cannot be offlined for binding to an authorizer | Delete the custom authorizer bound to the custom backend and then cancel deployment of the backend. |
| APIG.3463 |  | An API with the same path of the current API has already attached with another cors plugin | Unbind the plugin bound to the API |
| APIG.3464 |  | The allow methods of the cors plugin do not contain api method | Add the API method to the allow methods of the CORS plugin |
| APIG.3465 |  | The allow methods of the cors plugin do not contain the method of attached API | Do not perform this operation. |
| APIG.3466 |  | An OPTIONS API with the same path of the current API already exists | Delete the OPTIONS API with the same path of the current API. |
| APIG.3467 |  | An API with the same path of the current API has already attached with a cors plugin | No need to publish this OPTIONS API. |
| APIG.3470 |  | The API cannot be operated because it has been used by another API task | Delete the scheduled task bound to the API, and then try again. |
| APIG.3478 |  | The authorizer has been used by certain APIs. | Unbind all APIs from the custom authorizer and then delete it. |
| APIG.3482 |  | The default API group cannot be deleted. | Do not perform this operation. |
| APIG.3490 |  | The API deployment group ID cannot be changed. | Cancel the deployment before modifying the group ID. |
| APIG.3491 |  | The default response cannot be deleted. | Do not perform this operation. |
| APIG.3492 |  | The default response name cannot be modified. | Do not perform this operation. |
| APIG.3703 |  | Roma app id of the plugin must be the same with roma app id of the api | Modify the plugin to use the same application as the API. |
| APIG.3447 |  | The access control policy has been bound to APIs | Before deleting the access control policy, delete the binding relationship of access control policy and API. |
| APIG.3451 |  | The request throttling policy has been bound to APIs. | Before deleting the request throttling policy, delete the binding relationship of request throttling policy and API. |
| APIG.3456 |  | Cannot operate configuration of current app. | Use an integration application. |
| APIG.3458 |  | The feature is not supported by current instance. | Contact technical support engineers to upgrade the instance. |
| APIG.3468 |  | The member group cannot be deleted because it contains members | Delete the servers in the server group of the load balance channel, and then try again. |
| APIG.3480 |  | The signature key has been bound to APIs. | Unbind all APIs from the signature key and then delete it. |
| APIG.3481 |  | The app has been bound to APIs. | Unbind the app from all APIs, and then try again. |
| APIG.3488 |  | The signature has already binded to backend APIs. | Unbind the signature key from all custom backends, and then try again. |
| APIG.3462 |  | The plugin has already been attached to APIs | Do not perform this operation. |
| APIG.9008 |  | Too many requests. | Try again later. |
| APIC.9999 |  | Internal server error. | Contact technical support engineers to view the management plane logs and locate the error. |
| APIG.3500 |  | Failed to synchronize data to etcd. | Contact technical support engineers to view the management plane logs and check whether the network between the management plane and the data plane etcd is normal. |
| APIG.3501 |  | Failed to synchronize data to the instance. | Contact technical support engineers to view the management plane logs and check whether the network between the management plane and the data plane LDA is normal. |
| APIG.3503 |  | API testing failed. | Contact technical support engineers to view the management plane logs and check whether the network between the management plane and the data plane LDA is normal. |
| APIG.9002 |  | Invalid function URN. | Use a correct function URN. |
| APIG.9003 |  | Statistics Center request failed. | Contact technical support engineers to view the management plane logs and check whether the Statistics Center network is abnormal. |
| APIG.9004 |  | IAM request failed. | Contact technical support engineers to view the management plane logs and check whether the IAM network is abnormal. |
| APIG.9005 |  | VPC request failed. | Contact technical support engineers to view the management plane logs and check whether the VPC network is abnormal. |
| APIG.9006 |  | DNS request failed. | Contact technical support engineers to view the management plane logs and check whether the DNS network is abnormal. |
| APIG.9007 |  | ELB request failed. | Contact technical support engineers to view the management plane logs and check whether the ELB network is abnormal. |
| APIG.9009 |  | ROMA Quartz request failed. | Contact technical support engineers to view the management plane logs and check whether connection of the ROMA Quartz server is abnormal. |
| APIG.9999 |  | System error. | Contact technical support engineers to view the management plane logs and check whether the database connection is abnormal. |
| RML.0001 |  | The input parameter is null. |  |
| RML.0002 |  | The input parameter is invalid. |  |
| RML.0003 |  | The input parameter is not in JSON format or the format is invalid. |  |
| RML.0004 |  | The project ID is null or invalid. |  |
| RML.0005 |  | The request body is null. |  |
| RML.0006 |  | The request parameter is not in JSON format. |  |
| RML.0007 |  | The query parameter is invalid. |  |
| RML.0008 |  | No operation permission. |  |
| RML.0009 |  | No CSV found. |  |
| RML.0010 |  | Failed to write data into the CSV file. |  |
| RML.0011 |  | Failed to export data. |  |
| RML.0012 |  | Failed to download ssl certificate. |  |
| RML.0013 |  | The input parameter oid is null. |  |
| RML.0014 |  | The Topic field in the CSV file is incorrect. Check product serial number and device name in Topic. |  |
| RML.0015 |  | Incorrect file extension. |  |
| RML.0100 |  | Invalid instance ID. |  |
| RML.0101 |  | The instance is not running. |  |
| RML.0102 |  | The instance does not exist. |  |
| RML.0103 |  | The instance ID is null. |  |
| RML.0104 |  | Invalid instance parameter. |  |
| RML.0105 |  | Failed to reset the instance password. |  |
| RML.0106 |  | Invalid instance number. |  |
| RML.0200 |  | The device ID is null or invalid. |  |
| RML.0201 |  | The device name is null or invalid. |  |
| RML.0202 |  | The device name already exists. |  |
| RML.0203 |  | The device does not exist. |  |
| RML.0204 |  | The device status is null or invalid. |  |
| RML.0205 |  | The device description is longer than 200 characters. |  |
| RML.0206 |  | The client ID of the device is null or invalid. |  |
| RML.0207 |  | Duplicated device names exist during device adding in batches. |  |
| RML.0208 |  | The device quota is not enough. |  |
| RML.0209 |  | The number of devices to be imported to the CSV file is over 1000. |  |
| RML.0210 |  | The number of batch added devices exceeds 100. |  |
| RML.0212 |  | The topic name is null or invalid. |  |
| RML.0213 |  | The topic already exists. |  |
| RML.0214 |  | The topic does not exist. |  |
| RML.0215 |  | The permission name of the device topic is incorrect. |  |
| RML.0216 |  | The device topic description cannot exceed 200 characters. |  |
| RML.0217 |  | The topic name already exists. |  |
| RML.0218 |  | The topic quota is not enough. |  |
| RML.0219 |  | Incorrect title format for the device CSV file. |  |
| RML.0220 |  | The number of devices to be exported exceeds 1000. |  |
| RML.0221 |  | Choose at least one device when exporting data. |  |
| RML.0222 |  | The device parameter is null. |  |
| RML.0223 |  | Duplicate client IDs exist during device adding in batches. |  |
| RML.0224 |  | The device client ID already exists in the local database. |  |
| RML.0225 |  | Failed to reset the device password. |  |
| RML.0226 |  | Invalid user name of the device. |  |
| RML.0227 |  | Invalid password of the device. |  |
| RML.0228 |  | The number of devices to be exported exceeds 500. |  |
| RML.0229 |  | The device name is invalid or duplicated. |  |
| RML.0230 |  | The device status is invalid. |  |
| RML.0231 |  | All the uploaded devices already exist. |  |
| RML.0232 |  | The client ID is invalid or duplicated. |  |
| RML.0233 |  | The topic name does not exist. |  |
| RML.0234 |  | Invalid topic ID. |  |
| RML.0235 |  | Deleting online devices is not allowed. |  |
| RML.0236 |  | The device is offline. |  |
| RML.0237 |  | The device is not a gateway. |  |
| RML.0238 |  | The mqtt node does not exist. |  |
| RML.0300 |  | The product ID is null or invalid. |  |
| RML.0301 |  | The product name is invalid. |  |
| RML.0302 |  | The product does not exist. |  |
| RML.0303 |  | The product description is longer than 200 characters. |  |
| RML.0304 |  | The product already exists. |  |
| RML.0305 |  | The product quota is not enough. |  |
| RML.0306 |  | The product name does not exist. |  |
| RML.0308 |  | The product attribute does not exist. |  |
| RML.0309 |  | The product attribute already exists. |  |
| RML.0310 |  | The product attribute identifier is invalid. |  |
| RML.0311 |  | The product attribute identifier already exists. |  |
| RML.0312 |  | Import a product before importing a device. |  |
| RML.0313 |  | The product list is null. |  |
| RML.0314 |  | Invalid product serial number. |  |
| RML.0315 |  | All the uploaded products already exist. |  |
| RML.0316 |  | Incorrect field in the title of the product CVS file. |  |
| RML.0317 |  | The product name already exists. |  |
| RML.0318 |  | The product attribute name already exists. |  |
| RML.0319 |  | Invalid product name. |  |
| RML.0320 |  | Failed to reset the product password. |  |
| RML.0321 |  | A product with devices attached cannot be deleted. |  |
| RML.0322 |  | The number of products to be exported exceeds 500. |  |
| RML.0323 |  | The product user name in the CSV file is invalid. |  |
| RML.0324 |  | The product password in the CSV file is invalid. |  |
| RML.0400 |  | The model name already exists. |  |
| RML.0401 |  | Unable to edit the attribute when the model is in disabled state. |  |
| RML.0402 |  | The model attribute does not exist. |  |
| RML.0403 |  | The model attribute name already exists. |  |
| RML.0404 |  | The model attribute identifier already exists. |  |
| RML.0405 |  | A model with products attached cannot be deleted. |  |
| RML.0406 |  | Invalid model ID. |  |
| RML.0407 |  | The model ID does not exist. |  |
| RML.0408 |  | The model does not exist. |  |
| RML.0409 |  | Invalid model name. |  |
| RML.0410 |  | The model description is longer than 200 characters. |  |
| RML.0411 |  | The model already exists. |  |
| RML.0412 |  | Invalid attribute identifier. |  |
| RML.0413 |  | Invalid attribute data unit. |  |
| RML.0414 |  | Invalid attribute default data type. |  |
| RML.0415 |  | The attribute description is longer than 200 characters. |  |
| RML.0416 |  | Invalid attribute name. |  |
| RML.0417 |  | The model status is null or invalid. |  |
| RML.0500 |  | The data source of the rule engine is invalid. |  |
| RML.0501 |  | The rule engine does not exist. |  |
| RML.0502 |  | Invalid rule engine ID. |  |
| RML.0503 |  | The level of the rule engine should be 0 or 1. |  |
| RML.0504 |  | The rule engine does not exist. |  |
| RML.0505 |  | Invalid rule name. |  |
| RML.0506 |  | The topic is already added to the source. |  |
| RML.0507 |  | Only one topic can be added to the source rule. |  |
| RML.0508 |  | The source rule is not supported. |  |
| RML.0509 |  | Only one topic can be added to the destination rule. |  |
| RML.0510 |  | The topic quota is not enough. |  |
| RML.0511 |  | Invalid destination address. |  |
| RML.0512 |  | The topic of the MQS destination is invalid. |  |
| RML.0513 |  | The destination MQS user name or password is null. |  |
| RML.0514 |  | The level of the rule engine should be device or product. |  |
| RML.0515 |  | The rule engine already exists. |  |
| RML.0516 |  | The rule engine status is invalid. |  |
| RML.0517 |  | The rule engine description is too long. |  |
| RML.0518 |  | The rule name already exists. |  |
| RML.0519 |  | Invalid rule source ID. |  |
| RML.0520 |  | Invalid rule destination ID. |  |
| RML.0521 |  | Invalid rule destination type. |  |
| RML.0522 |  | Rule destination device topic exists. |  |
| RML.0523 |  | Rule destination connection failed. |  |
| RML.0524 |  | Rule already has javascript express. |  |
| RML.0525 |  | The sql field is invalid. |  |
| RML.0526 |  | Rule already has sql express. |  |
| RML.0527 |  | Product does not belong to the app. |  |
| RML.0528 |  | The rule and product belong to different apps. |  |
| RML.4038 |  | Invalid {x} parameter in the request. | Check whether the input parameters comply with the rules as prompted. |
| RML.4039 |  | Invalid {x} parameter in the request. | Check whether the input parameters comply with the rules as prompted. |
| RML.4040 |  | parameter {x} format error. It must be {1}. | Check whether the input parameters comply with the rules as prompted. |
| ROMA.00110001 |  | The parameter does not meet verification rules: {0} | Check whether the parameter complies with the rules as prompted. |
| RML.4101 |  | Invalid token. | The login page may have timed out and needs to be refreshed. Login again before operation. |
| RML.4303 |  | This role does not have the permission to perform this operation. | You need to replace the user or role that has the permission to perform this operation. |
| ROMA.00110005 |  | You do not have the {0} permission on the application to which the resource belongs. | Grant the required permission by clicking Authorize User on the Integration Applications page of the ROMA Connect console. |
| ROMA.00110007 |  | You do not have the permission to view any application resources. Choose Integration Applications > Authorize User, and check whether you have been granted the corresponding permission. | Grant the required permission by clicking Authorize User on the Integration Applications page of the ROMA Connect console. |
| ROMA.00110008 |  | You do not have the {0} permission on the resource. Check whether you have been granted the corresponding permission in the related service. | Grant the required permission by clicking Authorize User on the Integration Applications page of the ROMA Connect console. |
| ROMA.00110014 |  | The account is not an op_service account and does not have permission to perform the current operation | Change the account with op _ service permission to log in again. |
| ROMA.00110015 |  | The current account does not have permission to operate the current instance: {0} | Change the account with permission to operate the instance to log in and then operate. |
| ROMA.00110016 |  | The account has been frozen | Replace the account that is not frozen for login and operation. |
| RML.4041 |  | missing param {x}. | Add this field parameter according to the page prompt. |
| RML.4402 |  | This ROMALINK instance does not exist. | Contact technical support for assistance. |
| ROMA.00110006 |  | The resource does not exist. Check whether the resource ID {0} is correct. | Check whether the resource ID exists. |
| ROMA.00110000 |  | Internal Error. | Contact technical support for assistance. |
| ROMA.00110002 |  | The instance does not exist. project_id: {0}, instance_id: {1} | Create an instance or use another instance. |
| ROMA.00110003 |  | An error occurs when reading data from or writing data to Redis on the data plane. | Check whether the network and instance status are normal. If the fault persists, contact technical support for assistance. |
| ROMA.00110004 |  | The quota exceeds the upper limit, {0}. Increase the quota. | Contact the administrator to increase the quota. |
| ROMA.00110009 |  | The request body is empty. | Transfer the correct request body. |
| ROMA.00110010 |  | Failed to call the MQS interface. | Check whether the MQS service is normal. If the fault persists, contact technical support for assistance. |
| ROMA.00110011 |  | Invalid encoding format. Check whether the encoding format of the file is UTF8. | Check the file encoding format. If the file encoding format is not UTF8, change it to UTF8. |
| ROMA.00110012 |  | The maximum number of products to be deleted at a time cannot exceed {0}. | Reduce the number of products to batch delete each time. |
| ROMA.00110013 |  | The maximum number of devices to be deleted at a time cannot exceed {0}. | Reduce the number of devices to batch delete each time. |
| ROMA.00110201 |  | The product template name {0} already exists. Change the name and try again. | Use another product template name and try again. |
| ROMA.00110202 |  | The product template corresponding to the ID {0} does not exist. Select an existing product template and try again. | Select an existing product template and try again. |
| ROMA.00110203 |  | The product template is being disabled. Enable the template first. | Enable the product template and try again. |
| ROMA.00110401 |  | The command name {0} already exists. Change the name and try again. | Use another command name and try again. |
| ROMA.00110402 |  | The command name {0} does not exist. Select an existing command and try again. | Select an existing command and try again. |
| ROMA.00110403 |  | The command delivery field name {0} already exists. Change the name and try again. | Use another name and try again. |
| ROMA.00110404 |  | The command delivery field name {0} does not exist. Select an existing command delivery field and try again. | Select an existing command delivery field and try again. |
| ROMA.00110405 |  | The command response field name {0} already exists. Change the name and try again. | Use another command response field name and try again. |
| ROMA.00110406 |  | The service name {0} already exists. Change the name and try again. | Use another name and try again. |
| ROMA.00110407 |  | The attribute name {0} already exists. Change the name and try again. | Use another attribute name and try again. |
| ROMA.00110701 |  | The product name {0} already exists. | Use another product name. |
| ROMA.00110702 |  | The product with ID {0} does not exist. | Check whether the corresponding product exists. |
| ROMA.00110703 |  | The product named {0} contains devices. Delete all devices under the product and try again. | Delete all devices under the product and then delete the product. |
| ROMA.00110704 |  | The product has been used in a rule. | Delete the product used in the rule engine. |
| ROMA.00110705 |  | The topic name {0} of the product already exists. | Use another topic name and try again. |
| ROMA.00110706 |  | The manufacturer ID and product model already exist. | Use another manufacturer ID and product model and try again. |
| ROMA.00110707 |  | The product topic has been used in the rule {0} and cannot be modified. Delete the product topic used in the rule and then modify the product topic. | Delete the product topic used in the rule engine. |
| ROMA.00110708 |  | Failed to create an MQS topic for product {0}. Check whether the number of MQS topic partitions exceeds the partition limit or whether the MQS service is normal, and try again. | Check whether the MQS service is normal. If the fault persists, contact technical support for assistance. |
| ROMA.00110709 |  | Failed to delete the MQS topic when deleting product {0}. Check whether the MQS service is available. | Check whether the MQS service is normal. If the fault persists, contact technical support for assistance. |
| ROMA.00110710 |  | The product protocol {0} is not supported. | Select a correct product protocol. |
| ROMA.00110711 |  | The topic has been bound to a connection point on the OPC UA device {0} and cannot be modified. Delete the connection point from the OPC UA device first. | Delete the connection of the OPC UA device, and then modify the product topic. |
| ROMA.00110712 |  | The app ID does not exist. Enter a correct app ID. | Use a correct application ID. |
| ROMA.00110713 |  | Gateway products cannot be created on old instances. Create a common product. | Create a common product. |
| ROMA.00110714 |  | All products to be imported already exist. | Select the product to import again. |
| ROMA.00110715 |  | The title row contains incorrect fields. See the title: {0}. | Check and modify the fields in the title row of the file as prompted. |
| ROMA.00110716 |  | The product does not exist. Select at least one product to export. | Check whether the subscriber has products. If yes, select at least one product and export it again. |
| ROMA.00110717 |  | The number of products to be exported cannot exceed 500. | Check that the number of products to export does not exceed 500. |
| ROMA.00110718 |  | Failed to read the file stream. Check whether the file is normal or whether the network connection is normal. | Check whether the network connection is normal.
Check whether the file is damaged.
Check whether the file contains a large number of empty rows. |
| ROMA.00110719 |  | The app name does not exist. Check the app name {0}. | Based on the error information, change the application name in the file or create an application with the same name. |
| ROMA.00110720 |  | The file does not exist or the file format is incorrect. Import a CSV file. | Check whether the imported CSV file is correct. |
| ROMA.00110721 |  | Failed to read the CSV file. Check the file content. | Check whether the CSV file content is valid. |
| ROMA.00110722 |  | Failed to query the product. Check whether product data in the request exists. | Check whether the product data exists in the request. |
| ROMA.00110723 |  | Incorrect DeviceType field in the file: {0}. | Check whether the value of the DeviceType field is correct. |
| ROMA.00110724 |  | Incorrect ProductType field in the file: {0}. | Check whether the value of the ProductType field is correct. |
| ROMA.00110725 |  | Incorrect DataFormat field in the file: {0}. | Check whether the value of the DataFormat field is correct. |
| ROMA.00110726 |  | The file is abnormal. Check the file content {0}. | Check whether the file content is correct. |
| ROMA.00110727 |  | Failed to obtain the service address of ROMA Server. Check whether this service address is configured in the environment. | Contact technical support for assistance. |
| ROMA.00110728 |  | Incorrect device type: {0}. Enter a correct device type or define a new device type in the data dictionary. | Enter the correct device type when calling the API of creating a product. |
| ROMA.00110729 |  | Failed to request ROMA Server. Check whether ROMA Server is available. | Contact technical support for assistance. |
| ROMA.00110730 |  | Illegal product ID during export: {0}. | Check whether the entered product ID list is a numeric value. If yes, import the product ID list again. |
| ROMA.00111001 |  | The product associated with the device does not belong to the specified application {0}. Check whether the app ID is correct. | Check whether the application ID is correct. |
| ROMA.00111002 |  | Invalid tag name: {0}. Enter a maximum of 64 characters, consisting of letters, digits, hyphens (-), and underscores (_). | Check whether the tag key is valid. |
| ROMA.00111003 |  | The device ID {0} already exists. Change the device ID. | Change the device ID. |
| ROMA.00111004 |  | Failed to forcibly bring device {0} offline. Possible cause: The data plane service is abnormal. | Check whether the network between the management plane and the data plane is normal and whether the instance is running properly. If the fault persists, contact technical support for assistance. |
| ROMA.00111005 |  | Commands cannot be delivered to a device in disconnected or offline state. Bring the device online first. | Bring the device online and try again. |
| ROMA.00111006 |  | Commands cannot be delivered to a device in disabled state. Enable the device first. | Enable the device. |
| ROMA.00111007 |  | Commands cannot be delivered to an offline device if the device shadow is disabled. Enable the device shadow first. | Enable the device shadow. |
| ROMA.00111008 |  | Failed to deliver the command. Check whether the server status is normal. | Check whether the device is connected. Check whether the network connection of the data plane is normal. Check whether the instance status is normal. If the fault persists, contact technical support for assistance. |
| ROMA.00111009 |  | An online device cannot be deleted. Bring the device offline first. | Check whether the device is online. If the device is online, bring the device offline and delete the device. |
| ROMA.00111010 |  | Failed to query the device. Check whether the device data in the request exists. | Check whether the device data exists in the request. |
| ROMA.00111011 |  | The device contains subdevices and cannot be deleted. Delete the subdevices under the device first. | Delete the subdevices under the device and then delete the device. |
| ROMA.00111012 |  | Failed to deliver the command for deleting the subdevice. Check whether the gateway managing the subdevice exists. | Check whether the gateway of the subdevice exists. |
| ROMA.00111013 |  | Failed to deliver the command for deleting the subdevice. Check whether the product to which the subdevice belongs exists. | Check whether the product associated with the subdevice exists. |
| ROMA.00111014 |  | Failed to register the subdevice because the specified gateway does not exist. | Check whether the specified gateway device ID is correct. |
| ROMA.00111015 |  | Failed to register the subdevice because the specified gateway is invalid. | Use a correct gateway device ID. |
| ROMA.00111016 |  | Failed to register the subdevice because the product associated with the subdevice must be of the common type. | Check whether the associated product is a common product. |
| ROMA.00111017 |  | Failed to obtain the username and password of the device. Check whether the device data is correct. | Check whether the token_oid associated with the device exists. |
| ROMA.00111018 |  | Only a directly connected device can be added as a gateway subdevice. Check whether the type of the added device is correct. | Check the device type and select a directly connected device as the subdevice of the gateway. |
| ROMA.00111019 |  | An online device cannot be added as a gateway subdevice. Bring the device offline first. | Check the device status and bring the device offline. |
| ROMA.00111020 |  | The Modbus connection point does not exist. Device ID: {0}; connection point ID: {1}. | Check whether the Modbus connection point exists. If the connection point does not exist, create it. If yes, contact technical support for assistance. |
| ROMA.00111021 |  | The Modbus policy does not exist. Device ID: {0}; connection point ID: {1}; policy ID: {2}. | Check whether the Modbus policy exists. If the Modbus policy does not exist, create it. If the Modbus policy already exists, contact technical support for assistance. |
| ROMA.00111022 |  | The Modbus policy name {2} (device ID: {0}; connection point ID: {1}) already exists. Change the Modbus policy name. | Use another Modbus policy name. |
| ROMA.00111023 |  | All node paths in the imported file already exist. | Change the node path in the imported file. |
| ROMA.00111024 |  | The OPC UA connection point does not exist. Device ID: {0}; connection point ID: {1}. | Check whether the OPC UA connection point exists. If the connection point does not exist, create it. If the connection point already exists, contact technical support for assistance. |
| ROMA.00111025 |  | The OPC UA connection point name {1} (device ID: {0}) already exists. Change the OPC UA connection point name. | Use another connection point name. |
| ROMA.00111026 |  | The OPC UA node does not exist. Device ID: {0}; connection point ID: {1}; node ID: {2}. | Check whether the OPC UA node exists. If the OPC UA node does not exist, create it. If the OPC UA node already exists, contact technical support for assistance. |
| ROMA.00111027 |  | The OPC UA node does not belong to the current device. Node ID: {0}; device ID: {1}. | Check whether the OPC UA node exists. If the OPC UA node does not exist, create it. If the OPC UA node already exists, contact technical support for assistance. |
| ROMA.00111028 |  | The node_path {2} (device ID: {0}; connection point ID: {1}) already exists. Change the node path of the OPC UA node. | Modify the corresponding connection point in the OPC UA configuration of the device. |
| ROMA.00111029 |  | The Modbus connection point (device ID: {0}; connection point name: {1}) already exists. Change the Modbus connection point name. | Use another Modbus connection point name. |
| ROMA.00111030 |  | The Modbus connection point name {1} (device ID: {0}) already exists. Change the Modbus connection point name. | Modify the name of the Modbus connection point as prompted. |
| ROMA.00111031 |  | Failed to deliver the command to Edgeshell. | Check whether the LINK instance is normal. If the fault persists, contact technical support for assistance. |
| ROMA.00111032 |  | Failed to deliver commands to the offline Edgeshell. Bring Edgeshell online and try again. | Check whether the device is online. If not, bring the device online. |
| ROMA.00111033 |  | The specified service ID or command ID does not exist. Check whether the entered service ID or command ID is correct. | Check whether the service ID and command ID exist under the product to which the device belongs. |
| ROMA.00111034 |  | {0} OPC UA nodes to be exported, which exceeds the upper limit {1}. | Reduce the number of OPC UA nodes to ensure that the number of OPC UA nodes to export is less than the maximum limit allowed. |
| ROMA.00111035 |  | {0} OPC UA nodes to be imported, which exceeds the upper limit {1}. | Reduce the number of OPC UA nodes to ensure that the number of OPC UA nodes to import is less than the maximum limit allowed. |
| ROMA.00111036 |  | The imported OPC UA node file is empty. Select a valid file. | Select a valid file. |
| ROMA.00111038 |  | The total number of node paths exceeds the quota. Ensure that the total number of imported nodes and existing nodes under the same OPC UA connection point is less than the quota. | Reduce the number of nodes to import or contact the administrator to increase the quota. |
| ROMA.00111039 |  | The topic {0} used for command delivery does not meet the "%s/in/%s" rule. | Check whether the topic used for command delivery meets the rules. |
| ROMA.00111040 |  | The attribute value of the device shadow is invalid. Check the parameter and try again. | Check whether the entered attribute value of the device shadow is valid. |
| ROMA.00111041 |  | The exported device data is empty. Export at least one device data record. | Select at least one device to export. |
| ROMA.00111042 |  | The number of exported devices cannot exceed the upper limit {0}. | Reduce the number of devices to export and try again. |
| ROMA.00111043 |  | The customized topic {0} already exists. Change the topic name and try again. | Use another topic name and try again. |
| ROMA.00111044 |  | Devices using the Modbus or OPC UA protocol cannot be added as subdevices. | Select a device that uses another protocol. |
| ROMA.00111045 |  | Subdevice registration does not support products using the Modbus or OPC UA protocol. | Use another protocol when registering a subdevice. |
| ROMA.00111046 |  | Connection point {0} can be created only for common devices. Check the device type. | Check whether the device is a common device. If not, change the device type. |
| ROMA.00111047 |  | All the devices to be imported already exist or the devices do not have corresponding products. | Check whether all devices exist. Check whether the corresponding product exists for the devices. |
| ROMA.00111048 |  | The number of imported devices exceeds the upper limit {0}. | Reduce the number of devices in the file based on the maximum number of devices that can be imported. |
| ROMA.00111049 |  | The imported field does not match the title. Import correct data based on the title {0}. | Import correct data based on the title fields. |
| ROMA.00111050 |  | The device name {0} already exists in the product {1}. | Use another device name. |
| ROMA.00111051 |  | The device {0} does not exist. Check the parameters and try again. | Register a new device or replace the device with another one. |
| ROMA.00111052 |  | Invalid topic permission. Change the permission to pub or sub and try again. | Change the topic permission and try again. |
| ROMA.00111053 |  | The device topic {0} does not exist. Check the parameters and try again. | Check whether the topic exists. |
| ROMA.00111054 |  | The device password cannot be empty. Check information of the device ID {0}. | Check whether the device password in the file is empty. |
| ROMA.00111055 |  | Incorrect Enable field. Enter 0 (indicating that the device is enabled) or 1 (indicating that the device is disabled). | Check whether the Enable field of the device in the file is correct. |
| ROMA.00111056 |  | The topic_perm field cannot be empty when devices with customized topics are exported. Log in to the database and check the device whose client ID is {0}. | Based on the clientId field, check whether the topic_perm field of the custom topic corresponding to the device is empty. If the field is empty, change the value to pub or sub and export the topic again. |
| ROMA.00111301 |  | The group name {0} already exists. Change the name and try again. | Use another name and try again. |
| ROMA.00111302 |  | The current group is associated with devices and cannot be deleted. Delete the devices first. | Delete the devices associated with the group and try again. |
| ROMA.00111303 |  | The parent group {0} does not exist. Change the parent group and try again. | Change the parent group and try again. |
| ROMA.00111304 |  | The group supports a maximum of five levels. Create subgroups under other groups. | Change the parent group and try again. |
| ROMA.00111601 |  | The rule name {0} already exists. Change the rule name and try again. | Use another rule name and try again. |
| ROMA.00111602 |  | The product at the source does not exist. Select an existing product and try again. | Select an existing product and try again. |
| ROMA.00111603 |  | The device at the source does not exist. Select an existing device and try again. | Select an existing device and try again. |
| ROMA.00111605 |  | Invalid data parsing parameter. If data parsing is enabled, the query field cannot be left blank. If data parsing is disabled, the query field and search criteria must be left blank. | Check whether the rule data parsing parameter is valid. |
| ROMA.00111606 |  | If the destination type is KAFKA or ROMA_MQS and supports SSL connections, the value of mqs_sasl_ssl must be true and the username and password cannot be left empty. | Ensure that the username and password are not empty when the value of mqs_sasl_ssl is true. |
| ROMA.00111607 |  | The topic {0} of the destination KAFKA or ROMA_MQS does not meet the rule. Enter 3 to 200 characters, including only digits, letters, underscores (_), and hyphens (-). | Check whether the topic meets the rules and modify it if necessary. |
| ROMA.00111608 |  | The connection address {0} of the destination does not meet the rule. Enter 10 to 200 characters, including digits, colons (:), periods (.), and commas (,). | Check whether the connection address meets the rules. |
| ROMA.00111609 |  | The application ID of the device is inconsistent with that of the rule. Enter a correct application ID. | Enter the correct application ID of the device. |
| ROMA.00111610 |  | If the destination type is KAFKA or ROMA_MQS, the destination_type, app_id, server and topic fields must be specified. | Check the parameters and try again. |
| ROMA.00111611 |  | Failed to connect to the destination {0}. Check whether the connection information is correct or whether the destination address is reachable. | Check whether the connection information is correct or whether the destination address is reachable. The username and password correspond to the appKey and appSecret of the application to which the topic belongs, respectively. |
| ROMA.00111612 |  | The device-level topic {0} at the source does not meet the "/v1/devices/device ID/datas" or "product serial number/out/device ID" rule. | Check whether the topic meets the rules and try again. |
| ROMA.00111613 |  | The product-level topic {0} at the source does not meet the "/v1/products/product serial number/datas" or "product serial number/out/+" rule. | Check whether the topic meets the rules and try again. |
| ROMA.00111614 |  | The topic {0} at the source already exists. Check the topic and try again. | Change the name and try again. |
| ROMA.00111615 |  | If the destination type is DEVICE, multiple destinations can be added. If not, only one destination can be added. Check the destination type and try again. | Check the destination type and modify the number of records added to the destination. |
| ROMA.00111616 |  | Failed to obtain the data source from FDI. Check whether the data source name and application name are correct and whether FDI is normal. | Check whether the data source name and application name are correct. Check whether the FDI service is normal. |
| ROMA.00111617 |  | Failed to parse the application SQL. Enter the correct SQL field and try again. | Enter the correct SQL field or SQL condition and try again. |
| ROMA.00111618 |  | If the destination KAFKA or ROMA_MQS does not support SSL connections, the value of mqs_sasl_ssl must be false (default value), and the username and password must be left blank. | Check the parameters when the destination is Kafka or ROMA_MQS and try again. |
| ROMA.00111619 |  | If the destination type is MQS, the destination_type, app_id, server, token, and topic fields must be specified. | Check whether the parameters meet the requirements as prompted. |
| ROMA.00111620 |  | If the destination type is DEVICE, the destination_type, server, token, topic, and tag fields must be specified. | Check whether the parameters meet the requirements as prompted. |
| ROMA.00111621 |  | If the destination type is DIS, the destination_type, tag, and topic fields must be specified. | Check whether the parameters meet the requirements as prompted. |
| ROMA.00111622 |  | The connection address {0} of the destination does not meet the rule. Enter 10 to 200 characters, consisting only digits, colons (:), periods (.), and semicolons (;). | Check and correct the connection address of the destination. |
| ROMA.00111623 |  | The Topic Level parameter at the source of the rule is invalid. If the device name is specified, Topic Level must be Device-level. If the device name is not specified, Topic Level must be Product-level. | Check the rule level parameter and try again. |
| ROMA.00111624 |  | The Topic Name parameter at the source of the rule is invalid. If the device name is specified, Topic Name must be specified. If the device name is left blank, Topic Name can be left blank. | Check whether the topic parameter is valid and try again. |
| ROMA.00111625 |  | The application ID {0} is inconsistent with the ID of the application to which the rule {1} belongs. Check the rule name and application ID and try again. | Check whether the application ID to which the rule name belongs is the same as the application ID in the request. If they are different, change the application ID or rule name in the request. |
| ROMA.00111626 |  | The application ID is empty. When the rule does not exist, the application ID must be specified. | Check whether the rule exists in the system. If the rule does not exist, enter the correct application ID in the request. |
| ROMA.00111627 |  | The application ID of the product is inconsistent with that of the rule. Enter a correct application ID. | Enter the correct application ID of the product. |
| ROMA.00111637 |  | The data source type cannot be set to the destination in the current version. | If this function is required, upgrade the data plane instance to a later version to support this function. |
| ROMA.00111901 |  | The destination configuration of the subscription type already exists in the current application. Cancel the enabled destination configuration and try again. | Cancel the enabled configuration of the destination and try again. |
| MQS.00400002 |  |  |  |
| MQS.00400004 |  |  |  |
| DMS.00400866 |  |  |  |
| MQS.00400005 |  |  |  |
| MQS.00400008 |  |  |  |
| MQS.00400009 |  |  |  |
| MQS.00400010 |  |  |  |
| MQS.00400011 |  |  |  |
| MQS.00400012 |  |  |  |
| MQS.00400014 |  |  |  |
| MQS.00400026 |  |  |  |
| MQS.00400037 |  |  |  |
| MQS.00400038 |  |  |  |
| MQS.00400042 |  |  |  |
| MQS.00400060 |  |  |  |
| MQS.00400061 |  |  |  |
| MQS.00400062 |  |  |  |
| MQS.00400064 |  |  |  |
| MQS.00400065 |  |  |  |
| MQS.00400085 |  |  |  |
| MQS.00400099 |  |  |  |
| MQS.00400100 |  |  |  |
| MQS.00400101 |  |  |  |
| MQS.00400102 |  |  |  |
| MQS.00400103 |  |  |  |
| MQS.00400105 |  |  |  |
| MQS.00400106 |  |  |  |
| MQS.00400800 |  |  |  |
| MQS.00400861 |  |  |  |
| MQS.4006 |  |  |  |
| MQS.00401001 |  |  |  |
| MQS.00403002 |  |  |  |
| MQS.00403003 |  |  |  |
| MQS.4007 |  |  |  |
| MQS.00404001 |  |  |  |
| MQS.00404022 |  |  |  |
| MQS.00405001 |  |  |  |
| MQS.00500000 |  |  |  |
| MQS.00500006 |  |  |  |
| MQS.00500017 |  |  |  |
| MQS.00500020 |  |  |  |
| MQS.00500024 |  |  |  |
| MQS.00500025 |  |  |  |
| MQS.00500031 |  |  |  |
| MQS.00500041 |  |  |  |
| MQS.00500044 |  |  |  |
| MQS.00500053 |  |  |  |
| MQS.00500054 |  |  |  |
| MQS.00500070 |  |  |  |
| MQS.00500802 |  |  |  |
| MQS.00500963 |  | Failed to delete the asset. | Contact technical support to upgrade the MQS instance version. |
| ROMA.1000 |  | No token is available in the request. | Add the token field to the header of the request. |
| ROMA.10010 |  | Failed to create the task. | Rectify the fault against the failure cause, and try again. |
| ROMA.10011 |  | Failed to decompress the file. | Rectify the fault against the failure cause, and try again. |
| ROMA.10012 |  | An asset management task is running. | Try again after the task is complete. |
| ROMA.10013 |  | Only .zip files are supported. The file name must start with a letter or digit. Among all the special characters, only the plus sign (+), minus sign (-), and underscore (_) are allowed. | Check whether the conditions are met and try again. |
| ROMA.1002 |  | Incorrect token in the request. | Add the correct token to the header of the request. |
| ROMA.1006 |  | You do not have the permissions required to perform this operation. | Grant the required permissions to the user account on the IAM console. |
| ROMA.1007 |  | Invalid request URL. | Modify the request URL. |
| ROMA.11011 |  | Failed to write the dictionary information to etcd. | Obtain the IP address of the roma-server node, log in to the node, check the information against the failure cause, and try again. |
| ROMA.12001 |  | You do not have the permissions required to operate the application. | Use an account that has the required permissions. |
| ROMA.12002 |  | The user does not support this feature. | Add operation permissions for this feature. |
| ROMA.13000 |  | Invalid parameters. | Use valid parameters. |
| ROMA.13001 |  | No request body is available. | Add a request body. |
| ROMA.13002 |  | The route description length exceeds the limit. | Shorten the route description. |
| ROMA.13003 |  | The route is invalid or conflicts with another route. | Configure a correct route. |
| ROMA.13011 |  | The dictionary does not exist. | Check whether the accessed dictionary information is correct. |
| ROMA.13012 |  | The dictionary already exists. | Modify or create a dictionary. |
| ROMA.13013 |  | The parent dictionary is invalid. | Create a valid parent dictionary. |
| ROMA.13014 |  | The system dictionary cannot be deleted. | Do not delete the system dictionary. |
| ROMA.14001 |  | The application does not exist. | Check whether the application information is correct. |
| ROMA.14002 |  | The instance does not exist. | Check whether the instance information is correct. |
| ROMA.14003 |  | The instance is not running. | Perform the operation when the instance is running. |
| ROMA.14004 |  | The site does not exist. | Check whether the site information is correct. |
| ROMA.14005 |  | The site configuration does not exist. | Check whether the site information is correct. |
| ROMA.14006 |  | The site configuration is being downloaded. | Try again after the download is complete. |
| ROMA.14007 |  | The site status does not support the requested operation. | Do not perform this operation. |
| ROMA.14011 |  | The application already exists. | Enter the correct application name. |
| ROMA.14012 |  | The application key already exists. | Use another key or modify the existing key. |
| ROMA.14014 |  | The application cannot be deleted because it contains resources. | View the application details, delete resources under the application, and then delete the application. |
| ROMA.15001 |  | The MO response is empty. | Provide your instance ID to technical support for assistance. |
| ROMA.15002 |  | Insufficient instance quota. | Delete useless instances or apply for a higher instance quota. |
| ROMA.15003 |  | The IP addresses available in the subnet are insufficient. | Use a subnet with sufficient available IP addresses. |
| ROMA.15004 |  | There is no available IP address in the subnet. | Check whether the available IP address of the subnet is correct. |
| ROMA.15005 |  | Invalid VPC status. | Use another VPC. |
| ROMA.15006 |  | The DHCP function of the subnet is unavailable. | Enable the DHCP function for the subnet. |
| ROMA.15007 |  | The subnet does not belong to the VPC. | Use a subnet that belongs to the VPC. |
| ROMA.15008 |  | The security group rule is empty. | Add a security group rule based on the ROMA service. |
| ROMA.15009 |  | The security group does not have default rules. | Use a security group that has default rules. |
| ROMA.15010 |  | The EIP has already been bound. | Use an EIP that is not bound. |
| ROMA.15011 |  | Failed to query the database. | Provide your instance ID to technical support for assistance. |
| ROMA.15012 |  | Failed to update the database. | Provide your instance ID to technical support for assistance. |
| ROMA.15013 |  | The resource tenant does not exist. | Provide your instance ID to technical support for assistance. |
| ROMA.15014 |  | The LVS VM does not exist. | Provide your instance ID to technical support for assistance. |
| ROMA.15015 |  | The subnet IP address of the LVS does not exist. | Provide your instance ID to technical support for assistance. |
| ROMA.15016 |  | Failed to create the NIC for the subnet. | Provide your instance ID to technical support for assistance. |
| ROMA.15017 |  | Failed to create the sub-service. | Click the instance name to view the error details of the sub-service, and rectify the fault as instructed. If the error persists, provide the instance ID to technical support for assistance. |
| ROMA.15018 |  | Invalid OBS address. | Provide your instance ID to technical support for assistance. |
| ROMA.15019 |  | Invalid VPC CIDR. | Use a VPC with a valid CIDR. |
| ROMA.15020 |  | Failed to invoke the ECS service. | Provide your instance ID to technical support for assistance. |
| ROMA.15021 |  | Failed to invoke the VPC service. | Provide your instance ID to technical support for assistance. |
| ROMA.15022 |  | Failed to create the instance. The ECS service may be abnormal. | Provide your instance ID to technical support for assistance. |
| ROMA.15023 |  | REST request failed. | The network is abnormal or the peer service is abnormal. |
| ROMA.4001000 |  | Invalid parameters. | Correct the parameter values. |
| ROMA.4001001 |  | The ROMA Connect instance name already exists. | Use another ROMA Connect instance name. |
| ROMA.4001010 |  | The ROMA Connect instance name is invalid. | Use a valid ROMA Connect instance name. |
| ROMA.4001012 |  | The maintenance time window parameter of the ROMA Connect instance is invalid. | Modify the maintenance time window parameter. |
| ROMA.4001016 |  | Failed to create the LVS. | 1. Increase the quota, and contact technical support to expand the resources. 2. Check whether the CIDR block of the VPC used to create the instance is --, which means that the CIDR block is not configured. If yes, set the CIDR block of the VPC as the same CIDR block of the subnet. |
| ROMA.4001017 |  | The token has expired. | Obtain another token. |
| ROMA.4001019 |  | This operation cannot be performed on instances in the current status. | Provide your instance ID to technical support for assistance. |
| ROMA.4001024 |  | The password is too simple. | Use another password. |
| ROMA.4001025 |  | The ROMA Connect instance does not exist. | On the ROMA Connect console, check whether the instance corresponding to the instance ID exists. If no, check the instance ID. |
| ROMA.4001026 |  | The ROMA Connect instance is not running. | Check the instance status on the ROMA Connect console. If the instance is abnormal, contact technical support. |
| ROMA.4001027 |  | The application does not exist. | Check whether the application exists. |
| ROMA.4001028 |  | The application already exists. | Check whether the application already exists. |
| ROMA.4001029 |  | Invalid application name. | Use another application name that contains 1 to 256 characters, including letters, digits, underscores (_), hyphens (-), and periods (.). |
| ROMA.4001030 |  | The application description is too long. | Shorten the application description. |
| ROMA.4001031 |  | Failed to write data into etcd. | Obtain the IP address of the roma-server node, log in to the node, check the information against the failure cause, and try again. |
| ROMA.4001033 |  | The application cannot be deleted because it contains resources. | View the application details, delete resources under the application, and then delete the application. |
| ROMA.4001034 |  | The application quota is insufficient. | The number of applications has reached the maximum allowed limit. Apply for a higher quota. |
| ROMA.4001040 |  | Invalid application key. | Check that the application key contains 3 to 200 characters, including digits, letters, and hyphens (-). |
| ROMA.4001041 |  | Invalid application secret. | Check that the application secret contains 8 to 128 characters, including digits and letters. |
| ROMA.4001048 |  | The site already exists. | Check whether the site already exists on the ROMA Connect console. If yes, there is no need to create it again. |
| ROMA.4001053 |  | Another order for deleting the instance is in progress. | Process the ongoing order first. |
| ROMA.4011000 |  | The user token in the request does not match the project ID. | Check whether the token or project ID in the request has been tampered with. |
| ROMA.4030001 |  | You do not have the permissions required for this resource. | Check whether the resource corresponding to the ID belongs to the current user. |
| ROMA.4031001 |  | Insufficient quota. | Provide your account name to technical support for assistance. |
| ROMA.4031005 |  | The trial instance quota is insufficient. | Provide your account name to technical support for assistance. |
| ROMA.4031006 |  | A resource with the same name already exists. | Use another resource name. |
| ROMA.4031007 |  | The EIP has already been bound. | Use another available EIP. |
| ROMA.4031008 |  | An LVS with the same name already exists. | Use another LVS name. |
| ROMA.4031009 |  | You do not have the permissions required to create a trial instance. | Contact the service personnel to apply for a trial instance. |
| ROMA.4031011 |  | You need to apply for a trial period. | Provide your account name to technical support for assistance. |
| ROMA.4041000 |  | The resource does not exist. | Check whether the resource exists. |
| ROMA.4041002 |  | The account cannot access enterprise projects. | Check whether the account is an enterprise account. |
| ROMA.4041003 |  | You do not have the permissions required to view the IAM user list. | Grant the Security Administrator role to the user on the IAM console. |
| ROMA.5001000 |  | This is an internal service. | Contact technical support for assistance. |
| ROMA.5001003 |  | The product ID does not exist. | Check whether the service has been removed. If yes, release it again. |
| ROMA.5002000 |  | The AZ does not exist. | Check the AZ specified in the instance creation request. |
| ROMA.5008000 |  | The database connection is abnormal. | Check the database connection address or the database service. |
| ROMA.5008020 |  | Failed to unbind the EIP. | Try again after 1 minute. |
| ROMA.5008021 |  | Failed to bind the EIP. | Try again after 1 minute. |
| FDI.3002 |  | Invalid parameters. | Change the parameter value according to the API document. |
| FDI.3016 |  | Failed to test the connectivity. | Check whether the data source configuration is correct or contact technical support. |
| FDI.3019 |  | Failed to stop the real-time task. | Check whether the task configuration is correct or contact technical support. |
| FDI.3020 |  | Failed to stop the scheduled task. | Check whether the task configuration is correct or contact technical support. |
| FDI.3021 |  | One or more tasks do not exist. | Check whether the task exists. |
| FDI.3022 |  | One or more tasks have empty task IDs. | Check whether task_id exists. |
| FDI.3023 |  | One or more tasks are running. | Check whether any task is running. |
| FDI.3026 |  | Failed to manually start the task. | Check whether the task configuration is correct or contact technical support. |
| FDI.3027 |  | Failed to manually stop the task. | Check whether the task configuration is correct or contact technical support. |
| FDI.3028 |  | Failed to delete the task. | Try again later or contact technical support. |
| FDI.3033 |  | Invalid parameter [%s]. | Modify parameters by referring to the API document. |
| FDI.3035 |  | Invalid SQL statement. | Check whether the SQL statement is correct. |
| FDI.3037 |  | The parameter in mapping information is invalid or does not match the task. | Check the parameters in the mapping information. |
| FDI.3039 |  | The project ID is empty or does not match the project ID in the URL. | Check the project ID. |
| FDI.3043 |  | The data source IP address is not in the valid network segment. | Check whether the value of task_id is correct. Change the value of task_id and try again. |
| FDI.3048 |  | Invalid pagination parameters. | Modify the limit and offset parameters according to the API document. |
| FDI.3049 |  | The parameter used for sorting is invalid. | Modify the sorting parameter by referring to the API document. |
| FDI.3050 |  | The running status is invalid. | Modify the execute_status parameter according to the API document. |
| FDI.3051 |  | The length of an SQL statement cannot exceed 20000 characters. | Check whether the length of the SQL statement exceeds the limit. |
| FDI.3057 |  | The instance quota exceeds the upper limit. | Check the instance quota. |
| FDI.3058 |  | The task name already exists. | Change the name of the current task. |
| FDI.3059 |  | The data source does not support the real-time integration mode. | Check the data source configuration. |
| FDI.3060 |  | The data source does not support the scheduled integration mode. | Check the data source configuration. |
| FDI.3063 |  | The parameter for setting the compensation period is invalid. | Check the time compensation parameter of the API. |
| FDI.3064 |  | The parameter for setting the incremental migration category is invalid. | Check the incremental migration type of the API. |
| FDI.3065 |  | The start time field and end time field must be specified. | Specify the start time and end time fields. |
| FDI.3066 |  | The parameter for setting the time format is invalid. | Check the time format. |
| FDI.3067 |  | The parameter for setting the time interval is invalid. | Check the interval parameter. |
| FDI.3069 |  | The parameter for setting the right periodic boundary is invalid. | Check whether the right periodic boundary is correct. |
| FDI.3070 |  | The parameter for setting the right periodic boundary is invalid. | Check whether the right periodic boundary is correct. |
| FDI.3071 |  | The SQL statement of incremental migration does not contain "${{begin}}" and "${{end}}". | Check the SQL statements for incremental migration. |
| FDI.3073 |  | The SQL statement is empty. | Check the SQL statement. |
| FDI.3074 |  | The SQL statement in a non-incremental migration task cannot contain "${{begin}}" and "${{end}}". | Check the SQL statements for non-incremental migration. |
| FDI.3083 |  | One or more scheduled tasks are not configured with scheduled plans. | Check whether the task has a scheduling plan. |
| FDI.3104 |  | Invalid data source. | Check whether the data source configuration is correct or contact technical support. |
| FDI.3137 |  | The number of tasks on the source instance exceeds the upper limit. | Check the task quota. |
| FDI.3138 |  | The number of tasks on the destination instance exceeds the upper limit. | Check the task quota. |
| FDI.3139 |  | The task is running. | Check the task status. Stop the task and try again. |
| FDI.3140 |  | Non-running instance is not allowed to create or update tasks. | Check the instance running status. |
| FDI.3141 |  | The instance ID is empty. | Check whether the instance ID is empty. |
| FDI.3142 |  | The description length cannot exceed 1024. | Reduce the length of the description field. |
| FDI.3144 |  | The integration mode can only be Scheduled or Real-Time. | Check the integration mode field. |
| FDI.3145 |  | The mapping information is empty or invalid. | Check the mapping information field. |
| FDI.3146 |  | The source information or destination information is empty. | Check whether the source or destination is empty. |
| FDI.3147 |  | The data source does not exist. | Check whether the data source exists. |
| FDI.3148 |  | The destination instance does not match the source instance. | Check whether the source or destination instance is matched. |
| FDI.3149 |  | The task ID is empty. | Enter the task ID. |
| FDI.3150 |  | The task list is empty. | Check whether the task ID is correct. |
| FDI.3157 |  | The task name must contain 3 to 100 characters and start with a letter or digit. It can consist of only letters, digits, periods .), and underscores _), and strikethrough -). | Check whether the task name meets the rule. |
| FDI.3160 |  | The source and destination instances must be the same. | Check whether the source and destination instances are the same. |
| FDI.3161 |  | The action must be start or stop. | Check the action field. |
| FDI.3165 |  | The task cannot be empty. | Check the task ID. |
| FDI.3166 |  | The task details cannot be empty. | Check the task details parameter. |
| FDI.3173 |  | The data source ID is empty. | Check the data source ID. |
| FDI.3174 |  | The instance ID is empty. | Check the instance ID. |
| FDI.3179 |  | This instance does not exist. | Check the instance ID. |
| FDI.3183 |  | The scheduled task that is running cannot be stopped manually. | Wait till the task is complete. |
| FDI.3435 |  | The appId is invalid or can not find apps by this instance id. | Check the application ID. |
| FDI.3437 |  | The connector ID cannot be empty. | Check the connector ID. |
| FDI.3442 |  | The description exceeds maximum length. | Reduce the length of the description. |
| FDI.3443 |  | Invalid data source type. | Check the data source type. |
| FDI.3447 |  | Incorrect content. | Check the content parameter. |
| FDI.3448 |  | The connector instance ID is empty. | Check the connector instance ID. |
| FDI.3449 |  | The connector instance ID is incorrect. | Check the connector instance ID. |
| FDI.3451 |  | The connector ID is not required for non-connectors. | Delete the connector instance ID. |
| FDI.3467 |  | The task quota in this project is insufficient. | Check the task quota of the project. |
| FDI.3478 |  | You do not have permission to perform operations on this application. | Check whether you have the permission. |
| FDI.3549 |  | The task cannot be started because the topic used by an instance is being deleted. | Start the task after the deletion is successful. |
| FDI.3557 |  | The task tag is illegal. | Check the task tag. |
| FDI.3081 |  | The task does not exist. | Check whether task_id is valid. If it is invalid, modify task_id and retry. |
| FDI.3101 |  | The datasource does not exist. | Check whether the data source exists. |
| FDI.3108 |  | Task details do not exist. | Check the task details parameter. |
| FDI.3109 |  | This task does not exist. | Check whether the task ID is correct. |
| FDI.3180 |  | This task is not in the project. | Check whether task_id is valid. If it is invalid, modify task_id and retry. |
| FDI.3427 |  | The specified connector is not found. | Check whether the specified connector exists. |
| FDI.1007 |  | The number of requests exceeds the upper limit. | Retry later or contact technical support. |
| FDI.3017 |  | Failed to start the real-time task. | Check whether the task configuration is valid or contact technical support. |
| FDI.3018 |  | Failed to start the scheduled task. | TCheck whether the task configuration is valid or contact technical support. |
| FDI.3030 |  | The task is started. | Retry after the task is completed. |
| FDI.3121 |  | Failed to delete the data source. | Check whether there are associated tasks. |
| FDI.9999 |  | Network error. | Check whether the task configuration is valid or contact technical support. |

