# ER (ER) Error Codes

This file is the model error code table for all operations of the service ER. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| ER.04001003 | 400 | The enterprise router is unavailable or is being operated. | Check whether the enterprise router is available and try again. |
| ER.04001104 | 400 | The default route table association function is not enabled. | Enable the default route table association function and try again. |
| ER.04001105 | 400 | The default route table propagation function is not enabled. | Enable the default route table propagation function and try again. |
| ER.04001106 | 400 | Invalid ASN. | Enter a valid ASN. |
| ER.04002002 | 400 | The association already exists. | Check the association and try again. |
| ER.04002003 | 400 | An operation is being performed on this association. | Try again after the association status changes to Normal. |
| ER.04003002 | 400 | The propagation already exists. | Check the propagation and try again. |
| ER.04003003 | 400 | An operation is being performed on this propagation. | Try again after the propagation status changes to Normal. |
| ER.04004002 | 400 | This attachment is being used by other resources. | Check whether the attachment is being used by other resources. If there are such resources, delete them and try again. |
| ER.04004003 | 400 | This attachment is unavailable or is being operated. | Check whether the attachment is available and try again. |
| ER.04004004 | 400 | This resource is being used by another attachment. | Check whether an attachment has been created for the resource. |
| ER.04004101 | 400 | This route already exists in the VPC route table. | Disable the Auto Add Routes function and try again. |
| ER.04004102 | 400 | Failed to add the route to the VPC route table. | Check whether a route with the same destination already exists in the VPC route table. |
| ER.04005003 | 400 | This route table is unavailable or is being operated. | Check whether the route table is available and try again. |
| ER.04006002 | 400 | The destination of the route already exists. | Check the destination in the route. |
| ER.04006103 | 400 | The destination of the route is invalid. | Check the destination in the route. |
| ER.04006104 | 400 | The destination cannot be 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, or any of their subnets. | Do not add a route with destination set to 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, or any of their subnets. |
| ER.04006105 | 400 | The network instance type of the next hop is not supported. | Use another type of network instance. |
| ER.04006106 | 400 | Invalid route. | Check the route. |
| ER.04009005 | 400 | Invalid parameters. | Check the parameters. |
| ER.04009008 | 400 | Insufficient quota. | Submit a service ticket to apply for quota increase. |
| ER.04009009 | 400 | The quota type does not exist. | Check the parameters. |
| ER.04009011 | 400 | The resource is frozen. | Unfreeze the resource and try again. |
| ER.04009012 | 400 | This account is frozen or restricted. | Contact the customer. |
| ER.04009013 | 400 | This enterprise router has frozen attachments. | Contact the customer service. |
| ER.04009019 | 400 | This feature is not available yet. | Contact the customer service. |
| ER.04041001 | 404 | This enterprise router does not exist. | Check whether the parameter is correct. |
| ER.04042001 | 404 | This association does not exist. | Check whether the parameter is correct. |
| ER.04043001 | 404 | This propagation does not exist. | Check whether the parameter is correct. |
| ER.04044001 | 404 | This attachment does not exist. | Check whether the parameter is correct. |
| ER.04045001 | 404 | This route table does not exist. | Check whether the parameter is correct. |
| ER.04046001 | 404 | This route does not exist. | Check whether the parameter is correct. |
| ER.04091002 | 409 | This enterprise router is being used by other resources. | Delete the resources and try again. |
| ER.04095002 | 409 | This route table is being used by other resources. | Delete the resources and try again. |
| ER.04095104 | 409 | The default association route table cannot be deleted. | Disable the Default Route Table Association function. |
| ER.04095105 | 409 | The default propagation route table cannot be deleted. | Disable the Default Route Table Propagation function. |
| ER.05039006 | 503 | This service is temporarily unavailable. | Contact the customer or try again later. |
| ER.04008500 | 400 | Flow logs are not supported by the resource type. | Check the resource type. |
| ER.04008501 | 400 | The flow log task does not exist. | Check the flow log ID. |
| ER.04008502 | 400 | The flow log task is being operated. | Check the flow log task status and try again later. |
| ER.04008503 | 400 | The flow log task already exists. | Check the flow log task. |

