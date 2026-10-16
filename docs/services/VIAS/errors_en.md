# VIAS (VIAS) Error Codes

This file is the model error code table for all operations of the service VIAS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| VIAS.00010001 | 400 | The parameters are invalid. | Ensure that the input parameters are valid. |
| VIAS.00010002 | 400 | The object does not exist. | Check the configuration. |
| VIAS.00010003 | 400 | The object already exists. | Use or create another object. |
| VIAS.00010004 | 400 | The object or parameter is invalid. | Check the format of the object or parameter. |
| VIAS.00010007 | 400 | No task is found based on the task ID. | Check the task ID. |
| VIAS.00010008 | 400 | No task is found based on the ID. | Check the ID. |
| VIAS.00010010 | 400 | There is a video source with the same name. | Change the video source name. |
| VIAS.00010011 | 400 | There is a job with the same name. | Change the job name. |
| VIAS.00010017 | 400 | The resource code is duplicate. (Internal error) | Locate the fault based on logs. |
| VIAS.00010018 | 400 | The video source configuration is invalid. | Check whether the parameters are valid. |
| VIAS.00010019 | 400 | The project ID is invalid. | Check whether the project ID is correct. |
| VIAS.00010022 | 400 | The database entity object is not found. (Internal error) | Check possible causes of the error. |
| VIAS.00010040 | 400 | The account type is not supported. | Use an account other than the op_svc account. |
| VIAS.00010045 | 400 | The OBS object does not exist. | Select an existing OBS object. |
| VIAS.00010046 | 400 | IVM has not been enabled. | Enable IVM. |
| VIAS.00010047 | 400 | The maximum number of video sources has been reached. | Contact the administrator to adjust the quota. |
| VIAS.00010048 | 400 | The maximum number of tasks has been reached. | Contact the administrator to adjust the quota. |
| VIAS.00010050 | 400 | Pool quota exceeds the upper limit. | Purchase more licenses or delete idle resource pools. |
| VIAS.00010051 | 400 | do not match unique constraint. | check parameter uniqueness. |
| VIAS.00010005 | 401 | Authorization failed. | Check whether you have required permissions. |
| VIAS.00010021 | 401 | The account is restricted, frozen, or unauthenticated. | Perform real-name authentication. |
| VIAS.00010006 | 500 | An internal error occurs. | Locate the fault based on logs. |
| VIAS.00010009 | 500 | The serviced failed to be accessed. (Internal error) | Locate the fault based on logs. |
| VIAS.00010012 | 500 | This operation is not allowed. (Internal error) | Locate the fault based on logs. |
| VIAS.00010013 | 500 | Requests are sent too frequently. | Try again later. |
| VIAS.00010014 | 500 | This operation is forbidden. (Internal error) | Locate the fault based on logs. |
| VIAS.00010015 | 500 | The resource is not found. (Internal error) | Locate the fault based on logs. |
| VIAS.00010016 | 500 | Dependent services are unavailable. (Internal error) | Check the status of the dependent services. |
| VIAS.00010020 | 500 | An error occurs on the agency client. (Internal error) | Locate the fault based on logs. |
| VIAS.00010023 | 500 | Token authentication failed or the permission is insufficient. (Internal error) | Check the required permissions. |
| VIAS.00010024 | 500 | The request is invalid. (Internal error) | Check the required permissions. |
| VIAS.00010025 | 500 | A network error occurs when the dependent service is accessed. | Check the network connection for accessing the dependent service. |
| VIAS.00010026 | 500 | The internal response body cannot be analyzed. (Internal error) | Check the format of the internal response body. |
| VIAS.00010027 | 500 | The agency parameters are invalid. (Internal error) | Check the request parameters of the agency operation. |
| VIAS.00010028 | 500 | An IAM service exception occurs. (Internal error) | Check the status of IAM. |
| VIAS.00010029 | 500 | The maximum number of agencies has been reached. (Internal error) | Delete other agencies. |
| VIAS.00010030 | 500 | The current zone has the same name as the trusted zone. (Internal error) | The current zone name must be different from the trusted zone name. |
| VIAS.00010031 | 500 | The agency is not found. (Internal error) | Locate the fault based on logs. |
| VIAS.00010032 | 500 | The trusted zone name is incorrect. (Internal error) | Check the trusted zone parameters. |
| VIAS.00010033 | 500 | Deleting the agency failed. (Internal error) | Check the operation on the database table. |
| VIAS.00010034 | 500 | Updating the agency failed. (Internal error) | Check the operation on the database table. |
| VIAS.00010035 | 500 | An agency with the same name already exists. (Internal error) | Ignore the error or create another agency. |
| VIAS.00010036 | 500 | An interrupt exception occurs when the IAM API is called. (Internal error) | Check the request. |
| VIAS.00010037 | 500 | An exception occurs when the IAM API is called. (Internal error) | Check the request. |
| VIAS.00010038 | 500 | The request body for calling the IAM API is invalid. (Internal error) | Check the request body. |
| VIAS.00010039 | 500 | Failed to verify the image repository. (Internal error) | Check whether the internal token is obtained. |

