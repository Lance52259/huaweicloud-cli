# IoTAnalytics (IoTAnalytics) Error Codes

This file is the model error code table for all operations of the service IoTAnalytics. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IoTA.04010102 |  | The job has running instances | Stop a job in launching or running first, then delete the job |
| IoTA.04010103 |  | Schedule job parameters are invalid | Ensure that the timed job start time, end time, and CRON expressions are not empty and legal |
| IoTA.04010104 |  | Schedule job end time earlier than start time | Modify the timed job start time or end time so that the end time is later than the start time |
| IoTA.04010105 |  | Schedule job end time earlier than current time | Modify the timed job end time so that it is later than the current time |
| IoTA.04010106 |  | Date time format is invalid | Fix date and time format |
| IoTA.04010107 |  | Cron expression is invalid | Modify cron expressions |
| IoTA.04010108 |  | Schedule job scheduling information cannot be empty | Add schedule job scheduling information |
| IoTA.04010201 |  | Run does not exist | Use the existing run ID |
| IoTA.04010202 |  | SQL is blank | Add SQL statement |
| IoTA.04010203 |  | End time earlier than start time | Modify the start time or end time so that the end time is later than the start time |
| IoTA.04010204 |  | SQL statements with comments only | Modify SQL statements |
| IoTA.04010205 |  | Run configuration items over the limit | Reduce run configuration items |
| IoTA.04010206 |  | The run is finished | The run is finished, no need to stop the job again |
| IoTA.04010207 |  | Run configuration item length exceeds limit | Fix run configuration item |
| IoTA.04010301 |  | The job is not a query type | Modify SQL statements |
| IoTA.04010302 |  | Importing this type of file is not supported | Use of supported file type |
| IoTA.04010303 |  | File path is invalid | Fix file path |
| IoTA.04010304 |  | Run not finished | Wait for the job to finish running before querying the job results |
| IoTA.04010305 |  | Data set content length exceeds limit | Exporting job query results to OBS |
| IoTA.04010306 |  | Query result has expired | Re-execute the job, then query the results |
| IoTA.04010401 |  | SQL syntax error | Modify SQL statements |
| IoTA.04010402 |  | Can not create or drop database | Delete the SQL statement that creates or deletes the database |
| IoTA.04010403 |  | Not support create table with SQL | Create a table using console |
| IoTA.04010404 |  | Not support multiple query | Modify the SQL statement to keep at most one query statement |
| IoTA.04010501 |  | This computing resource specification is not supported | Use of valid computing resource specifications |
| IoTA.04010502 |  | Cannot delete default computing resource | Cannot delete default computing resource |
| IoTA.04010508 |  | Computing resource is being used | Stop using the computing resource, and then delete the computing resource |
| IoTA.04010509 |  | Does not support the use of default computing resource | Use of non-default computing resource |
| IoTA.04010601 |  | Table name is blank | Add table name parameter |
| IoTA.04010602 |  | Can not drop platform system table | Use the table ID of the user business data table |
| IoTA.04010603 |  | Table names cannot use reserved prefixes | Modify table name |
| IoTA.04010604 |  | Custom tables cannot use reserved tags | Modify tags |
| IoTA.04010605 |  | Can not modify platform table | Use the table name of the user business data table |
| IoTA.04010606 |  | The table must have at least one column | Add at least one column |
| IoTA.04010607 |  | Do not allow importing data to read-only tables | Do not allow importing data to read-only tables |
| IoTA.04010608 |  | Table column count exceeds limit | Reduce the number of table columns |
| IoTA.04010405 |  | The number of SQL statements exceeds the limit | Reduce the number of SQL statements |
| IoTA.04010503 |  | Exceed free usage of computing resources | Use of self-purchased computing resources |
| IoTA.04010504 |  | The number of computing resources exceeds the limit | Delete an existing computing resource and then create a new one |
| IoTA.04010701 |  | OBS bucket is not authorized | Adding a batch data source |
| IoTA.04010109 |  | Job not exist | Use the existing job ID |
| IoTA.04010307 |  | Query result does not exist | Use the existing run ID |
| IoTA.04010505 |  | Computing resource does not exist | Use the existing computing resource ID |
| IoTA.04010609 |  | Table does not exist | Use the existing table ID |
| IoTA.04010110 |  | Job name already exist | Modify job name |
| IoTA.04010506 |  | Computing resource name already exist | Modify the name of a computing resource |
| IoTA.04010610 |  | Table name already exist | Modify table name |
| IoTA.04010208 |  | Fail to submit job | Feedback on work orders |
| IoTA.04010209 |  | Failed to stop the job | Feedback on work orders |
| IoTA.04010308 |  | Fail to get job result | Feedback on work orders |
| IoTA.04010309 |  | Fail to get data source | Feedback on work orders |
| IoTA.04010507 |  | Fail to delete computing resource | Feedback on work orders |
| IoTA.04010611 |  | Database name is blank | Feedback on work orders |
| IoTA.04010612 |  | Fail to get table schema | Feedback on work orders |
| IoTA.04010613 |  | Fail to preview table | Feedback on work orders |
| IoTA.04010702 |  | Fail to call OBS API | Feedback on work orders |
| IoTA.05000008 |  | failed to verify data source connectivity | check datasource parameter |
| IoTA.05000305 |  | user has not subscribed IoTDA service. | subscribe IoTDA service |
| IoTA.05000052 |  | switch token failed | check current user priviledge |
| IoTA.05000005 |  | datasource count already reach limit | delete unused datasource |
| IoTA.05000010 |  | config is in use | delete datasource usage from pipeline or realtime analyze task |
| IoTA.05000002 |  | datasource not exist | check input parameter |
| IoTA.05000072 |  | not found agency | Please add authorization |
| IoTA.05000006 |  | datasource with same config already exist | check input parameter |
| IoTA.05000071 |  | add authorization failed | contact on call |
| IoTA.05000301 |  | iotda rule create failed | contact on call |
| IoTA.05000500 |  | query resource of functiongraph failed | contact on call |
| IoTA.05000503 |  | query resource of modelarts failed | contact on call |
| IoTA.05000603 |  | DCS datasource error | contact on call |
| IoTA.05000701 |  | Kafka datasource error | contact on call |
| IoTA.01010024 |  | property count limit |  |
| IoTA.01010025 |  | analysis count limit |  |
| IoTA.01010027 |  | asset model circular dependency |  |
| IoTA.01010032 |  | has inactive asset |  |
| IoTA.01010034 |  | cannot change data type |  |
| IoTA.01010039 |  | job state is not available |  |
| IoTA.01010040 |  | property has been referenced |  |
| IoTA.01010041 |  | formula error |  |
| IoTA.01010042 |  | property name repeated |  |
| IoTA.01010043 |  | input param name repeated |  |
| IoTA.01010044 |  | output property repeated or has been output for other analysis |  |
| IoTA.01010045 |  | analysis name repeated |  |
| IoTA.01010046 |  | aggregate cannot directly or indirectly refer to aggregate |  |
| IoTA.01010047 |  | upload file size limit: 30MB |  |
| IoTA.01010307 |  | query metrics quantity exceed |  |
| IoTA.01010308 |  | query properties quantity exceed |  |
| IoTA.01020301 |  | formula of analysis has syntax error(s) | please correct the syntax of the formula |
| IoTA.01020302 |  | function is not supported | please use functions supported by the platform |
| IoTA.01020303 |  | function is not available in the analysis | please use functions supported by analysis of the corresponding type |
| IoTA.01020304 |  | property referenced by analysis output is absent in the asset model | please check whether the property referenced by analysis output exists in the asset model |
| IoTA.01020305 |  | no child asset can be referenced by the children type parameter | please add children asset or remove the children type parameter |
| IoTA.01020306 |  | asset id is not configured for the single type parameter | please configure asset id for the single type parameter |
| IoTA.01020307 |  | device id is not configured for the measurement type property | please configure a device id for the measurement type property |
| IoTA.01020308 |  | no value is configured for the static type property | please configure a value for the static type property |
| IoTA.01020309 |  | aggregate cannot directly or indirectly refer to aggregate |  |
| IoTA.01010022 |  | cannot delete asset model which has asset |  |
| IoTA.01010026 |  | asset model count limit |  |
| IoTA.01010028 |  | asset count limit |  |
| IoTA.01010029 |  | root asset count limit |  |
| IoTA.01010033 |  | asset model referenced by other asset model |  |
| IoTA.01010035 |  | child assets count limit |  |
| IoTA.01010036 |  | property reference depth limit |  |
| IoTA.01010037 |  | property reference bnreadth limit |  |
| IoTA.01010048 |  | asset property count limit |  |
| IoTA.01010049 |  | asset analysis count limit |  |
| IoTA.01010053 |  | cannot stop task in current state |  |
| IoTA.01010056 |  | The number of referenced asset attributes exceeds the limit. | The number of referenced asset attributes exceeds the upper limit. Check the number of asset attributes referenced by the analysis task. |
| IoTA.01010204 |  | asset depth limit |  |
| IoTA.01010023 |  | asset model does not exist |  |
| IoTA.01010038 |  | asset input type job does not exist |  |
| IoTA.01010051 |  | import assets task not exist |  |
| IoTA.01010052 |  | file not exist |  |
| IoTA.01010055 |  | export assets task not exist |  |
| IoTA.01010201 |  | parent asset does not exist |  |
| IoTA.01010202 |  | asset does not exist |  |
| IoTA.01010309 |  | property not exist |  |
| IoTA.01010012 |  | operation conflict for same root asset |  |
| IoTA.01010021 |  | asset model name existing |  |
| IoTA.01010030 |  | asset is publishing |  |
| IoTA.01010050 |  | asset is importing |  |
| IoTA.01010054 |  | asset is exporting | 请检查任务ID是否存在 |
| IoTA.01010203 |  | asset name existing |  |
| IoTA.01020101 |  | current root asset is in operation | please try again after other operation is completed |
| IoTA.03013003 |  | The model file type is incorrect. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.03013006 |  | The model frame type is incorrect. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.99000010 |  | Invalid parameters. | Please check the request parameters. |
| IoTA.99000003 |  | Unauthorized. | Please check your token. |
| IoTA.03013005 |  | The number of models exceeds the upper limit. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.99000001 |  | Demo user has no permission. | Please use non-demo user to access. |
| IoTA.99000002 |  | Subuser has no permission. | Please use primary user to access. |
| IoTA.99000004 |  | The account has been restricted. | Please check your account. |
| IoTA.99000005 |  | The account has been frozen. | Please check your account. |
| IoTA.99000006 |  | SDR user has no permission. | Please use non-sdr user to access. |
| IoTA.99000007 |  | IoTA is not ordered. | Please order IoTA first. |
| IoTA.99000008 |  | IoTA has been frozen. | Please check the request parameters. |
| IoTA.99000009 |  | No permission. | Please check that token and project match exactly. |
| IoTA.99000012 |  | The Licence expired. |  |
| IoTA.99000013 |  | The Licensed resource usage exceeded. |  |
| IoTA.03013001 |  | The model does not exist. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.03013004 |  | The model file does not exist. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.03013007 |  | The model name already exists. | Set the correct parameters by referring to the parameter description and try again. |
| IoTA.99000011 |  | System is busy. | Please retry later. |
| IoTA.03013002 |  | Failed to upload the model file. | Contact the customer service administrator or try again later. |
| IoTA.99999998 |  | Gateway Internal error. | Please contact customer service for technical support. |
| IoTA.99999999 |  | Internal error. | Please contact customer service for technical support. |
| IoTA.06010001 |  | Create on-demand service failed. | Please contact customer service for technical support. |
| IoTA.06010002 |  | Delete on-demand service failed. | Please contact customer service for technical support. |
| IoTA.06010003 |  | Freeze on-demand service failed. | Please contact customer service for technical support. |
| IoTA.06010004 |  | UnFreeze on-demand service failed. | Please contact customer service for technical support. |
| IoTA.03011001 |  |  |  |
| IoTA.03011002 |  |  |  |
| IoTA.03011003 |  |  |  |
| IoTA.03011004 |  |  |  |
| IoTA.03011005 |  |  |  |
| IoTA.03011008 |  |  |  |
| IoTA.03011009 |  |  |  |
| IoTA.03011011 |  |  |  |
| IoTA.03011013 |  |  |  |
| IoTA.03011015 |  |  |  |
| IoTA.03011016 |  |  |  |
| IoTA.03011017 |  |  |  |
| IoTA.03011018 |  |  |  |
| IoTA.03011022 |  | The savepoint does not exist |  |
| IoTA.03012002 |  |  |  |
| IoTA.03012003 |  |  |  |
| IoTA.03012005 |  |  |  |
| IoTA.03012006 |  |  |  |
| IoTA.03012007 |  |  |  |
| IoTA.03011007 |  |  |  |
| IoTA.03011012 |  |  |  |
| IoTA.03011006 |  |  |  |
| IoTA.03011010 |  |  |  |
| IoTA.03011014 |  |  |  |
| IoTA.03011019 |  |  |  |
| IoTA.03011020 |  |  |  |
| IoTA.03011021 |  |  |  |
| IoTA.03012001 |  |  |  |
| IoTA.03012004 |  |  |  |
| IoTA.03012008 |  |  |  |
| IoTA.02010104 |  | illegal retention policy |  |
| IoTA.02010105 |  | not recognized group type |  |
| IoTA.02010107 |  | group contains data-store, unable to proceed |  |
| IoTA.02010203 |  | data-store name has been used by pipeline |  |
| IoTA.02010207 |  | property data type unknown |  |
| IoTA.02010208 |  | property or tag name contains illegal character |  |
| IoTA.02010209 |  | property or tag name has already exists |  |
| IoTA.02010103 |  | AssetStorage group rename is not allowed |  |
| IoTA.02010106 |  | the number of group exceeded, can not create |  |
| IoTA.02010205 |  | the number of data-store exceeded, can not create |  |
| IoTA.02010206 |  | not allowed alter property data type |  |
| IoTA.02010210 |  | the number of tags exceeded |  |
| IoTA.02010211 |  | the number of properties exceeded |  |
| IoTA.02010108 |  | group not found |  |
| IoTA.02010204 |  | data-store not found |  |
| IoTA.02010102 |  | group name has already exists |  |
| IoTA.02010201 |  | this data-store or data-store group is being operated, try again later |  |
| IoTA.02010202 |  | data-store name has already exists |  |

