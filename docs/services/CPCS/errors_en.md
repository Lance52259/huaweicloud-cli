# CPCS (CPCS) Error Codes

This file is the model error code table for all operations of the service CPCS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CPCS.0100 | 404 | No applications. | Enter the correct application ID. |
| CPCS.0101 | 400 | Application cannot be bound to the cluster. | Check the cluster status. |
| CPCS.0102 | 400 | Application bound to the cluster. | Unbind from the cluster. |
| CPCS.0103 | 400 | Invalid application name. | Enter a valid name. |
| CPCS.0104 | 400 | Application not bound to the cluster or unauthorized to access the cluster. | Check the actual situation. |
| CPCS.0105 | 400 | Invalid application ID. | Enter a valid application ID. |
| CPCS.0106 | 400 | Application name already exists. | Enter another application name. |
| CPCS.0107 | 400 | AK cannot be empty. | Enter a valid AK. |
| CPCS.0108 | 400 | Invalid AK. | Check whether the key has been authorized. |
| CPCS.0109 | 400 | The application has an AK that has been authorized to the cluster. | Remove the AK that has been authorized to the cluster. |
| CPCS.0110 | 400 | The cluster has bound applications. | Unbind from other applications. |
| CPCS.0111 | 400 | The binding is being processed. | Wait until the processing is complete. |
| CPCS.0112 | 400 | Binding already exists. | Check the current binding. |
| CPCS.0113 | 400 | Retry the unbind. | Retry the unbind. |
| CPCS.0114 | 400 | VPC or subnet not found. | Check the VPC or subnet. |
| CPCS.0120 | 400 | An application must be bound when creating a NIC cluster. | Enter an application ID. |
| CPCS.0121 | 400 | The NIC cluster must be an exclusive cluster. | Select an exclusive cluster. |
| CPCS.0122 | 400 | Binding and unbinding are not supported after a NIC cluster is created. | Perform the binding during NIC cluster creation. |
| CPCS.0123 | 400 | Authorized key already exists in the NIC cluster. | Check the authorized key. |
| CPCS.0124 | 400 | Specify the distributed type for SSL-VPN. | Set the distributed type. |
| CPCS.0125 | 400 | Deployment mode not supported for the current service. | Enter a valid deployment mode. |
| CPCS.0130 | 400 | Image not found. | Enter a valid image ID. |
| CPCS.0131 | 400 | Image not supported in the current site. | Enter the image ID of the current site. |
| CPCS.0132 | 400 | Image upgrade path not found. | Enter a valid image upgrade path. |
| CPCS.0133 | 400 | Image upgrade path already exists. | Check the existing image upgrade path. |
| CPCS.0134 | 400 | Invalid service type. | Enter a valid service type. |
| CPCS.0135 | 400 | Platform version too early. | Enter a valid platform version. |
| CPCS.0200 | 404 | Application AK not found. | Enter a valid application AK. |
| CPCS.0201 | 400 | Application AK does not support this operation. | Check the application AK status. |
| CPCS.0202 | 400 | Invalid application AK name. | Enter a valid application AK name. |
| CPCS.0203 | 400 | Invalid application AK ID. | Enter a valid application AK ID. |
| CPCS.0204 | 400 | Application AK name already exists. | Enter a valid application AK name. |
| CPCS.0205 | 400 | Failed to add AK to CCSP. | Check the connection to CCSP. |
| CPCS.0206 | 400 | Failed to synchronize AK authorization to CCSP. | Check the connection to CCSP. |
| CPCS.0207 | 400 | Failed to synchronize the AK status to CCSP. | Check the connection to CCSP. |
| CPCS.0208 | 400 | Failed to delete the AK from CCSP. | Check the connection to CCSP. |
| CPCS.0209 | 400 | The AK can be downloaded only once. | Check the downloaded AK or generate one. |
| CPCS.0210 | 400 | AK has been authorized to the cluster. Cancel the authorization before the deletion. | Cancel the AK authorization. |
| CPCS.0301 | 404 | Cluster instance not found. | Check the cluster instance. |
| CPCS.0302 | 400 | Operation not allowed for cluster instance status. | Check the cluster instance status. |
| CPCS.0303 | 400 | Invalid cluster instance ID. | Enter a valid cluster instance ID. |
| CPCS.0311 | 404 | Cluster not found. | Enter a valid cluster ID. |
| CPCS.0312 | 400 | Cluster not started. | Wait until the cluster is started. |
| CPCS.0400 | 400 | Cluster name already exists. | Enter another cluster name. |
| CPCS.0401 | 400 | Invalid cluster name. | Enter a valid cluster name. |
| CPCS.0402 | 400 | Invalid cluster ID. | Enter a valid cluster ID. |
| CPCS.0403 | 400 | Cluster can be deleted only after all instances are unsubscribed. | Unsubscribe from all instances in the cluster. |
| CPCS.0404 | 400 | Cluster instance cannot be added in Public Cloud. | Contact customer service. |
| CPCS.0800 | 400 | The cluster distribution mode is not <CLUSTER_ELB>. | Check the cluster distribution mode. |
| CPCS.0801 | 400 | <CLUSTER_ELB> distribution mode not supported. | Select another valid distribution mode. |
| CPCS.0802 | 400 | Tunnel port mapping not supported for the cluster. | Select another port mapping mode. |
| CPCS.0803 | 400 | Listening port of tunnel port mapping cannot be left empty. | Enter a valid listening port. |
| CPCS.0804 | 400 | Backend port of proxy port mapping cannot be the same as the fixed tunnel backend port. | Enter another valid proxy port. |
| CPCS.0805 | 400 | Backend port of tunnel port mapping must be unique. The value must be different from that stored in CPCS. | Enter a valid tunnel port. |
| CPCS.0806 | 400 | Backend port of tunnel port mapping cannot be customized. | Enter a valid tunnel port. |
| CPCS.0807 | 400 | Backend port of the IAS service cannot be customized. | Enter a valid backend port. |
| CPCS.0808 | 400 | NIC not registered in the tenant VPC for the current cluster. | Check the NIC registered in the tenant VPC for the cluster. |
| CPCS.0809 | 400 | ELB listening port already exists in CPCS. | Check the ELB listening port. |
| CPCS.0810 | 400 | Port mapping not found. | Check the port mapping. |
| CPCS.0811 | 400 | Port mapping does not belong to the current cluster. | Check the cluster to which the port mapping belongs. |
| CPCS.0812 | 400 | TCP listeners not supported for ELB. Only application ELBs are not supported. Network ELBs or other types of ELBs must also be supported. | Change the ELB type. |
| CPCS.0813 | 400 | ELB does not support IP addresses as backend addresses. ELB attribute ip_target_enable should be true. | Set the ELB attribute ip_target_enable to true. |
| CPCS.0814 | 400 | Subnet of the ELB is different from the VPC of the application bound to the current cluster. | Check the subnet of the ELB. |
| CPCS.0815 | 500 | Failed to create a listener and backend service group in the tenant ELB. | Try again later or contact customer service. |
| CPCS.0700 | 400 | Image ID already registered or image name already exists. | Enter another valid image ID or name. |
| CPCS.0701 | 400 | Invalid image name. | Enter a valid image name. |
| CPCS.0702 | 500 | Failed to obtain the token from IAM. | Try again later or contact customer service. |
| CPCS.0703 | 500 | Failed to perform operations on the CPCS-Tenant database. | Try again later or contact customer service. |
| CPCS.0501 | 400 | Unauthorized to access the target resource. | Try again later or contact customer service. |
| CPCS.0502 | 400 | Invalid parameter. Enter a 32-byte UUID. | Enter a valid parameter. |
| CPCS.0503 | 400 | Invalid parameter. | Enter a valid parameter. |
| CPCS.0504 | 500 | Required configuration missing for changing the service type. | Try again later or contact customer service. |

