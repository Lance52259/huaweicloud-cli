# EIP (EIP) Error Codes

This file is the model error code table for all operations of the service EIP. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| VPC.0310 |  | Insufficient shared bandwidth quota. | Please remove unused shared bandwidth or contact technical support. |
| VPC.0323 |  | publicIp can not be operate with this bandwidth. | Please check whether the shared bandwidth or EIP status is normal. |
| VPC.1207 |  | publicIp can not be operate with this bandwidth. | Please use the correct type that already exists. |
| VPC.0504 |  | Publicip not found | Please check whether elastic IP resources exist. |
| VPC.0517 |  | Elastic IP binding virtual machine, deletion failed | Please unbind the elastic IP from the virtual machine before attempting to delete it. |
| VPC.0306 |  | No Eip bandwidth exist with id. | Check whether the bandwidth ID is correct. |
| VPC.0002 |  | The AZ is left blank. | Verify whether the availability_zone field in the request body for creating a subnet is empty. |
| VPC.0004 |  | The status of the VPC is abnormal. | Try again later or contact technical support. |
| VPC.0007 |  | Inconsistent tenant IDs. | The tenant ID in the URL is different from that parsed in the token. |
| VPC.0525 |  | The FloatingIp is billing, can not delete. | Please unsubscribe |
| VPC.0011 |  | The enterprise project ID must be a UUID. | Check whether the specified enterprise project ID is a valid UUID. |
| VPC.0012 |  | Requested resources not found. | Check whether the specified enterprise project ID exists in this tenant. |
| VPC.0014 |  | The enterprise project is unavailable. | Use the ID of another available enterprise project. |
| VPC.0301 |  | invalid Bandwidth param. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.0501 |  | invalid EIP parameters. | Check whether the parameter values are valid based on the returned error message and API reference document. |
| VPC.0531 |  | nvalid parameter when creating a yearly/monthly EIP. | Check whether the parameter period_type or period_num is valid. |
| VPC.0008 |  | Invalid token. | Check whether the token in the request header is valid. |
| VPC.0009 |  | Real-name authentication fails. | Contact technical support. |
| VPC.0010 |  | Insufficient permissions to make calls to the underlying system. | Obtain the required permissions. |
| VPC.0502 |  | You are not allowed to assign the EIP. | Check whether the account balance is insufficient or whether your account has been frozen. |
| VPC.2201 |  | Insufficient fine-grained permissions. | Obtain the required permissions. |
| VPC.2701 |  | You do not have permission to perform this operation, or your account balance is insufficient. | Check whether the account balance is insufficient or whether your account has been frozen. |
| VPC.0003 |  | The VPC does not exist. | Check whether the VPC ID is correct or whether the VPC exists under the tenant. |
| VPC.0510 |  | The EIP has already been bound with another ECS. | Unbind the EIP from the ECS. |
| VPC.0511 |  | The port has already been bound with an EIP. | Unbind the port from the EIP. |
| VPC.0512 |  | The EIP status is abnormal. | Try again later or contact technical support. |
| VPC.0521 |  | Insufficient EIP quota. | Release the unbound EIPs or request to increase the EIP quota. |
| VPC.0522 |  | The IP address is invalid or in use. | Check whether the IP address format is valid or replace it to another IP address. |
| VPC.0532 |  | Failed to assign the IP address because no IP addresses are available. | Release unbound EIPs or try again later. |
| VPC.0302 |  | An exception occurs in the IaaS OpenStack system. | Check whether the Neutron service is normal or contact technical support. |
| VPC.0304 |  | An internal error occurs when operations are being performed on the bandwidth. | Contact technical support for handling the error based on the displayed error message. |
| VPC.0305 |  | An internal error occurs during the bandwidth update. | Contact technical support. |
| VPC.0503 |  | Failed to assign the EIP. | Contact technical support. |
| VPC.0508 |  | Port-related resources could not be found. | Contact technical support. |
| VPC.0509 |  | The port has already been bound with an EIP. | Unbind the port from the EIP. |
| VPC.0513 |  | Network resources cannot be found. | Contact technical support. |
| VPC.0514 |  | An exception occurs in the IaaS OpenStack system. | Check whether the Neutron service is normal or contact technical support. |
| VPC.0516 |  | Failed to release the EIP because it is being used by a load balancer. | Disassociate the EIP from the load balancer. |
| VPC.0518 |  | Failed to release the EIP because it is being used by a network ACL. | Contact technical support. |
| EIP.7901 |  | Input param is invalid. | 1. Check the JSON format.2. Check the value range as prompted. |

