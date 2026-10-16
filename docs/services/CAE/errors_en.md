# CAE (CAE) Error Codes

This file is the model error code table for all operations of the service CAE. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CAE.01400804 | 401 | not a domain user, or no security administrator role | Switch primary account or grant security administrator privileges |
| CAE.01401101 | 401 | user is restricted, can not execute create operation | Contact technical engineer |
| CAE.01401102 | 401 | user is suspended, can not execute any operation, except view | Contact technical engineer |
| CAE.01400202 | 500 | execute component action failed | Contact technical engineer |
| CAE.01400203 | 500 | get component config failed | Contact technical engineer |
| CAE.01400401 | 500 | creates env failed | Contact technical engineer |
| CAE.01400402 | 500 | deletes env failed | Contact technical engineer |
| CAE.01400403 | 500 | env is deleting | Wait for environment elimination to complete |
| CAE.01400404 | 500 | env not found | Check if the environment exists |
| CAE.01400501 | 500 | retry job failed | Contact technical engineer |
| CAE.01400601 | 500 | creates volume failed | Contact technical engineer |
| CAE.01400602 | 500 | deletes volume failed | Contact technical engineer |
| CAE.01400701 | 500 | increase used failed | Contact technical engineer |
| CAE.01400702 | 500 | decrease used failed | Contact technical engineer |

