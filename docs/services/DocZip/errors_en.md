# DocZip (DocZip) Error Codes

This file is the model error code table for all operations of the service DocZip. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DOCZIP.02100601 | 400 | Application does not exist. | Check the application_id parameter |
| DOCZIP.00001000 | 400 | Parameter error (invalid status parameter). | Check the parameters |
| DOCZIP.02100801 | 400 | The number of applications exceeds the limit. | Check the application quota or delete idle applications |
| DOCZIP.01100015 | 400 | The package does not exist or its status is abnormal. | Check whether the tenant package exists and its status is normal |
| DOCZIP.02100201 | 400 | The tenant of the deleted application is inconsistent. | Check whether the requesting tenant matches the application owner tenant |
| DOCZIP.01100006 | 400 | Failed to delete the application. | Check whether external sync (AI/Content/Application services) for published applications is available |
| DOCZIP.02100501 | 400 | Failed to release the application. | Check the availability of external sync services (Application/Content/AI) and whether editor settings config exists |

