# DeH (DeH) Error Codes

This file is the model error code table for all operations of the service DeH. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DEH.0001 |  | Failed to parse request body | Request body parsing failed, please check if the request data is correct |
| DEH.0006 |  | An error has occurred in job submission | For details, see the returned error message or contact technical support |
| DEH.0018 |  | Illegal parameter | For details, see the returned error message or contact technical support |
| DEH.0033 |  | Operations are prohibited on the client due to permissions | You do not have the permission to perform such an operation. Check token permissions. For details, see the error message returned by the API |
| DEH.0051 |  | Failed to query the dedicated host quota of the tenant | For details, see the returned error message or contact technical support |
| DEH.0052 |  | PDP authentication failed | Configure corresponding permissions |
| DEH.0054 |  | Your account lacks the necessary permissions | For details, see the returned error message or contact technical support |
| DEH.1007 |  | Failed to access the OpenStack | For details, see the returned error message or contact technical support |
| DEH.3009 |  | OpenStack access timed out | The task timed out. For details, contact technical support |
| DEH.3011 |  | System error | For details, see the returned error message or contact technical support |
| DEH.3016 |  | Failed to call the IAM API | For details, see the returned error message or contact technical support |
| DEH.3028 |  | Failed to allocate dedicated host | For details, see the returned error message or contact technical support |
| DEH.3039 |  | Failed to release dedicated host | For details, see the returned error message or contact technical support |
| DEH.3040 |  | Failed to list dedicated hosts | For details, see the returned error message or contact technical support |
| DEH.3041 |  | Failed to get dedicated host | For details, see the returned error message or contact technical support |
| DEH.3042 |  | Failed to list dedicated host resource types | For details, see the returned error message or contact technical support |
| DEH.3043 |  | Failed to list dedicated host types | For details, see the returned error message or contact technical support |
| DEH.3044 |  | Failed to update dedicated host | For details, see the returned error message or contact technical support |
| DEH.3045 |  | Failed to list dedicated host servers | For details, see the returned error message or contact technical support |
| DEH.3046 |  | Failed to list dedicated host resource type flavors | For details, see the returned error message or contact technical support |
| DEH.3051 |  | Failed to list dedicated host resources | For details, see the returned error message or contact technical support |
| DEH.3052 |  | Authentication failed | For details, see the returned error message or contact technical support |
| DEH.4004 |  | Charging mode is not supported | Please check whether the current region supports the current charging mode |
| DEH.4009 |  | Tag policy compliance verification failed | Please check the tag policy or contact technical support |
| DEH.4002 |  | Prepaid mode dedicated hosts cannot be released | Releasing dedicated hosts in prepaid charging mode is not supported, please check the charging model |
| DEH.4006 |  | An error has occurred when querying dedicated hosts by tags | For details, see the returned error message or contact technical support |
| DEH.4007 |  | An error has occurred when adding or removing dedicated host tags | For details, see the returned error message or contact technical support |
| DEH.4010 |  | Failed to list dedicated host types | For details, see the returned error message or contact technical support |
| Pdp.0001 |  | API authentication failed | For details, see the returned error message or contact technical support |
| DEH.0019 |  | Failed to query enterprise project id | For details, see the returned error message or contact technical support |
| DEH.0055 |  | Failed to update server status scene | When updating the dedicated host status, scene can be empty. If it is not empty, please check whether scene is one of the following: POLICE, ILLEGAL, VERIFY, PARTNER, or DELETE_ACCOUNT |
| DEH.3004 |  | Failed to allocate dedicated hosts | For details, see the returned error message or contact technical support |
| DEH.3047 |  | Failed to get domain name | Please check if the domain name is correct |
| DEH.3048 |  | Failed to get dedicated hosts version information | For details, see the returned error message or contact technical support |
| DEH.3049 |  | The requested version is not supported | For details, see the returned error message or contact technical support |
| DEH.3050 |  | Request api version is incorrect | Please check if the api version in the request is correct |
| DEH.3054 |  | Failed to terminate the dedicated host server | For details, see the returned error message or contact technical support |
| DEH.4001 |  | Failed to delete the dedicated host because it has associated instances | Please delete all associated instances in the current dedicated host and try again |
| DEH.4003 |  | Failed to create the dedicated host due to no flavor matching | For details, see the returned error message or contact technical support |
| DEH.4005 |  | An error has occurred in order submission | For details, see the returned error message or contact technical support |
| DEH.4008 |  | An error has occurred while querying the dedicated host metadata | For details, see the returned error message or contact technical support |
| CMM.0101 |  | Invalid parameter | Please check if the parameters in the request are correct |

