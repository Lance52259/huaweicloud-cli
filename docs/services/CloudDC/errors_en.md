# CloudDC (CloudDC) Error Codes

This file is the model error code table for all operations of the service CloudDC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| iMetal.0001 | 400 | The request contains invalid or unsupported parameters. | Check the request body based on the returned error message. |
| iMetal.0002 | 400 | Required parameters are missing in the request. | Check the request body based on the returned error message. |
| iMetal.0003 | 401 | The request is not authenticated. | Authenticate the request again and try again. |
| iMetal.0004 | 403 | Insufficient permission. | Contact technical support to check the account permissions. |
| iMetal.0005 | 429 | The request is overloaded. | Try again later. |
| iMetal.0099 | 500 | Internal server error. | Implement retries with exponential backoff. |
| iMetal.0100 | 404 | The physical server ID is not found. | Check the validity of the physical server ID. |
| iMetal.0101 | 400 | The physical server is not ready. | Try again later. |
| iMetal.0102 | 400 | The physical server already exists. | Check parameters. |
| iMetal.0110 | 400 | Hardware collection failed. | Rectify the fault based on the returned message or contact technical support engineers. |
| iMetal.0200 | 404 | The iMetal instance does not exist. | Check the instance ID validity. |
| iMetal.0201 | 400 | Insufficient iMetal server resources. | Check the Max Count validity. |
| iMetal.0202 | 400 | The operation conflicts with the instance status, for example, changing the password of an instance that is being deleted. | Rectify the fault based on the returned message or contact technical support engineers. |
| iMetal.0203 | 400 | The value of Max count is smaller than that of Min count. | Check the validity of Max count and Min count. |
| iMetal.0204 | 400 | The image does not exist. | Check the validity of the image parameters. |
| iMetal.0205 | 400 | Incorrect password. | Check the password validity. |
| iMetal.0206 | 400 | The user data exceeds 32 KB. | Reduce the length of the custom script. |
| iMetal.0207 | 400 | Too many or too large metadata configurations. | Check the validity of the number and length of instance metadata. |
| iMetal.0230 | 404 | The subnet does not exist. | Check the subnet validity. |
| iMetal.0231 | 400 | The subnet is unavailable. | Ensure that the subnet status is ACTIVE. |
| iMetal.0232 | 400 | Insufficient subnet IP addresses. | Check the subnet availability. |
| iMetal.0233 | 400 | IP address conflict. | Check the validity of the IP address configuration. |
| iMetal.0234 | 400 | IP addresses cannot be specified during batch creation. | Remove the IP address configuration parameter. |
| iMetal.0235 | 400 | Too many VPC ports created in a batch. | Try again. |
| iMetal.0236 | 500 | Delete VPC ports failed. | Try again. |

