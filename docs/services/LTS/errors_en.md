# LTS (LTS) Error Codes

This file is the model error code table for all operations of the service LTS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| LTS.0003 |  | Invalid token | Obtain the token again. |
| LTS.0107 |  | Failed to update the log group. | Failed to connect to the database. Check the database instance status. |
| LTS.0001 |  | Invalid projectId. ProjectId is invalid or null. | Check the projectId to ensure it is valid and not null. |
| LTS.0002 |  | The parameter is empty. The parameter cannot be empty. | Check the parameter to ensure it is not empty. |
| LTS.0007 |  | The incoming request body is invalid. The incoming request body is not JSON. | Check the request body to ensure it is a valid JSON format. |
| LTS.0009 |  | Failed to validate the request body. Request parameters are illegal. | Check the request parameters to ensure they are valid. |
| LTS.0010 |  | The system encountered an internal error. | Contact support or check the system logs for more information. |
| LTS.0011 |  | Illegal projectId. The projectId is empty or inconsistent with the projectId in the token. | Check the projectId to ensure it is not empty and matches the projectId in the token. |
| LTS.0014 |  | The operation database is abnormal. The connection to the database is abnormal. | Check the database connection and ensure the database is running normally. |
| LTS.0018 |  | The current user does not have permission to make this request. The current user does not have the operation permission of the OBS bucket. | Check the user permissions to ensure they have the required access to the OBS bucket. |
| LTS.0101 |  | Failed to create log group. The log group name has already existed. | Check the log group name to ensure it is unique. |
| LTS.0102 |  | Failed to create log group. Failed to connect to database. | Check the database connection. |
| LTS.0103 |  | Failed to delete log group. Failed to connect to database. | Check the database connection. |
| LTS.0104 |  | Failed to create log group, the number of log groups exceeds the quota. | Increase the quota or reduce the number of log groups. |
| LTS.0105 |  | The log group is associated by transfer. Some log streams in the log group is associated by transfer. | Check the transfer strategy associated with the log group. |
| LTS.0106 |  | The number of TTL days is out of range. | Set the TTL days correctly. |
| LTS.0108 |  | Failed to delete log group. The log group contains the log stream of the created host access. | Remove the log stream from the log group or delete the host access. |
| LTS.0500 |  | The system encountered an internal error. | Contact support for assistance. |
| LTS.0201 |  | The log group does not existed. | Verify the log group name or create a new log group. |
| LTS.0202 |  | Failed to create log stream. Failed to connect to database. | Check the database connection. |
| LTS.0205 |  | The log stream name has been existed. | Use a different log stream name. |
| LTS.0206 |  | Failed to create log stream, the number of log streams exceeds the quota. | Increase the quota or reduce the number of log streams. |
| LTS.0207 |  | The log stream is associated by transfer. | Check the transfer strategy associated with the log stream. |
| LTS.0208 |  | The log stream does not existed. | Verify the log stream name or create a new log stream. |
| LTS.0209 |  | Failed to delete log stream. Host access has been configured for this log stream. | Remove the host access configuration or delete the log stream. |
| LTS.0402 |  | Failed to delete transfer strategy. Failed to connect to database. | Check the database connection. |
| LTS.0403 |  | Failed to create transfer strategy, transfer is already associated. Failed to create transfer strategy because the log stream is already bound to another transfer strategy. | Check the existing transfer strategy or use a different log stream. |
| LTS.0405 |  | The transfer strategy does not exist. Failed to delete transfer strategy because the transfer strategy does not exist. | Verify the transfer strategy name or create a new transfer strategy. |
| LTS.0412 |  | Failed to create transfer strategy. Failed to create transfer policy, log file prefix name is invalid. | Use a valid log file prefix name. |
| LTS.0413 |  | Failed to create transfer strategy. Failed to create transfer policy, the provided log folder prefix name is invalid. | Use a valid log folder prefix name. |
| LTS.0503 |  | Failed to create collection path. The system encountered an internal error. | Check the collection path configuration or system status. |
| LTS.0505 |  | Failed to delete collection path. The system encountered an internal error. | Verify the collection path existence or system status. |
| LTS.0506 |  | Failed to update collection path. The system encountered an internal error. | Check the collection path configuration or system status. |
| LTS.0511 |  | Failed to operate collection path. The system encountered an internal error. | Verify the collection path configuration or system status. |
| LTS.0603 |  | The log group or log stream does not exist. | Check the log group and log stream existence. |
| LTS.0604 |  | Failed to create transfer because the log stream has been configured for transfer. | Verify the log stream transfer configuration. |
| LTS.0605 |  | Failed to save DIS transfer. Failed to connect to database. | Check the DIS transfer configuration and database connection. |
| LTS.0607 |  | Failed to update DIS transfer configuration. Updating the DIS transfer configuration failed because the transfer configuration does not exist. | Verify the existence of the DIS transfer configuration. |
| LTS.0608 |  | Failed to create or update DIS transfer. Failed to create or update DIS transfer because the DIS channel does not exist. | Check the existence of the DIS channel. |
| LTS.0610 |  | Failed to create or update DIS transfer. Failed to create or update DIS transfer because the user does not have permission to this DIS channel. | Verify the user permissions for the DIS channel. |
| LTS.0611 |  | Failed to delete DIS transfer. Failed to connect to database. | Check the DIS transfer configuration and database connection. |
| LTS.0901 |  | The filter name has been existed. | Use a unique filter name. |
| LTS.0902 |  | Failed to create log filter. Failed to connect to database. | Check the log filter configuration and database connection. |
| LTS.0903 |  | Failed to delete filter. Failed to connect to database. | Check the filter configuration and database connection. |
| LTS.0904 |  | Filter update failed. Failed to connect to database. | Check the filter configuration and database connection. |
| LTS.0906 |  | Failed to delete or update filter. The filter does not exist. | Verify the existence of the filter. |
| LTS.0908 |  | Failed to create statisticsRule report query. Failed to connect to database. | Check the statistics rule configuration and database connection. |
| LTS.0909 |  | Failed to delete statistical rule. Failed to connect to database. | Check the statistical rule configuration and database connection. |
| LTS.0910 |  | Failed to update statistical rules. Failed to connect to database. | Check the statistical rules configuration and database connection. |
| LTS.0911 |  | The number of filters has reached the upper limit. A single log stream can only have up to 5 filters. | Reduce the number of filters or create a new log stream. |
| LTS.0912 |  | The metric name has been existed. | Use a unique metric name. |
| LTS.1602 |  | Create quick search failed. Max. quick searches per log stream: 200 | Delete existing quick searches or use a new log stream. |
| LTS.1603 |  | Create quick search failed. Quick search name already in use. | Use a unique quick search name. |
| LTS.1604 |  | Failed to create quick search. Failed to connect to database. | Check the quick search configuration and database connection. |
| LTS.1606 |  | Failed to delete or update quick search. This quick search does not exist. | Verify the existence of the quick search. |
| LTS.1607 |  | Failed to delete quick search. Failed to connect to database. | Check the quick search configuration and database connection. |
| LTS.1702 |  | Failed to create VPC channel. The system encountered an internal error. | Check the VPC channel configuration or system status. |
| LTS.1703 |  | Failed to obtain kafka instance. The system encountered an internal error. | Check the Kafka instance configuration or system status. |
| LTS.1704 |  | Failed to connect to kafka. The provided kafka password is empty. | Provide a valid Kafka password. |
| LTS.1706 |  | Unable to send data to kafka. kakfa topic does not exist. | Create the Kafka topic or verify the topic name. |
| LTS.1707 |  | Failed to connect to kafka. Kafka status is abnormal. | Check the Kafka service status and configuration. |
| LTS.1720 |  | Failed to connect to Kafka. | Check Kafka connection parameters and service status. |
| LTS.0601 |  | Parameter verification failed. | Verify and correct the input parameters. |
| LTS.0711 |  | Incorrect parameter settings. Modify the parameters and try again. | Adjust the parameter settings and retry the operation. |
| LTS.0721 |  | Failed to operate the ES. | Check Elasticsearch service status and configuration. |
| LTS.0722 |  | Failed to operate the ETCD. | Verify ETCD service availability and configuration. |
| LTS.1719 |  | Username or password is incorrect. | Verify the username and password credentials. |
| LTS.00141 |  | Querying custom Kafka failed. | Check custom Kafka configuration and connectivity. |
| LTS.1723 |  | Kafka permission verification failed. | Verify Kafka user permissions and access policies. |
| LTS.1722 |  | Query Topic failed. | Check Kafka topic existence and configuration. |
| LTS.1712 |  | dms instance registration failed. | Verify DMS instance configuration and registration process. |
| LTS.1821 |  | Failed to create the agency. | Check IAM agency configuration and permissions. |
| LTS.1822 |  | Failed to obtain the agency. | Verify agency existence and access permissions. |
| LTS.1823 |  | The agency of user lts_admin_trust does not exist. | Create the required agency for user lts_admin_trust. |
| LTS.1824 |  | The authorization period of user lts_admin_trust is not permanent. | Adjust the agency authorization period to permanent. |
| LTS.1825 |  | The DMS UserAccess system policy does not exist. | Create the required DMS UserAccess system policy. |
| LTS.1826 |  | Failed to obtain the DMS UserAccess delegation authorization information. | Verify DMS UserAccess delegation configuration. |
| LTS.1827 |  | Failed to add the DMS UserAccess authorization. | Check DMS UserAccess authorization parameters and retry. |
| LTS.2819 |  | Failed to query the host group list. | Check host group configuration and service status. |
| LTS.0612 |  | Incorrect structured field type. | Adjust the structured field type to match the data. |
| LTS.1802 |  | DMS dump has been configured for this topic. Replace the topic and try again. | Use a different topic for DMS dump configuration. |
| LTS.1803 |  | The topic has been configured for dms access. Please change the topic and try again. | Select a new topic not configured for DMS access. |
| LTS.0019 |  | Failed to create a dump. Encryption is enabled for the OBS bucket. Disable the encryption and try again. | Disable OBS bucket encryption and retry dump creation. |
| LTS.0020 |  | Failed to modify a dump. Encryption is enabled for the OBS bucket. Disable the encryption and try again. | Disable OBS bucket encryption and retry dump modification. |
| LTS.0751 |  | Parameter verification failed. | Verify and correct the input parameters. |
| LTS.0752 |  | The number of user-defined templates has reached the upper limit (50). | Delete unused templates or increase the limit. |
| LTS.0753 |  | The number of fields in the customized template exceeds the upper limit (1 to 200). | Adjust the template to meet the field count requirements. |
| LTS.0754 |  | The customized template name already exists. | Use a unique name for the customized template. |
| LTS.0755 |  | Duplicate field name. | Ensure all field names are unique within the template. |
| LTS.0756 |  | The field name or alias is the same as the built-in field. | Rename the field to avoid conflicts with built-in fields. |
| LTS.0757 |  | Operation failed. | Check system status and retry the operation. |
| LTS.2001 |  | Failed to create the alarm rule. | Verify alarm rule parameters and retry creation. |
| LTS.2002 |  | Failed to delete the alarm rule. | Check alarm rule existence and permissions. |
| LTS.2003 |  | Failed to modify the alarm rule. | Verify alarm rule parameters and retry modification. |
| LTS.2004 |  | Max. number of rules reached. Delete rules that you no longer require and try again. | Remove unused rules to create new ones. |
| LTS.2024 |  | Max. number of rules reached. Delete rules that you no longer require and try again. | Remove unused rules to create new ones. |
| LTS.2005 |  | Incorrect alarm rule parameters. Modify the parameters and try again. | Adjust the alarm rule parameters and retry. |
| LTS.2006 |  | The rule name or original rule name exists. | Use a unique rule name. |
| LTS.2007 |  | The alarm rule does not exist. | Verify the existence of the alarm rule. |
| LTS.2008 |  | Failed to obtain the alarm rule. | Check alarm rule configuration and permissions. |
| LTS.2009 |  | You do not have the permissions required for SMN. | Check SMN permissions or contact the administrator. |
| LTS.2010 |  | Select an SMN topic. | Choose an existing SMN topic from the list. |
| LTS.2011 |  | Invalid query frequency or Invalid cron expression. | Verify query frequency settings and cron expression syntax. |
| LTS.2012 |  | The query time range cannot be larger than 1 hour when the query frequency is less than every 5 minutes. | Adjust query time range to be within 1 hour for frequencies under 5 minutes. |
| LTS.2013 |  | Check whether the notification rule exists. | Verify the existence of the notification rule in the system. |
| LTS.2014 |  | Create message template failed. Check whether the template name is already in use. | Use a unique name for the message template. |
| LTS.2015 |  | Deletion failed. The current message template has been associated with a notification rule. | Disassociate the template from notification rules before deletion. |
| LTS.2101 |  | Failed to create the host group. | Check host group configuration and retry creation. |
| LTS.2102 |  | The host group name already exists. | Use a unique host group name. |
| LTS.2103 |  | Failed to delete the host. | Verify host existence and permissions before deletion. |
| LTS.2104 |  | Failed to edit the host group. | Check host group configuration and permissions. |
| LTS.2105 |  | The host group does not exist. | Verify the existence of the host group. |
| LTS.2106 |  | The ingestion configuration name already exists. | Use a unique ingestion configuration name. |
| LTS.2107 |  | The host group index does not exist. | Verify the host group index configuration. |
| LTS.2108 |  | The ingestion configuration index does not exist. | Check ingestion configuration index settings. |
| LTS.2109 |  | The ingestion configuration does not exist. | Verify the existence of the ingestion configuration. |
| LTS.2110 |  | ICMgr failed to obtain the host information. | Check ICMgr service status and host connectivity. |
| LTS.2111 |  | The group name already exists. | Use a unique group name. |
| LTS.2112 |  | The template name already exists. | Use a unique template name. |
| LTS.2113 |  | Database operation error. | Check database connectivity and retry the operation. |
| LTS.2114 |  | The template does not exist. | Verify the existence of the template. |
| LTS.2120 |  | The group does not exist. | Verify the existence of the group. |
| LTS.0724 |  | The chart name already exists. | Use a unique chart name. |
| LTS.0420 |  | Failed to query resource information. Verify the delegator account and agency names and agency expiry. | Check delegator account, agency names, and agency expiration. |
| LTS.0421 |  | The agency has not been granted the permissions on the log group or log streams. Modify the agency permissions and try again. | Update the agency permissions for log groups and streams. |
| LTS.0734 |  | The name must be unique. | Ensure the name is unique within the system. |
| LTS.0736 |  | Max. number of dashboards reached, Delete dashboards that you no longer require and try again. | Remove unused dashboards to create new ones. |
| LTS.0738 |  | Max. number of charts reached, Delete charts that you no longer require and try again. | Remove unused charts to create new ones. |
| LTS.2121 |  | Max. number of dashboard groups reached, Delete dashboard groups that you no longer require and try again. | Remove unused dashboard groups to create new ones. |
| LTS.2122 |  | Max. number of dashboard template groups reached, Delete dashboard template groups that you no longer require and try again. | Remove unused dashboard template groups to create new ones. |
| LTS.2123 |  | Max. number of dashboard templates reached, Delete dashboard templates that you no longer require and try again. | Remove unused dashboard templates to create new ones. |
| LTS.2124 |  | Another user is performing this task. Please try again later. | Wait for the current operation to complete and retry. |
| LTS.2421 |  | The log stream name cannot be the same as the name of the associated data source table. | Rename the log stream or data source table to avoid conflicts. |
| LTS.2440 |  | Field {0} is not configured with index and cannot be queried. | Configure an index for field {0} or select another field for querying. |
| LTS.2441 |  | Full-text index not enabled. Content fields and full text cannot be queried. | Enable full-text index for content fields. |
| LTS.2442 |  | Set query time range to 180 days. | Adjust the query time range to be within 180 days. |
| LTS.2443 |  | Do not start with an asterisk (*) or a question mark (?). | Modify the query to avoid starting with * or ?. |
| LTS.2444 |  | Fields of long and float types do not support fuzzy search using asterisks (*) or question marks (?). | Use exact values for long and float type fields in queries. |
| LTS.2445 |  | Fields of the string type do not support range query using the operator (>=<) or the 'in' syntax. | Use exact string values or modify the query syntax. |
| LTS.2446 |  | Incorrect search syntax. Modify the query statement. | Correct the search syntax and retry the query. |
| LTS.2447 |  | Incorrect query syntax. Enter a query parameter. | Provide valid query parameters and retry. |
| LTS.2462 |  | Fields of the json type do not support range query using the operator (>=<) or the 'in' syntax. | Use exact JSON values or modify the query syntax. |
| LTS.2301 |  | Request parameter are illeagle. | Verify and correct the request parameters. |
| LTS.2302 |  | Incorrect window expression. | Correct the window expression syntax. |
| LTS.2303 |  | Incorrect cron expression. | Verify and correct the cron expression. |
| LTS.2304 |  | Too many SQL scheduled jobs. | Delete unused SQL scheduled jobs to create new ones. |
| LTS.2305 |  | The SQL scheduled job already exists. | Use a unique name for the SQL scheduled job. |
| LTS.2306 |  | The SQL scheduled job does not exist. | Verify the existence of the SQL scheduled job. |
| LTS.2307 |  | Create SQL scheduled job failed. | Check SQL scheduled job parameters and retry creation. |
| LTS.2308 |  | Delete SQL scheduled job failed. | Verify SQL scheduled job existence and permissions. |
| LTS.2309 |  | Modify SQL scheduled job failed. | Check SQL scheduled job parameters and retry modification. |
| LTS.2310 |  | The execution instance of the SQL scheduled job does not exist. | Verify the existence of the execution instance. |
| LTS.2311 |  | Delete execution instance of SQL scheduled job failed. | Check execution instance existence and permissions. |
| LTS.2312 |  | The query span of the time window expression was too long. Maximum span is 60 times the interval. | Adjust the time window expression to meet the span requirements. |
| LTS.2314 |  | Retry SQL scheduled job execution instance failed. | Check execution instance status and retry. |
| LTS.2315 |  | The SQL scheduled job does not exist. | Verify the existence of the SQL scheduled job. |
| LTS.2316 |  | Too many retry times. | Reduce the number of retry attempts. |
| LTS.2317 |  | Too many SQL scheduled jobs. | Delete unused SQL scheduled jobs to create new ones. |
| LTS.2318 |  | The query time range is too long. Maximum is 7 days. | Adjust the query time range to be within 7 days. |
| LTS.2319 |  | The scheduling time range exceeds 365 days. Please change the start time. | Modify the scheduling time range to be within 365 days. |
| LTS.2320 |  | The source log stream cannot be a configured target log stream. | Ensure source and target log streams are distinct. |
| LTS.2321 |  | The target log stream cannot be a configured source log stream. | Ensure source and target log streams are distinct. |
| LTS.2322 |  | Query DWS cluster failed. | Check DWS cluster connectivity and configuration. |
| LTS.2323 |  | Query DWS cluster failed. | Check DWS cluster connectivity and configuration. |
| LTS.2324 |  | Query ELB details failed. | Verify ELB service status and configuration. |
| LTS.2325 |  | Create VPC endpoint service failed. | Check VPC endpoint service configuration and permissions. |
| LTS.2326 |  | Create VPC endpoint whitelist failed. | Verify VPC endpoint whitelist settings. |
| LTS.2327 |  | Query VPC endpoint service failed. | Check VPC endpoint service connectivity and configuration. |
| LTS.2328 |  | Create VPC endpoint failed. | Verify VPC endpoint configuration and permissions. |
| LTS.2329 |  | Query VPC endpoint failed. | Check VPC endpoint connectivity and configuration. |
| LTS.2330 |  | Query SQL statements using DWS failed. | Verify DWS connectivity and SQL syntax. |
| LTS.2331 |  | Save data to Elasticsearch failed. | Check Elasticsearch connectivity and permissions. |
| LTS.2332 |  | Query transfer configurations in Elasticsearch failed. | Verify Elasticsearch transfer configuration settings. |
| LTS.2333 |  | Delete transfer configurations in Elasticsearch failed. | Check Elasticsearch transfer configuration existence and permissions. |
| LTS.2334 |  | DWS is not bound to ELB. | Bind DWS to ELB and retry the operation. |
| LTS.2336 |  | DWS transfer already configured for the log stream. | Use a different log stream for DWS transfer. |
| LTS.2401 |  | Table name is already in use. | Use a unique table name. |
| LTS.2402 |  | Create associated data source failed. | Check data source configuration and retry creation. |
| LTS.2403 |  | Delete associated data source failed. | Verify data source existence and permissions. |
| LTS.2405 |  | Invalid table name. | Correct the table name and retry. |
| LTS.2406 |  | File upload error. | Check file format and retry upload. |
| LTS.2407 |  | Mismatched number of fields or invalid field name. | Verify field count and names in the file. |
| LTS.2409 |  | File not uploaded. | Upload the file and retry the operation. |
| LTS.2410 |  | CSV file is empty. | Upload a non-empty CSV file. |
| LTS.2411 |  | Upload a CSV file. | Ensure the uploaded file is in CSV format. |
| LTS.2416 |  | The associated data source table does not exist. | Verify the existence of the associated data source table. |
| LTS.2417 |  | Creating associated data source. Try again later. | Wait for the data source creation to complete and retry. |
| LTS.2422 |  | Obtain file first line failed. | Check file integrity and retry. |
| LTS.2423 |  | Do not quote or delimit using \. | Modify the file to avoid using quotes or backslashes. |
| LTS.2424 |  | When First Line as Field Name is enabled, the file must have at least two lines. | Ensure the file contains at least two lines when using first line as field names. |
| LTS.2425 |  | Data ingestion failed. Check file format. | Verify file format and content before ingestion. |
| LTS.2222 |  | The number of user-defined identifiers has reached the upper limit. | Reduce the number of custom identifiers to within the limit. |
| LTS.0024 |  | Resource query is limited. You are advised to narrow down the time range or reduce the number of records on each page. | Adjust query time range or reduce records per page. |
| LTS.2233 |  | The event logs of the cluster have been connected to another log stream. | Check log stream associations. |
| LTS.2448 |  | Create consumer group failed. | Check consumer group configuration and try again. |
| LTS.2449 |  | Create consumer group failed. The group name already exists. | Use a unique consumer group name. |
| LTS.2450 |  | Create consumer group failed. Max. groups reached. | Delete unused consumer groups first. |
| LTS.2451 |  | Query group list failed. | Verify permissions and retry the query. |
| LTS.2452 |  | Query consumption offset failed. | Check consumer group status and retry. |
| LTS.2453 |  | Update consumption offset failed. | Verify consumer group permissions. |
| LTS.2454 |  | Delete consumer group failed. | Ensure no active tasks exist before deletion. |
| LTS.2455 |  | Agency authorization failed. | Check agency permissions configuration. |
| LTS.2456 |  | Agency authorization failed. | Verify agency trust relationship. |
| LTS.2457 |  | The metric rule name already exists. | Use a unique metric rule name. |
| LTS.2458 |  | The Prometheus instance does not exist. | Verify Prometheus instance configuration. |
| LTS.2459 |  | Too many metric rules. | Delete unused metric rules first. |
| LTS.2460 |  | The metric rule parameter failed to be verified. | Check metric rule parameter format. |
| LTS.2461 |  | The metric name already exists. | Use a unique metric name. |
| LTS.0404 |  | The metric rule does not exist. | Verify metric rule configuration. |
| LTS.2701 |  | The start time cannot be later than the current time. Select another time and try again. | Set start time to current or past time. |
| LTS.2601 |  | Failed to create log process task, the task name has been existed. | Use a unique task name. |
| LTS.2602 |  | Failed to create log process task. | Check task configuration and retry. |
| LTS.2603 |  | Failed to delete log process task. | Verify task dependencies before deletion. |
| LTS.2604 |  | Failed to update log process task. | Check task status and retry update. |
| LTS.2605 |  | Failed to create assume. | Verify assume role configuration. |
| LTS.0110 |  | The log group is associated by cloud service agency. | Check cloud service associations. |
| LTS.0211 |  | The log stream is associated by cloud service stream agency. | Verify stream agency relationships. |
| LTS.0602 |  | Please enter the correct password. | Enter valid authentication credentials. |
| LTS.2219 |  | Duplicate source log streams. | Remove duplicate source log streams. |
| LTS.2220 |  | Duplicate destination log stream. | Remove duplicate destination log streams. |
| LTS.1721 |  | Failed to Delete the Kafka Instance. The Kafka instance has been configured with transfer tasks. | Remove transfer tasks before deletion. |
| LTS.2221 |  | Enable at least one of Container standard output and Container standard error. | Configure at least one container log source. |
| LTS.2337 |  | DLI transfer already configured for the log stream. | Check existing DLI transfer configurations. |
| LTS.2338 |  | Invalid agency name. | Enter valid agency name format. |
| LTS.1841 |  | The tag cannot be deleted because it is dumped by the DMS. | Remove DMS dependencies before deletion. |
| LTS.2808 |  | The log group is associated by metric generation. Some log streams in the log group is associated by. | Check metric generation associations. |
| LTS.2809 |  | The log stream is associated by metric generation. | Verify metric generation configurations. |
| LTS.2907 |  | Failed to modify the log stream. The number of partitions in the current log stream has reached the upper limit. | Adjust shard count within limits. |
| LTS.2908 |  | Failed to create the log stream. The number of partitions in the current log stream has reached the upper limit. | Specify shard count within limits. |
| LTS.2023 |  | The log stream or log group does not exist. | Verify log stream/group existence. |
| LTS.0301 |  | * or ? can only go in the middle or at the end of a query statement. | Adjust wildcard placement in query. |
| LTS.0416 |  | The directory's OBS bucket was not found. | Verify OBS bucket configuration. |
| LTS.2503 |  | The LTS trusted service is not enabled. | Enable LTS trusted service via {link}. |
| LTS.2339 |  | Invalid metric or tag name. | Use valid metric/tag naming conventions. |
| LTS.2910 |  | Log content too large. Reduce the test data. | Reduce log content size for testing. |
| LTS.2920 |  | Delete log stream failed. DSL processing already configured for the log stream. | Remove DSL processing before deletion. |
| LTS.2936 |  | Delete log group failed. DSL processing already configured for it. | Remove DSL processing from log group. |
| LTS.2804 |  | Background service timed out. Try again later. | Retry operation after service recovery. |
| LTS.2923 |  | Too many OBS import tasks are running. Close or delete some tasks and try again. | Manage active OBS import tasks. |
| LTS.2340 |  | Invalid scheduling time range. The start time must be later than the current time. | Set valid scheduling time range. |
| LTS.0747 |  | Verify chart parameters failed. | Check chart parameter configurations. |
| LTS.0706 |  | Narrow down query range. Max. 31 days. | Limit query range to 31 days. |
| LTS.2825 |  | This log stream already has an ICAgent structuring rule. | Check existing structuring rules. |
| LTS.2826 |  | This log stream already has a cloud structuring rule. | Verify cloud structuring configurations. |
| LTS.2508 |  | LTS has not been enabled for the member account. | Enable LTS for the member account. |
| LTS.2932 |  | _content_parse_fail_ does not support SQL query. | Use alternative fields for SQL queries. |
| LTS.2934 |  | Creation failed. The name is reserved by the system. | Use non-reserved names for resources. |
| LTS.0428 |  | Delete transfer tasks failed. Too many tasks in a batch. | Split deletion into smaller batches. |

