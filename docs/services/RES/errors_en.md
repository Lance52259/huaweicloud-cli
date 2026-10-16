# RES (RES) Error Codes

This file is the model error code table for all operations of the service RES. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| RES.1001 |  | The value of request parameter {0} is invalid. | Check whether the input parameter value is invalid |
| RES.1002 |  | The length of request parameter {0} is invalid. | Enter a valid value length for the request parameter. |
| RES.1006 |  | The request content is invalid. | Check whether the request content complies with the document requirements. |
| RES.1008 |  | Request parameter {0} is left blank. | Enter a correct parameter value. |
| RES.1009 |  | Complete real-name authentication. | Complete real-name authentication. |
| RES.1010 |  | Complete the OBT. | Apply for OBT. |
| RES.1012 |  | UserPair is left blank. | Check whether the request content complies with the document requirements. |
| RES.1020 |  | Failed to load the configuration file. | Reload the configuration file. |
| RES.1024 |  | You are not allowed to perform operations on job ({0}). | Ensure that the job information is correct. |
| RES.1025 |  | You are not allowed to perform operations on data source ({0}). | Check whether the data source information is correct. |
| RES.1026 |  | You are not allowed to perform operations on scenario ({0}). | Ensure that the scenario information is correct. |
| RES.1027 |  | You are not allowed to perform operations on resource ({0}). | Ensure that the job information is correct. |
| RES.1200 |  | The structure of the data source is not determined and therefore cannot be queried. | Check whether the data source information is correct. |
| RES.1201 |  | The data source is in use and therefore cannot be modified. | Check whether the data source is in use. |
| RES.1202 |  | A job is running. Therefore, the data range cannot be modified. | Check whether any job is running. |
| RES.1203 |  | An offline task is running. Therefore, the offline computing specifications cannot be modified. | Check whether an offline task is running. |
| RES.1204 |  | A real-time task is running. Therefore, the real-time computing specifications cannot be modified. | Check whether any real-time task is running. |
| RES.1205 |  | A ranking service is running. Therefore, the ranking model training specifications cannot be modified. | Check whether the ranking service is running. |
| RES.1206 |  | An online service is running. Therefore, the online concurrency specifications cannot be modified. | Check whether any online service is running. |
| RES.3004 |  | An error occurred when configuring the database resource model. | Contact the administrator to check the database model configurations. |
| RES.3005 |  | Insufficient data source connection quota. | You can build up to 5 data connections. Clear the connections in a timely manner. |
| RES.3301 |  | Incorrect data source type. | Check whether the data source information is correct. |
| RES.3302 |  | The file to which the data source URL points does not exist. | Check whether the value of datasourceUrl is correct. |
| RES.3303 |  | The data source URL is empty. | Check whether the value of datasourceUrl is empty. |
| RES.3304 |  | Failed to delete the data source. | Perform this operation again or contact the administrator to handle the problem. |
| RES.3305 |  | Failed to obtain the data source. | Perform this operation again or contact the administrator to handle the problem. |
| RES.3306 |  | Failed to modify data structure ({0}). | Perform this operation again or contact the administrator to handle the problem. |
| RES.3307 |  | Failed to add the data source. | Perform this operation again or contact the administrator to handle the problem. |
| RES.3308 |  | The offline data source configuration is not changed. | Perform this operation again or contact the administrator to handle the problem. |
| RES.3309 |  | An offline task is running. Therefore, the offline information cannot be modified. | Wait until the offline task is successfully executed. |
| RES.3310 |  | A nearline task is running. Therefore, the specifications of the nearline task cannot be modified. | Wait until the nearline task is successfully executed. |
| RES.3311 |  | Data source ({0}) does not exist. | Check whether the data source exists. |
| RES.3312 |  | The task or scenario associated with data source ({0}) is not empty. | Check whether the task or scenario associated with the data source is empty. |
| RES.3313 |  | Failed to delete task ({0}). | Perform this operation again or contact the administrator to handle the problem. |
| RES.3314 |  | Failed to lock task ({0}). | Perform this operation again or contact the administrator to handle the problem. |
| RES.3315 |  | The data source name in a workspace must be unique. | Change the data source name. |
| RES.3401 |  | Failed to obtain enterprise project list ({0}). | Contact the administrator to check whether the EPS service is functioning normally. |
| RES.3403 |  | Workspace ({0}) does not exist. | Check whether the workspace exists. |
| RES.3406 |  | Workspace ({0}) already exists. | Check whether the workspace exists. |
| RES.3407 |  | The workspace list is empty. | Check whether the workspace list is empty. |
| RES.3409 |  | Duplicate key value. | Ensure that the key value is unique. |
| RES.3410 |  | Key value {0} is not supported. | Check whether the key value meets the document requirements. |
| RES.3411 |  | Resources in workspace ({0}) are not cleared. | Clear the resources in the workspace. |
| RES.3501 |  | Scenario ({0}) does not exist. | Check whether the scenario exists. |
| RES.3502 |  | The task associated with scenario ({0}) cannot be empty. | Check whether the scenario has associated tasks. |
| RES.3503 |  | Scenario ({0}) already exists. | Check whether the scenario already exists. |
| RES.3510 |  | The data source is unavailable. | Enter a correct data source. |
| RES.5509 |  | Incorrect data source status ({0}). | Check the data source status. |
| RES.5510 |  | The status of the dependent job ({0}) is incorrect. | Check the status of the dependent job. |
| RES.5511 |  | The running job depends on this item and cannot be stopped. | Stop the jobs that depend on the job. |
| RES.1018 |  | The value of token ({0}) is invalid. | Check whether the input parameter value is invalid |
| RES.1019 |  | The token parameter ({0}) is empty. | Check whether the input parameter value is invalid |
| RES.2301 |  | Failed to parse the token in the request. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.2303 |  | Failed to obtain parameter x-subject-token. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3402 |  | You are not authorized to perform operations on enterprise project ({0}). | Apply for the permissions to perform operations on the enterprise project. |
| RES.3404 |  | You are not authorized to perform operations on workspace {0}. | Add the permissions to perform operations on the workspace. |
| RES.3405 |  | You are not authorized to perform this operation on the default workspace. | Switch to another workspace. |
| RES.3408 |  | Insufficient permissions. | Apply for the corresponding permissions. |
| RES.5001 |  | This operation cannot be performed because your account has been frozen. | Check the account status. |
| RES.5002 |  | This operation cannot be performed because your account has been suspended. | Please contact the administrator. |
| RES.5003 |  | You are not authorized to perform this operation. | Please contact the administrator. |
| RES.5004 |  | This operation cannot be performed because your account is in arrears. | Top up your account. |
| RES.5005 |  | This operation cannot be performed because your account has been frozen for security reasons. | Check the account status. |
| RES.5500 |  | You are not authorized to run res:({0}):({1}). | Please contact the administrator. |
| RES.5501 |  | The processing path is abnormal. | Check whether the processing path is normal. |
| RES.5502 |  | The current operation is not registered. | Check whether the operation is registered. |
| RES.5503 |  | The account is suspended. | Please contact the administrator. |
| RES.5504 |  | An error occurred when querying database ({0}). | Please contact the administrator. |
| RES.5505 |  | The project ID is empty. | Check whether the project ID is correct. |
| RES.5506 |  | This operation cannot be performed because real-name authentication has not been performed. | Complete the real-name authentication. |
| RES.5507 |  | You are not authorized to perform this operation. | Please contact the administrator. |
| RES.5508 |  | The project ID and token do not match. | Check whether the project ID matches the token. |
| RES.2001 |  | The job name must be unique in a scenario. | Change the scenario name. |
| RES.2002 |  | Job ({0}) does not exist. | Check whether the job exists. |
| RES.2003 |  | The job is in the {0} state. Therefore, it cannot be updated. | Check whether the job can be updated. |
| RES.2004 |  | The job is in the {0} state. Therefore, it cannot be deleted. | Check whether the job can be deleted. |
| RES.2901 |  | Failed to create DIS queue ({0}). | Contact the administrator to check whether the DIS service is functioning normally. |
| RES.2902 |  | Failed to create DIS agency ({0}). | Contact the administrator to check whether the DIS service is functioning normally. |
| RES.2903 |  | Failed to initialize the DIS queue. | Contact the administrator to check whether the DIS service is functioning normally. |
| RES.3001 |  | Failed to query DLI queue ({0}). | Contact the administrator to check whether the EPS service is functioning normally. |
| RES.3002 |  | Failed to create DLI queue ({0}). | Contact the administrator to check whether the EPS service is functioning normally. |
| RES.3003 |  | Failed to delete DLI queue ({0}). | Contact the administrator to check whether the DLI service is functioning normally. |
| RES.3006 |  | Failed to start DLI task {0}. | Contact the administrator to check whether the DLI service is functioning normally. |
| RES.3007 |  | DLI server system error. | Contact the administrator to check whether the DLI service is functioning normally. |
| RES.3101 |  | Failed to query CS cluster ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3102 |  | Failed to create CS cluster ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3103 |  | Failed to create the VPC peering connection ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3104 |  | The cluster status is abnormal. | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3106 |  | Failed to query the VPC peering connection ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3108 |  | Failed to create a route for CS cluster ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3109 |  | Failed to create VPC route ({0}). | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3110 |  | Failed to modify the CS cluster. | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3111 |  | Failed to bind the queue. | Contact the administrator to check whether the CS service is functioning normally. |
| RES.3201 |  | Failed to obtain parameter x-subject-token. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3202 |  | Failed to create resource tenant | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3203 |  | Failed to create domain ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3204 |  | Failed to create domain owner user ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3205 |  | Failed to create AK/SK pair({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3206 |  | Failed to create a bucket. | Contact the administrator to check whether the OBS service is functioning normally. |
| RES.3207 |  | Failed to obtain resource tenant information. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3208 |  | Failed to find URL ({0}) in the bucket. | Contact the administrator to check whether the OBS service is functioning normally. |
| RES.3209 |  | Failed to obtain the scenario information. | Check whether the scenario ID is correct. |
| RES.3211 |  | Failed to obtain the agency information ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3212 |  | The agency name does not exist or does not meet the requirements. | Please contact the administrator. |
| RES.3213 |  | Failed to obtain role ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3214 |  | Failed to create agency ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3215 |  | Failed to grant permissions to agency ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3216 |  | Create a resource tenant. | Contact the administrator to check whether the DLI service is functioning normally. |
| RES.3217 |  | The agency account or cloud service is incorrect. | Delete the agency. |
| RES.3218 |  | Failed to obtain MOS project information ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3219 |  | Failed to obtain account {0}. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3220 |  | Failed to delete agency {0}. | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.3221 |  | Failed to delete resource tenant ({0}). | Contact the administrator to check whether the IAM service is functioning normally. |
| RES.4710 |  | Insufficient resource quota ({0}). | Check whether the resource quota reaches the upper limit. |

