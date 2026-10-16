# UGO (UGO) Error Codes

This file is the model error code table for all operations of the service UGO. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| UGO.90000000 |  | Internal server error. | Internal server error. Contact technical support. |
| UGO.90000001 |  | Invalid token. | Check the X-Auth-Token parameter in the request. |
| UGO.91000001 |  | The value of %s is invalid. | Check the %s parameter in the request. |
| UGO.91000002 |  | SQL statement too long (%s KB). | Check the sql_statement parameter in the request. |
| UGO.91000003 |  | Only UTF-8 SQL statement can be converted. | Check the sql_statement parameter in the request. |
| UGO.91000004 |  | This evaluation project name already exists. | Check the evaluation_project_name parameter in the request. |
| UGO.91000005 |  | The elements in objects_type_list are invalid: %s. | Check the objects_type_list parameter in the request. |
| UGO.91000006 |  | This migration project name already exists. | Check the migration_project_name parameter in the request. |
| UGO.91000007 |  | The current account has been restricted. | Please Check the current account status. |
| UGO.92000001 |  | Queried version not found. | Check the api_version parameter in the request. |
| UGO.92000002 |  | Evaluation project not found. | Check the evaluation_project_id parameter in the request. |
| UGO.92000003 |  | The evaluation project is frozen. | Check the IAM account status and balance. |
| UGO.92000004 |  | This operation is not allowed due to the project status. | Check the project status. |
| UGO.92000005 |  | Failed to query RDS instance information. | Check the instance_id parameter in the request. |
| UGO.92000006 |  | Failed to create a VPC endpoint. | Failed to create a VPC endpoint. Contact technical support. |
| UGO.92000007 |  | Migration project not found. | Check the migration_project_id parameter in the request. |
| UGO.92000008 |  | The migration project is frozen. | Check the IAM account status and balance. |
| UGO.92000009 |  | The evaluation project is not in COMPLETED status. | Check the evaluation project status. |

