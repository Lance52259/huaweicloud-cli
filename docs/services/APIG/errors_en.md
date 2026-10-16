# APIG (APIG) Error Codes

This file is the model error code table for all operations of the service APIG. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| APIG.0000 | 204 | Successful | You do not need to take any actions. |
| APIC.7211 | 400 | Parameter value does not match the rules | Modify the parameter value. |
| APIC.7230 | 400 | The maintenance time window must be 4 hours. | Modify the maintenance time window to 4 hours. |
| APIC.7235 | 400 | The maintenance time window must start or end with 2, 6, 10, 14, 18, or 22. | Modify the maintenance time window to start or end with 2, 6, 10, 14, 18, or 22. |
| APIC.7238 | 400 | An AZ must be specified. | Specify an AZ when creating a gateway. |
| APIC.7239 | 400 | Invalid IP address. | Enter a valid IP address. |
| APIC.7241 | 400 | An enterprise project ID must be specified if you are an enterprise user. | Specify an enterprise project ID. |
| APIC.7242 | 400 | Load balancing is not supported by this edition. | Change the gateway edition. |
| APIC.7243 | 400 | Scale-up is not supported by this edition. | Change the gateway edition. |
| APIC.7244 | 400 | The bandwidth cannot be updated. | Do not perform this operation. |
| APIC.7254 | 400 |  IPv6 access not supported. |  Contact technical support. |
| APIC.7255 | 400 | IPv6 not supported for the subnet used when creating the gateway or enabling IPv6 access. | Use another subnet that supports IPv6. |
| APIC.7257 | 400 | The port is bound to another API group. | Delete or modify the domain name bound to the custom inbound port. |
| APIC.7258 | 400 |  Port already defined. |  Enter another port number. |
| APIC.7312 | 400 | The AZ does not support IPv6. | Use an AZ that supports IPv6. |
| APIC.7313 | 400 | The bandwidth for IPv6 cannot be less than 5 MB. | Increase the bandwidth |
| APIC.7500 | 400 | The gateway name already exists. | Use another gateway name. |
| APIC.7503 | 400 | Parameters az and azList cannot be used at the same time. | Delete az or azList. |
| APIC.7505 | 400 | The gateway ID already exists. | Change the gateway ID. |
| APIC.9206 | 400 | Failed to create the gateway. | If the resources are insufficient, expand the resources. If the network is abnormal, check the service network for connectivity. |
| APIC.9208 | 400 | Failed to disable public outbound access. | Contact technical support to view the logs. |
| APIC.9210 | 400 | create cloud nat eip failed | Contact technical support to view the background logs. |
| APIC.9211 | 400 | update bandwidth size failed | Contact technical support. |
| APIC.9215 | 400 | Failed to scale up the gateway. | Contact technical support to view the background logs. |
| APIC.9216 | 400 | Failed to enable public inbound access. | Contact technical support to view the background logs. |
| APIC.9217 | 400 | Failed to accept VPC peering connection or create route | Connect technical support to view background logs. |
| APIC.9218 | 400 | Create instance failed due to insufficient quota. | Increase the quota and try again. |
| APIC.9219 | 400 | Create instance failed due to insufficient resources. | Expand the resource capacity and try again. |
| APIC.9222 | 400 | Lock gateway operation failed. | Contact technical support. |
| APIC.9223 | 400 |  Delete custom inbound port failed. | Try again later or contact technical support. |
| APIC.9224 | 400 |  Add custom inbound port failed. | Try again later or contact technical support. |
| APIG.1119 | 400 | No permissions to perform this operation. | Apply for the required permissions and try again. |
| APIG.1120 | 400 | No permissions to create ELB channels. | Ensure that the ELB channel belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1201 | 400 | The resources belong to different tenants. | Ensure that the resources belong to the same tenant. |
| APIG.2000 | 400 | Parameter error. | Modify the request parameters based on the reasons stated in the API response. |
| APIG.2001 | 400 | The request parameters must be specified. | Set request parameters. |
| APIG.2002 | 400 | The parameter value is too small. | Modify the request parameter. |
| APIG.2003 | 400 | The parameter value is too large. | Modify the request parameter. |
| APIG.2004 | 400 | The parameter value is outside the allowable range. | Modify the request parameter. |
| APIG.2005 | 400 | The parameter is too short. | Modify the request parameter. |
| APIG.2006 | 400 | The parameter is too long. | Modify the request parameter. |
| APIG.2007 | 400 | Invalid length. | Modify the request parameter. |
| APIG.2008 | 400 | Only letters are allowed. | Modify the request parameter. |
| APIG.2009 | 400 | Only digits are allowed. | Modify the request parameter. |
| APIG.2010 | 400 | Only letters and digits are allowed. | Modify the request parameter. |
| APIG.2011 | 400 | Invalid parameter value. | Modify the request parameter. |
| APIG.2012 | 400 | Invalid parameter value. | Modify the request parameter. |
| APIG.2013 | 400 | Only letters, digits, hyphens (-), and underscores (_) are allowed. | Modify the request parameter. |
| APIG.2014 | 400 | Invalid email address. | Modify the request parameter. |
| APIG.2015 | 400 | Invalid IP address. | Modify the request parameter. |
| APIG.2016 | 400 | The characters are not encoded using Base 64. | Change the value of the request parameter to a Base 64-encoded character string. |
| APIG.2017 | 400 | Invalid mobile number. | Modify the request parameter. |
| APIG.2018 | 400 | Invalid telephone number. | Modify the request parameter. |
| APIG.2019 | 400 | Invalid telephone or mobile number. | Modify the request parameter. |
| APIG.2020 | 400 | Invalid postal code. | Modify the request parameter. |
| APIG.2021 | 400 | The URL domain is not included in the IP address whitelist. | Modify the request parameter. |
| APIG.2022 | 400 | The URL domain is included in the IP address blacklist. | Modify the request parameter. |
| APIG.2023 | 400 | URL domain CNAME resolution failed. | Register the CNAME resolution record of the domain name. |
| APIG.2024 | 400 | Invalid URL domain. | Use a correct domain name. |
| APIG.2025 | 400 | Invalid port number. | Use a correct port number. |
| APIG.2026 | 400 | The request path parameters are not defined. | Add the parameters contained in the request path to the request parameters. |
| APIG.2027 | 400 | The backend path parameters are not defined. | Add the parameters contained in the backend request path to the backend parameters. |
| APIG.2028 | 400 | The request parameters mapped to the backend parameters are not defined. | Map the backend parameters to the correct request parameters. |
| APIG.2029 | 400 | The default certificate already exists. | Contact technical support. |
| APIG.2030 | 400 | Bad request for debugging the API. | Set correct API debugging parameters. |
| APIG.2034 | 400 | The domain name has not been filed. File it first. | Complete ICP filing for the domain name. |
| APIG.2035 | 400 | The ICP Filing System is busy. Please try again later. | Contact technical support. |
| APIG.2036 | 400 | Only APIs that use custom authentication can have authorizer parameters. | Delete unnecessary parameters. |
| APIG.2041 | 400 | Invalid microservice. | Change service_id to a valid microservice ID. |
| APIG.2042 | 400 | Invalid engine. | Change engine_id to a valid microservice engine ID. |
| APIG.2044 | 400 | Invalid Info.title | The Info.title must meet the documents |
| APIG.2045 | 400 | Servers field parsing error. Servers field is invalid | The Servers must meet the documents |
| APIG.2046 | 400 | Incorrect custom authentication timeout. | Modify the custom authentication timeout. It should be less than or equal to the function execution timeout and the V2 API timeout (600s). |
| APIG.2047 | 400 | Set the number of custom authentication retries to a value between 0 and 10. | Set the number of custom authentication retries to a value between 0 and 10. |
| APIG.2048 | 400 |  Incorrect Nacos configurations. |  Correct the Nacos configurations. |
| APIG.2049 | 400 |  The port is not in the defined custom inbound ports. |  Use the default HTTP/HTTPS port, or define a new port in the inbound rule. |
| APIG.2050 | 400 | The combination of this domain name and port already exists. | Specify another domain name or port number. |
| APIG.2051 | 400 | A domain name cannot be bound with different certificates. | Bind the same certificate. |
| APIG.2101 | 400 | The certificate and private key do not match. | Use a certificate and private key that match each other. |
| APIG.2102 | 400 | The certificate has expired. | Use a valid certificate. |
| APIG.2103 | 400 | The certificate domain name and the custom domain name do not match. | Ensure that the domain name in the certificate is the same as the custom domain name. |
| APIG.2104 | 400 | The certificate chain is not matched. | In a certificate chain, ensure that the server certificate is in the first place and followed by other certificates in sequence. |
| APIG.2105 | 400 | Encrypted private keys are not supported. | Use unencrypted private keys. |
| APIG.2106 | 400 | Invalid certificate or private key. | Use a correct certificate and private key. |
| APIG.2108 | 400 | Microservice unavailable. | Change service_id to the ID of an available microservice. |
| APIG.2109 | 400 | Invalid certificate. SAN missing. | Generate a new certificate that contains a SAN. |
| APIG.3073 | 400 | The IP address or IP address/CIDR mask does not exist. | Check the IP address or IP address/CIDR mask. |
| APIG.3148 | 400 | Invalid certificate. Add one that expires before January 19, 2038 03:14:07 UTC. | Invalid certificate. Add one that expires before January 19, 2038 03:14:07 UTC. |
| APIG.3153 | 400 | The number of custom GeoIPs exceeds the limit. | Delete unnecessary custom GeoIPs. |
| APIG.3201 | 400 | The API group name already exists. | Use another name. |
| APIG.3202 | 400 | The API name already exists. | Use another name. |
| APIG.3203 | 400 | The app name already exists. | Use another name. |
| APIG.3204 | 400 | The request throttling policy name already exists. | Use another name. |
| APIG.3205 | 400 | The environment name already exists. | Use another name. |
| APIG.3206 | 400 | The access control policy name already exists. | Use another name. |
| APIG.3207 | 400 | The signature key name already exists. | Use another name. |
| APIG.3208 | 400 | The VPC channel name already exists. | Use another name. |
| APIG.3209 | 400 | The parameter name already exists. | Use another name. |
| APIG.3210 | 400 | The backend policy name already exists. | Use another name. |
| APIG.3211 | 400 | The authorizer name already exists. | Use another name. |
| APIG.3212 | 400 | The identity source name already exists. | Use another name. |
| APIG.3213 | 400 | The tag name already exists. | Use another name. |
| APIG.3216 | 400 | The response name already exists. | Use another name. |
| APIG.3301 | 400 | The API already exists. | Change the request method and URL of the API. |
| APIG.3302 | 400 | The excluded configuration already exists. | Use another name. |
| APIG.3303 | 400 | The environment variable already exists. | Use another name. |
| APIG.3304 | 400 | The purchasing order already exists. | Contact technical support. |
| APIG.3305 | 400 | The URL domain name already exists. | Contact technical support. |
| APIG.3306 | 400 | The IP address already exists. | Contact technical support. |
| APIG.3308 | 400 | The excluded request throttling configuration already exists. | Contact technical support. |
| APIG.3309 | 400 | The operation has already been performed. | Contact technical support. |
| APIG.3310 | 400 | The AppKey already exists. | Use another AppKey. |
| APIG.3316 | 400 | The API authorization record already exists. | Use another API or app. |
| APIG.3330 | 400 | VPC already bound to a microservice. | Change vpc_channel_id to another ID not bound to any microservice. |
| APIG.3331 | 400 | The orchestration rule name already exists. | Use a unique rule name. |
| APIG.3332 | 400 | The IP address or IP address/CIDR mask already exists. | Check whether the IP address or IP address/CIDR mask is unique. |
| APIG.3600 | 400 | JSON or YAML format error. | Check whether the file to be imported is in correct YAML or JSON format. |
| APIG.3601 | 400 | The Swagger file version must be 2.0. | Ensure that the Swagger file version is 2.0. |
| APIG.3602 | 400 | Syntax error in the Swagger file. | Check for syntax errors in the Swagger file. |
| APIG.3603 | 400 | The Swagger file content is too long. | Reduce the size of the Swagger file. |
| APIG.3608 | 400 | The API Designer does not support API modification. | Contact technical support. |
| APIG.3609 | 400 | The input file is empty. | Use a file that is not empty. |
| APIG.3710 | 400 | The VPC channel is being used by another third_auth plugin | Unbind the third-party plug-in from the load balance channel, and then delete the load balance channel. |
| APIG.3715 | 400 | A domain name can only be bound with CA certificates of the same algorithm type. | Unbind the existing CA certificates and try again. |
| APIG.3717 | 400 | Two-way TLS authentication not supported for HTTP or GRPC backend requests. | Disable two-way TLS  authentication first. |
| APIC.7100 | 401 | Token missing. Log in again or try again later. | Provide a token. |
| APIC.7101 | 401 | Token expired. Try again later. | Obtain a new token. |
| APIC.7102 | 401 | Incorrect token or token resolution failure | Contact technical support to check the token encryption/decryption setting. |
| APIC.7103 | 401 | Token contains no project information. | Specify project information when obtaining a token. |
| APIC.7105 | 401 | Token contains no user information. | Specify user information when obtaining a token. |
| APIC.7107 | 401 | Token contains no role information. | Specify role information when obtaining a token. |
| APIG.1000 | 401 | Token missing. Log in again or try again later. | Provide a token. |
| APIG.1001 | 401 | Session expired. Please try again later. | Obtain another token and try again. |
| APIG.1002 | 401 | Incorrect token or token resolution failed.. | Use a correct token. |
| APIG.1003 | 401 | Token contains no project information. | Use a token containing project information. |
| APIG.1005 | 401 | No permissions to request this method | Use a token with the required permissions. |
| APIG.1007 | 401 | Token contains no domain information. | Contact technical support. |
| APIG.1008 | 401 | Invalid domain. | Contact technical support. |
| APIG.1009 | 401 | Token contains no user information. | Use a token containing user information. |
| APIG.1010 | 401 | PDP server connection failed. | Contact technical support. |
| APIG.1011 | 401 | You can request resources only after you complete real-name authentication. | Perform real-name authentication for your account and try again. |
| APIG.1012 | 401 | Your account balance is insufficient. Top up your account. | Top up your account. |
| APIG.1013 | 401 | Your account has been frozen. Some functions become unavailable. To unfreeze your account, contact customer service. | Restore your account and try again. |
| APIC.7106 | 403 | Operation restricted. Check at My Account. | Use a token with the required permissions. |
| APIC.7108 | 403 | Access denied because your account is frozen. | Unfreeze your account first. |
| APIC.7109 | 403 | Access denied because your account is suspended. | Restore your account first. |
| APIC.7110 | 403 | Your account only has read permissions and can only send GET requests. | Contact the account administrator to grant you administrator or fine-grained permissions. |
| APIC.7111 | 403 | The requested resource does not belong to your account. | Use a correct token. |
| APIC.7118 | 403 | User domain does not match. | Check the domain info. |
| APIC.7130 | 403 | No permissions to access gateways in other projects. | Specify the correct project ID. |
| APIC.7134 | 403 | No permissions to access this enterprise project. | Use an enterprise project that you have permissions to access. |
| APIC.7300 | 403 | You do not have permission to perform action {x} on resource {x}. | Check your permissions. |
| APIC.7400 | 403 | Maximum number of gateways reached. | Contact technical support to increase the gateway quota. |
| APIC.7402 | 403 | The number of tags exceeds the maximum allowed limit. | Delete unnecessary tags. |
| APIC.7403 | 403 |  The number of custom inbound ports has reached the maximum. | Increase the quota for custom inbound ports. |
| APIG.1020 | 403 | Insufficient permissions.
 | Grant the read and write permissions to the user. |
