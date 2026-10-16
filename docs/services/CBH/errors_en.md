# CBH (CBH) Error Codes

This file is the model error code table for all operations of the service CBH. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CBH.10020001 | 400 | Incorrect tenant ID. | Incorrect project ID. Please enter the correct project ID. |
| CBH.10020009 | 400 | Request message format error | Please pass the correct message body. |
| CBH.10020010 | 400 | Request message param error. | Please check your request parameters. |
| CBH.10020011 | 400 | Incorrect instance ID. | Please enter the correct serverId. |
| CBH.10027007 | 400 | No resource found. | Modifying a Resource ID |
| CBH.10027011 | 400 | Operation failed. This operation is not allowed in the current instance status. | Check the current instance status |
| CBH.10020100 | 400 | The IAM token is invalid. | Please check if your token is correct. |
| CBH.10020002 | 400 | Tenant has no authority. | The tenant has no permissions. Please go to IAM to confirm the user's permissions. |
| 11000000 | 500 | Internal system exception. Contact technical support engineers | Please contact Huawei technical support for assistance. |
| CBH.10020000 | 500 | Unknown error. | Unknown error. Please contact Huawei technical support for assistance. |

