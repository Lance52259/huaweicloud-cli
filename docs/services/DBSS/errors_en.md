# DBSS (DBSS) Error Codes

This file is the model error code table for all operations of the service DBSS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DBSS.10000001 | 400 | Enter a valid request message | check parameter |
| DBSS.10020101 | 400 | Enter a valid request message | check parameter |
| DBSS.10020102 | 400 | Enter a valid request message | check parameter |
| DBSS.10020140 | 400 | Illegal order ID | check order ID |
| DBSS.10020100 | 401 | Failed to authenticate the token in the request | check token |
| DBSS.10021004 | 404 | ECS can not found the request page | Check the ECS path configuration |
| DBSS.10020118 | 400 | Failed to add database, exceeding the limit | Delete unnecessary databases or purchase new instances |
| DBSS.11000000 | 500 | Internal system exception. Contact technical support engineers | Contact technical support engineers |
| DBSS.10020021 | 400 | Invalid request parameter ID. | check parameter |
| DBSS.10020131 | 400 | Failed to stop DBSS instance. | Contact technical support engineers |
| DBSS.10020132 | 400 | Restarting DBSS instance failed. | Contact technical support engineers |
| DBSS.10020130 | 400 | Failed to start DBSS instance. | Contact technical support engineers |

