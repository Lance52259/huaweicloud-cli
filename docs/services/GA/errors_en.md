# GA (GA) Error Codes

This file is the model error code table for all operations of the service GA. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| GA.9001 | 400 | Invalid parameter in the request body. | Check the parameter as prompted and then resend the request. |
| GA.9004 | 400 | The resource status does not allow the operation. | Resend the request after the resource status changes. |
| GA.9006 | 400 | This operation cannot be performed because the resource is frozen. | Check whether the account is frozen or contact technical support. |
| GA.9101 | 400 | Invalid or overlapped port range. | Enter a port range that is valid or does not overlap with that configured for other listeners. |
| GA.9103 | 400 | Insufficient resource quota. | Delete existing resources or change associated resources. |
| GA.9104 | 400 | The resource already exists. | Change the resource ID and try again. |
| GA.9105 | 400 | Acceleration has not been enabled for the selected region. | Refresh the drop-down list of available regions. |
| GA.9106 | 400 | EIPs in edge regions are not supported. | Use EIPs in central regions instead. |
| GA.9107 | 400 | The tag key must be unique. | Delete duplicate keys. |
| GA.9108 | 400 | The tag value must be unique. | Delete duplicate values. |
| GA.9109 | 400 | The tag key cannot be empty. | Specify the tag key. |
| GA.9002 | 404 | The resource does not exist. | Enter a valid parameter. |
| GA.9005 | 409 | Failed to delete the resource because it is associated with other resources. | Delete the associated resources and try again. |
| GA.9201 | 500 | No anycast IP address is available in the anycast IP address pool. | Contact technical support. |
| GA.9206 | 500 | Resource unavailable. Requests reach the upper limit. | Contact technical support. |
| GA.9207 | 500 | Failed to query the EIP details. | Try again later or contact technical support. |
| GA.9208 | 500 | Failed to obtain the reason for freezing the account. | Contact technical support. |
| GA.9209 | 500 | Failed to access IAM. | Contact technical support. |
| GA.9110 | 400 | There are duplicate entries in the request. | Remove duplicate entries. |

