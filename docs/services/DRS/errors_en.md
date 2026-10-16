# DRS (DRS) Error Codes

This file is the model error code table for all operations of the service DRS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DRS.M00002 |  | The returned result is empty. | Check the request parameters or task status. |
| DRS.M00004 |  | Service is abnormal. Check logs. | Service exception. Contact technical support. |
| DRS.M00007 |  | Invalid request parameter. | Check the request parameters. |
| DRS.M00100 |  | Invalid token | Check the requested user token information. |
| DRS.M00101 |  | The user role is empty. | Check the role information of the user. |
| DRS.M00102 |  | You do not have sufficient permissions. | Check the DRS permission of the current user. |
| DRS.M00103 |  | You do not have operation permissions. Check account permissions on IAM. | Check the DRS permission of the current user. |
| DRS.M00105 |  | User restricted. | Check the DRS permission of the current user. |
| DRS.M00200 |  | Parameter error. | Check the request parameters. |
| DRS.M00201 |  | The parameter %s is empty. | Check the request parameters. |
| DRS.M00202 |  | The value of parameter %s is invalid. | Check the request parameters. |
| DRS.M00210 |  | The value of Page is invalid, %s | Check the page parameter in the request. |
| DRS.M00211 |  | The value of Page exceeds the upper limit. | Check the page parameter in the request. |
| DRS.M00261 |  | Invalid project ID. | Check the request parameters. |
| DRS.M00269 |  | The tag key must be unique. | Check the request parameters. |
| DRS.M00270 |  | The tag key or value is too long. | Check the request parameters. |
| DRS.M00271 |  | The number of tags exceeds the limit. | Check the request parameters. |
| DRS.M00273 |  | Invalid parameter. The parameter contains %s. | Check the request parameters. |
| DRS.M00277 |  | The task name already exists. | Change the task name. |
| DRS.M00298 |  | Job does not exist, please check job id. | Check the request parameters. |
| DRS.M00299 |  | Only one jobId is allowed. | Check the request parameters. |
| DRS.M00300 |  | Invalid request, %s | Check the request parameters. |
| DRS.M00301 |  | There are duplicate %s in request.  | Check the request parameters. |
| DRS.M00302 |  | The transfer schema is invalid, please refer to supported transfer schema. | Check the request parameters. |
| DRS.M00303 |  | The corresponding parameter is not obtained from the cache. | Check the request parameters. |
| DRS.M00304 |  | This API cannot be called in the current task status. | Check the current task status. |
| DRS.M00305 |  | Parameter error:%s | Check the request parameters. |
| DRS.M00306 |  | Start time can not same with end time. | Check the request parameters. |
| DRS.M00307 |  | Only subtasks can invoke this interface. | Change the task ID. |
| DRS.M00308 |  | Only parent tasks can invoke this interface. | Change the task ID. |
| DRS.M00401 |  | %s is not support re-editing of synchronization tasks. | Change the task ID. |
| DRS.M00402 |  | The edit subtask already exists in the task. | Change the task ID. |
| DRS.M00403 |  | The job is not support modify the speed limit. | Change the task ID. |
| DRS.M00414 |  | The value for Logical Copy Slot Advance Interval must be between 1 and 999. | Change the value of the logical replication slot advance interval. |
| DRS.M01501 |  | Service error. | Service exception. Contact technical support. |
| DRS.M01504 |  | Another operation is being performed on the migration task or the migration task is abnormal. | Check the current task status. |
| DRS.M05003 |  | Task information not found. | Check the requested task ID. |
| DRS.M05004 |  | The task has been deleted or the resource has been released. | Check the current task status. |
| DRS.M05006 |  | Invalid RDS DB instance. | Check the RDS DB instance ID. |
| DRS.M05066 |  | Failed to create instance! | Contact technical support. |
| DRS.M06007 |  | The DB instance cannot be left blank. | Check the RDS DB instance ID. |
| DRS.M06011 |  | Failed to obtain RDS information. | Check the RDS DB instance ID. |
| DRS.M06020 |  | The destination DB instance has been set to read/write by the migration task %s and cannot be used. | Check the RDS DB instance ID. |
| DRS.M06021 |  | The destination DB instance has been set to read/write by the synchronization task %s and cannot be used. | Check the RDS DB instance ID. |
| DRS.M07000 |  | The data transformation is already existed! | Check the request parameters. |
| DRS.10000001 |  | Failed | Contact technical support. |
| DRS.10020000 |  | Parameter error:%s | Check the request parameters. |
| DRS.10020001 |  | Parameter %s is null | Check the request parameters. |
| DRS.10020002 |  | The value of parameter %s is invalid. | Check the request parameters. |
| DRS.10000010 |  | The task does not exist. Check the task ID. | Check the task ID. |
| DRS.10000011 |  | The database is abnormal. | Contact technical support engineers to view logs. |
| DRS.10000012 |  | The start time cannot be the same as the end time. | Change the time in the request parameter. |
| DRS.10010000 |  | The start time cannot be the same as the end time. | Change the time in the request parameter. |
| DRS.10010002 |  | Async job param checking, Please wait param check complete and resubmit. | Please wait param check complete and resubmit. |
| DRS.10010004 |  | Submit job failed. | Contact technical support engineers to view logs. |
| DRS.10010006 |  | Create job failed. | Contact technical support engineers to view logs. |
| DRS.10010007 |  | Test connection failed. | Contact technical support engineers to view logs. |
| DRS.10010009 |  | Set policy config failed,%s | Check the task policy. |
| DRS.10010010 |  | Set progressing data failed,%s | Check the data processing rules. |
| DRS.10010011 |  | Set user migration data failed,%s | Checking User Migration Settings. |
| DRS.10010012 |  | Precheck failed,%s | Contact technical support engineers to view logs. |
| DRS.10010013 |  | Database param modify success, please restart the database. | Restart the database. |
| DRS.10010014 |  | Start job failed,%s | Contact technical support engineers to view logs. |
| DRS.10010016 |  | %s is an EPS system tag and cannot be added manually. | Check the label parameters. |
| DRS.10010024 |  | Param check failed,%s | Check the parameters. |
| DRS.10010025 |  | The current API does not support this %s engine type now. | Modify the request parameters. |
| DRS.10010026 |  | Reset job failed,%s. | Contact technical support engineers to view logs. |
| DRS.10010027 |  | Restart job failed,%s. | Contact technical support engineers to view logs. |
| DRS.10010028 |  | Pause job failed,%s. | Contact technical support engineers to view logs. |
| DRS.10010029 |  | Teminate job failed,%s. | Contact technical support engineers to view logs. |
| DRS.10010030 |  | Delete job failed,%s. | Contact technical support engineers to view logs. |
| DRS.10010031 |  | Test connection timeout. | Contact technical support engineers to view logs. |
| DRS.10010032 |  | Failed to create the comparison task,%s. | Contact technical support engineers to view logs. |
| DRS.10010033 |  | Query progress failed,%s. | Contact technical support engineers to view logs. |
| DRS.10020072 |  | Invalid projectId. | Check the projectId. |
| DRS.10020077 |  | Duplicate task name. | Check the task name. |
| DRS.10030000 |  | Excel content is empty. | Check the uploaded Excel file. |
| DRS.10030001 |  | Excel file size is too large, exceeds the threshold %s. | Check the size of the uploaded Excel file. |
| DRS.10030002 |  | Excel has more than one sheet. | Check the number of Excel files to be uploaded. |
| DRS.10030003 |  | The object name is invalid. | Check the object name. |
| DRS.10030004 |  | Only support Excel 2007 and subsequent versions (suffix name is .xlsx). | Check the format of the imported Excel file. |
| DRS.10030005 |  | Export excel fail. | Contact technical support engineers to view logs. |
| DRS.10030006 |  | The file name format is %s. | Check the file name. |
| DRS.10030007 |  | The supported file format is .xls or .xlsx. Please check. | Check the file format. |
| DRS.10030008 |  | Failed to download the file. | Contact technical support engineers to view logs. |
| DRS.10030009 |  | Failed to export data, because %s. | Contact technical support engineers to view logs. |
| DRS.10030010 |  | The information of imported database is empty. Please check. | Check the imported file. |
| DRS.10030011 |  | The number of selection database exceeds the limit of 5000. | Check the imported file. |
| DRS.10030012 |  | Failed to import the Excel file. | Contact technical support engineers to view logs. |
| DRS.10020111 |  | The length exceeds %s. | Check the parameter length |
| DRS.10060015 |  | Task is waiting for running. | Check the parameter length |
| DRS.KE0001 |  | Failed to connect to the database network. | Check the network configuration between the database and the migration instance. |
| DRS.KE0002 |  | The username or password is incorrect. | Check the user name or password. |
| DRS.KE0003 |  | The port cannot be accessed. | Check the database port. |
| DRS.KE0004 |  | Connection failed. | Please check the security group/firewall/SSL configuration of the database. |
| DRS.KE0005 |  | The database user must allow remote connections. | Run CREATE USER 'Account'@'%' IDENTIFIED BY 'Password' to create a user that allows remote connections. After the migration, delete this user. |
| DRS.KE0006 |  | The remote connection permission is not configured in pg_hba.conf for the replication instance and database user. | Add \"host all xxx(dbuser) 0.0.0.0/0 password\" to the pg_hba.conf configuration file to grant the remote connection permission to the user and restart the database. After the migration is complete, delete this record and restart the database again. |
| DRS.KE0007 |  | The database user does not have the login permission. | Run alter role xxx (dbuser) login to grant the login permission. |
| DRS.KE0008 |  | The specified source database does not exist. | Create a database or enter an existing database name. |
| DRS.KE0009 |  | The SSL CA certificate does not exist. | Contact technical support. |
| DRS.KE0010 |  | Enable SSL or upload a valid SSL CA certificate. | Enable SSL or upload a valid SSL CA certificate. |
| DRS.KE0011 |  | The source database does not have the Microsoft SQL Server replication component installed. | Install the Microsoft SQL Server replication component on the source database. |
| DRS.KE0012 |  | The user does not have the permission to access the database. | Grant the permission to access the database to the user. |
| DRS.KE0013 |  | Insufficient permissions. | Grant the permission to access the database to the user. |
| DRS.KE0014 |  | Internal error. | Contact technical support. |
| DRS.KE0015 |  | The network connection between the replication instance and database is faulty. | Contact technical support. |
| DRS.KE0016 |  | Failed to connect to the database. In the postgresql.conf file, the listen_addresses parameter value or port number is incorrect. | In postgres.conf, set listen_addresses to * or change the port number to the correct value. Then, restart the database for the modification to take effect. |
| DRS.KE0017 |  | The IP address cannot be pinged. | See migration preparations in the DRS Best Practices. |
| DRS.KE0018 |  | Failed to resolve the domain name. | Contact technical support. |
| DRS.KE0019 |  | The subnets of any of the source, destination, or replication (synchronization or disaster recovery) instances in different VPCs overlap. | See migration preparations in the DRS Best Practices. |
| DRS.KE0020 |  | Incorrect replica set name. | Contact technical support. |
| DRS.KE0021 |  | The source database cannot connect to the port of the replication instance. | Modify the firewall and security group configurations of the source and destination databases to enable the source database to connect to the port of the replication instance. See migration preparations in the DRS Best Practices. |
| DRS.KE0022 |  | The SSL certificate is incorrect. | Upload a correct SSL certificate. |
| DRS.KE0023 |  | The DRS EIP is not in the whitelist of the source database. | Add the DRS EIP to the whitelist of the source database. |
| DRS.KE0030 |  | The service name is incorrect. | Check whether the service name is correct before the connection test. |
| DRS.KE0031 |  | Query failed. | Check whether the migration account has sufficient permissions. |
| DRS.KE0032 |  | The Oracle certificate is incorrect. | Upload a correct Oracle certificate. |
| DRS.KE0033 |  | The username, password, or authentication database of the source database is incorrect. | Check that the input username, password, and authentication database for the connection test are correct. |
| DRS.KE0034 |  | The username, password, or authentication database of the destination database is incorrect. | Check that the input username, password, and authentication database for the connection test are correct. |
| DRS.KE0035 |  | The database middleware is not a MySQL sharding middleware. | Contact technical support. |
| DRS.KE0036 |  | SSL must be enabled when the database password plugin caching_sha2_password is verified. | Enable SSL or create a user. |
| DRS.KE0037 |  | The username or password is incorrect. | Check that the input username and password for the connection test are correct. |
| DRS.KE0038 |  | The account is locked. | Contact technical support to unlock the account. |
| DRS.KE0039 |  | The database cannot be connected because the client IP address is not in the whitelist. | Use an account with the ALTER SYSTEM permission and execute the following SQL statement: alter system add hba entry (hostssl [Username] [Subnet of the RDS instance]);. |
| DRS.KE0040 |  | The kafka brokers is not available. | Contact technical support. |
| DRS.KE0041 |  | The kafka is not available. | Contact technical support. |
| DRS.KE0042 |  | The kafka topic is not existed. | Contact technical support. |
| DRS.KE0043 |  | The user does not have the permission to create connections. | Grant the required permission to the user and try again. |
| DRS.KE0044 |  | The parameters for test connection contains non-ascii character.  | Please check test connection parameters, use user info without NON-ASCII characters to test connection. |
| DRS.KE0045 |  | The user account is locked. | Contact technical support. |
| DRS.KE0046 |  | The IP address that the user requested to establish a connection is not monitored by the database. | Contact technical support. |
| DRS.KE0047 |  | The queue name is not exist. | Check that the input queue name for the connection test are correct. |
| DRS.KE0048 |  | Failed to connect to the database. | Contact technical support. |
| DRS.KE0049 |  | Database user privilege is not enough. | Contact technical support. |
| DRS.KE0050 |  | The PDB database is not open. | Open the PDB database. |
| DRS.KE0051 |  | The PDB database does not exist. | Contact technical support. |
| DRS.KE0052 |  | Versions earlier than Oracle 12c do not support PDB. | Contact technical support. |
| DRS.KE0053 |  | Entered Oracle user has insufficient permissions. | Contact technical support. |
| DRS.KE0054 |  | Agent Connection Failed. | Please check whether the logical replication agent is enabled or IP address and port number of the logical replication agent is correct. |
| DRS.KE0055 |  | Password has expired. | Please reset the password. |
| DRS.KE0056 |  | The current instance does not support connections on multiple IP addresses during synchronization. | Select a stable node, enter the single IP address of the node, and try to connect to the instance again. |
| DRS.KE0057 |  | The Kafka user name or password is incorrect. | Check the user name or password. |
| DRS.KE0058 |  | The Kafka encryption certificate or certificate password is incorrect. | Check the user name, password, or certificate. |
| DRS.KE0059 |  | The connected DB engine does not match the DB engine supported by the task. | Contact technical support. |
| DRS.KE0060 |  | Test connection is succeeded. | The Oracle database is a RAC cluster. You are advised to use the SCAN IP address as the connection. |
| DRS.KE0061 |  | Test connection is failed. | Contact technical support. |
| DRS.KE0062 |  | The archived space is full, need to release. | Clearing the Archive Space. |
| DRS.KE0063 |  | The database query result is empty. The database does not have a table or does not have the SELECT permission on the table. | Contact technical support. |
| DRS.KE0064 |  | The account password has expired. | Changing the Expired Status of a User to OPEN.Refer to the modification statement: UPDATE SYS.USER$ SET ASTATUS = 0 WHERE NAME = 'user_name'. |
| DRS.KE0065 |  | Database access denied. | 1.Check whether the database name is correct before the connection test. 2.Check whether the DB2 database listening port number is correct. 3.Check whether the DB2 server is stopped. 4.Check whether the Firewall is stopped. |
| DRS.KE0066 |  | The number of DRS task shards must be the same as the actual number of GaussDB shard nodes. | Contact technical support. |
| DRS.KE0067 |  | Cannot open user default database. | Contact technical support. |
| DRS.KE0068 |  | The GTID format is incorrect. | Contact technical support. |
| DRS.KE0069 |  | The specified point is unavailable, the specified point must be between the task start point and the current point. | Contact technical support. |
| DRS.KE0070 |  | Connection failed. | Please check the security group/firewall/SSL configuration/pg_hba.conf whitelist of the database. |
| DRS.M00289 |  | Missing query result. | Missing query result: %s |
| DRS.10130014 |  | The number of DRS job in the current region has exceeded the system security capacity limit! | Contact technical support to expand the capacity as soon as possible. |