| APIG.1101 | 403 | No permissions to perform operations on this API group. | Ensure that the API group belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1102 | 403 | No permissions to perform operations on this API. | Ensure that the API belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1103 | 403 | No permissions to perform operations on this environment. | Ensure that the environment belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1104 | 403 | No permissions to perform operations on this app. | Ensure that the app belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1105 | 403 | No permissions to perform operations on this request throttling policy. | Ensure that the request throttling policy belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1106 | 403 | No permissions to perform operations on this access control policy. | Ensure that the access control policy belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1107 | 403 | No permissions to perform operations on this configuration. | Contact technical support. |
| APIG.1108 | 403 | No permissions to perform operations on this excluded configuration. | Contact technical support. |
| APIG.1109 | 403 | No permissions to perform operations on this app authorization record. | Ensure that the app authorization information belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1110 | 403 | No permissions to perform operations on this environment variable. | Ensure that the environment variable belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1111 | 403 | No permissions to perform operations on this subscription record. | Ensure that the subscription belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1112 | 403 | No permissions to perform operations on this signature key. | Ensure that the signature key belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1113 | 403 | No permissions to perform operations on this VPC channel. | Ensure that the VPC channel belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1115 | 403 | No permissions to perform operations on this certificate. | Ensure that the certificate belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1116 | 403 | No permissions to perform operations on this on-sale API. | Ensure that the API belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1136 | 403 | No permissions to perform operations on this instance. | Contact technical support. |
| APIG.1137 | 403 | No permissions to perform operations on this authorizer. | Ensure that the custom authorizer belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1140 | 403 | No permissions to perform operations on this feature. | Ensure that the feature belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1200 | 403 | No permissions to perform operations on this API Swagger file. | Ensure that the Swagger file belongs to your account. If you are an IAM user, apply for the required permissions. |
| APIG.1301 | 403 | No permissions to perform operations on this domain | The domain to be operated must be under your own account.  |
| APIG.3100 | 403 | The number of resources exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3101 | 403 | The number of API groups exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3102 | 403 | The number of APIs exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3103 | 403 | The number of apps exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3104 | 403 | The number of environments exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3105 | 403 | The number of signature keys exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3106 | 403 | The number of variables exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3107 | 403 | The number of request throttling policies exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3108 | 403 | The number of domain names exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3109 | 403 | The number of VPC channels exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3110 | 403 | The number of cloud servers in the VPC channel exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3111 | 403 | The number of parameters in req_params exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3112 | 403 | The number of access control policies exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3113 | 403 | The number of API backend policies exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3114 | 403 | The number of policy conditions exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3116 | 403 | The number of authorizers exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3117 | 403 | The number of identity sources exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3125 | 403 | The number of APIs in the API group exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3127 | 403 | The number of APIs has reached the upper limit. A maximum of xxx APIs can be imported at a time. | Reduce the number of APIs to import. |
| APIG.3131 | 403 | The number of AppCodes exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3132 | 403 | The number of Swagger APIs in the API group exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3133 | 403 | The number of API tags exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3136 | 403 | The number of responses exceeds the maximum allowed limit. | Contact technical support to increase the quota. |
| APIG.3150 | 403 | The number of orchestration rules exceeds the maximum. | Contact technical support to increase the quota of orchestration rules. |
| APIG.3151 | 403 | The number of orchestration rules bound to the API exceeds the maximum. | Contact technical support to increase the quota of orchestration rules that can be bound to the API. |
| APIG.3411 | 403 | The APIs belong to different tenants. | This operation is not allowed. |
| APIG.3412 | 403 | The API provider has been frozen. | Contact technical support. |
| APIG.3414 | 403 | The VPC channel is already being used by another API. | Delete the API associated with the VPC channel and then delete the VPC channel. |
| APIG.3415 | 403 | The API group cannot be deleted because it contains APIs. | Delete the APIs in the API group and then delete the API group. |
| APIG.3416 | 403 | The API cannot be deleted because it has been published. | Take the API offline and then delete it. |
| APIG.3418 | 403 | The environment contains published APIs. | This operation is not allowed. |
| APIG.3420 | 403 | The API group is no longer available on the marketplace. | Check whether the API group has been listed on the marketplace. |
| APIG.3447 | 403 | The access control policy cannot be deleted because it has been bound to APIs. | Delete the APIs bound with the access control policy and then delete the access control policy. |
| APIG.3451 | 403 | The request throttling policy cannot be deleted because it has been bound to APIs. | Delete the APIs bound with the request throttling policy and then delete the request throttling policy. |
| APIG.3471 | 403 | The operation cannot be performed on this type of VPC channel. | This operation is not allowed. |
| APIG.3472 | 403 | The load balancer is already being used by another VPC channel. | Unbind the load balancer from the VPC channel. |
| APIG.3473 | 403 | The load balancer has already been bound to another endpoint service. | This operation is not allowed. |
| APIG.3474 | 403 | The API group ID in the URL does not match the API group to which the URL domain has been bound. | Change the API group specified in the URL to the API group associated with the domain name. |
| APIC.7301 | 404 | Instance spec not found | Use a valid instance spec. |
| APIC.7302 | 404 | Instance not found | Check whether the instance exists, and use a valid instance ID. |
| APIC.7307 | 404 | The security group does not exist in the VPC. | Use an existing security group. |
| APIC.7310 | 404 | The region does not have any AZs. | Use another region. |
| APIC.7311 | 404 | The NAT EIP does not exist in the VPC. | Use an existing NAT EIP. |
| APIC.7314 | 404 | The VPC Endpoint of the gateway does not exist. | Contact technical support to check the VPC Endpoint. |
| APIG.3001 | 404 | The API group does not exist | Check whether the API group exists. |
| APIG.3002 | 404 | The API does not exist. | Check whether the API exists. |
| APIG.3003 | 404 | The environment does not exist. | Check whether the environment exists. |
| APIG.3004 | 404 | The app does not exist. | Check whether the app exists. |
| APIG.3005 | 404 | The request throttling policy does not exist. | Check whether the request throttling policy exists. |
| APIG.3006 | 404 | The access control policy does not exist. | Check whether the access control policy exists. |
| APIG.3007 | 404 | The configuration does not exist. | Check whether the configuration exists. |
| APIG.3008 | 404 | The excluded configuration does not exist. | Check whether the excluded configuration exists. |
| APIG.3009 | 404 | The app authorization record does not exist. | Check whether the app authorization record exists. |
| APIG.3010 | 404 | The access control policy binding record does not exist. | Check whether the access control policy binding record exists. |
| APIG.3011 | 404 | The environment variable does not exist. | Check whether the environment variable exists. |
| APIG.3012 | 404 | The request throttling policy binding record does not exist. | Check whether the request throttling policy binding record exists. |
| APIG.3013 | 404 | The excluded request throttling configuration does not exist. | Check whether the excluded request throttling configuration exists. |
| APIG.3014 | 404 | The pre-subscription record does not exist. | Check whether the purchasing record exists. |
| APIG.3015 | 404 | The API publication record does not exist. | Check whether the API publication record exists. |
| APIG.3016 | 404 | The API group listing information does not exist. | Check whether the API group has been listed on the marketplace. |
| APIG.3017 | 404 | The signature key does not exist. | Check whether the signature key exists. |
| APIG.3018 | 404 | The signature key binding record does not exist. | Check whether the signature key binding record exists. |
| APIG.3019 | 404 | The function URN does not exist. | Check whether the function URN exists. |
| APIG.3020 | 404 | The URL domain does not exist. | Check whether the domain name exists. |
| APIG.3021 | 404 | The SSL certificate does not exist. | Check whether the SSL certificate exists. |
| APIG.3022 | 404 | The API version does not exist. | Check whether the API version exists. |
| APIG.3023 | 404 | The VPC channel does not exist. | Check whether the VPC channel exists. |
| APIG.3024 | 404 | The cloud server does not exist. | Check whether the cloud server exists in the VPC channel. |
| APIG.3025 | 404 | The certificate does not exist. | Check whether the certificate exists. |
| APIG.3030 | 404 | The instance does not exist. | Check whether the instance exists. |
| APIG.3072 | 404 | The specified task does not exist | The specified task does not exist |
| APIG.3081 | 404 | The authorizer does not exist. | Check whether the custom authorizer exists. |
| APIG.3082 | 404 | The AppCode does not exist. | Check whether the AppCode exists. |
| APIG.3087 | 404 | The feature configuration does not exist. | Check whether the feature configuration exists. |
| APIG.3090 | 404 | The API Swagger file does not exist. | Check whether the Swagger file exists. |
| APIG.3092 | 404 | The ECS does not exist. | The ECS has already been deleted, or the ECS ID is incorrect. |
| APIG.3094 | 404 | Instance task does not exist. | Instance task is deleted or task ID is invalid. |
| APIG.3095 | 404 | The orchestrations does not exist | Check whether the orchestration rule corresponding to orchestration_id in the request parameter exists. |
| APIG.3097 | 404 | The binding record of this SSL certificate and domain name does not exist. | Check whether the binding record exists. |
| APIC.7701 | 409 | Instance status conflict. | Try again after the gateway upgrade is complete. |
| APIC.7707 | 409 | Scaling up to the same specifications is not allowed. | Scale up to other specifications. |
| APIC.7709 | 409 | Public network access is enabled for the gateway. | Disable public network access and try again. |
| APIC.7710 | 409 | ELB is available only when the instance is in the Available state. | Contact technical support to restore the gateway status to Running, and try again. |
| APIC.7711 | 409 | Public inbound access is enabled for the instance. | Disable public inbound access and try again. |
| APIC.7712 | 409 | The gateway operation has already been locked. | Pay the order. |
| APIG.1149 | 409 | No permission for this instance task. | Use a token of the correct project. |
| APIG.3491 | 409 | The default response cannot be deleted. | This operation is not allowed. |
| APIG.3492 | 409 | The default response name cannot be modified. | This operation is not allowed. |
| APIG.3707 | 409 | Only published APIs can be bound with plug-ins. | Publish the API and try again. |
| APIG.3708 | 409 | The key usage of the certificate does not match | Use matched key usage |
| APIG.3709 | 409 | The signature algorithm of the certificate does not match | Change signature algorithm type |
| APIG.3711 | 409 | A configuration parameter can be modified only once per minute. | Try again after 1 minute. |
| APIG.3712 | 409 | User domain does not match. | Check the domain info. |
| APIG.3716 | 409 | The orchestration rule is currently in use by another API. | Unbind the orchestration rule from the API. |
| APIG.3718 | 409 | An instance task is currently being processed. | Start a new task after the current one is complete. |
| APIG.3719 | 409 | The load balance channel is referenced by another load balance channel and cannot be deleted. | Delete the referencing load balance channel first. |
| APIG.3458 | 412 | The feature is not supported by the current instance. | Contact technical support. |
| APIG.3713 | 412 | orchestration_mapped_param cannot be modified. | Do not modify orchestration_mapped_param. |
| APIG.3714 | 412 | The backend request protocol does not support SM cryptographic algorithms. | Change the protocol to HTTPS. |
| APIC.7253 | 500 | Internal configuration error. | Check the internal configuration. |
| APIC.9000 | 500 | Failed to request internal service | Contact technical support to view the background logs. |
| APIC.9005 | 500 | Order creation failed. | Contact technical support to view background logs related to CBC. |
| APIC.9007 | 500 | Failed to access VPCEP | Contact technical support to view logs related to VPCEP. |
| APIC.9100 | 500 | Failed to access the database. | Contact technical support to view background logs related to the database. |
| APIC.9200 | 500 | Failed to query AZ information. | Contact technical support to view the background logs. |
| APIC.9204 | 500 | Failed to bind the EIP. | Contact technical support to view the background logs. |
| APIC.9209 | 500 | Failed to access EPS. | Contact technical support to view logs related to EPS. |
| APIC.9999 | 500 | System error. Contact technical support. | Contact technical support to view background logs of the management plane and locate the fault. |
| APIG.1029 | 500 | PDP5 cannot be connected. | Check the PDP5 connection. |
| APIG.3500 | 500 | Failed to synchronize data to etcd. | Contact technical support. |
| APIG.9002 | 500 | Invalid function URN. | Use a valid function URN. |
| APIG.9003 | 500 | Statistics Center request failed. | Contact technical support. |
| APIG.9004 | 500 | IAM request failed. | Contact technical support. |
| APIG.9005 | 500 | VPC request failed. | Contact technical support. |
| APIG.9006 | 500 | DNS request failed. | Contact technical support. |
| APIG.9007 | 500 | ELB request failed. | Contact technical support. |
| APIG.9008 | 500 | Too many requests. Try again later. | Please try again later. |
| APIG.9013 | 500 | Synchronize CCMS data failed | Contact technical support. |
| APIG.9999 | 500 | Internal Server Error | Contact technical support. |

