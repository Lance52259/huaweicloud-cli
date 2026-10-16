# GEIP (GEIP) Error Codes

This file is the model error code table for all operations of the service GEIP. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| GEIP.5001 | 400 | Bad Request |  |
| GEIP.5006 | 400 |  |  |
| GEIP.5103 | 400 | Param is invalid. |  |
| GEIP.5106 | 400 | Failed to invoke the local interface. |  |
| GEIP.5110 | 400 | Param is invalid. |  |
| GEIP.5112 | 400 | The resource is not prepaid. |  |
| GEIP.7106 | 400 | port id or device id is null. |  |
| GEIP.8001 | 400 | Param is invalid. |  |
| GEIP.8101 | 400 | Failed to invoke the backend interface. |  |
| GEIP.5005 | 403 |  |  |
| GEIP.5007 | 403 | Policy doesn't allow 'xx' to be performed. |  |
| GEIP.5108 | 403 | Non-administrator rights cannot perform operations. |  |
| GEIP.5003 | 404 |  |  |
| GEIP.5104 | 404 | The frozen and unfrozen resources do not exist. |  |
| GEIP.5105 | 404 | The resource to be deleted does not exist. |  |
| GEIP.6101 | 404 | The tenant exit task does not exist. |  |
| GEIP.5002 | 409 | Operation conflict |  |
| GEIP.5004 | 409 |  | Please increase the quota first. |
| GEIP.5101 | 409 | Mis-deletion protection: By default, resources in the bound, activated, or applied state cannot be directly deleted. |  |
| GEIP.5109 | 409 | Insufficient quota |  |
| GEIP.7002 | 409 | The number of IP addresses in the pool xxx is insufficient. |  |
| GEIP.5102 | 500 | Failed to check the asynchronous task before submission. |  |
| GEIP.7001 | 500 | An internal service error occurs. |  |
| GEIP.7101 | 500 | Failed to execute the asynchronous task. |  |
| GEIP.8001 | 500 | The system error. |  |
| GEIP.8002 | 500 | The database operation is abnormal. |  |
| GEIP.8101 | 500 | Failed to invoke the backend interface. |  |

