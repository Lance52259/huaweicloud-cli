# VPC (VPC) Error Codes

This file is the model error code table for all operations of the service VPC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| VPC.0002 |  | The AZ is null. | Check whether availability_zone in the request body for creating a subnet is null. |
| VPC.0004 |  | The VPC status is abnormal. | Try again later or contact technical support. |
| VPC.0005 |  | User restricted. | Check whether the account is in arrears or has not applied for the OBT permission. |
| VPC.0007 |  | Inconsistent tenantId. | The tenant ID in the URL is different from that parsed in the token. |
| VPC.0011 |  | Invalid enterprise project ID. | Enter a valid enterprise project ID. |
| VPC.0014 |  | The enterprise project is unavailable. | Use the ID of an available enterprise project. |
| VPC.0101 |  | Invalid VPC parameter values. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.0115 |  | The VPC name already exists. | Change the VPC name. |
| VPC.0117 |  | Invalid parameter. This CIDR block of the VPC does not contain all its subnet CIDR blocks. | Change the VPC CIDR block. |
| VPC.0201 |  | Invalid subnet parameter. | Check whether the parameter values are valid based on the returned error message. |
| VPC.0203 |  | The CIDR block of the subnet is not in the range of the VPC. | Change the CIDR block of the subnet. |
| VPC.0204 |  | The CIDR block of the subnet already exists in the VPC. | Change the CIDR block of the subnet. |
| VPC.0207 |  | The subnet does not belong to the VPC. | Check whether the subnet is in the VPC. |
| VPC.0212 |  | Invalid subnet CIDR block. | Check whether the CIDR block of the subnet is valid. |
| VPC.2500 |  | Invalid port parameter. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.2502 |  | System error. | Try again later or contact technical support. |
| VPC.2511 |  | The maximum number of virtual IP addresses has been reached. | Delete virtual IP addresses that are no longer required. |
| VPC.0703 |  | No more IP addresses available. | Check whether the subnet has sufficient IP addresses. |
| VPC.0601 |  | Invalid security group parameter. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.0702 |  | Invalid parameter. | Check whether the parameter values are valid based on the returned error message. |
| VPC.0705 |  | Invalid private IP address. | Check whether the IP address in the request body is in the subnet. |
| VPC.1207 |  | The specified resource type does not exist. | Use an existing resource type. |
| VPC.1801 |  | Invalid request body format. | Use the valid request body format. |
| VPC.2301 |  | Invalid parameter. | Enter the network ID in the valid format. |
| VPC.2302 |  | The network ID does not exist. | Ensure that the entered network ID exists. |
| VPC.0008 |  | Invalid token. | Check whether the token in the request header is valid. |
| VPC.0009 |  | Real-name authentication failed. | Contact technical support. |
| VPC.0010 |  | Insufficient permissions to call the underlying system. | Obtain the required permissions. |
| VPC.2201 |  | Insufficient fine-grained permissions. | Obtain the required permissions. |
| VPC.2701 |  | You do not have permissions to perform this operation, or your account balance is insufficient. | Check whether the account has insufficient balance or has been frozen. |
| VPC.0003 |  | The VPC does not exist. | Check whether the VPC ID is valid or whether the VPC exists. |
| VPC.0603 |  | The security group does not exist. | Check whether the security group ID is valid or whether the security group exists. |
| VPC.0704 |  | The private IP address does not exist. | Check whether the private IP address exists. |
| VPC.2204 |  | The account does not have permissions to query the subnet or the subnet does not exist. | Check whether the specified subnet in the request body exists or the account has permissions to query the subnet. |
| VPC.0105 |  | System error. | Check whether the Neutron service is normal or contact customer service. |
| VPC.0202 |  | Subnet error. | Contact technical support. |
| VPC.0612 |  | Security group error. | Contact technical support. |
| VPC.0103 |  | The VPC cannot be deleted because it is being created. | Contact technical support. |
| VPC.0104 |  | The VPC cannot be deleted because it has subnets. | Delete the subnets in the VPC first. |
| VPC.0107 |  | The VPC cannot be deleted because it has network ACLs. | Delete the network ACLs first. |
| VPC.0108 |  | The VPC cannot be deleted because it has EIPs. | Release the EIPs first. |
| VPC.0109 |  | The VPC cannot be deleted because it has VPNs. | Delete the VPNs first. |
| VPC.0110 |  | The VPC cannot be deleted because it is not in the stable status. | Contact technical support. |
| VPC.0112 |  | The VPC cannot be deleted because it has security groups. | Delete the security groups first. |
| VPC.0114 |  | The number of VPCs has reached the maximum quota. | Delete VPCs that are no longer required or apply for a quota increase. |
| VPC.0118 |  | The VPC cannot be deleted because it has load balancers. | Delete the load balancers that use the VPC first. |
| VPC.0120 |  | The VPC cannot be deleted because it has extension routes. | Delete the extension routes in the VPC first. |
| VPC.0602 |  | 1. The security group rule already exists. 
2. The security group rule quota is insufficient. | 1. Change the request body for creating a security group rule. 
2. Delete the security group rules that are no longer required or apply for a quota increase. |
| VPC.0604 |  | Insufficient security group quota. | Delete the security groups that are no longer required or apply for a quota increase. |
| VPC.0707 |  | The private IP address is in use. | Check whether the private IP address is being used by any resource. |
| VPC.0102 |  | Failed to obtain routes. | Contact technical support. |
| VPC.0106 |  | The response result of calling background services is null or empty. | Check whether the Neutron service is normal or contact customer service. |
| VPC.0111 |  | VPC error. | Contact technical support. |
| VPC.0113 |  | The VPC cannot be updated because the VPC is abnormal. | Try again later or contact technical support. |
| VPC.0119 |  | An error occurs when the VPC service calls the ELB service. | Check whether the ELB service is normal or contact technical support. |
| VPC.0205 |  | The subnet cannot be updated because it is in the processing state. | Try again later or contact technical support. |
| VPC.0206 |  | The subnet cannot be deleted because it is being used by the VPN. | Delete the VPN that uses the subnet first. |
| VPC.0208 |  | The subnet cannot be deleted because it has private IP addresses that are being used. | Release the private IP addresses in the subnet first. |
| VPC.0209 |  | The subnet cannot be deleted because it is being used by an ECS or a load balancer. | Delete the ECS or load balancer that uses the subnet first. |
| VPC.0210 |  | The subnet cannot be deleted because it is being used by custom routes. | Delete the custom routes first. |
| VPC.0211 |  | The subnet cannot be deleted because it is being used by a load balancer. | Delete the load balancer that uses the subnet first. |
| VPC.0701 |  | The private IP address is in use. | Use another private IP address and try again. |
| VPC.0706 |  | Deletion error. | Try again later or contact technical support. |
| VPC.2800 |  | Invalid routetable parameter values. | Check whether the request parameters are correct. |
| VPC.2801 |  | Routetable internal error. | Check the request parameters or contact technical support. |
| VPC.2802 |  | Routetable internal error. | Check the request resource exists. |
| VPC.2803 |  | Route destination overlaps with subnet cidr. | The destination address of request route overlaps. |
| VPC.2804 |  | The routetable binded with subnet cannot be deleted. | Unbind the routetable from the subnet and delete the subnet. |
| VPC.2805 |  | Failed to change the nexthop in the routetable. | Please contact technical support. |
| VPC.2806 |  | Failed to bind or unbind a subnet from the routetable. | Please contact technical support. |
| VPC.2807 |  | The subnet bound to the routetable does not exist or does not belong to the VPC. | Please check request parameters, replace it with the subnet of the VPC which the routetable belongs to. |
| VPC.2808 |  | The routetable resource cannot be found. | Please check whether the request resource exists. |
| VPC.2809 |  | The route address overlaps with the system route address. | The destination address of request route overlaps. |
| VPC.2810 |  | The VPC cannot support customized routetable. | Change the VPC or contact technical support. |
| VPC.2811 |  | The DC route cannot be delivered because the VGW of the current DC is not associated with any device. | Change the dc. |
| VPC.2812 |  | The destination of route to add exists already. | Use an unused route destination address. |
| VPC.2813 |  | The quota of route exceeds the limit. | Increase the route quota or change the routetable. |
| VPC.2814 |  | Routetable internal service error. | Contact the technical support. |
| VPC.2815 |  | Duplicate route destination address. | Use an unused route destination address. |
| VPC.2816 |  | The subnet has been bound to the routetable and cannot be bound repeatedly. | Unbind the subnet, and then bind the subnet to other routetables. |
| VPC.3001 |  | Invalid flow log parameter values. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.3002 |  | System error. | Try again later or contact technical support. |
| VPC.3004 |  | Duplicate flow log | Change the request body for creating a flow log |
| VPC.3005 |  | The flow log does not exist. | Check whether the flow_log ID is valid or whether the flow_log exists or whether the log topic exists. |
| VPC.9907 |  | 1. The IP address group is used by a security group rule.
2. The IP address group is used by a network ACL rule. | Check whether the security group rule or network ACL rule is required. If not, use the API for forcibly deleting the IP address group. |
| VPC.9905 |  | Insufficient resource quota. The parameter 'resource_quota' corresponds to multiple types of quotas: security_group, security_group_rule, traffic_mirror_session, traffic_mirror_filter, traffic_mirror_filter_contain_rules_each_direction, traffic_mirror_session_contain_sources, traffic_mirror_source_referred_by_session, parent_port_contain_subeni, flavor_contain_subeni | Delete the resources that are not required or increase the quota. |
| VPC.9916 |  | The secondary CIDR block overlaps with a blacklisted CIDR block. | Enter a secondary CIDR block that is not blacklisted. For details about the secondary CIDR block blacklist, see the API Reference. |
| VPC.9904 |  | The resource to be queried, updated, or deleted does not exist. In the error message, the parameter 'Resource' indicates the resource type, and 'resource_id' indicates the resource ID. | Please check whether the resource to be queried, updated, or deleted exists. |
| VPC.9915 |  | The secondary CIDR block to be removed does not exist. | Enter an existing secondary CIDR block. |
| VPC.9914 |  | The secondary CIDR block conflicts with an existing CIDR block. | Enter a different secondary CIDR block. |
| VPC.9902 |  | The security group to be deleted is associated with a port. | Disassociate the port from the security group and try again. |
| VPC.9901 |  | The ip_set request body contains duplicate data. | Ensure that the ip_set request body does not contain duplicate data. |
| VPC.9912 |  | The number of secondary CIDR blocks to be added exceeds the upper limit. | Check whether there are too many secondary CIDR blocks in the VPC. |
| VPC.9911 |  | Invalid CIDR block format. | Enter a valid CIDR block. |
| VPC.9948 |  | The number of IPv4 network ACL rules configured with IP address groups or non-consecutive ports in one direction exceeds the limit. | Delete the network ACL rules that are not required or request a quota increase. |
| VPC.9949 |  | The number of IPv6 network ACL rules configured with IP address groups or non-consecutive ports in one direction exceeds the limit. | Delete the network ACL rules that are not required or request a quota increase. |

