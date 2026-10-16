# CES (CES) Error Codes

This file is the model error code table for all operations of the service CES. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| ces.0001 |  | The content must be specified. | Specify the request content. |
| ces.0002 |  | The alarm ID must be specified. | Specify the alarm ID. |
| ces.0003 |  | The tenant ID is left blank or incorrect. | Add or use the correct tenant ID. |
| ces.0004 |  | The API version must be specified. | Specify the API version in the request URL. |
| ces.0005 |  | The API version is incorrect. | Use the correct API version. |
| ces.0006 |  | The paging address is incorrect. | Use the correct paging information. |
| ces.0007 |  | Internal service error. | Contact technical support. |
| ces.0008 |  | Database error. | Contact technical support. |
| ces.0009 |  | Adding SYS metric is not allowed | Use correct rights to add metrics. |
| ces.0010 |  | Deleting SYS metric is not allowed | Use correct rights to delete metrics. |
| ces.0011 |  | The request is invalid. | Check the request. |
| ces.0013 |  | The URL parameter is invalid or does not exist. | Check the URL parameter. |
| ces.0014 |  | Some content in message body is not correct. | Check the request body parameters. |
| ces.0015 |  | Authentication fails or the authentication information is not provided. | Check whether the user name or password (or AK or SK) for obtaining the token is correct. |
| ces.0016 |  | The requested resource does not exist. | Check whether the requested resource exists. |
| ces.0017 |  | The authentication information is incorrect or the service invoker does not have sufficient rights. | Check whether the user name or password (or AK or SK) or the user rights for obtaining the token are correct. |
| ces.0018 |  | The number of alarms exceeds the quota | Apply for a higher alarm quota. |
| ces.0019 |  | The metric processing engine is abnormal. | Contact technical support. |
| ces.0021 |  | Internal locking error. | Contact technical support. |
| ces.0028 |  | The metric does not support the alarm action type. | Modify the metric or notification type according to the parameter description to make them match. |

