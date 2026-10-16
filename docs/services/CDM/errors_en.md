# CDM (CDM) Error Codes

This file is the model error code table for all operations of the service CDM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| Cdm.0000 |  | A system error occurs. | Contact customer service or technical support. |
| Cdm.0001 |  | The requested resource does not exist or you have no permission to access the resource. | Contact customer service or technical support. |
| Cdm.0004 |  | Type of input parameter is invalid. | Change the parameter based on the error message and try again. |
| Cdm.0009 |  | The input parameter is not an integer or is beyond the value range. | Change the parameter value based on the error message and try again. |
| Cdm.0010 |  | The parameter is missing or its length is 0. | Change the parameter value based on the error message and try again. |
| Cdm.0011 |  | The parameter format is incorrect or the parameter value exceeds the value range. As a result, the parsing failed. | Check whether the parameter value is valid based on the error message. If it is not, correct it and try again. |
| Cdm.0012 |  | JDBC driver is not found. | Contact customer service or technical support. |
| Cdm.0014 |  | The parameter is invalid. | Change the parameter value and try again. |
| Cdm.0015 |  | The file fails to be parsed. | Check whether the content or format of the uploaded file is correct. If it is not, correct it and try again. |
| Cdm.0016 |  | The uploaded file is empty. | Ensure that the file you uploaded is not empty and try again. |
| Cdm.0017 |  | The input value cannot be saved. | Contact customer service or technical support. |
| Cdm.0018 |  | The content of jobs or links is invalid. | Contact customer service or technical support. |
| Cdm.0019 |  | The link in the database fails to be deleted. | Try again later or contact customer service or technical support. |
| Cdm.0020 |  | The verified parameter is empty or does not contain the specified substring. | Change the parameter value based on the error message and try again. |
| Cdm.0021 |  | The server fails to be connected. | Contact customer service or technical support. |
| Cdm.0024 |  | The verified parameter is not in the specified value range. | Change the parameter value based on the error message and try again. |
| Cdm.0031 |  | Failed to create new submissions. | Contact customer service or technical support. |
| Cdm.0032 |  | Insufficient permissions | CDM console: Obtain required permissions by referring to Permissions Management. DataArts Studio console: Obtain required permissions by referring to Permission Management. |
| Cdm.0036 |  | An internal error occurred. The displayed error message may vary. Contact the customer service or technical support based on the error message (for example, "Internal error: null pointer exception"). | Contact customer service or technical support. |
| Cdm.0037 |  | The job fails to be submitted. | Contact customer service or technical support. |
| Cdm.0051 |  | Invalid job engine name. | Specify a correct job engine and try again. |
| Cdm.0052 |  | The job is running. | The operation cannot be performed because the job is running. Try again after the job completes. |
| Cdm.0053 |  | The job is not running. | Run the job and try again. |
| Cdm.0054 |  | The job does not exist. | Check whether the job exists. |
| Cdm.0055 |  | The job type is not supported. | Please refer to the official website to make supported configurations. |
| Cdm.0056 |  | The job fails to be submitted. | Locate the cause based on the error message, rectify the fault, and try again. |
| Cdm.0057 |  | The job engine is invalid. | Specify a correct job engine and try again. |
| Cdm.0058 |  | The combination of submission and execution engines is invalid. | Specify a correct job engine and try again. |
| Cdm.0059 |  | The job has been disabled and cannot be submitted. | Create a job and try again. Alternatively, contact customer service or technical support. |
| Cdm.0060 |  | The link for this job has been disabled. | Change the link and submit the job again. |
| Cdm.0061 |  | The connector cannot be used as the source or destination of a job. | The connector cannot be used as the source or destination of a job. Change the connector and submit the job again. |
| Cdm.0062 |  | The connector is invalid. | Specify a correct connector and try again. |
| Cdm.0063 |  | The table fails to be created. | Locate the cause based on the error message, rectify the fault, and try again. |
| Cdm.0064 |  | The data format is incorrect. | Check whether the data format is correct based on the error message. If it is not, correct it and try again. |
| Cdm.0065 |  | The timer fails to be started. | Contact customer service or technical support. |
| Cdm.0066 |  | The sample value fails to be obtained. | Contact customer service or technical support. |
| Cdm.0067 |  | The schema field fails to be obtained. | Contact customer service or technical support. |
| Cdm.0085 |  | The parameter value exceeds the maximum value. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0089 |  | The configuration item does not exist. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0100 |  | The job does not exist. | Specify a correct job and try again. |
| Cdm.0101 |  | The link does not exist. | Specify a correct link and try again. |
| Cdm.0102 |  | The connector does not exist. | Specify a correct connector and try again. |
| Cdm.0104 |  | The job name already exists. | Rename the job and try again. |
| Cdm.0201 |  | The instance fails to be obtained. | Contact customer service or technical support. |
| Cdm.0202 |  | The job status is unknown. | Try again later or contact customer service or technical support. |
| Cdm.0204 |  | No MRS link is created. | Go to the Links page to create an MRS link and try again. |
| Cdm.0230 |  | The class fails to be loaded. | Contact customer service or technical support. |
| Cdm.0231 |  | The class fails to be initialized. | Contact customer service or technical support. |
| Cdm.0232 |  | Data fails to be written. | Contact customer service or technical support. |
| Cdm.0233 |  | An exception occurs during data extraction. | Contact customer service or technical support. |
| Cdm.0234 |  | An exception occurs during data loading. | Contact customer service or technical support. |
| Cdm.0235 |  | All data has been used up. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0236 |  | Invalid partitions have been retrieved from Partitioner. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0238 |  | The parameter is invalid. | Change the parameter value based on the error message and try again. |
| Cdm.0240 |  | The file status fails to be obtained. | Contact customer service or technical support. |
| Cdm.0241 |  | The file type fails to be obtained. | Contact customer service or technical support. |
| Cdm.0242 |  | An exception occurs during file check. | Contact customer service or technical support. |
| Cdm.0243 |  | Rename failed. | Rename the job and try again. |
| Cdm.0244 |  | The file fails to be created. | Check whether you have the permissions or try again later. If the fault persists, contact customer service or technical support. |
| Cdm.0245 |  | The file fails to be deleted. | Check whether you have the permissions or try again later. If the fault persists, contact customer service or technical support. |
| Cdm.0246 |  | The directory fails to be created. | Check whether you have the permissions or try again later. If the fault persists, contact customer service or technical support. |
| Cdm.0247 |  | HBase operation failed. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0248 |  | Data fails to be cleared. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0249 |  | The file name is invalid. | Change the file name and try again. |
| Cdm.0250 |  | Operations on path %s are not allowed. | Check whether you have the permissions or try again later. If the fault persists, contact customer service or technical support. |
| Cdm.0251 |  | Data fails to be uploaded to HBase. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0307 |  | The connection lease for the requested transaction fails to be obtained. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0315 |  | The link already exists. | Specify another link name and try again. |
| Cdm.0316 |  | The link that does not exist cannot be updated. | Specify a correct link and try again. |
| Cdm.0317 |  | The link is invalid. | Specify a correct link and try again. |
| Cdm.0318 |  | The job already exists. | Specify another job name and try again. |
| Cdm.0319 |  | The job that does not exist cannot be updated. | Check whether the job to be updated exists. If it does, change the job name and try again. |
| Cdm.0320 |  | The job is invalid. | Contact customer service or technical support. |
| Cdm.0321 |  | The link has been used. | Release the link and try again. |
| Cdm.0322 |  | The job has been used. | Contact customer service or technical support. |
| Cdm.0323 |  | The submission already exists. | Try again later. |
| Cdm.0327 |  | Link or job %s is invalid. | Specify a correct link or job and try again. |
| Cdm.0411 |  | An error occurs when connecting to the file server. | Contact customer service or technical support. |
| Cdm.0413 |  | An error occurs in data transfer to the file server. | Contact customer service or technical support. |
| Cdm.0415 |  | An error occurs when downloading files from the file server. | Contact customer service or technical support. |
| Cdm.0416 |  | An error occurs when extracting data. | Contact customer service or technical support. |
| Cdm.0420 |  | The source file or source directory does not exist. | Check whether the source file or source directory exists. If it does not, specify a correct source file or directory and try again. |
| Cdm.0423 |  | Duplicate files exist in the destination path. | Delete duplicate files from the destination path and try again. |
| Cdm.0467 |  | Connect timeout. | Check whether the IP address, host name, and port number are correct, and whether the network security group and firewall are correctly configured. |
| Cdm.0501 |  | The URI is invalid. | Specify a correct URI and try again. |
| Cdm.0518 |  | HDFS fails to be connected. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0600 |  | The FTP server fails to be connected. | It is possible that the network is disconnected, no security group or firewall rule is configured to allow access, the FTP host name cannot be parsed, or the FTP username or password is incorrect. If the fault persists, contact customer service or technical support. |
| Cdm.0700 |  | The SFTP server fails to be connected. | It is possible that the network is disconnected, no security group or firewall rule is configured to allow access, the SFTP host name cannot be parsed, or the SFTP username or password is incorrect. If the fault persists, contact customer service or technical support. |
| Cdm.0800 |  | The OBS server fails to be connected. | It is possible that the OBS endpoint is inconsistent with the current region, the AK/SK pair is incorrect, the AK/SK pair is not the one of the current user, or no security group or firewall rule is configured to allow access. If the fault persists, contact customer service or technical support. |
| Cdm.0801 |  | The OBS bucket does not exist. | The OBS bucket may not exist or is not in the current region. Specify a correct OBS bucket and try again. |
| Cdm.0831 |  | The KODO server fails to be connected. | Contact customer service or technical support. |
| Cdm.0900 |  | The table does not exist. | Specify a correct table name and try again. |
| Cdm.0901 |  | The database server fails to be connected. | Contact customer service or technical support. |
| Cdm.0902 |  | The SQL statement fails to be executed. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0903 |  | Metadata fails to be obtained. | Check whether the quote character is correct or whether the database table exists when you create the link. If the fault persists, contact customer service or technical support. |
| Cdm.0904 |  | An error occurs when retrieving data from the result. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0913 |  | Either Schema or SQL must be specified. | Specify one of them and try again. |
| Cdm.0916 |  | The previous value is not specified in incremental reading. | Specify the previous value and try again. |
| Cdm.0917 |  | The field is missing. | Contact customer service or technical support. |
| Cdm.0921 |  | The type is invalid. | Specify a correct type and try again. |
| Cdm.0925 |  | The partition field contains unsupported values. | Correct the values and try again. |
| Cdm.0926 |  | The schema field fails to be obtained. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0927 |  | The relay table cannot be empty. | Specify an empty relay table and try again. |
| Cdm.0928 |  | An error occurs when transferring data from the relay table to the destination table. | Contact customer service or technical support. |
| Cdm.0931 |  | The value of the schema field [%s] does not match that of the field [%s] in the result set. | Change the schema value to be the same as that in the result set and try again. |
| Cdm.0932 |  | The maximum value of the field cannot be found. | Contact customer service or technical support. |
| Cdm.0934 |  | Tables with the same name exist in different schemas/catalogs. | Contact customer service or technical support. |
| Cdm.0936 |  | The number of dirty data records reaches the upper limit. | Edit the job and increase the number of dirty data records. |
| Cdm.0940 |  | Precise match of the table name failed. | Specify a correct table name and try again. |
| Cdm.0941 |  | The server fails to be connected. | Check whether the IP address, host name, and port number are correct, and whether the network security group and firewall are correctly configured. Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.0950 |  | The authentication information cannot be connected to the database. | Correct the authentication information and try again. |
| Cdm.0962 |  | No host IP address is specified. | Specify the host IP address and try again. |
| Cdm.0963 |  | No host port is specified. | Specify the host port and try again. |
| Cdm.0964 |  | No database is specified. | Specify a database and try again. |
| Cdm.0989 |  | The jdbc operation fails to be executed. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1000 |  | The Hive table does not exist. | Specify a correct Hive table name and try again. |
| Cdm.1010 |  | The URI is invalid. | Specify a correct URI and try again. Correct URI examples: hdfs://example.com:8020/、hdfs://example.com/、file:///、file:///tmp、file://localhost/tmp |
| Cdm.1011 |  | Hive fails to be connected. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1100 |  | The table does not exist. | Enter a correct table name and try again. |
| Cdm.1101 |  | The link fails to be obtained. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1102 |  | The table fails to be created. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1103 |  | No rowkey is set. | Set the rowkey and try again. |
| Cdm.1104 |  | The table fails to be opened. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1105 |  | The job fails to be initialized. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1111 |  | The table name is not specified. | Specify a correct table name and try again. |
| Cdm.1114 |  | Rowkey is empty. | Fix the error based on the error message. |
| Cdm.1115 |  | Columns is empty. | Fix the error based on the error message. |
| Cdm.1116 |  | The column name already exists. | Fix the error based on the error message. |
| Cdm.1117 |  | An error occurs when checking whether the table exists. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1118 |  | The table does not contain the specified column family. | Specify a column family and try again. |
| Cdm.1120 |  | The table contains data. Clear the data or reset the parameter to determine whether to clear the table data before importing the table. | Fix the error based on the error message. |
| Cdm.1121 |  | The link fails to be closed. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1201 |  | The Redis server fails to be connected. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1203 |  | Data fails to be extracted from the Redis server. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1205 |  | The prefix of the Redis value cannot be empty. | Delete the whitespace before the Redis prefix and try again. |
| Cdm.1206 |  | The storage type of the Redis value must be string or hash. | Fix the error based on the error message. |
| Cdm.1207 |  | The value storage type is string, but Value Delimiter is not specified. | Specify a value delimiter and try again. |
| Cdm.1208 |  | columnList of Redis must be specified. | Specify columnList and try again. |
| Cdm.1209 |  | Redis Key Delimiter cannot be empty. | Specify a correct delimiter and try again. |
| Cdm.1210 |  | primaryKeyList of Redis is not specified. | Specify primaryKeyList and try again. |
| Cdm.1211 |  | primaryKeyList of Redis does not exist in columnList. | Specify primaryKeyList and try again. |
| Cdm.1213 |  | Redis Server Address is not specified. | Specify Redis Server Address and try again. |
| Cdm.1301 |  | The MongoDB server fails to be connected. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1302 |  | Data fails to be extracted from the MongoDB server. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1304 |  | The MongoDB server set is not specified. | Specify the MongoDB server set and try again. |
| Cdm.1305 |  | Server Address of MongoDB is not specified. | Specify Server Address and try again. |
| Cdm.1306 |  | The database name of the MongoDB service is not specified. | Specify a database and try again. |
| Cdm.1307 |  | serverlist of MongoDB is not specified. | Specify serverlist and try again. |
| Cdm.1501 |  | The Elasticsearch server fails to be connected. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1502 |  | Data fails to be written to the Elasticsearch server. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1503 |  | The Elasticsearch link fails to be closed. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1504 |  | An error occurs when obtaining the Elasticsearch index. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1505 |  | An error occurs when obtaining the Elasticsearch type. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1506 |  | An error occurs when obtaining the Elasticsearch file field. | Locate the cause based on the error message. If the fault persists, contact customer service or technical support. |
| Cdm.1508 |  | The host name or IP address of the Elasticsearch server is not specified. | Specify the host name or IP address and try again. |
| Cdm.1510 |  | The Elasticsearch index is not specified. | Specify an index and try again. |
| Cdm.1511 |  | The Elasticsearch type is not specified. | Specify a type and try again. |
| Cdm.1513 |  | columnList does not contain the field type definition. | Include the field type definition and try again. |
| Cdm.1514 |  | columnList does not contain primaryKey. | Specify primaryKey and try again. |
| Cdm.1516 |  | The column name is invalid. | Enter a correct column name and try again. |
| Cdm.1517 |  | An error occurs when obtaining the number of documents. | Contact customer service or technical support. |
| Cdm.1519 |  | An error occurs when extracting data. | Contact customer service or technical support. |
| Cdm.1601 |  | The server fails to be connected. | Contact customer service or technical support. |
| Cdm.1603 |  | The sample value of topic %s fails to be obtained. | Contact customer service or technical support. |
| Cdm.1604 |  | No data exists in the topic. | Locate the cause. Alternatively, change the topic and try again. |

