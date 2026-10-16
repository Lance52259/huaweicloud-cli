# IEC (IEC) Error Codes

This file is the model error code table for all operations of the service IEC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IEC.000000 |  | Failed to query the quota. | System error. Please try again later. |
| IEC.000006 |  | Incorrect query parameters in the URL. | Modify the parameters and try again. |
| IEC.000007 |  | Incorrect parameters in the request body. | Modify the parameters and try again. |
| IEC.000008 |  | Incorrect path in the URL. | Modify the path. |
| IEC.000010 |  | Invalid parameters in the request body. | Modify the request body and try again. |
| IEC.000030 |  | Invalid path in the URL. | Modify the path. |
| IEC.000031 |  | The path in the URL was left blank. | Specify the path and try again. |
| IEC.010002 |  | The edge service is in the Creating, Capacity expanding, Deploying, or Deleting state. | Try again when the edge service is in the Stable state. |
| IEC.010004 |  | Invalid edge service name. | Modify the name and try again. |
| IEC.010005 |  | The edge service name was left blank. | Enter a name and try again. |
| IEC.010009 |  | The edge service is in the Failed state. | Delete the edge service. |
| IEC.010010 |  | Incorrect edge service description. | Modify the description and try again. |
| IEC.010020 |  | Invalid request body. | Modify the request body and try again. |
| IEC.010101 |  | The edge service needs to match the deployment plan used during capacity expansion. | Modify the deployment plan and try again. |
| IEC.010203 |  | The edge instance is in the Creating state. | Try again when the edge instance is in the Stable state. |
| IEC.010210 |  | Only batch restarting, stopping, and starting edge instances are supported. | Change the operation and try again. |
| IEC.010221 |  | Failed to add the key pair. | Modify the parameters and try again. |
| IEC.010223 |  | Invalid system disk image ID. | Change the image ID and try again. |
| IEC.010224 |  | Incorrect parameters for changing the OS. | Modify the parameters and try again. |
| IEC.010225 |  | Incorrect parameters for creating the key pair. | Modify the parameters and try again. |
| IEC.010227 |  | Failed to query the key pair. | Check the parameters and try again, or contact customer service. |
| IEC.010229 |  | Invalid request body for importing the key pair. | Modify the parameters and try again. |
| IEC.010303 |  | Invalid parameters under the stack parameter. | Modify the parameters and try again. |
| IEC.010401 |  | The edge service name was left blank or incorrect. | Enter a name, or modify the name. |
| IEC.010406 |  | The resource is not in the Running state. | Try again when the resource is in the Running state. |
| IEC.010410 |  | Invalid name or description length. | Modify the resource name or description and try again. |
| IEC.010603 |  | The specification is not supported. | Modify specification parameters and try again. |
| IEC.010641 |  | The edge image does not exist. | Change the image ID and try again. |
| IEC.010700 |  | Invalid edge instance quantity. | Change the edge instance quantity to a positive integer and try again. |
| IEC.010800 |  | Invalid parameters under the coverage parameter. | Modify the parameters and try again. |
| IEC.010900 |  | Failed to schedule the resources. | Modify the scheduling parameters based on the error message and try again. |
| IEC.010910 |  | Insufficient quota. | Ensure that the quota is sufficient. |
| IEC.011018 |  | No sites available. | Modify the edge instance distribution in the request body and try again. |
| IEC.020000 |  | Failed to query edge subnets. | Contact customer service. |
| IEC.020004 |  | Failed to query details about the edge subnet. | Contact customer service. |
| IEC.020006 |  | Failed to update the edge subnet. | Contact customer service. |
| IEC.020008 |  | The edge subnet is being used by compute resources. | Release the compute resources and try again. |
| IEC.020009 |  | Virtual IP addresses assigned from this subnet are being used. | Release the virtual IP addresses and try again. |
| IEC.020010 |  | The primaryDns or secondaryDns value is different from the dnslist value configured for the subnet. | Change the primaryDns or secondaryDns value based on the dnslist value and try again. |
| IEC.020012 |  | Failed to enable IPv6 for the subnet. | Contact customer service. |
| IEC.020013 |  | Invalid subnet CIDR block or gateway. | Change the CIDR block or gateway and try again. |
| IEC.020014 |  | Private IP addresses assigned from this subnet are being used. | Release the private IP addresses and try again. |
| IEC.020100 |  | Failed to delete the VPC. | Contact customer service. |
| IEC.020102 |  | Failed to query the VPC quantity. | Contact customer service. |
| IEC.020103 |  | Failed to query VPCs. | Contact customer service. |
| IEC.020107 |  | Subnets cannot be manually created for a VPC planned in the system. | Use the subnets created by the system. |
| IEC.020108 |  | Failed to allocate the CIDR block. | Contact customer service. |
| IEC.020111 |  | Failed to update the VPC information. | Contact customer service. |
| IEC.020112 |  | Failed to query details about the VPC. | Contact customer service. |
| IEC.020114 |  | Invalid VPC creation mode. | Change the mode and try again. |
| IEC.020115 |  | Invalid VPC CIDR block. | Change the VPC CIDR block and try again. |
| IEC.020200 |  | Failed to create the security group. | Contact customer service. |
| IEC.020201 |  | Failed to query details about the security group. | Contact customer service. |
| IEC.020202 |  | Failed to delete the security group. | Contact customer service. |
| IEC.020203 |  | Failed to query security groups. | Contact customer service. |
| IEC.020300 |  | Failed to create the security group rule. | Contact customer service. |
| IEC.020301 |  | Failed to query details about the security group rule. | Contact customer service. |
| IEC.020302 |  | Failed to delete the security group rule. | Contact customer service. |
| IEC.020303 |  | Failed to query security group rules. | Contact customer service. |
| IEC.020306 |  | The number of security group rules has reached the maximum allowed. | Create another security group and add rules. |
| IEC.020307 |  | Invalid destination in the security group rule. | Change the destination and try again. |
| IEC.020308 |  | The destination IP address cannot coexist with the security group ID. | Determine whether the destination is a security group or an IP address. |
| IEC.020310 |  | Security groups named Sys-default cannot be created manually. | Change the security group name and try again. |
| IEC.020401 |  | Insufficient edge network resource quota. | Contact customer service. |
| IEC.020403 |  | Invalid site ID. | Change the site ID and try again. |
| IEC.020405 |  | Failed to update the edge network resource quota. | Contact customer service. |
| IEC.020409 |  | Failed to disable IPv6. | Once enabled, IPv6 cannot be disabled. |
| IEC.020600 |  | Failed to query port details. | Contact customer service. |
| IEC.020601 |  | Failed to bind the port. | Contact customer service. |
| IEC.020602 |  | Failed to query the ports. | Contact customer service. |
| IEC.020603 |  | Failed to create the port. | Contact customer service. |
| IEC.020604 |  | Failed to unbind the port. | Contact customer service. |
| IEC.020605 |  | Failed to update the port. | Contact customer service. |
| IEC.020606 |  | Failed to delete the port. | Contact customer service. |
| IEC.020608 |  | Invalid IP address. | Change the IP address and try again. |
| IEC.020609 |  | Invalid port ID. | Change the port ID and try again. |
| IEC.020610 |  | Failed to bind the virtual IP address to the VM. | Bind another virtual IP address to the VM. |
| IEC.020611 |  | Invalid ID of the NIC to which the virtual IP address is bound. | Check the NIC ID and try again. |
| IEC.020612 |  | The virtual IP address has bandwidth associated. | Disassociate the virtual IP address from the bandwidth first. |
| IEC.020613 |  | Only IPv6 addresses can have bandwidth associated. | Change the virtual IP address to an IPv6 address. |
| IEC.020614 |  | Failed to disassociate the virtual IP address from the bandwidth because it has no bandwidth associated. | Modify the parameters and try again. |
| IEC.020615 |  | Failed to bind the virtual IP address to the NIC. | Unbind the virtual IP address from the NIC and try again. |
| IEC.020616 |  | The IP address is in use. | Change the IP address and try again. |
| IEC.020617 |  | Insufficient IP addresses. | Contact customer service. |
| IEC.020618 |  | Invalid IP address in the current subnet. | Ensure that the IP address is in the subnet and try again. |
| IEC.020700 |  | Failed to query EIPs. | Contact customer service. |
| IEC.020701 |  | Failed to assign the EIP. | Contact customer service. |
| IEC.020702 |  | Invalid request body for assigning the EIP. | Check the request body and try again. |
| IEC.020703 |  | Failed to release the EIP. | Contact customer service. |
| IEC.020704 |  | Failed to update the EIP information. | Contact customer service. |
| IEC.020705 |  | Failed to query details about the EIP. | Contact customer service. |
| IEC.020707 |  | EIPs cannot be used across sites. | Ensure that the port ID and the current EIP ID belong to the same site and try again. |
| IEC.020708 |  | The EIP is being assigned. | Try again later. |
| IEC.020711 |  | The line does not support EIPs. | Select a line that supports EIPs. |
| IEC.020712 |  | Failed to release the EIP because it has a port bound. | Unbind the port from the EIP and try again. |
| IEC.020713 |  | No available pool ID. | Contact customer service. |
| IEC.020714 |  | Invalid EIP version. | Enter a valid EIP version and try again. |
| IEC.020715 |  | The ip_version value of the EIP does not match the actual IP address. | Ensure that the IP version matches the IP address and try again. |
| IEC.020716 |  | The EIP is in use. | Change the EIP and try again. |
| IEC.020717 |  | Insufficient EIPs. | Contact customer service. |
| IEC.020718 |  | Invalid EIP ID. | Check the EIP ID and try again. |
| IEC.020801 |  | Failed to query bandwidths. | Contact customer service. |
| IEC.020803 |  | Failed to query details about the bandwidth. | Contact customer service. |
| IEC.020804 |  | Invalid bandwidth ID. | Check the bandwidth ID and try again. |
| IEC.020809 |  | Invalid bandwidth. | Check the bandwidth and try again. If you want a bandwidth that is not in the provided bandwidth range, contact customer service. |
| IEC.020810 |  | The bandwidth has been frozen. | Check whether the account is in arrears. |
| IEC.020817 |  | The maximum bandwidth fails to meet the requirements. | Contact customer service. |
| IEC.020819 |  | The bandwidth cannot be left blank. | Enter a bandwidth. |
| IEC.020909 |  | Incorrect parameters for updating the network ACL. | Modify the parameters and try again. |
| IEC.020910 |  | Incorrect parameters for updating the network ACL rule. | Modify the parameters and try again. |
| IEC.020911 |  | Incorrect parameters for creating the network ACL. | Modify the parameters and try again. |
| IEC.020915 |  | Invalid network ACL ID. | Change the network ACL ID and try again. |
| IEC.020916 |  | The offset value cannot be a negative number. | Change the offset value to a positive number and try again. |
| IEC.020917 |  | Network ACL rules do not support IPv6. | Contact customer service. |
| IEC.000002 |  | The request header does not contain the token. | Check X-Auth-Token in the request header and try again. |
| IEC.000003 |  | Invalid token in the request header. | Check X-Auth-Token in the request header. |
| IEC.000004 |  | The token in the request header has expired. | Obtain the latest token and try again. |
| IEC.000009 |  | The token does not contain the domain ID (account ID). | Check whether X-Auth-Token in the request header contains domain_id and try again. |
| IEC.000005 |  | Insufficient permissions. | Check whether the account is in arrears or has the permission to access the service. |
| IEC.000022 |  | The resource does not exist. | Change the resource ID and try again. |
| IEC.010000 |  | The edge service ID does not exist. | Change the edge service ID and try again. |
| IEC.010100 |  | The deployment plan does not exist. | Change the deployment plan and try again. |
| IEC.010200 |  | The edge instance ID does not exist. | Change the edge instance ID and try again. |
| IEC.010220 |  | The key pair name does not exist. | Modify the key pair name and try again. |
| IEC.010307 |  | The resource group ID does not exist. | Ensure that the edge resource group ID exists. |
| IEC.010560 |  | The disk name does not exist. | Modify the disk name in the request body and try again. |
| IEC.011010 |  | The edge location does not exist. | Change the edge region in the request body and try again. |
| IEC.020003 |  | The subnet does not exist. | Change the subnet ID and try again. |
| IEC.020104 |  | The VPC does not exist. | Change the VPC ID and try again. |
| IEC.020204 |  | The security group does not exist. | Change the security group ID and try again. |
| IEC.020304 |  | The security group rule does not exist. | Change the security group rule ID and try again. |
| IEC.020311 |  | The default security group cannot be deleted. | Enter the ID of a non-default security group and try again. |
| IEC.020607 |  | Information showing that the port does not exist | Change the port ID and try again. |
| IEC.020706 |  | The EIP does not exist. | Change the EIP ID and try again. |
| IEC.020811 |  | The bandwidth does not exist. | Ensure that the bandwidth exists and try again. |
| IEC.020903 |  | The network ACL does not exist. | Ensure that the network ACL exists and try again. |
| IEC.030201 |  | The edge image does not exist. | Change the image ID and try again. |
| IEC.030202 |  | The edge image has been deleted. | Check the image ID and try again. |
| IEC.010008 |  | The edge service name already exists. | Change the edge service name and try again. |
| IEC.010222 |  | The edge instance status does not support OS change or other operations are being performed on the instance. | Change the OS when the edge instance is stopped. |
| IEC.020007 |  | A subnet with this CIDR block has been created in the VPC. | Change the CIDR block. |
| IEC.020105 |  | The VPC name already exists. | Change the VPC name and try again. |
| IEC.020113 |  | Failed to delete the VPC because it has subnets. | Delete the subnets and try again. |
| IEC.020305 |  | Incorrect port range configured for the security group rule. | Change the port range and try again. |
| IEC.000001 |  | Internal service error. | Contact customer service. |
| IEC.010226 |  | Failed to add the key pair. | Modify the parameters and try again. |
| IEC.010228 |  | Failed to query key pairs. | Contact customer service. |
| IEC.010230 |  | Failed to import the key pair. | Contact customer service. |
| IEC.020001 |  | Failed to delete the edge subnet. | Contact customer service. |
| IEC.020101 |  | Failed to create the VPC. | Contact customer service. |
| IEC.020206 |  | Failed to query the default security group. | Contact customer service. |
| IEC.020901 |  | Failed to query network ACLs. | Contact customer service. |
| IEC.020902 |  | Failed to query details about the network ACL. | Contact customer service. |
| IEC.020904 |  | Failed to delete the network ACL. | Contact customer service. |
| IEC.020905 |  | Failed to create the network ACL. | Contact customer service. |
| IEC.020906 |  | Failed to update the network ACL. | Contact customer service. |
| IEC.020907 |  | Failed to update the network ACL rule. | Contact customer service. |
| IEC.020912 |  | Internal service error. | Contact customer service. |
| IEC.020913 |  | Failed to delete the network ACL. | Disassociate the network ACL from the subnet and try again. |
| IEC.020914 |  | The subnet has a network ACL associated. | Select another subnet, or disassociate the network ACL from the subnet and then try again. |
| IEC.030002 |  | Service unavailable. | Contact customer service. |

