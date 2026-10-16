# CloudPond (CloudPond) Error Codes

This file is the model error code table for all operations of the service CloudPond. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SYS.0400 | 400 | Incorrect parameters in the request. | Modify the parameters and try again. |
| SYS.0401 | 401 | You do not have the required permission. | Contact customer service. |
| SYS.0500 | 500 | Internal service error. | Contact customer service. |
| IES.00001001 | 500 | Incorrect token. | Change the token or contact customer service. |
| IES.00001003 | 403 | You do not have the required permission. | Apply for OBT and try again. |
| IES.00001005 | 400 | Incorrect parameters in the request. | Modify the parameters and try again. |
| IES.00001007 | 500 | Invalid token. | Change the token and try again. |
| IES.00001008 | 400 | Insufficient quota. | Delete the resources that are no longer required or increase the quota, and try again. |
| IES.00011001 | 400 | The edge site name already exists. | Change the name and try again. |
| IES.00011002 | 404 | The edge site does not exist. | Check the edge site ID and try again. |
| IES.00011003 | 403 | Edge sites in this status can not be deleted. | Check the edge site ID and try again. |
| IES.00011004 | 500 | You do not have the required permission in this region. | Change the region or contact customer service. |
| IES.00011005 | 500 | Internal service error during edge site creation. | Contact customer service. |
| IES.00011007 | 400 | The location of an edge site in this status can not be updated. | Check the edge site ID and try again. |
| IES.00021001 | 404 | CloudPond is unavailable in this region. | Change the region or contact customer service. |
| SYS.0404 | 404 | Resource not Found. | Check the resource ID and try again. |

