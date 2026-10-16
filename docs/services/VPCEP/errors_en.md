# VPCEP (VPCEP) Error Codes

This file is the model error code table for all operations of the service VPCEP. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| EndPoint.0002 |  | Parameter error. | Check whether the parameter is correct. |
| EndPoint.0006 |  | Invalid limit. | Enter a correct limit. |
| EndPoint.0007 |  | Invalid action. | Enter a correct action. |
| EndPoint.0009 |  | The remote address does not match. | Check whether you have the access permission. |
| EndPoint.0010 |  | Invalid offset. | Enter a correct offset. |
| EndPoint.0014 |  | Invalid project ID. | Enter a correct project ID. |
| EndPoint.0015 |  | Invalid specification. | Enter a correct specification. |
| EndPoint.0016 |  | The number of batch operated resources exceeded the limit. | Reduce the number of resources to be batch operated. |
| EndPoint.0017 |  | Invalid sort_key. | Enter a correct sort key. |
| EndPoint.0018 |  | Invalid sort_dir. | Enter a correct sort DIR. |
| EndPoint.0019 |  | Invalid status. | Enter a correct status. |
| EndPoint.0020 |  | Invalid VPC ID. | Enter a correct VPC ID. |
| EndPoint.0021 |  | Invalid marker_id. | Enter a correct marker ID. |
| EndPoint.0022 |  | The number of requests exceeded the limit. Please try later. | Try again later. |
| EndPoint.0023 |  | Invalid subnet_id. | Enter a correct subnet ID. |
| EndPoint.1003 |  | Invalid service name. | Enter a correct service name. |
| EndPoint.1004 |  | Invalid request. | Enter a correct request body. |
| EndPoint.1008 |  | Failed to obtain the token. | Contact customer service. |
| Endpoint.1018 |  | Endpoint.1018 | Contact customer service. |
| EndPoint.1019 |  | Invalid route table ID. | Enter a correct route table ID. |
| EndPoint.2001 |  | The VPC does not exist. | Enter a correct VPC ID for the current tenant. |
| EndPoint.2002 |  | The request input parameter is empty. | Please input a correct parameter. |
| EndPoint.2003 |  | The endpoint service does not exist. | Enter a VPC endpoint service. |
| EndPoint.2004 |  | The endpoint service is unavailable. | Try again later. If the fault persists, contact customer service. |
| EndPoint.2009 |  | The specification information does not exist. | Enter a correct specification. |
| EndPoint.2011 |  | The input parameter VPC ID is empty. | Enter a valid VPC ID. |
| EndPoint.2012 |  | You have no permission to connect to the VPC endpoint service. | Check whether you have the access permission. |
| EndPoint.2013 |  | The endpoint does not belong to the endpoint service. | Check whether the VPC endpoint is correct. |
| EndPoint.2014 |  | The endpoint has been connected to the endpoint service. | Connected. You do not need to connect again. |
| EndPoint.2015 |  | The endpoint has been frozen. | Contact customer service to confirm the freezing reason. |
| EndPoint.2016 |  | The endpoint pool IP address does not exist. | Contact customer service. |
| EndPoint.2017 |  | Invalid endpoint ID. | Enter a correct VPC endpoint ID. |
| EndPoint.2018 |  | The endpoint is being deleted. | Select an available VPC endpoint. |
| EndPoint.2019 |  | The endpoint is being created. | Try again later. |
| EndPoint.2020 |  | qrMac or sgMac does not exist. | Contact customer service. |
| EndPoint.2021 |  | Failed to query the VPC. | Contact customer service. |
| EndPoint.2022 |  | Failed to create an endpoint. | Contact customer service. |
| EndPoint.2023 |  | CIDR is not found. | Contact customer service. |
| EndPoint.2024 |  | shadowVpc or shadowPort does not exist. | Contact customer service. |
| EndPoint.2025 |  | The endpoint port does not exist. | Contact customer service. |
| EndPoint.2026 |  | VNI is empty. | Contact customer service. |
| EndPoint.2027 |  | Invalid action. | Contact customer service. |
| EndPoint.2028 |  | The endpoint service port or protocol is empty. | Enter a valid port number or protocol. |
| EndPoint.2029 |  | The requested endpoint service ID is empty. | Enter a valid VPC endpoint service ID. |
| EndPoint.2031 |  | Only one endpoint is allowed. | A VPC endpoint service allows accepting or rejecting only one VPC endpoint. |
| EndPoint.2033 |  | The entered parameter enable_dns is invalid. | Enter a valid parameter. |
| EndPoint.2034 |  | The entered parameter enable_dns is incorrect. | Enter a valid parameter. |
| EndPoint.2035 |  | The system parameter dns.enable is invalid. | Contact customer service. |
| EndPoint.2037 |  | The current network does not belong to the VPC. | Check whether the parameter is correct. |
| EndPoint.2038 |  | The pool does not exist. | Contact customer service. |
| EndPoint.2039 |  | The route table is being used by another VPC endpoint. | Contact customer service. |
| EndPoint.2040 |  | The VPC endpoint has no route table bound. | Contact customer service. |
| EndPoint.3001 |  | Failed to create a port. | Contact customer service. |
| EndPoint.3002 |  | Invalid permission. | Contact customer service. |
| EndPoint.3003 |  | Invalid port ID. | Contact customer service. |
| EndPoint.3004 |  | Invalid port. | Contact customer service. |
| EndPoint.3005 |  | Failed to delete the endpoint service. | Contact customer service. |
| EndPoint.3006 |  | The endpoint service is being used. | Contact customer service. |
| EndPoint.3008 |  | The port does not exist. | Contact customer service. |
| EndPoint.3009 |  | Invalid CIDR. | Contact customer service. |
| EndPoint.3010 |  | Invalid IP address. | Enter a correct IP address. |
| EndPoint.3011 |  | Parameter IP is not required to create an endpoint service (interface). | Enter a correct request body. |
| EndPoint.3013 |  | endpointService interface vlan can't have vpcId. | Enter a correct request body. |
| EndPoint.3014 |  | endpointService interface can't have cidr. | Enter a correct request body. |
| EndPoint.3015 |  | endpointService gateway vlan can't have portId. | Enter a correct request body. |
| EndPoint.3016 |  | endpointService gateway vlan can't have ip. | Enter a correct request body. |
| EndPoint.3017 |  | Invalid CIDRs. | Enter correct CIDRs. |
| EndPoint.3018 |  | endpointService gateway vlan can't have vpcId. | Enter a correct request body. |
| EndPoint.3021 |  | Invalid serverType. | Enter a valid parameter. |
| EndPoint.3022 |  | Failed to create a network. | Contact customer service. |
| EndPoint.3023 |  | Failed to create a subnet. | Contact customer service. |
| EndPoint.3035 |  | Invalid action. | Enter a correct action. |
| EndPoint.3036 |  | Invalid permissions. | Enter a correct request body. |
| EndPoint.3040 |  | Failed to add a rollback task. | Contact customer service. |
| EndPoint.3042 |  | The port ID does not belong to the current VPC. | Enter a correct request body. |
| EndPoint.3043 |  | The service port is invalid. | Enter a correct request body. |
| EndPoint.3044 |  | The parameter ports conflicted with ports in an existing endpoint service. | Enter a correct request body. |
| EndPoint.3045 |  | Other properties cannot be modified in the current endpoint service state. | Enter a correct request body. |
| EndPoint.3046 |  | The IP address conflicted with an existing endpoint service. | Enter a correct request body. |
| EndPoint.3048 |  | Invalid netType. | Enter a valid value. |
| EndPoint.3049 |  | The maximum number of whitelist records has been reached. | Delete invalid whitelist records or add an asterisk (*). |
| EndPoint.3051 |  | Endpoint service vip port id is invalid. | Enter a correct value. |
| EndPoint.3052 |  | portId and ip cannot be modified at the same time. | Enter a correct request body. |
| EndPoint.3053 |  | vipPortId and ip cannot be modified at the same time. | Enter a correct request body. |
| EndPoint.3054 |  | portId or vipPortId cannot be modified. | Enter a correct request body. |
| EndPoint.3055 |  | ip cannot be modified. | Enter a correct request body. |
| EndPoint.3056 |  | The maximum of VPC endpoint services using the same IP address has been reached. | Contact customer service. |
| EndPoint.3057 |  | cidr cannot be modified. | Enter a correct request body. |
| EndPoint.3058 |  | The domain name is invalid. | Enter a correct domain name. |
| EndPoint.3059 |  | The domain name already exists. | Contact customer service. |
| EndPoint.3060 |  | You have no permission to add domain names. | Contact customer service. |
| EndPoint.3061 |  | The maximum number of domain names has reached. | Contact customer service. |
| EndPoint.3062 |  | Invalid endpoint service ID. | Enter a correct parameter. |
| EndPoint.3063 |  | Invalid port ID. | Enter a correct port ID. |
| EndPoint.3066 |  | The tag cannot be empty. | Enter a correct request body. |
| EndPoint.3067 |  | The tag key cannot be duplicated. | Enter a correct request body. |
| EndPoint.3068 |  | Tag keys and values should meet relevant requirements. | Enter a correct request body. |
| EndPoint.3069 |  | The maximum number of tags has been reached. | Contact customer service. |
| EndPoint.3070 |  | Invalid resource type. | Contact customer service. |
| EndPoint.3071 |  | The tag value cannot be duplicated. | Contact customer service. |
| EndPoint.3072 |  | The tag key size is invalid. | Enter a correct tag key. |
| EndPoint.3073 |  | The tag value size is invalid. | Enter a correct tag value. |
| EndPoint.3074 |  | The maximum of ports has been reached. | Contact customer service. |
| EndPoint.3075 |  | The protocol is invalid. | Contact customer service. |
| EndPoint.3076 |  | Invalid service name. | Enter a valid service name. |
| EndPoint.4001 |  | Failed to query the subnet. | Contact customer service. |
| EndPoint.4002 |  | Failed to create a subnet. | Contact customer service. |
| EndPoint.4003 |  | Failed to delete the subnet. | Contact customer service. |
| EndPoint.4005 |  | Failed to query the network. | Contact customer service. |
| EndPoint.4006 |  | Failed to create a network. | Contact customer service. |
| EndPoint.4007 |  | Failed to delete the network. | Contact customer service. |
| EndPoint.4009 |  | Failed to query the port. | Contact customer service. |
| EndPoint.4010 |  | Failed to create a port. | Contact customer service. |
| EndPoint.4011 |  | Failed to delete the port. | Contact customer service. |
| EndPoint.4013 |  | Failed to query the proxy. | Contact customer service. |
| EndPoint.4014 |  | Failed to query the router. | Contact customer service. |
| EndPoint.4015 |  | The router is not found. | Contact customer service. |
| EndPoint.4016 |  | Failed to add an interface router. | Contact customer service. |
| EndPoint.4017 |  | Failed to delete the interface router. | Contact customer service. |
| EndPoint.4018 |  | Failed to add an extension router. | Contact customer service. |
| EndPoint.4019 |  | Failed to delete the extension router. | Contact customer service. |
| EndPoint.4020 |  | Failed to query Neutron L3 Agent. | Contact customer service. |
| EndPoint.4025 |  | The specification is being used. | Contact customer service. |
| EndPoint.4026 |  | Failed to query the default route table of the VPC. | Contact customer service. |
| EndPoint.4027 |  | Failed to query route tables of the VPC. | Contact customer service. |
| EndPoint.4028 |  | Failed to add routes to the VPC's route table. | Contact customer service. |
| EndPoint.4029 |  | Failed to remove routes from the VPC's route table. | Contact customer service. |
| EndPoint.4030 |  | The route table is not found. | Contact customer service. |
| EndPoint.0003 |  | Authentication failed or authentication information is invalid. |  |
| EndPoint.0004 |  | Authentication information is incorrect or you have no permissions. | Check whether the permission is enabled. |
| EndPoint.0005 |  | The requested resource does not exist. | Check whether input parameters are correct. |
| EndPoint.2006 |  | The requested endpoint does not exist. | Enter a correct VPC endpoint. |
| EndPoint.2007 |  | The endpoint information does not exist. | Enter a correct VPC endpoint and check whether the endpoint is deleted. |
| EndPoint.2008 |  | The endpoint has been deleted. | Check whether the VPC endpoint is deleted. |
| EndPoint.2030 |  | markerId is empty. | 	
Enter a valid marker ID. |
| EndPoint.4004 |  | The subnet is not found. | Check the entered subnet ID. If the fault persists, contact customer service. |
| EndPoint.4008 |  | Network is unavailable. | Contact customer service. |
| EndPoint.4012 |  | The port is not found. | Contact customer service. |
| EndPoint.4021 |  | Neutron L3 Agent is not found. | Contact customer service. |
| EndPoint.0001 |  | System error. Please retry. | Try again. If the fault persists, contact customer service. |
| EndPoint.0011 |  | The request body is null. | Enter the request body again. |
| EndPoint.0012 |  | The request header is null. | Enter a request header. |
| EndPoint.0013 |  | The request timed out. | Contact customer service if the problem persists after a retry. |
| EndPoint.2010 |  | The input parameter subnet ID is empty. | Contact customer service if the problem persists after a retry. |
| EndPoint.2041 |  | Invalid Port IP address. | Enter a correct port IP address. |
| EndPoint.2042 |  | The Port IP is in use. | Enter a correct port IP address. |
| EndPoint.2043 |  | The Port IP is not vaild for the subnet. | Enter a correct port IP address. |
| EndPoint.2044 |  | Invalid whitelist. | Enter a correct parameter. |
| EndPoint.2045 |  | The maximum number of whitelist records has been reached. | Contact technical support. |
| EndPoint.2046 |  | Can not modify a specified mac endpoint.can not modify a specified mac endpoint. | Contact technical support. |
| EndPoint.2047 |  | The VPC endpoint in the Failed status cannot be modified. | Select a valid VPC endpoint. |
| EndPoint.2048 |  | The VPC endpoint policy is invalid. | Enter a correct parameter. |
| EndPoint.2049 |  | The VPC endpoint has no policy associated. | Contact technical support. |
| EndPoint.2050 |  | The endpoint has been disable. | Contact technical support. |
| EndPoint.2051 |  | The current endpoint is switching to new pool. | Please try again later. |
| EndPoint.2052 |  | The current endpoint does not need to be rolled back. | Contact technical support. |
| EndPoint.1005 |  | DNS service Failed: Failed to create a DNS zone. | Contact customer service. |
| EndPoint.6070 |  | DNS service Failed: Failed to create a DNS zone. | The VPC endpoint service is already in advanced mode and does not need to be upgraded. |

