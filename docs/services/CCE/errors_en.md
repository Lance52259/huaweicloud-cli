# CCE (CCE) Error Codes

This file is the model error code table for all operations of the service CCE. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CCE.01400001 | 400 | Invalid request body. | Modify the request body based on the returned message and the CCE API documentation, or contact technical support. |
| CCE.01400002 | 400 | No subnet is found in the VPC. | Check whether the subnet in the request body is in the corresponding VPC. |
| CCE.01400003 | 400 | The subnet does not support IPv6. | Use a subnet that supports IPv6. |
| CCE.01400004 | 400 | There is no available flavor for the master node. | Change to another available cluster flavor or contact technical support. |
| CCE.01400005 | 400 | The container CIDR block conflicts with the existing one. | Check the container CIDR block based on the returned message. |
| CCE.01400006 | 400 | The content type is invalid. | Use the supported content type by referring to the CCE API documentation. |
| CCE.01400007 | 400 | Insufficient cluster quota. | Submit a service ticket to increase the cluster quota. |
| CCE.01400008 | 400 | Insufficient ECS quota. | Submit a service ticket to increase the ECS quota. |
| CCE.01400009 | 400 | Insufficient ECS CPU quota. | Submit a service ticket to increase the ECS CPU quota. |
| CCE.01400010 | 400 | Insufficient ECS memory quota. | Submit a service ticket to increase the ECS memory quota. |
| CCE.01400011 | 400 | Insufficient security group quota. | Submit a service ticket to increase the security group quota. |
| CCE.01400012 | 400 | Insufficient EIP quota. | Submit a service ticket to increase the EIP quota. |
| CCE.01400013 | 400 | Insufficient disk quota. | Submit a service ticket to increase the disk quota based on the returned message. |
| CCE.01400014 | 400 | The number of nodes exceeds the cluster scale. | Submit a service ticket to change the cluster flavor. |
| CCE.01400015 | 400 | The cluster version is not supported. | Create a cluster of the supported version based on the returned message. |
| CCE.01400016 | 400 | The current cluster type does not support this node flavor. | Use the correct node flavor based on the returned message. |
| CCE.01400017 | 400 | No available container CIDR block is found. | Use a correct container CIDR block based on the returned message. |
| CCE.01400018 | 400 | The current CCE version does not support this type of OS. | Use a supported OS based on the returned message. |
| CCE.01400019 | 400 | The quota of the resource tenant is insufficient. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01400020 | 400 | Insufficient VPC quota. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01400021 | 400 | There is no available flavor for the node. | Change to another available node flavor or contact technical support. |
| CCE.01400022 | 400 | There is no available EVS disk flavor for the node. | Change to another available EVS disk flavor or contact technical support. |
| CCE.02400001 | 400 | Invalid request body. | Modify the request body based on the returned message and the CCE API documentation, or contact technical support. |
| CCE.03400001 | 400 | Invalid request body. | Modify the request body based on the returned message and the CCE API documentation, or contact technical support. |
| CCE.03400002 | 400 | The access key is missing. | Ensure that the version of the installed or upgraded storage add-on is correct, or contact technical support. |
| CCE.01401001 | 401 | Authentication failed. | Rectify the fault based on the returned message or contact technical support. |
| CCE.02401001 | 401 | Authentication failed. | Rectify the fault based on the returned message or contact technical support. |
| CCE.03401001 | 401 | Authentication failed. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01403001 | 403 | Access denied. | Rectify the fault based on the returned message or contact technical support. |
| CCE.02403001 | 403 | Access denied. | Rectify the fault based on the returned message or contact technical support. |
| CCE.03403001 | 403 | Access denied. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01404001 | 404 | Resources not found. | Check whether the resource to be accessed has been deleted. |
| CCE.02404001 | 404 | Resources not found. | Check whether the resource to be accessed has been deleted. |
| CCE.03404001 | 404 | Resources not found. | Check whether the resource to be accessed has been deleted. |
| CCE.01409001 | 409 | The resource already exists. | Delete the resource and try again. |
| CCE.01409002 | 409 | An out-of-date version is used to update the target resource. | Ensure that the target resource version is the latest one or contact technical support. |
| CCE.02409001 | 409 | The resource already exists. | Delete the resource and try again. |
| CCE.03409001 | 409 | The add-on instance has been installed. | Delete the add-on instance and install it again. |
| CCE.01429002 | 429 | The resource is locked by another request. | Rectify the fault based on the returned message or contact technical support. |
| CCE.02429001 | 429 | The maximum number of requests has been reached. | Reduce the frequency of sending requests or contact technical support. |
| CCE.01500001 | 500 | Internal error. | Rectify the fault based on the returned message or contact technical support. |
| CCE.02500001 | 500 | Internal error. | Rectify the fault based on the returned message or contact technical support. |
| CCE.03500001 | 500 | Internal error. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01500002 | 500 | No node pool can be deleted during a cluster upgrade. | Wait until the cluster is upgraded and try again. |
| CCE.01403002 | 403 | Account is restricted. | Rectify the fault based on the returned message or contact technical support. |
| CCE.01403003 | 403 | The node pool in the current state cannot be deleted. | Wait until the node pool runs properly and try again. |
| CCE.01403004 | 403 | The node pool is being locked by an order and cannot be deleted. | Pay for or cancel the yearly/monthly order and try again. |
| CCE.01403005 | 403 | The node pool is being scaled out and cannot be deleted. | Wait until the node pool is scaled and try again. |
| CCE.01403006 | 403 | There are nodes being installed or deleted and the node pool cannot be deleted. | Wait until the nodes in the node pool are installed or deleted and try again. |
| CCE.01403009 | 403 | No node pool can be deleted from the cluster in the current state. | Wait until the cluster runs properly and try again. |
| CCE.01400033 | 400 | A cluster backup task already exists. | Wait until the cluster backup task is complete and try again. |
| CCE.01400074 | 400 | A critical step in the cluster upgrade has failed, and the upgrade task cannot be canceled. | Click to retry the upgrade or contact technical support. |
| CCE.01429003 | 429 | The number of concurrent tasks has reached the upper limit. | Reduce the frequency of sending requests or contact technical support. |
| CCE.01400075 | 400 | The pre-upgrade check has expired. | Please re-run the pre-upgrade check. |
| CCE.01400023 | 400 | Nodes cannot be created during cluster scale-out. | Try again later. |
| CCE.01400034 | 400 | The cluster has deletion protection enabled and cannot be deleted. | Disable the cluster deletion protection before deleting the cluster. |
| CCE.01400025 | 400 | The sub-ENI quota is insufficient. The VM flavor is not supported by CCE Turbo clusters. | Select a VM flavor whose sub-ENI quota is not 0. |
| CCE.01400024 | 400 | This cluster cannot be deleted. It has nodes that are currently being installed or deleted. | Try again later. |

