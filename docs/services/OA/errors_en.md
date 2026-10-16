# OA (OA) Error Codes

This file is the model error code table for all operations of the service OA. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| OA.00000001 |  | internal error! | Internal system error. Please contact customer service. |
| OA.00000002 |  | The request parameter is incorrect. | Check the request parameters. |
| OA.00000003 |  | Incorrect request body. | Check the request body. |
| OA.15000000 |  | Failed to verify the user permission. | Check whether your request token is correct. |
| OA.15000023 |  | Failed to query user information. | Please contact customer service |
| OA.15000019 |  | The inspection is already exists. | Wait until the inspection is complete. |
| OA.15000000 |  | Authentication failed. | Check whether the token is correct or whether the token is your own data. |
| OA.15000031 |  | The inspection is not found or is offline. | Check whether the check item ID is correct. |
| OA.15000034 |  | The check item has been disabled, or the check item has been brought offline. | Enable the check item on the user-defined rule page. |

