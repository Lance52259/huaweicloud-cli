# NAT (NAT) Error Codes

This file is the model error code table for all operations of the service NAT. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| NAT.0001 |  | Invalid timestamp. | Make sure that you enter the time in the correct format. |
| NAT.0002 |  | Invalid request parameter. | Check whether the input parameter is correct. |
| NAT.0006 |  | NAT gateway deletion failed because its rule has not been deleted. | Check whether there are SNAT or DNAT rules using this NAT gateway. |
| NAT.0007 |  | The database is abnormal. | Contact technical support. |
| NAT.0008 |  | The subnet is not connected to the virtual router. | Add the subnet to the router port. |
| NAT.0009 |  | The resource is in use. | Check whether the resource is in use. |
| NAT.0010 |  | No subnets added in this VPC. | Check whether a subnet is added in this VPC. If no, add one. |
| NAT.0012 |  | A NAT gateway has been created for this subnet. | Select a subnet for which no NAT gateway has been created. |
| NAT.0014 |  | description contains more than 255 characters. | Enter a maximum of 255 characters. |
| NAT.0015 |  | name contains more than 255 characters. | Enter a maximum of 255 characters. |
| NAT.0016 |  | The value of spec is not 1, 2, 3, or 4. | Set spec to 1, 2, 3, or 4. |
| NAT.0017 |  | router_id is an invalid UUID. | Enter a valid router_id. |
| NAT.0018 |  | internal_network_id is an invalid UUID. | Enter a valid internal_network_id. |
| NAT.0022 |  | The subnet for which the SNAT rule is configured conflicts with the VPC subnet. | Specify either network_id or cidr. |
| NAT.0026 |  | The ID of the floating IP address is not found. | Check whether the floating IP address ID is correct. |
| NAT.0101 |  | NAT gateway request error. | Troubleshoot the fault as prompted or contact technical support. |
| NAT.0102 |  | The system is busy. Please try again later. | Try again later. |
| NAT.0103 |  | The NAT gateway is not activated. | If the NAT gateway is not in the running state for a long time, contact technical support. |
| NAT.0104 |  | The NAT gateway is frozen. | Check the NAT gateway status. The gateway may be frozen due to arrears and cannot be updated. |
| NAT.0106 |  | Concurrent operations on the NAT gateway conflict. | Contact technical support. |
| NAT.0107 |  | Failed to create the internal port of the NAT gateway. | Contact technical support. |
| NAT.0108 |  | Failed to bind the internal port to the NAT gateway. | Contact technical support. |
| NAT.0109 |  | NAT Gateway does not support IPv6 EIPs. | Bind an IPv4 EIP. |
| NAT.0110 |  | Failed to select the gateway node. | Contact technical support. |
| NAT.0111 |  | Failed to obtain the gateway node IP address. | Contact technical support. |
| NAT.0112 |  | Failed to obtain the Virtual Private Cloud (VPC) route table. | Contact technical support. |
| NAT.0113 |  | The maximum number of NAT gateways has been reached. | Create a NAT gateway in another VPC or delete existing NAT gateways in this VPC. |
| NAT.0201 |  | Incorrect SNAT rule parameter. | Check whether the SNAT rule is correctly configured or contact technical support. |
| NAT.0202 |  | The subnet for which the SNAT rule is configured conflicts with the VPC subnet. | Do not configure both Cidr and Network_id when you are configuring an SNAT rule. |
| NAT.0203 |  | Invalid CIDR block. | Enter a valid CIDR block, for example, 192.168.0.0/24. |
| NAT.0204 |  | Invalid SNAT rule type. | If the SNAT rule is configured for servers in a VPC, Source_Type is optional or must be set to 0. |
| NAT.0205 |  | The CIDR block is not a subset of the VPC subnet. | Enter a subset of the subnet CIDR block. For example, if the subnet is 192.168.0.0/24, cidr can be 192.168.0.0/25. |
| NAT.0206 |  | The CIDR block of the SNAT rule conflicts with the subnet CIDR block. | If the SNAT rule is configured for subnets connected to a VPC through Direct Connect or Cloud Connect, the CIDR block cannot conflict with the VPC subnet CIDR block. |
| NAT.0207 |  | The CIDR block conflicts with the existing one. | Enter a CIDR block that does not conflict with existing ones. |
| NAT.0208 |  | The rule already exists. | Select a subnet that has no SNAT rules configured. |
| NAT.0210 |  | The public IP address UUID of the SNAT rule is invalid. | Enter a valid UUID. |
| NAT.0211 |  | The maximum number of EIPs that can be bound to the SNAT rule has been reached. | Ensure that the number of EIPs does not exceed the maximum number allowed. |
| NAT.0212 |  | Failed to bind the EIP to or unbind the EIP from the SNAT rule. | Contact technical support. |
| NAT.0301 |  | Incorrect DNAT rule parameter. | Check whether the DNAT rule is correctly configured or contact technical support. |
| NAT.0302 |  | Invalid DNAT rule protocol. | Configure a valid protocol. The number can be 6, 17, or 0, corresponding to protocols TCP, UDP, and ANY, respectively. |
| NAT.0303 |  | Invalid port in the DNAT rule. | Configure a valid internal port and external port. Supported range: 0 to 65535 |
| NAT.0304 |  | The internal network information in this DNAT rule conflicts with that in existing DNAT rules. | Enter a VM port ID, or private IP address and internal port, that does not conflict with existing DNAT rules. |
| NAT.0305 |  | The external network information in this DNAT rule conflicts with that in existing DNAT rules. | Enter a floating IP address ID, external port number, and protocol that do not conflict with those in existing DNAT rules. |
| NAT.0306 |  | Incorrect request for the DNAT rule. | Set both the internal port and external port to 0 and protocol to ANY to make the configurations take effect. |
| NAT.0307 |  | The port ID in this DNAT rule conflicts with that in an existing DNAT rule. | Change the VM port ID to create a new DNAT rule or modify this DNAT rule. |
| NAT.0308 |  | The private IP address configured in the DNAT rule conflicts with that in an existing DNAT rule. | Change the private IP address or modify this DNAT rule. |
| NAT.0309 |  | The maximum number of DNAT rules has been reached. | Ensure that the number of DNAT rules added to the NAT gateway is within the upper limit. |
| NAT.0310 |  | Some parameters of this DNAT rule are not configured. | Check whether port_id and private_ip are configured. If no, configure at least one of them. |
| NAT.0311 |  | Invalid private IP address in the DNAT rule. | Configure a valid private IP address. |
| NAT.0312 |  | Virtual IP addresses are not supported. | Configure a valid private IP address. |
| NAT.0313 |  | The maximum number of DNAT rules has been reached. | The maximum number of DNAT rules that are allowed to have the same floating IP address bound has been reached. |
| NAT.0314 |  | The maximum number of DNAT rules that can be added in batches has been reached. | Reduce the number of DNAT rules and then add them in batches. |
| NAT.0315 |  | Invalid VM port ID in the DNAT rule. | Configure a valid VM port ID. |
| NAT.0316 |  | VtepIp must be specified. | Delete this DNAT rule and create a new one, or contact technical support. |
| NAT.0317 |  | The DNAT rule contains mutually exclusive parameters. | Configure either port_id or private_ip. |
| NAT.0318 |  | The DNAT rule has been frozen and cannot be updated. | Check whether the floating IP address bound to the DNAT rule is in arrears or whether the user account is in arrears. |
| NAT.0401 |  | The EIP is frozen. | Select an EIP that is not frozen. |
| NAT.0402 |  | The EIP has been bound to a port. | Select an EIP that has not been bound to any resource. For example, if an EIP has been bound to an ECS, it cannot be bound to a NAT gateway. |
| NAT.0403 |  | The EIP has been used by an SNAT rule. | Select another EIP. |
| NAT.0404 |  | The EIP has been bound to a NAT gateway. | Select another EIP. |
| NAT.0405 |  | The EIP is in use. | Select another EIP. |
| NAT.0407 |  | The EIP has been bound to a rule. | Select an EIP that is not in use. |
| NAT.0408 |  | A DNAT rule cannot share an EIP with another DNAT rule in which mapping to a specific port is not set. | Select another EIP. |
| NAT.0409 |  | An SNAT rule cannot share an EIP with a DNAT rule in which mapping to a specific port is not set. | Select another EIP. |
| NAT.0410 |  | Invalid floating IP address. | Enter a valid floating IP address. |
| NAT.1010 |  | Parsing JSON request failed. | Check whether the request parameters are in the correct format. |
| NAT.1015 |  | Invalid tag. | Enter a valid tag value. |
| NAT.1016 |  | The maximum number of tags has been reached. | Add up to %s tags. |
| NAT.1022 |  | The private NAT gateway cannot be created because your account has been suspended. | Check whether your account is suspended and contact technical support. |
| NAT.1023 |  | The private NAT gateway cannot be created because your account has been frozen. | Check whether your account is frozen and contact technical support. |
| NAT.1101 |  | The subnet where the transit IP address is located is unavailable. | Contact technical support. |
| NAT.1201 |  | Only one downlink_vpc can be entered. | Enter only one downlink_vpc. |
| NAT.1202 |  | The private NAT gateway cannot be deleted because it has rules. | Delete a private NAT gateway after deleting all its rules. |
| NAT.1204 |  | The maximum number of private NAT gateways in the VPC has been reached. | Use another VPC or delete other private NAT gateways in this VPC. |
| NAT.1206 |  | The private NAT gateway can be updated only to different specifications. | Update the private NAT gateway to different specifications. |
| NAT.1207 |  | The maximum number of rules that can be added on the private NAT gateway of the new specifications has been exceeded, so the gateway specifications cannot be updated. The maximum number of NAT gateway rules has been reached. No more rules can be created. | Ensure that the number of rules added on the private NAT gateway does not exceed the maximum number of rules after the update. Delete some rules or update the private NAT gateway to more robust specifications. |
| NAT.1208 |  | Operation not allowed. The private NAT gateway has been frozen. | Check whether your private NAT gateway is frozen and contact technical support. |
| NAT.1306 |  | Invalid parameters in the request body of the DNAT rule. | Set protocol to any, internal_service_port to 0, and transit_service_port to 0. |
| NAT.1311 |  | Either network_interface_id or private_ip_address must be specified. | Specify network_interface_id or private_ip_address. |
| NAT.1404 |  | There are no available IP addresses in the subnet. | Contact technical support. |
| NAT.1405 |  | Invalid IP address in the subnet. | Contact technical support. |
| NAT.1501 |  | Either virsubnet_id or cidr must be specified. | Specify virsubnet_id or cidr. |
| NAT.1502 |  | Invalid cidr. | Enter a valid CIDR block, for example, 192.168.0.0/24. |
| NAT.1506 |  | The maximum number of transit IP addresses that can be selected for the SNAT rule has been exceeded. | Enter only one transit IP address. |
| NAT.1507 |  | Invalid transit_ip_id. | Enter the transit_ip_id value in UUID format. |
| VPC.0002 |  | The AZ is left blank. | Check whether availability_zone in the request body for creating a subnet is left blank. |
| VPC.0004 |  | The VPC status is abnormal. | Try again later or contact technical support. |
| VPC.0007 |  | The tenant ID in the URL is different from that parsed in the token. | Contact technical support. |
| VPC.0011 |  | Invalid enterprise project ID. | Enter a valid enterprise project ID. |
| VPC.0014 |  | Unavailable enterprise project. | Use the ID of an available enterprise project. |
| VPC.2000 |  | NAT gateway request error. | Contact technical support. |
| VPC.2001 |  | Incorrect NAT gateway parameter. | Check whether the NAT gateway is correctly configured or contact technical support. |
| VPC.2002 |  | Invalid request parameter. | Check whether the input parameter is correct. |
| VPC.2004 |  | The NAT gateway is not activated. | If the NAT gateway is not in the running state for a long time, contact technical support. |
| VPC.2005 |  | The NAT gateway is not in the UP state. | Check whether the gateway has been frozen due to arrears or other reasons. |
| VPC.2006 |  | The NAT gateway is frozen. | Check whether the gateway is frozen due to arrears. If yes, it cannot be updated. |
| VPC.2007 |  | The NAT gateway is not found. | Check whether the NAT gateway ID is correct. |
| VPC.2008 |  | No subnets added in this VPC. | Contact technical support. |
| VPC.2009 |  | The subnet is not found. | Enter a valid subnet. |
| VPC.2010 |  | The default route already exists. | Delete the default route and then create a NAT gateway. |
| VPC.2011 |  | The router is not found. | Check whether the entered router ID is correct. |
| VPC.2012 |  | The VPC already has a NAT gateway. | Select another VPC. |
| VPC.2013 |  | The subnet is not connected to the virtual router. | Add the subnet to the router port. |
| VPC.2014 |  | Incorrect SNAT rule parameter. | Check whether the SNAT rule is correctly configured or contact technical support. |
| VPC.2016 |  | NAT gateway deletion failed because its rule has not been deleted. | Contact technical support. |
| VPC.2018 |  | The rule already exists. | Select a subnet that has no SNAT rules configured. |
| VPC.2019 |  | The resource is in use. | Contact technical support. |
| VPC.2020 |  | Incorrect DNAT rule parameter. | Check whether the DNAT rule is correctly configured or contact technical support. |
| VPC.2022 |  | Invalid VM port ID in the DNAT rule. | Configure a valid VM port ID. |
| VPC.2023 |  | The internal network information in this DNAT rule conflicts with that in existing DNAT rules. | Enter a VM port ID, or private IP address and internal port, that does not conflict with existing DNAT rules. |
| VPC.2024 |  | The external network information in this DNAT rule conflicts with that in existing DNAT rules. | Enter a floating IP address ID, external port number, and protocol that do not conflict with those in existing DNAT rules. |
| VPC.2026 |  | The maximum number of DNAT rules that are allowed to have the same floating IP address bound has been reached. | Reduce the number of DNAT rules. |
| VPC.2027 |  | The port ID in this DNAT rule conflicts with that in an existing DNAT rule. | Change the VM port ID to create a new DNAT rule or modify this DNAT rule. |
| VPC.2028 |  | The private IP address configured in the DNAT rule conflicts with that in an existing DNAT rule. | Change the private IP address or modify this DNAT rule. |
| VPC.2029 |  | The DNAT rule has been frozen and cannot be updated. | Check whether the floating IP address bound to the DNAT rule is in arrears or whether the user account is in arrears. |
| VPC.2030 |  | The system is busy. Please try again later. | Try again later. |
| VPC.2031 |  | The subnet for which the SNAT rule is configured conflicts with the VPC subnet. | Do not configure both Cidr and Network_id when you are configuring an SNAT rule. |
| VPC.2032 |  | Invalid CIDR block. | Enter a valid CIDR block, for example, 192.168.0.0/24. |
| VPC.2033 |  | Invalid SNAT rule type. | If the SNAT rule is configured for servers in a VPC, Source_Type is optional or must be set to 0. If the SNAT rule is configured for servers in your on-premises data centers that are connected to a VPC through Direct Connect or your servers in another VPC, Source_Type must be set to 1. |
| VPC.2034 |  | The CIDR block is not a subset of the VPC subnet. | Enter a subset of the subnet CIDR block. For example, if the subnet is 192.168.0.0/24, cidr can be 192.168.0.0/25. |
| VPC.2035 |  | The CIDR block of the SNAT rule conflicts with the subnet CIDR block. | If the SNAT rule is configured for subnets connected to a VPC through Direct Connect or Cloud Connect, the CIDR block cannot conflict with the VPC subnet CIDR block. |
| VPC.2036 |  | The CIDR block conflicts with the existing one. | Enter a CIDR block that does not conflict with existing ones. |
| VPC.2037 |  | Virtual IP addresses are not supported. | Configure a valid private IP address. |
| VPC.2038 |  | The maximum number of DNAT rules has been reached. | Delete some DNAT rules. |
| VPC.2039 |  | The maximum number of EIPs bound to the SNAT rule has been reached. | Reduce the number of EIPs. |
| VPC.2040 |  | The public IP address ID of an SNAT rule cannot be left blank. | Enter a valid UUID. |
| VPC.2042 |  | The EIP has been used by an SNAT rule. | Select another EIP. |
| VPC.2043 |  | The EIP has been bound to a rule. | Select another EIP. |
| VPC.2044 |  | The public IP address UUID of the SNAT rule is invalid. | Enter a valid UUID. |
| VPC.2045 |  | Failed to select the gateway node. | Contact technical support. |
| VPC.2046 |  | Failed to obtain the gateway node IP address. | Contact technical support. |
| VPC.2047 |  | Failed to obtain the VPC route table. | Contact technical support. |
| VPC.2048 |  | Invalid timestamp. | Make sure that you enter the time in the correct format. |
| VPC.2049 |  | The database is abnormal. | Contact technical support. |
| VPC.2050 |  | Concurrent operations on the NAT gateway conflict. | Contact technical support. |
| VPC.2051 |  | Failed to create the internal port of the NAT gateway. | Contact technical support. |
| VPC.2052 |  | Failed to bind the internal port to the NAT gateway. | Contact technical support. |
| VPC.2053 |  | NAT Gateway does not support IPv6 EIPs. | Bind an IPv4 EIP. |
| VPC.2054 |  | Invalid DNAT rule protocol. | Configure a valid protocol. The number can be 6, 17, or 0, corresponding to protocols TCP, UDP, and ANY, respectively. |
| VPC.2055 |  | The DNAT rule contains mutually exclusive parameters. | Configure either port_id or private_ip. |
| VPC.2056 |  | Some parameters of this DNAT rule are not configured. | Check whether port_id and private_ip are configured. If no, configure at least one of them. |
| VPC.2057 |  | The maximum number of DNAT rules allowed to be added in batches has been exceeded. | Reduce the number of DNAT rules for batch addition. |
| VPC.2058 |  | VtepIp must be specified. | Contact technical support. |
| VPC.2059 |  | The EIP is frozen. | Select an EIP that is not frozen. |
| VPC.2060 |  | The EIP has been bound to a port. | Select an EIP that has not been bound to any resource. For example, if an EIP has been bound to an ECS, it cannot be bound to a NAT gateway. |
| VPC.2061 |  | The EIP has been bound to a NAT gateway. | Select another EIP. |
| VPC.2062 |  | The EIP is in use. | Select another EIP. |
| VPC.2069 |  | Invalid port in the DNAT rule. | Configure a valid internal port and external port. Supported range: 0 to 65535 |
| VPC.2070 |  | Incorrect request for the DNAT rule. | Set the private port number and public port number to 0 and Protocol to Any. |
| VPC.2071 |  | Invalid private IP address in the DNAT rule. | Configure a valid private IP address. |
| VPC.2073 |  | A DNAT rule cannot share an EIP with another DNAT rule in which mapping to a specific port is not set. | Select another EIP. |
| VPC.2074 |  | An SNAT rule cannot share an EIP with another DNAT rule in which mapping to a specific port is not set. | Select another EIP. |
| VPC.2075 |  | The description contains more than 255 characters. | Enter a maximum of 255 characters. |
| NAT.0105 |  | The NAT gateway is not found. (HTTP status code 400 indicates that the gateway to be deleted is not found. HTTP status code 404 indicates that the gateway that you created or queried is not found.) | Check whether the NAT gateway ID is available. |
| NAT.0025 |  | Token expired. | Check whether the token is within the validity period. |
| VPC.0008 |  | Invalid token. | Check whether the token in the request header is valid. |
| VPC.0009 |  | Real-name authentication failed. | Contact technical support. |
| VPC.0010 |  | Insufficient permissions to call the underlying system. | Obtain required permissions. |
| VPC.2201 |  | Insufficient fine-grained permissions. | Obtain required permissions. |
| VPC.2701 |  | You do not have permissions to perform this operation, or your account balance is insufficient. | Check whether your account balance is insufficient or whether your account has been frozen. |
| NAT.0004 |  | The router is not found. | Check whether the entered router ID is correct. |
| NAT.0005 |  | The subnet is not found. | Enter a valid subnet. |
| NAT.0013 |  | The route for the specified NAT gateway is not found. | Create a route for the specified NAT gateway. |
| NAT.0019 |  | The subnet ID is not found. | Check whether the subnet ID is available. |
| NAT.0020 |  | tenant_id is left blank or not found. | Check whether the tenant ID is available. |
| NAT.0021 |  | Nat_gateway_id is left blank or not found. | Check whether the NAT gateway ID is available. |
| NAT.0023 |  | The port ID is not found. | Check whether the port ID is available. |
| NAT.0024 |  | Floating_ip_id is left blank, not found, or is invalid. | Check whether the floating IP address ID is correct. |
| NAT.0209 |  | The SNAT rule is not found. | Check whether the SNAT rule ID is available. |
| NAT.0319 |  | The DNAT rule is not found. | Contact technical support. |
| NAT.1002 |  | The resource is not found. | Check whether the resource is available or contact technical support. |
| NAT.1003 |  | The subnet for which the SNAT rule is configured is not in the VPC of the private NAT gateway. | Ensure that the subnet for which the SNAT rule is configured is in the VPC of the private NAT gateway. |
| NAT.1009 |  | Port information is missing. | Contact technical support. |
| VPC.0003 |  | The VPC is not found. | Check whether the VPC ID is valid or whether the VPC is available. |
| NAT.1303 |  | The VPC of the transit IP address must be different from that of the private NAT gateway. | Use a transit IP address that is in a different VPC of the private NAT gateway. |
| NAT.1304 |  | The port for which the DNAT rule is configured is not in the VPC of the private NAT gateway. | Ensure that the port for which the DNAT rule is configured is in the VPC of the private NAT gateway. |
| NAT.1305 |  | The transit IP address is already used by a DNAT rule. | Use a transit IP address that is not used by any DNAT rule. |
| NAT.1307 |  | The internal network information in this DNAT rule conflicts with that in existing DNAT rules. | Use a port, private IP address, backend port, and protocol that do not conflict with those of existing DNAT rules. |
| NAT.1308 |  | The transit IP address is already used by an SNAT rule. | Use a transit IP address that is not used by any SNAT rule. |
| NAT.1309 |  | The port is being used by a DNAT rule of another protocol type. | Use a port that is not used by DNAT rules of another protocol type. |
| NAT.1310 |  | The external network information in this DNAT rule conflicts with the existing one. | Use a transit IP address, port number, and protocol that do not conflict with those in existing DNAT rules. |
| NAT.1403 |  | This IP address is already in use. | Contact technical support. |
| NAT.1406 |  | The transit IP address has been used by another private NAT gateway. | Use a transit IP address that is not used by other private NAT gateways. |
| NAT.1409 |  | The transit IP address is used by a rule. | Ensure that the transit IP address is not used by other rules before deleting it. |
| NAT.1410 |  | The transit IP address is being used by a DNAT rule of another protocol type. | Use a transit IP address that is not used by DNAT rules of another protocol type. |
| NAT.1503 |  | An SNAT rule has been configured for this subnet. | Select a subnet that has no SNAT rules configured. |
| NAT.1505 |  | An SNAT rule has been configured for this CIDR block. | Enter a CIDR block that does not conflict with existing ones. |
| NAT.1001 |  | Internal service error. | Contact technical support. |
| NAT.1004 |  | Failed to create the port in the subnet. | Contact technical support. |
| NAT.1005 |  | Port deletion failed. | Contact technical support. |

