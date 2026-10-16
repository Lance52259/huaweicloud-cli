# ELB (ELB) Error Codes

This file is the model error code table for all operations of the service ELB. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| ELB.0002 |  | The request body is empty. | Configure the parameters by following the instructions in the Elastic Load Balance API Reference. |
| ELB.0004 |  | The response is empty. | Ensure that the backend server is healthy. |
| ELB.0230 |  | The project ID is left blank. | Correct the project ID. |
| ELB.1000 |  | The URL length exceeds the limit. | Correct the URL. |
| ELB.1001 |  | Invalid parameters. | Enter valid parameters. |
| ELB.1003 |  | The load balancer does not exist. | Check the load balancer ID. |
| ELB.1004 |  | Invalid query condition. | Change the query condition. |
| ELB.1005 |  | Failed to modify the load balancer. | Check the parameters. |
| ELB.1007 |  | Failed to query the details of the private network load balancer. | Contact customer service. |
| ELB.1008 |  | Failed to delete the load balancer. | Change the parameter settings. |
| ELB.1010 |  | Failed to query the quota. | Contact customer service. |
| ELB.1011 |  | Invalid private or public key of the server certificate. | Enter a valid private or public key. |
| ELB.1012 |  | Failed to create the relationship between resources and the user. | Contact customer service. |
| ELB.1013 |  | The quota modification failed due to an excessively high quota setting in the Cloud Eye alarm rule. | Contact customer service. |
| ELB.1014 |  | Failed to query the relationship between resources and the user. | Contact customer service. |
| ELB.1015 |  | Failed to modify the load balancer. | Check the parameters. |
| ELB.1018 |  | Failed to delete the load balancer because it has backend servers associated. | Remove the backend servers from the associated backend server group and delete the backend server group first. |
| ELB.1020 |  | Incorrect load balancer ID. | Change the parameter settings. |
| ELB.1021 |  | Invalid load balancer name. | Change the name. |
| ELB.1025 |  | The load balancer name exceeds the length limit. | Change the name. |
| ELB.1031 |  | The load balancer description exceeds the length limit. | Change the description. |
| ELB.1035 |  | Invalid load balancer name. | Change the name. |
| ELB.1041 |  | Invalid load balancer type. | Change the parameter settings. |
| ELB.1045 |  | The load balancer description exceeds the length limit. | Change the description. |
| ELB.1051 |  | Invalid bandwidth configured for the load balancer. | Modify the bandwidth. |
| ELB.1061 |  | The EIP or subnet ID is left blank. | Enter a valid EIP or subnet ID. |
| ELB.1071 |  | Invalid EIP. | Enter a valid EIP. |
| ELB.1081 |  | The VPC ID is left blank. | Enter a valid VPC ID. |
| ELB.1101 |  | The EIP already exists. | Enter another EIP. |
| ELB.1110 |  | The API version does not exist. | Contact customer service. |
| ELB.1201 |  | Failed to obtain the token. | Contact customer service. |
| ELB.1202 |  | Verification of the enterprise project ID failed. | Check the enterprise project ID. |
| ELB.1204 |  | Failed to associate the load balancer with the enterprise project. | Contact customer service. |
| ELB.2002 |  | Failed to remove the backend server because the parameters are invalid. | Change the parameter settings. |
| ELB.2003 |  | Failed to query the backend server. | Contact customer service. |
| ELB.2005 |  | Failed to update the backend server. | Contact customer service. |
| ELB.2010 |  | The listener ID exceeds the length limit. | Change the listener ID. |
| ELB.2011 |  | The listener does not exist. | Ensure that the listener exists. |
| ELB.2012 |  | The backend server does not exist. | Ensure that the backend server exists. |
| ELB.2020 |  | Invalid listener ID. | Change the listener ID. |
| ELB.2021 |  | Invalid backend server IP address. | Check the backend server IP address. |
| ELB.3001 |  | Failed to assign the EIP. | Contact customer service. |
| ELB.3002 |  | Failed to release the EIP. | Contact customer service. |
| ELB.3003 |  | Failed to query the EIP. | Contact customer service. |
| ELB.3004 |  | Failed to query EIPs. | Contact customer service. |
| ELB.4001 |  | Failed to assign the EIP. | Contact customer service. |
| ELB.4002 |  | Failed to release the EIP. | Contact customer service. |
| ELB.4003 |  | Failed to query the EIP. | Contact customer service. |
| ELB.4004 |  | Failed to query EIPs. | Contact customer service. |
| ELB.4005 |  | Failed to update the EIP. | Contact customer service. |
| ELB.5002 |  | Failed to delete the certificate. | Contact customer service. |
| ELB.5003 |  | Failed to query the bandwidth. | Contact customer service. |
| ELB.5004 |  | Invalid query condition. | Change the query condition. |
| ELB.5005 |  | Failed to modify the bandwidth. | Contact customer service. |
| ELB.5013 |  | Invalid public or private key of the server certificate. | Enter a valid public or private key. |
| ELB.5020 |  | The certificate ID is not a 32-character string. | Enter a valid certificate ID. |
| ELB.5033 |  | Failed to modify the certificate. | Contact customer service. |
| ELB.5040 |  | The certificate does not exist. | Ensure that the certificate exists. |
| ELB.5051 |  | Invalid CA certificate body. | Enter a valid certificate body. |
| ELB.5053 |  | Invalid CA certificate body. | Enter a valid certificate body. |
| ELB.5131 |  | Failed to query the certificate quota. | Contact customer service. |
| ELB.5141 |  | Failed to query the used certificate quota. | Contact customer service. |
| ELB.5151 |  | The certificate quota has been used up. | Delete the certificates that are no longer used or request a higher quota. |
| ELB.6010 |  | Invalid listener ID. | Change the listener ID. |
| ELB.6011 |  | The listener name exceeds the length limit. | Change the name. |
| ELB.6015 |  | The listener property cannot be modified. | Select a property that can be modified. |
| ELB.6021 |  | Invalid listener name. | Change the name. |
| ELB.6025 |  | The listener name exceeds the length limit. | Change the name. |
| ELB.6030 |  | The listener does not belong to any load balancer. | Check the listener ID. |
| ELB.6031 |  | The listener description exceeds the length limit. | Change the description. |
| ELB.6035 |  | Invalid listener name. | Change the name. |
| ELB.6040 |  | The load balancer that the listener is associated with does not exist. | Check the load balancer ID. |
| ELB.6041 |  | Invalid port number. | Change the port number. |
| ELB.6045 |  | The listener description exceeds the length limit. | Change the description. |
| ELB.6051 |  | Invalid load balancing algorithm. | Change the load balancing algorithm. |
| ELB.6061 |  | Invalid listener protocol. | Change the protocol. |
| ELB.6071 |  | Invalid backend protocol. | Change the protocol. |
| ELB.6200 |  | The port number is in use. | Change the port number. |
| ELB.7000 |  | The listener ID is left blank. | Change the listener ID. |
| ELB.7001 |  | Invalid update condition. | Change the update condition. |
| ELB.7002 |  | Invalid deletion condition. | Change the deletion condition. |
| ELB.7004 |  | Invalid query condition. | Change the query condition. |
| ELB.7010 |  | The listener with which the health check is associated does not exist. | Change the listener ID. |
| ELB.7014 |  | The health check does not exist. | Check the health check ID. |
| ELB.7020 |  | The health check does not exist. | Change the health check ID. |
| ELB.8001 |  | Failed to create the security group. | Contact customer service. |
| ELB.8101 |  | Failed to create the VPC. | Contact customer service. |
| ELB.8102 |  | Failed to delete the VPC. | Contact customer service. |
| ELB.8103 |  | Failed to query the VPC. | Contact customer service. |
| ELB.8201 |  | Failed to create the subnet. | Contact customer service. |
| ELB.8202 |  | Failed to delete the subnet. | Contact customer service. |
| ELB.8203 |  | Failed to query the subnet. | Contact customer service. |
| ELB.8902 |  | Invalid input parameters. | Check input parameters. |
| ELB.8909 |  | Certificates with multiple domains are not supported by dedicated load balancers. | Check input parameters. |
| ELB.8938 |  | Invalid input parameters. | Add members to supported pools or pass parameter subnet_cidr_id. |
| ELB.8939 |  | Invalid input parameters. | Set ip_target_enable to false or pass parameter subnet_cidr_id. |
| ELB.8959 |  | Invalid input parameters when updating the flavor. | Check input parameters. |
| ELB.8962 |  | The feature is not supported. | Contact customer service. |
| ELB.9001 |  | Failed to create the VM. | Contact customer service. |
| ELB.9002 |  | Failed to delete the VM. | Contact customer service. |
| ELB.9003 |  | Failed to query details of the VM. | Contact customer service. |
| ELB.9006 |  | Failed to update the port bound to the VM. | Contact customer service. |
| ELB.9007 |  | Failed to bind the port to the VM. | Contact customer service. |
| ELB.9023 |  | Failed to query the image. | Contact customer service. |
| ELB.9033 |  | Failed to query the VM specifications. | Contact customer service. |
| ELB.9043 |  | Failed to query the port bound to the VM. | Contact customer service. |
| ELB.9061 |  | Failed to query the SMN topic. | Contact customer service. |
| ELB.9062 |  | Failed to create the SMN topic. | Contact customer service. |
| ELB.9063 |  | Failed to query the SMN subscription. | Contact customer service. |
| ELB.9064 |  | Failed to create the SMN subscription. | Contact customer service. |
| ELB.9800 |  | The specified load balancer does not exist when ep_id is queried. | Ensure that the load balancer belongs to the enterprise project. |
| ELB.9801 |  | In fine-grained authorization, the enterprise ID is not passed in the request for querying load balancers. | Ensure that the parameters in the request for querying load balancers are correct. |
| ELB.9805 |  | ep_id in the URI is not a valid UUID. | Check the enterprise project ID. |
| ELB.9807 |  | Not enough resource quotas. | Contact customer to expand quotas. |
| ELB.9899 |  | Invalid parameter. For details about the error, see the returned information. | Please check parameters. |
| ELB.1103 |  | Invalid token. | Contact customer service. |
| ELB.1104 |  | Invalid token. | Contact customer service. |
| ELB.1105 |  | Invalid token. | Contact customer service. |
| ELB.1109 |  | Real-name authentication failed. | Contact customer service. |
| ELB.1091 |  | The number of load balancers exceeds the quota. | Request a higher quota or delete load balancers that are no longer needed. |
| ELB.1102 |  | The token is empty. | Enter a valid token that has not expired. |
| ELB.2001 |  | Failed to add the backend server because the number of backend servers reaches the limit. | Check the maximum number of backend servers. |
| ELB.6091 |  | The number of listeners reaches the limit. | Request a higher quota or delete listeners that are no longer needed. |
| ELB.9802 |  | Authentication failed. | Ensure that you have the permission to perform this operation. |
| ELB.9803 |  | Authentication failed. | Ensure that you have the permission to perform this operation. |
| ELB.9804 |  | Authentication failed. | Ensure that you have the permission to perform this operation. |
| ELB.1002 |  | The load balancer does not exist. | Change the load balancer ID. |
| ELB.8904 |  | The resource could not be found. | Please check the parameters. |
| ELB.8905 |  | Not enough resource quotas. | Contact customer service. |
| ELB.8906 |  | Internal error. For details about the error, see the returned information. | Contact customer service. |
| ELB.8907 |  | Data conflict. For details about the error, see the returned information. | Check your request based on the error message. |
| ELB.8934 |  | The number of available IP addresses in the subnet on the downstream plane is insufficient. | Check your request based on the error message. |
| ELB.8950 |  | Resources cannot be allocated to the load balancer. | Contact customer service. |
| ELB.8916 |  | Duplicate domain names configured for the certificates used by the listener. | Delete duplicate domain names. |
| ELB.11001 |  | Health check is not supported for IP members. | Do not enable health check. |
| SYS.0403 |  | Insufficient permissions. | Check the account permissions or token validity and try again. |
| ELB.8981 |  | The resource name or description contains unallowed characters. | Delete the unallowed characters from the name or description, and submit the request again. |
| ELB.8903 |  | Insufficient permissions. | Contact the administrator. |
| ELB.8935 |  | A backend subnet must be specified for enabling IP as a backend. | Specify a backend subnet. |
| ELB.8972 |  | 'port_ranges' is available only when 'protocol_port' is set to '0'. | Set 'protocol_port' to '0' |
| SYS.0404 |  | Failed to obtain the enterprise project ID. | Check whether the entered enterprise project ID is correct or whether the project exists. If yes, try again. |
| ELB.8800 |  | The load balancer is being migrated. Upgrading the load balancer is not allowed. | Try again after the migration is complete. |
| ELB.8974 |  | The health check port of a gateway load balancer cannot be left blank or set to 0. | Enter a valid health check port. |
| ELB.8971 |  | Listeners of shared load balancers do not support traffic forwarding by port ranges. | Specify a listener of a dedicated load balancer or disable traffic forwarding by port ranges. |
| ELB.8940 |  | If IP as a backend is enabled, the IP address of the backend server cannot be in the specified CIDR block. | Ensure that the IP address of the backend server is not in the specified CIDR block. |
| ELB.8964 |  | The listener protocol does not support traffic forwarding by port ranges. | Change the listener protocol to one that supports traffic forwarding by port ranges. |
| ELB.8921 |  | The certificate is used by a listener. | Disassociate the certificate from the listener before performing the operation. |
| ELB.8976 |  | The port of a backend server in a backend server group of a gateway load balancer cannot be changed. | If you need to change the port, create a backend server group, add the backend server to this group, specify a new port, and associate the backend server group with the gateway load balancer. |
| ELB.8966 |  | The configured port ranges overlap. | Ensure that each port range does not overlap with others. |
| ELB.8968 |  | The health check port must be specified if 'any_port_enable' is set to 'true'. | Check the health check configuration and ensure that the health check port has been specified. |
| ELB.8912 |  | Duplicate domain names configured for the certificate, causing the listener configuration to fail. | Check and delete duplicate domain names. |
| ELB.8914 |  | Duplicate domain names configured for the certificate associated with the listener. | Delete duplicate domain names used by the certificate. |
| ELB.8970 |  | The load balancer has been associated with a WAF instance and cannot be deleted. | Disassociate the load balancer from the WAF instance and then delete the load balancer. |
| ELB.8937 |  | Only IPv4 addresses can be added as backend servers. | Ensure that the IP address of the backend server is IPv4. |
| ELB.11002 |  | The backend server is healthy. No health check is required. | Only if a backend server is unhealthy, the health check can be triggered. |
| ELB.8960 |  | Auto scaling is not supported. | Check your account permissions or contact the administrator to enable the related service. |
| ELB.8932 |  | The downstream subnet has only IPv4 CIDR blocks, and does not support IPv6 services. | Specify IPv4 subnets and try again. |
| ELB.8967 |  | The member port number cannot be changed with 'any_port_enable' set to 'true'. | To change the port, set 'any_port_enable' set to 'false'. |
| ELB.8915 |  | Too many domain names configured for the certificates used by the listener. | Delete some domain names. |
| ELB.8969 |  | The backend server group protocol does not support 'any_port_enable'. | Change the backend server group protocol to TCP or UDP if you want to use this function. |
| ELB.8919 |  | The load balancer in the recycle bin cannot be modified. | Restore the resource before performing the operation. |
| ELB.8913 |  | Duplicate domain names configured for the certificates used by the listener. | Change the certificate used by the listener or change the domain names used by the certificate. |
| ELB.8918 |  | A yearly/monthly load balancer can be deleted only after it is unsubscribed from or expires. | Unsubscribe from the yearly/monthly load balancer or wait for the resource to be automatically released. |
| ELB.8982 |  | The load balancer cannot be migrated. Its mirror source load balancer is being migrated. | Wait until the mirror source load balancer migration is complete. |
| ELB.8975 |  | Listening port cannot be configured for gateway load balancers. | Set 'protocol_port' to '0' or leave it blank, and do not configure port ranges. |
| ELB.8917 |  | Deletion protection has been enabled. | Disable deletion protection and then delete the resource. |
| ELB.8963 |  | The load balancer is being migrated and cannot be updated. | Perform the operation after the migration is complete. |
| ELB.8933 |  | The downstream subnet has only IPv4 CIDR blocks, so IPv6 members cannot be created. | Change the member type to IPv4 and try again. |
| ELB.8911 |  | Invalid domain name configured for the certificate. | Check and change the certificate domain name. |
| ELB.8910 |  | Too many domain names configured for the certificate. | Delete some domain names. |
| ELB.8965 |  | Invalid port range. | Adjust the port range and ensure that the start port number is less than or equal to the end port number. |
| ELB.8922 |  | You are not allowed to create or modify HomeZones resources using v2.0 APIs. | Use the specified API or console to manage HomeZones resources. |
| ELB.8931 |  | Inconsistent IP address version of the downstream subnet CIDR blocks. | Modify the IP address version. |
| ELB.8973 |  | If 'protocol_port' is set to '0', valid port ranges must be configured. | Enter port ranges before submitting the request. |
| ELB.8901 |  | Invalid request body. | Enter a valid request body. |

