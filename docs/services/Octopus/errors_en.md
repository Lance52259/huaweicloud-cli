# Octopus (Octopus) Error Codes

This file is the model error code table for all operations of the service Octopus. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| octopus.400000 |  | Request parameter verification failed. | Please confirm the request parameters are correct. |
| octopus.400001 |  | The request token is invalid. | Please update the Token in Authorization. |
| octopus.400003 |  | Insufficient permission to operate. | Please contact the administrator to apply for permission. |
| octopus.400004 |  | The resource does not exist. | Please confirm that you are accessing the correct resource. |
| octopus.400005 |  | The server denies the request using the current HTTP method. | Change the HTTP request method. |
| octopus.400009 |  | The resource you requested is already in use, or the resource is bound to another resource. | Please try again late, or ensure that the resource associated with the requested resource has been deleted or unbound. |
| octopus.400100 |  | Internal server error. | Please contact Huawei Autopilot Cloud Service technical support team or try again later. |
| octopus.400102 |  | The response received from the upstream server is invalid. | Check the gateway and proxy server. |
| octopus.400104 |  | The server acting as a gateway or proxy cannot get the desired response within the specified time. | Check the gateway and proxy server. |
| octopus.102003 |  | The collect yaml content error. | Please check the yaml content. |
| octopus.102006 |  | Collection status conflict. | Please check the collection status. |
| octopus.102010 |  | The data package is not found. | Please select another data package. |
| octopus.103001 |  | Check object storage bucket error. | Please try again later. |
| octopus.109001 |  | The processor you requested does not exist. | Please check the input parameters and try again. |
| octopus.109002 |  | The name of processor already exist. | Please check the input parameters and try again. |
| octopus.109003 |  | The job does not exist. | Please check the input parameters and try again. |
| octopus.109004 |  | The job status is abnormal. | Please try again later. |
| octopus.109005 |  | The job precondition unsatisfied. | Please try again later. |

