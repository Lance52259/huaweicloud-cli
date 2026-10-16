# DAS (DAS) Error Codes

This file is the model error code table for all operations of the service DAS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DAS.200002 |  | Too many requests. | Try again later. |
| DAS.200100 |  | Invalid parameter. | Check whether the parameter value is correct. |
| DAS.200101 |  | Invalid parameter start_at. | Check whether the parameter is null. |
| DAS.200102 |  | Invalid parameter end_at. | Check whether the parameter is null or the value is earlier than the start_at value. |
| DAS.200103 |  | Invalid parameter offset. | Check whether the parameter value is correct. |
| DAS.200104 |  | Invalid parameter limit. | Check whether the parameter value is correct. |
| DAS.200105 |  | Invalid parameter order. | Check whether the parameter value is correct. |
| DAS.200106 |  | Invalid parameter order_by. | Check whether the parameter value is correct. |
| DAS.200107 |  | Invalid parameter datastore_type. | Check whether the parameter value is correct. |
| DAS.200108 |  | Invalid parameter database. | Check whether the parameter value is correct. |
| DAS.200109 |  | Invalid parameter script. | Check whether the parameter is null. |
| DAS.200110 |  | Invalid parameter lock_status. | Check whether the parameter value is correct. |
| DAS.200111 |  | Invalid parameter lock_type. | Check whether the parameter value is correct. |
| DAS.200112 |  | Invalid db_user_id. | Check whether the parameter is null or whether the user ID belongs to the current instance. |
| DAS.200113 |  | Invalid parameter project_id. | Check whether the parameter value is correct. |
| DAS.200114 |  | Invalid parameter instance_id. | Check whether the instance ID exists or whether the ID belongs to the current project. |
| DAS.200115 |  | Invalid parameter. | Check whether the parameter value is correct. Specify at least one of parameters database, user, and process_ids. |
| DAS.200116 |  | Invalid parameter type. | Check whether the parameter value is correct. |
| DAS.200117 |  | Invalid parameter status. | Check whether the parameter value is correct. |
| DAS.200118 |  | Invalid parameter retention_days. | Check whether the parameter value is correct. |
| DAS.200119 |  | Invalid parameter object_type. | Check whether the parameter value is correct. |
| DAS.200120 |  | This API is only available for paid instances. | Buy intelligent O&M services and set the current instance as a paid instance. |
| DAS.200121 |  | The marker is only valid for three minutes. If it times out, export slow or all SQL logs again. | Export slow or all SQL logs again. |
| DAS.220002 |  | Failed to connect to the database. | Check whether the database status is normal or whether the database connection information is correct. |
| DAS.220003 |  | The database user does not exist. | Check whether db_user_id exists. |
| DAS.220004 |  | The database user already exists. | Check whether the database user exists using the API for querying database users. |
| DAS.220029 |  | Failed to operate the SQL limit switch. | Rectify the fault based on the error message. |
| DAS.220030 |  | Failed to operate the SQL limit rules. | Rectify the fault based on the error message. |
| DAS.200050 |  | Invalid token. | Check whether the token is correct, or obtain the token and try again. |
| DAS.200051 |  | Authentication failed. | Check whether you have the required permission. |
| DAS.200001 |  | Internal service error. | Contact customer service. |
| DAS.200003 |  | Internal service invoking error. | Contact customer service. |
| DAS.220005 |  | Failed to kill the process.  | Rectify the fault based on the error message. |
| DAS.220006 |  | Failed to query metadata locks. | Rectify the fault based on the error message. |
| DAS.220007 |  | Failed to query InnoDB lock waits. | Rectify the fault based on the error message. |
| DAS.220008 |  | Failed to query instance processes. | Rectify the fault based on the error message. |
| DAS.220009 |  | Failed to query the SQL execution plan. | Rectify the fault based on the error message. |
| DAS.220010 |  | Failed to obtain slow SQL statements. | Rectify the fault based on the error message. |
| DAS.220011 |  | Failed to obtain all SQL statements. | Rectify the fault based on the error message. |
| DAS.220012 |  | Failed to configure the function of collecting all SQL logs. | Try again later. |
| DAS.220013 |  | Failed to configure the function of collecting slow SQL logs. | Try again later. |
| DAS.220014 |  | Failed to query the switch status. | Rectify the fault based on the error message. |
| DAS.220015 |  | Failed to query space analysis data. | Rectify the fault based on the error message. |
| DAS.220016 |  | Failed to execute the space analysis task. | Check whether the database user has been registered. |
| DAS.220017 |  | SQL log collection is not enabled. | Enable the function of collecting slow or all SQL logs. |
| DAS.220066 |  | Failed to query the historical transaction switch status. | Rectify the fault based on the error message. |
| DAS.220065 |  | Failed to enable or disable the historical transaction switch. | Rectify the fault based on the error message. |
| DAS.220067 |  | Failed to query the historical transaction list. | Rectify the fault based on the error message. |

