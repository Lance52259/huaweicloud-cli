# DSS (DSS) Error Codes

This file is the model error code table for all operations of the service DSS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DSS.0001 |  | Incorrect tenant ID in the URI. | Use the correct project ID. |
| DSS.0002 |  | Header parameters in the HTTP request are incorrect. | Use the correct token. |
| DSS.0003 |  | The token used is incorrect. | Check whether the token has the desired role. If not, add the role for the token. |
| DSS.1001 |  | Incorrect storage pool ID | Modify the storage pool ID format. |
| DSS.1002 |  | Parameter name in the URL for querying the storage pool is incorrect. | Modify the storage pool name format. |
| DSS.1003 |  | Parameter limit in the URL for querying the storage pool is incorrect. | Enter a value larger than 0 for parameter limit. |
| DSS.1004 |  | Parameter offset in the URL for querying the storage pool details is incorrect. | Check whether the offset parameter in the request is correct. |
| DSS.1005 |  | Parameter usage in the URL for querying the storage pool details is incorrect. | Check whether the usage parameter in the request is correct. |
| DSS.1006 |  | User permission error. | Add the required user permission. |
| DSS.1007 |  | You have no permission to the operation. | Add the required user permission. |
| DSS.1008 |  | Type conversion error. The parameter type is unexpected. | Check whether the input parameters are correct. |
| DSS.1009 |  | Type conversion error. | Check whether the input parameters are correct. |
| DSS.1010 |  | The service is unavailable. | Contact technical support. |

