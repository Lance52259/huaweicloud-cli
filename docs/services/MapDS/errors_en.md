# MapDS (MapDS) Error Codes

This file is the model error code table for all operations of the service MapDS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| MapDS.10000003 | 400 | Invalid session. | Check whether the parameter is valid. |
| MapDS.10100002 | 400 | The parameter is empty. | Check whether the parameter is valid. |
| MapDS.10100003 | 400 | The parameter does not comply with the specifications. | Check whether the parameter is valid. |
| MapDS.10100004 | 400 | The number of credential exceeds the specification | Please use the credential you have created. |
| MapDS.10000002 | 401 | Authentication failed. | Check whether the user has the permission. |
| MapDS.10100005 | 404 | The requested resource does not exist. | Check the parameters in the request. |
| MapDS.10000000 | 500 | An internal system error . | Please try again later. |
| MapDS.10000001 | 503 | The system is busy. Please try again later. | Please try again later. |

